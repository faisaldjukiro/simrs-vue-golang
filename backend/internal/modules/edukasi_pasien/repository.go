package edukasi_pasien

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"

	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-sql-driver/mysql"
	"simrs-backend/internal/shared/khanzamutasi"
)

var ErrValidasi = errors.New("catatan edukasi tidak valid")
var ErrAkses = errors.New("catatan hanya boleh diubah oleh petugas pencatat atau administrator")
var ErrKonflik = errors.New("catatan berubah, hilang, atau tidak unik; muat ulang riwayat")
var ErrDuplikat = errors.New("catatan pada waktu tersebut sudah ada atau tabel masih membatasi satu catatan per hari; muat ulang riwayat. Jika jam berbeda, hubungi administrator untuk memperbarui kunci tabel edukasi")
var ErrFotoTerunggah = errors.New("foto sudah terkirim ke server berkas, tetapi penyimpanan catatan belum berhasil dikonfirmasi; muat ulang riwayat sebelum mencoba kembali")

const tabel = "catatan_edukasi"

type Input struct {
	NoRawat string            `json:"no_rawat"`
	Sumber  string            `json:"sumber"`
	Data    map[string]string `json:"data"`
	Asli    map[string]string `json:"asli"`
}

type Catatan struct {
	Data            map[string]string `json:"data"`
	Sumber          string            `json:"sumber"`
	BisaUbah        bool              `json:"bisa_ubah"`
	NamaPetugas     string            `json:"nama_petugas"`
	NamaRuangan     string            `json:"nama_ruangan"`
	NamaVerifikator string            `json:"nama_verifikator"`
	FotoURL         string            `json:"foto_url"`
	FotoPenerimaURL string            `json:"foto_penerima_url"`
}

type Hasil struct {
	FotoPenerimaTersedia  bool      `json:"foto_penerima_tersedia"`
	NamaPenerimaTersedia  bool      `json:"nama_penerima_tersedia"`
	ParafPenerimaTersedia bool      `json:"paraf_penerima_tersedia"`
	ParafTersedia         bool      `json:"paraf_tersedia"`
	Catatan               []Catatan `json:"catatan"`
	PetugasLogin          Pilihan   `json:"petugas_login"`
	BolehPilihPetugas     bool      `json:"boleh_pilih_petugas"`
}

type Pilihan struct {
	Kode string `json:"kode"`
	Nama string `json:"nama"`
}

type Repositori struct{ simrs *sql.DB }

func NewRepositori(simrs *sql.DB) *Repositori { return &Repositori{simrs: simrs} }

func Kolom() []string {
	return []string{"tgl_perawatan", "jam_rawat", "kd_ruangan", "nip", "metode", "durasi", "materi", "penerima", "keterangan", "foto",
		"kemampuan_membaca", "tingkat_pendidikan", "bahasa", "hambatan_emosional", "motivasi", "keterbatasan_fisik", "keterbatasan_kognitif", "kesediaan_menerima", "nilai_budaya",
		"tingkat_pemahaman", "catatan_verifikasi", "status_verifikasi", "tanggal_verifikasi", "nip_verifikator", "paraf_petugas", "nama_penerima", "paraf_penerima", "foto_penerima"}
}

func Validasi(in *Input) error {
	return validasiInput(in, nil)
}

func validasiInput(in *Input, fotoBaru map[string]bool) error {
	if strings.TrimSpace(in.NoRawat) == "" || len(in.NoRawat) > 17 || in.Data == nil {
		return ErrValidasi
	}

	if _, err := time.Parse("2006-01-02", in.Data["tgl_perawatan"]); err != nil {
		return fmt.Errorf("%w: tanggal tidak valid", ErrValidasi)
	}
	if len(in.Data["jam_rawat"]) == 5 {
		in.Data["jam_rawat"] += ":00"
	}
	if _, err := time.Parse("15:04:05", in.Data["jam_rawat"]); err != nil {
		return fmt.Errorf("%w: jam tidak valid", ErrValidasi)
	}
	switch in.Data["metode"] {
	case "Audio", "Demonstrasi", "Lisan", "Tulisan", "Visual":
	default:
		return fmt.Errorf("%w: metode edukasi tidak valid", ErrValidasi)
	}
	// Sesuai struktur catatan_edukasi SIMRS yang dikonfirmasi pengguna.
	// Tolak kelebihan panjang, jangan memotong isi catatan klinis.
	for k, batas := range map[string]int{"kd_ruangan": 30, "nip": 20, "durasi": 30, "penerima": 30, "keterangan": 255, "foto": 255, "foto_penerima": 255, "nama_penerima": 100,
		"kemampuan_membaca": 30, "tingkat_pendidikan": 30, "bahasa": 50, "hambatan_emosional": 255, "motivasi": 100, "keterbatasan_fisik": 255, "keterbatasan_kognitif": 255, "kesediaan_menerima": 30, "nilai_budaya": 255,
		"tingkat_pemahaman": 30, "status_verifikasi": 20, "nip_verifikator": 20} {
		in.Data[k] = strings.TrimSpace(in.Data[k])
		if utf8.RuneCountInString(in.Data[k]) > batas {
			return fmt.Errorf("%w: %s maksimal %d karakter", ErrValidasi, k, batas)
		}
	}
	if in.Data["nip"] == "" {
		return fmt.Errorf("%w: petugas wajib diisi", ErrValidasi)
	}

	return validasiAsesmen(in, fotoBaru)
}

func (r *Repositori) Daftar(ctx context.Context, no, username string, admin bool) (Hasil, error) {
	h := Hasil{Catatan: []Catatan{}}
	if strings.TrimSpace(no) == "" || len(no) > 17 {
		return h, ErrValidasi
	}

	h.BolehPilihPetugas = admin
	tersedia, err := r.kolomBuktiTersedia(ctx)
	if err != nil {
		return h, err
	}
	h.ParafTersedia = tersedia["paraf_petugas"]
	h.ParafPenerimaTersedia = tersedia["nama_penerima"] && tersedia["paraf_penerima"]
	h.FotoPenerimaTersedia = tersedia["foto_penerima"]
	h.NamaPenerimaTersedia = tersedia["nama_penerima"]
	err = r.simrs.QueryRowContext(ctx, "SELECT nip,nama FROM petugas WHERE nip=?", username).Scan(&h.PetugasLogin.Kode, &h.PetugasLogin.Nama)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return h, err
	}

	for _, sumber := range []struct {
		db          *sql.DB
		tabel, nama string
		ubah        bool
	}{
		{r.simrs, tabel, "SIMRS", true},
	} {
		selects := []string{"DATE_FORMAT(c.tgl_perawatan,'%Y-%m-%d')", "TIME_FORMAT(c.jam_rawat,'%H:%i:%s')"}
		for _, k := range Kolom()[2:] {
			if kolomBuktiOpsional(k) && !tersedia[k] {
				selects = append(selects, "''")
				continue
			}
			if k == "tanggal_verifikasi" {
				selects = append(selects, "COALESCE(DATE_FORMAT(c.tanggal_verifikasi,'%Y-%m-%d %H:%i:%s'),'')")
				continue
			}
			selects = append(selects, "COALESCE(c."+k+",'')")
		}
		rows, err := sumber.db.QueryContext(ctx, "SELECT "+strings.Join(selects, ",")+" FROM "+sumber.tabel+" c WHERE c.no_rawat=? ORDER BY c.tgl_perawatan DESC,c.jam_rawat DESC", no)
		if err != nil {
			return h, err
		}
		for rows.Next() {
			nilai := make([]string, len(selects))
			tujuan := make([]any, len(nilai))
			for i := range nilai {
				tujuan[i] = &nilai[i]
			}
			if err := rows.Scan(tujuan...); err != nil {
				rows.Close()
				return h, err
			}
			c := Catatan{Data: map[string]string{}, Sumber: sumber.nama, BisaUbah: sumber.ubah && (admin || (username != "" && nilai[3] == username))}
			for i, k := range Kolom() {
				c.Data[k] = nilai[i]
			}
			h.Catatan = append(h.Catatan, c)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return h, err
		}
	}
	sort.SliceStable(h.Catatan, func(i, j int) bool {
		return h.Catatan[i].Data["tgl_perawatan"]+h.Catatan[i].Data["jam_rawat"] > h.Catatan[j].Data["tgl_perawatan"]+h.Catatan[j].Data["jam_rawat"]
	})
	if err := r.lengkapiNama(ctx, h.Catatan); err != nil {
		return h, err
	}
	return h, nil
}

// Referensi selalu dibaca dari koneksi SIMRS lama.
func (r *Repositori) Referensi(ctx context.Context, jenis, q, username string, admin bool) ([]Pilihan, error) {
	query := ""
	switch jenis {
	case "petugas":
		query = "SELECT nip,nama FROM petugas WHERE (nip LIKE ? OR nama LIKE ?)"
	case "ruangan":
		query = "SELECT kd_ruangan,nama_ruangan FROM ruangan WHERE (kd_ruangan LIKE ? OR nama_ruangan LIKE ?)"
	default:
		return nil, ErrValidasi
	}
	q = strings.TrimSpace(q)
	if len(q) > 100 {
		return nil, ErrValidasi
	}
	args := []any{"%" + q + "%", "%" + q + "%"}
	if jenis == "petugas" && !admin {
		query += " AND nip=?"
		args = append(args, username)
	}
	rows, err := r.simrs.QueryContext(ctx, query+" ORDER BY 2 LIMIT 30", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	hasil := []Pilihan{}
	for rows.Next() {
		var p Pilihan
		if err = rows.Scan(&p.Kode, &p.Nama); err != nil {
			return nil, err
		}
		hasil = append(hasil, p)
	}
	return hasil, rows.Err()
}

func (r *Repositori) lengkapiNama(ctx context.Context, catatan []Catatan) error {
	for _, ref := range []struct{ kolom, tabel, nama, kunci string }{
		{"nip", "petugas", "nama", "nip"}, {"kd_ruangan", "ruangan", "nama_ruangan", "kd_ruangan"}, {"nip_verifikator", "petugas", "nama", "nip"},
	} {
		keys := []any{}
		seen := map[string]bool{}
		for _, c := range catatan {
			v := c.Data[ref.kolom]
			if v != "" && !seen[v] {
				keys = append(keys, v)
				seen[v] = true
			}
		}
		if len(keys) == 0 {
			continue
		}
		marks := strings.TrimSuffix(strings.Repeat("?,", len(keys)), ",")
		rows, err := r.simrs.QueryContext(ctx, "SELECT "+ref.kunci+","+ref.nama+" FROM "+ref.tabel+" WHERE "+ref.kunci+" IN ("+marks+")", keys...)
		if err != nil {
			return err
		}
		nama := map[string]string{}
		for rows.Next() {
			var k, n string
			if err = rows.Scan(&k, &n); err != nil {
				rows.Close()
				return err
			}
			nama[k] = n
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		for i := range catatan {
			if ref.kolom == "nip" {
				catatan[i].NamaPetugas = nama[catatan[i].Data["nip"]]
			} else if ref.kolom == "nip_verifikator" {
				catatan[i].NamaVerifikator = nama[catatan[i].Data["nip_verifikator"]]
			} else {
				catatan[i].NamaRuangan = nama[catatan[i].Data["kd_ruangan"]]
			}
		}
	}
	return nil
}

func (r *Repositori) Mutasi(ctx context.Context, in Input, metode, username string, admin bool) error {
	return r.MutasiDenganFoto(ctx, in, metode, username, admin, nil)
}

// Unggah hanya dipanggil setelah validasi, penguncian snapshot, dan mutasi SQL berhasil.
// File di server berkas tidak ikut transaksi MySQL; kegagalan sesudah upload dilaporkan khusus.
func (r *Repositori) MutasiDenganFoto(ctx context.Context, in Input, metode, username string, admin bool, unggah func() (string, error)) (err error) {
	upload := map[string]func() (string, error){}
	if unggah != nil {
		upload["foto"] = unggah
	}
	return r.MutasiDenganBukti(ctx, in, metode, username, admin, upload)
}

func (r *Repositori) MutasiDenganBukti(ctx context.Context, in Input, metode, username string, admin bool, unggah map[string]func() (string, error)) (err error) {
	fotoBaru := map[string]bool{}
	for k, fn := range unggah {
		if (k != "foto" && k != "foto_penerima") || fn == nil || metode == "DELETE" {
			return ErrValidasi
		}
		fotoBaru[k] = true
	}
	if in.NoRawat == "" || len(in.NoRawat) > 17 {
		return ErrValidasi
	}
	if metode != "POST" && metode != "PUT" && metode != "DELETE" {
		return ErrValidasi
	}
	if metode != "POST" && in.Sumber != "SIMRS" {
		return fmt.Errorf("%w: arsip lokal hanya baca; rekonsiliasi diperlukan", ErrValidasi)
	}
	if metode != "DELETE" {
		if in.Data == nil {
			return ErrValidasi
		}
		for _, k := range []string{"foto", "foto_penerima"} {
			if _, ada := in.Data[k]; !ada && metode == "PUT" {
				in.Data[k] = in.Asli[k]
			}
			if in.Data[k] != "" && (metode == "POST" || in.Data[k] != in.Asli[k]) {
				return fmt.Errorf("%w: foto baru wajib dikirim sebagai file upload", ErrValidasi)
			}
		}
		if err = validasiInput(&in, fotoBaru); err != nil {
			return err
		}

		if !admin && (username == "" || in.Data["nip"] != username) {
			return ErrAkses
		}
		if !admin && in.Data["status_verifikasi"] == "Terverifikasi" && in.Data["nip_verifikator"] != "" && in.Data["nip_verifikator"] != in.Asli["nip_verifikator"] && in.Data["nip_verifikator"] != username {
			return fmt.Errorf("%w: verifikator harus sesuai petugas login", ErrAkses)
		}
	}
	tersedia, err := r.kolomBuktiTersedia(ctx)
	if err != nil {
		return err
	}
	for _, k := range []string{"paraf_petugas", "nama_penerima", "paraf_penerima", "foto_penerima"} {
		if !tersedia[k] && (in.Data[k] != "" || in.Asli[k] != "" || fotoBaru[k]) {
			return fmt.Errorf("%w: penyimpanan bukti belum tersedia; administrator perlu menambahkan kolom %s pada catatan_edukasi", ErrValidasi, k)
		}
	}
	if metode == "PUT" {
		for _, paraf := range []string{"paraf_petugas", "paraf_penerima"} {
			if in.Data[paraf] == "" || in.Data[paraf] != in.Asli[paraf] {
				continue
			}
			for _, k := range Kolom() {
				if !kolomGambarBukti(k) && in.Data[k] != in.Asli[k] {
					return fmt.Errorf("%w: isi edukasi berubah; gambar ulang paraf pemberi dan penerima", ErrValidasi)
				}
			}
		}
	}
	kolom := []string{"no_rawat"}
	for _, k := range Kolom() {
		if !kolomBuktiOpsional(k) || tersedia[k] {
			kolom = append(kolom, k)
		}
	}
	lama, baru := []any{in.NoRawat}, []any{in.NoRawat}
	for _, k := range kolom[1:] {
		if metode != "POST" {
			if _, ok := in.Asli[k]; !ok {
				return ErrValidasi
			}
		}
		lama = append(lama, in.Asli[k])
		baru = append(baru, nilaiSimpan(k, in.Data[k]))
	}
	if metode != "POST" && !admin && (username == "" || in.Asli["nip"] != username) {
		return ErrAkses
	}
	var ada bool
	if err = r.simrs.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM reg_periksa WHERE no_rawat=?)", in.NoRawat).Scan(&ada); err != nil {
		return err
	}
	if !ada {
		return fmt.Errorf("%w: kunjungan tidak ditemukan", ErrValidasi)
	}

	if metode != "DELETE" {
		for _, ref := range []struct{ tabel, kolom, input string }{{"petugas", "nip", "nip"}, {"ruangan", "kd_ruangan", "kd_ruangan"}, {"petugas", "nip", "nip_verifikator"}} {
			// Java tidak mewajibkan ruangan; nilai kosong tetap mengikuti aturan tabel SIMRS.
			if ref.input != "nip" && in.Data[ref.input] == "" {
				continue
			}
			if err = r.simrs.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM "+ref.tabel+" WHERE "+ref.kolom+"=?)", in.Data[ref.input]).Scan(&ada); err != nil {
				return err
			}
			if !ada {
				return fmt.Errorf("%w: %s tidak ditemukan", ErrValidasi, ref.tabel)
			}
		}
	}

	defer func() {
		var e *mysql.MySQLError
		var konflik error
		if errors.As(err, &e) && e.Number == 1062 {
			konflik = ErrDuplikat
		} else if errors.Is(err, khanzamutasi.ErrKonflik) {
			konflik = ErrKonflik
		}
		if konflik != nil {
			if errors.Is(err, ErrFotoTerunggah) {
				err = errors.Join(konflik, ErrFotoTerunggah)
			} else {
				err = konflik
			}
		}
	}()
	tx, err := r.simrs.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if len(unggah) > 0 {
		var engine string
		if err = tx.QueryRowContext(ctx, `SELECT ENGINE FROM information_schema.TABLES WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME=?`, tabel).Scan(&engine); err != nil {
			return err
		}
		if !strings.EqualFold(engine, "InnoDB") {
			return fmt.Errorf("%w: penyimpanan foto memerlukan tabel catatan_edukasi dengan transaksi InnoDB", ErrValidasi)
		}
	}
	where, args := khanzamutasi.Kondisi(kolom, lama)
	if metode != "POST" {
		rows, e := tx.QueryContext(ctx, "SELECT 1 FROM "+tabel+" WHERE "+where+" LIMIT 2 FOR UPDATE", args...)
		if e != nil {
			return e
		}
		jumlah := 0
		for rows.Next() {
			jumlah++
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return e
		}
		if jumlah != 1 {
			return ErrKonflik
		}
	}
	switch metode {
	case "POST":
		_, err = tx.ExecContext(ctx, "INSERT INTO "+tabel+" ("+strings.Join(kolom, ",")+") VALUES ("+strings.TrimSuffix(strings.Repeat("?,", len(kolom)), ",")+")", baru...)
	case "DELETE":
		_, err = tx.ExecContext(ctx, "DELETE FROM "+tabel+" WHERE "+where+" LIMIT 1", args...)
	default:
		set := make([]string, len(kolom))
		for i, k := range kolom {
			set[i] = k + "=?"
		}
		_, err = tx.ExecContext(ctx, "UPDATE "+tabel+" SET "+strings.Join(set, ",")+" WHERE "+where+" LIMIT 1", append(append([]any(nil), baru...), args...)...)
	}
	if err != nil {
		return err
	}
	if len(unggah) > 0 {
		terunggah := false
		defer func() {
			if err != nil && terunggah {
				err = errors.Join(err, ErrFotoTerunggah)
			}
		}()
		setFoto := []string{}
		nilaiFoto := []any{}
		for _, k := range []string{"foto", "foto_penerima"} {
			fn := unggah[k]
			if fn == nil {
				continue
			}
			lokasi, e := fn()
			if e != nil {
				return e
			}
			terunggah = true
			if lokasi == "" || len(lokasi) > 255 {
				return fmt.Errorf("%w: lokasi foto tidak valid", ErrValidasi)
			}
			if lokasi != in.Data[k] {
				setFoto = append(setFoto, k+"=?")
				nilaiFoto = append(nilaiFoto, lokasi)
			}
		}
		if len(setFoto) > 0 {
			whereFoto, argsFoto := khanzamutasi.Kondisi(kolom, baru)
			// Kondisi membandingkan COALESCE(nilai,''); parameter NULL harus menjadi string kosong.
			for i, nilai := range argsFoto {
				if nilai == nil {
					argsFoto[i] = ""
				}
			}
			hasil, e := tx.ExecContext(ctx, "UPDATE "+tabel+" SET "+strings.Join(setFoto, ",")+" WHERE "+whereFoto+" LIMIT 1", append(nilaiFoto, argsFoto...)...)
			err = e
			if err != nil {
				return err
			}
			jumlah, e := hasil.RowsAffected()
			if e != nil {
				return e
			}
			if jumlah != 1 {
				return ErrKonflik
			}
		}
	}
	return tx.Commit()
}
