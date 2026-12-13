package permintaan_resep

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrResepTidakDitemukan = errors.New("resep tidak ditemukan")
	ErrSudahDivalidasi     = errors.New("resep sudah divalidasi / terlayani sebelumnya")
	ErrPasienBPJSTanpaSEP  = errors.New("gagal validasi: pasien BPJS belum memiliki No. SEP")
	ErrBillingTerkunci     = errors.New("data billing pasien sudah terverifikasi / dikunci")
	ErrTidakAdaObatValid   = errors.New("minimal harus ada 1 obat atau racikan dengan jumlah lebih dari 0 untuk validasi resep")
)

type Repositori struct {
	simrsDB *sql.DB
}

// Resep belum terlayani jika tanggal atau jam pelayanan belum terisi.
const kondisiBelumTerlayani = `(COALESCE(ro.tgl_perawatan, '0000-00-00') = '0000-00-00' OR COALESCE(ro.jam, '00:00:00') = '00:00:00')`

func NewRepositori(simrsDB *sql.DB) *Repositori {
	return &Repositori{simrsDB: simrsDB}
}

func (r *Repositori) DaftarPermintaan(ctx context.Context, f FilterPermintaan) ([]ItemPermintaanResep, error) {
	if strings.TrimSpace(f.TglMulai) == "" {
		f.TglMulai = time.Now().Format("2006-01-02")
	}
	if strings.TrimSpace(f.TglSelesai) == "" {
		f.TglSelesai = time.Now().Format("2006-01-02")
	}

	query := `
		SELECT 
			ro.no_resep,
			DATE_FORMAT(ro.tgl_peresepan, '%Y-%m-%d') AS tgl_peresepan,
			TIME_FORMAT(ro.jam_peresepan, '%H:%i:%s') AS jam_peresepan,
			ro.no_rawat,
			rp.no_rkm_medis,
			p.nm_pasien,
			CONCAT(COALESCE(rp.umurdaftar, 0), ' ', COALESCE(rp.sttsumur, 'Th')) AS umur,
			ro.kd_dokter,
			COALESCE(d.nm_dokter, '') AS nm_dokter,
			IF(` + kondisiBelumTerlayani + `, 'Belum Terlayani', 'Sudah Terlayani') AS status,
			CASE 
				WHEN ro.status = 'ranap' THEN COALESCE(b.nm_bangsal, poli.nm_poli, '')
				ELSE COALESCE(poli.nm_poli, '')
			END AS unit_asal,
			COALESCE(rp.kd_poli, '') AS kd_poli,
			CASE 
				WHEN ro.status = 'ranap' THEN 'Rawat Inap'
				WHEN poli.kd_poli LIKE '%IGD%' THEN 'IGD'
				ELSE 'Rawat Jalan'
			END AS jenis_pelayanan,
			COALESCE(pj.png_jawab, '') AS cara_bayar,
			COALESCE(sep.no_sep, '-') AS no_sep,
			IF(ro.tgl_perawatan = '0000-00-00' OR ro.tgl_perawatan IS NULL, '', DATE_FORMAT(ro.tgl_perawatan, '%Y-%m-%d')) AS tgl_perawatan,
			IF(ro.jam = '00:00:00' OR ro.jam IS NULL, '', TIME_FORMAT(ro.jam, '%H:%i:%s')) AS jam,
			IF(ro.tgl_penyerahan = '0000-00-00' OR ro.tgl_penyerahan IS NULL, '', DATE_FORMAT(ro.tgl_penyerahan, '%Y-%m-%d')) AS tgl_penyerahan,
			IF(ro.jam_penyerahan = '00:00:00' OR ro.jam_penyerahan IS NULL, '', TIME_FORMAT(ro.jam_penyerahan, '%H:%i:%s')) AS jam_penyerahan,
			(SELECT COUNT(*) FROM resep_dokter WHERE no_resep = ro.no_resep) AS total_obat,
			(SELECT COUNT(*) FROM resep_dokter_racikan WHERE no_resep = ro.no_resep) AS total_racik
		FROM resep_obat ro
		INNER JOIN reg_periksa rp ON ro.no_rawat = rp.no_rawat
		INNER JOIN pasien p ON rp.no_rkm_medis = p.no_rkm_medis
		LEFT JOIN dokter d ON ro.kd_dokter = d.kd_dokter
		LEFT JOIN poliklinik poli ON rp.kd_poli = poli.kd_poli
		LEFT JOIN penjab pj ON rp.kd_pj = pj.kd_pj
		LEFT JOIN bridging_sep sep ON rp.no_rawat = sep.no_rawat
		LEFT JOIN (
			SELECT ki.no_rawat, MAX(bgl.nm_bangsal) AS nm_bangsal
			FROM kamar_inap ki
			INNER JOIN kamar kmr ON ki.kd_kamar = kmr.kd_kamar
			INNER JOIN bangsal bgl ON kmr.kd_bangsal = bgl.kd_bangsal
			WHERE ki.stts_pulang = '-'
			GROUP BY ki.no_rawat
		) b ON b.no_rawat = ro.no_rawat
		WHERE ro.tgl_peresepan BETWEEN ? AND ?
	`

	args := []any{f.TglMulai, f.TglSelesai}

	if f.KdDokter != "" {
		query += ` AND ro.kd_dokter = ?`
		args = append(args, f.KdDokter)
	}

	if f.KdPoli != "" {
		query += ` AND rp.kd_poli = ?`
		args = append(args, f.KdPoli)
	}

	if f.Status == "Sudah Terlayani" {
		query += ` AND NOT ` + kondisiBelumTerlayani
	} else if f.Status == "Belum Terlayani" {
		query += ` AND ` + kondisiBelumTerlayani
	}

	if f.JenisPelayanan == "Rawat Inap" || f.JenisPelayanan == "ranap" {
		query += ` AND ro.status = 'ranap'`
	} else if f.JenisPelayanan == "Rawat Jalan" || f.JenisPelayanan == "ralan" {
		query += ` AND ro.status = 'ralan'`
	} else if f.JenisPelayanan == "IGD" {
		query += ` AND poli.kd_poli LIKE '%IGD%'`
	}

	if strings.TrimSpace(f.Keyword) != "" {
		kw := "%" + strings.TrimSpace(f.Keyword) + "%"
		query += ` AND (ro.no_resep LIKE ? OR ro.no_rawat LIKE ? OR rp.no_rkm_medis LIKE ? OR p.nm_pasien LIKE ? OR d.nm_dokter LIKE ? OR pj.png_jawab LIKE ? OR sep.no_sep LIKE ?)`
		args = append(args, kw, kw, kw, kw, kw, kw, kw)
	}

	query += ` ORDER BY ro.tgl_peresepan DESC, ro.jam_peresepan DESC LIMIT 300`

	rows, err := r.simrsDB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal query daftar permintaan resep: %w", err)
	}
	defer rows.Close()

	var daftar []ItemPermintaanResep
	for rows.Next() {
		var item ItemPermintaanResep
		err := rows.Scan(
			&item.NoResep,
			&item.TglPeresepan,
			&item.JamPeresepan,
			&item.NoRawat,
			&item.NoRKM,
			&item.NamaPasien,
			&item.Umur,
			&item.KdDokter,
			&item.DokterPeresep,
			&item.Status,
			&item.UnitAsal,
			&item.KdPoli,
			&item.JenisPelayanan,
			&item.CaraBayar,
			&item.NoSEP,
			&item.TglPerawatan,
			&item.Jam,
			&item.TglPenyerahan,
			&item.JamPenyerahan,
			&item.TotalObat,
			&item.TotalRacik,
		)
		if err != nil {
			return nil, fmt.Errorf("gagal scan item permintaan resep: %w", err)
		}
		item.TglPermintaan = fmt.Sprintf("%s %s", item.TglPeresepan, item.JamPeresepan)
		daftar = append(daftar, item)
	}

	return daftar, rows.Err()
}

func normalisasiPosisiFornas(posisi string) string {
	if strings.EqualFold(strings.TrimSpace(posisi), "ranap") || strings.EqualFold(strings.TrimSpace(posisi), "Rawat Inap") {
		return "ranap"
	}
	return "ralan"
}

// leftJoinFornasSQL menyusun JOIN obat_fornas_non_fornas aktif dengan prioritas
// kecocokan: 1) posisi + kd_poli, 2) posisi + poli umum (NULL), 3) aturan aktif poli umum.
func leftJoinFornasSQL(kolomKode string) string {
	return `
		LEFT JOIN (
			SELECT
				kode_brng,
				COALESCE(
					MAX(CASE WHEN posisi = ? AND kd_poli = ? THEN CAST(kategori AS CHAR) END),
					MAX(CASE WHEN posisi = ? AND (kd_poli IS NULL OR kd_poli = '') THEN CAST(kategori AS CHAR) END),
					MAX(CAST(kategori AS CHAR))
				) AS kategori
			FROM obat_fornas_non_fornas
			WHERE status = 'aktif'
			  AND (kd_poli = ? OR kd_poli IS NULL OR kd_poli = '')
			GROUP BY kode_brng
		) ofn ON ofn.kode_brng = ` + kolomKode + "\n"
}

func (r *Repositori) DetailPermintaan(ctx context.Context, noResep string) (*DetailPermintaanResep, error) {
	headerQuery := `
		SELECT 
			ro.no_resep,
			DATE_FORMAT(ro.tgl_peresepan, '%Y-%m-%d') AS tgl_peresepan,
			TIME_FORMAT(ro.jam_peresepan, '%H:%i:%s') AS jam_peresepan,
			ro.no_rawat,
			rp.no_rkm_medis,
			p.nm_pasien,
			CONCAT(COALESCE(rp.umurdaftar, 0), ' ', COALESCE(rp.sttsumur, 'Th')) AS umur,
			ro.kd_dokter,
			COALESCE(d.nm_dokter, '') AS nm_dokter,
			IF(` + kondisiBelumTerlayani + `, 'Belum Terlayani', 'Sudah Terlayani') AS status,
			CASE 
				WHEN ro.status = 'ranap' THEN COALESCE(b.nm_bangsal, poli.nm_poli, '')
				ELSE COALESCE(poli.nm_poli, '')
			END AS unit_asal,
			COALESCE(rp.kd_poli, '') AS kd_poli,
			CASE 
				WHEN ro.status = 'ranap' THEN 'Rawat Inap'
				WHEN poli.kd_poli LIKE '%IGD%' THEN 'IGD'
				ELSE 'Rawat Jalan'
			END AS jenis_pelayanan,
			COALESCE(pj.png_jawab, '') AS cara_bayar,
			COALESCE(sep.no_sep, '-') AS no_sep,
			IF(ro.tgl_perawatan = '0000-00-00' OR ro.tgl_perawatan IS NULL, '', DATE_FORMAT(ro.tgl_perawatan, '%Y-%m-%d')) AS tgl_perawatan,
			IF(ro.jam = '00:00:00' OR ro.jam IS NULL, '', TIME_FORMAT(ro.jam, '%H:%i:%s')) AS jam,
			IF(ro.tgl_penyerahan = '0000-00-00' OR ro.tgl_penyerahan IS NULL, '', DATE_FORMAT(ro.tgl_penyerahan, '%Y-%m-%d')) AS tgl_penyerahan,
			IF(ro.jam_penyerahan = '00:00:00' OR ro.jam_penyerahan IS NULL, '', TIME_FORMAT(ro.jam_penyerahan, '%H:%i:%s')) AS jam_penyerahan
		FROM resep_obat ro
		INNER JOIN reg_periksa rp ON ro.no_rawat = rp.no_rawat
		INNER JOIN pasien p ON rp.no_rkm_medis = p.no_rkm_medis
		LEFT JOIN dokter d ON ro.kd_dokter = d.kd_dokter
		LEFT JOIN poliklinik poli ON rp.kd_poli = poli.kd_poli
		LEFT JOIN penjab pj ON rp.kd_pj = pj.kd_pj
		LEFT JOIN bridging_sep sep ON rp.no_rawat = sep.no_rawat
		LEFT JOIN (
			SELECT ki.no_rawat, MAX(bgl.nm_bangsal) AS nm_bangsal
			FROM kamar_inap ki
			INNER JOIN kamar kmr ON ki.kd_kamar = kmr.kd_kamar
			INNER JOIN bangsal bgl ON kmr.kd_bangsal = bgl.kd_bangsal
			WHERE ki.stts_pulang = '-'
			GROUP BY ki.no_rawat
		) b ON b.no_rawat = ro.no_rawat
		WHERE ro.no_resep = ?
	`

	var header ItemPermintaanResep
	err := r.simrsDB.QueryRowContext(ctx, headerQuery, noResep).Scan(
		&header.NoResep,
		&header.TglPeresepan,
		&header.JamPeresepan,
		&header.NoRawat,
		&header.NoRKM,
		&header.NamaPasien,
		&header.Umur,
		&header.KdDokter,
		&header.DokterPeresep,
		&header.Status,
		&header.UnitAsal,
		&header.KdPoli,
		&header.JenisPelayanan,
		&header.CaraBayar,
		&header.NoSEP,
		&header.TglPerawatan,
		&header.Jam,
		&header.TglPenyerahan,
		&header.JamPenyerahan,
	)
	if err == sql.ErrNoRows {
		return nil, ErrResepTidakDitemukan
	} else if err != nil {
		return nil, fmt.Errorf("gagal query detail resep header: %w", err)
	}
	header.TglPermintaan = fmt.Sprintf("%s %s", header.TglPeresepan, header.JamPeresepan)

	kdBangsal := r.cariDepoDefault(ctx, header.NoRawat, header.JenisPelayanan)
	posisiFornas := normalisasiPosisiFornas(header.JenisPelayanan)
	kdPoliFornas := strings.TrimSpace(header.KdPoli)
	var namaDepo string
	if kdBangsal != "" {
		err := r.simrsDB.QueryRowContext(ctx, `SELECT COALESCE(nm_bangsal, '') FROM bangsal WHERE kd_bangsal = ?`, kdBangsal).Scan(&namaDepo)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("gagal membaca nama depo: %w", err)
		}
	}

	obatRows, err := r.simrsDB.QueryContext(ctx, `
		SELECT 
			rd.kode_brng,
			db.nama_brng,
			COALESCE(db.kode_sat, '') AS satuan,
			rd.jml,
			COALESCE(rd.aturan_pakai, '') AS aturan_pakai,
			COALESCE(db.ralan, 0) AS harga,
			COALESCE(db.h_beli, 0) AS h_beli,
			COALESCE((SELECT SUM(gb.stok) FROM gudangbarang gb WHERE gb.kode_brng = rd.kode_brng AND gb.kd_bangsal = ?), 0) AS stok,
			COALESCE(db.kapasitas, 1) AS kapasitas,
			COALESCE(ofn.kategori, '') AS kategori_fornas
		FROM resep_dokter rd
		INNER JOIN databarang db ON rd.kode_brng = db.kode_brng
`+leftJoinFornasSQL("rd.kode_brng")+`
		WHERE rd.no_resep = ?
		ORDER BY db.nama_brng
	`, kdBangsal, posisiFornas, kdPoliFornas, posisiFornas, kdPoliFornas, noResep)
	if err != nil {
		return nil, fmt.Errorf("gagal query item obat: %w", err)
	}
	defer obatRows.Close()

	obatList := []ObatItem{}
	for obatRows.Next() {
		var o ObatItem
		if err := obatRows.Scan(&o.KodeBarang, &o.NamaBarang, &o.Satuan, &o.Jumlah, &o.AturanPakai, &o.Harga, &o.HBeli, &o.Stok, &o.Kapasitas, &o.KategoriFornas); err != nil {
			return nil, err
		}
		o.Racikan = false
		o.AsalResep = true
		obatList = append(obatList, o)
	}
	if err := obatRows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca daftar obat resep: %w", err)
	}

	racikRows, err := r.simrsDB.QueryContext(ctx, `
		SELECT 
			rdr.no_racik,
			rdr.nama_racik,
			rdr.kd_racik,
			COALESCE(mr.nm_racik, '') AS nm_metode,
			rdr.jml_dr,
			COALESCE(rdr.aturan_pakai, '') AS aturan_pakai,
			COALESCE(rdr.keterangan, '') AS keterangan
		FROM resep_dokter_racikan rdr
		LEFT JOIN metode_racik mr ON rdr.kd_racik = mr.kd_racik
		WHERE rdr.no_resep = ?
		ORDER BY rdr.no_racik
	`, noResep)
	if err != nil {
		return nil, fmt.Errorf("gagal query resep racikan: %w", err)
	}
	defer racikRows.Close()

	racikanList := []RacikanItem{}
	for racikRows.Next() {
		var rc RacikanItem
		if err := racikRows.Scan(&rc.NoRacik, &rc.NamaRacik, &rc.KdRacik, &rc.NmMetode, &rc.JumlahDr, &rc.AturanPakai, &rc.Keterangan); err != nil {
			return nil, err
		}

		detRows, err := r.simrsDB.QueryContext(ctx, `
			SELECT 
				rdrd.kode_brng,
				db.nama_brng,
				COALESCE(db.kode_sat, '') AS satuan,
				rdrd.jml,
				COALESCE(rdrd.kandungan, '') AS kandungan,
				COALESCE(rdrd.p1, 1) AS p1,
				COALESCE(rdrd.p2, 1) AS p2,
				COALESCE(db.ralan, 0) AS harga,
				COALESCE(db.h_beli, 0) AS h_beli,
				COALESCE((SELECT SUM(gb.stok) FROM gudangbarang gb WHERE gb.kode_brng = rdrd.kode_brng AND gb.kd_bangsal = ?), 0) AS stok,
				COALESCE(db.kapasitas, 1) AS kapasitas,
				COALESCE(ofn.kategori, '') AS kategori_fornas
			FROM resep_dokter_racikan_detail rdrd
			INNER JOIN databarang db ON rdrd.kode_brng = db.kode_brng
`+leftJoinFornasSQL("rdrd.kode_brng")+`
			WHERE rdrd.no_resep = ? AND rdrd.no_racik = ?
			ORDER BY db.nama_brng
		`, kdBangsal, posisiFornas, kdPoliFornas, posisiFornas, kdPoliFornas, noResep, rc.NoRacik)
		if err != nil {
			return nil, fmt.Errorf("gagal query bahan racikan: %w", err)
		}
		rc.Detail = []RacikanBahan{}
		for detRows.Next() {
			var b RacikanBahan
			if err := detRows.Scan(&b.KodeBarang, &b.NamaBarang, &b.Satuan, &b.Jumlah, &b.Kandungan, &b.P1, &b.P2, &b.Harga, &b.HBeli, &b.Stok, &b.Kapasitas, &b.KategoriFornas); err != nil {
				detRows.Close()
				return nil, err
			}
			rc.Detail = append(rc.Detail, b)
		}
		if err := detRows.Err(); err != nil {
			detRows.Close()
			return nil, fmt.Errorf("gagal membaca bahan racikan: %w", err)
		}
		detRows.Close()

		racikanList = append(racikanList, rc)
	}
	if err := racikRows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca daftar racikan resep: %w", err)
	}

	realisasiList := []ObatItem{}
	if header.Status == "Sudah Terlayani" && header.TglPerawatan != "" && header.Jam != "" {
		realRows, err := r.simrsDB.QueryContext(ctx, `
			SELECT
				dpo.kode_brng,
				COALESCE(db.nama_brng, dpo.kode_brng) AS nama_brng,
				COALESCE(db.kode_sat, '') AS satuan,
				dpo.jml,
				COALESCE(ap.aturan, '') AS aturan_pakai,
				COALESCE(dpo.biaya_obat, 0) AS harga,
				COALESCE(dpo.h_beli, 0) AS h_beli,
				COALESCE((SELECT SUM(gb.stok) FROM gudangbarang gb WHERE gb.kode_brng = dpo.kode_brng AND gb.kd_bangsal = dpo.kd_bangsal), 0) AS stok,
				COALESCE(db.kapasitas, 1) AS kapasitas,
				COALESCE(ofn.kategori, '') AS kategori_fornas
			FROM detail_pemberian_obat dpo
			LEFT JOIN databarang db ON db.kode_brng = dpo.kode_brng
`+leftJoinFornasSQL("dpo.kode_brng")+`
			LEFT JOIN aturan_pakai ap ON ap.tgl_perawatan = dpo.tgl_perawatan
				AND ap.jam = dpo.jam
				AND ap.no_rawat = dpo.no_rawat
				AND ap.kode_brng = dpo.kode_brng
			WHERE dpo.no_rawat = ?
			  AND dpo.tgl_perawatan = ?
			  AND dpo.jam = ?
			ORDER BY db.nama_brng, dpo.kode_brng
		`, posisiFornas, kdPoliFornas, posisiFornas, kdPoliFornas, header.NoRawat, header.TglPerawatan, header.Jam)
		if err != nil {
			return nil, fmt.Errorf("gagal query realisasi pemberian obat: %w", err)
		}
		defer realRows.Close()

		for realRows.Next() {
			var o ObatItem
			if err := realRows.Scan(&o.KodeBarang, &o.NamaBarang, &o.Satuan, &o.Jumlah, &o.AturanPakai, &o.Harga, &o.HBeli, &o.Stok, &o.Kapasitas, &o.KategoriFornas); err != nil {
				return nil, err
			}
			realisasiList = append(realisasiList, o)
		}
		if err := realRows.Err(); err != nil {
			return nil, fmt.Errorf("gagal membaca realisasi pemberian obat: %w", err)
		}
	}

	header.TotalObat = len(obatList)
	header.TotalRacik = len(racikanList)

	return &DetailPermintaanResep{
		KodeDepo:      kdBangsal,
		NamaDepo:      namaDepo,
		Header:        header,
		Obat:          obatList,
		Racikan:       racikanList,
		RealisasiObat: realisasiList,
	}, nil
}

func (r *Repositori) CariObat(ctx context.Context, q, kdBangsal, posisi, kdPoli string) ([]ObatItem, error) {
	if kdBangsal == "" {
		_ = r.simrsDB.QueryRowContext(ctx, `SELECT kd_bangsal FROM set_lokasi LIMIT 1`).Scan(&kdBangsal)
	}
	posisiFornas := normalisasiPosisiFornas(posisi)
	kdPoliFornas := strings.TrimSpace(kdPoli)

	like := "%" + strings.TrimSpace(q) + "%"
	query := `
		SELECT 
			db.kode_brng,
			db.nama_brng,
			COALESCE(db.kode_sat, '') AS satuan,
			COALESCE(db.ralan, 0) AS harga,
			COALESCE(db.h_beli, 0) AS h_beli,
			COALESCE(SUM(gb.stok), 0) AS stok,
			COALESCE(db.kapasitas, 1) AS kapasitas,
			COALESCE(MAX(ofn.kategori), '') AS kategori_fornas
		FROM databarang db
		LEFT JOIN gudangbarang gb ON gb.kode_brng = db.kode_brng AND gb.kd_bangsal = ?
` + leftJoinFornasSQL("db.kode_brng") + `
		WHERE db.status = '1' AND (db.kode_brng LIKE ? OR db.nama_brng LIKE ?)
		GROUP BY db.kode_brng, db.nama_brng, db.kode_sat, db.ralan, db.h_beli, db.kapasitas
		ORDER BY db.nama_brng
		LIMIT 50
	`

	rows, err := r.simrsDB.QueryContext(ctx, query, kdBangsal, posisiFornas, kdPoliFornas, posisiFornas, kdPoliFornas, like, like)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hasil []ObatItem
	for rows.Next() {
		var o ObatItem
		if err := rows.Scan(&o.KodeBarang, &o.NamaBarang, &o.Satuan, &o.Harga, &o.HBeli, &o.Stok, &o.Kapasitas, &o.KategoriFornas); err != nil {
			return nil, err
		}
		o.Jumlah = 1
		hasil = append(hasil, o)
	}

	return hasil, rows.Err()
}

type itemPemberian struct {
	kodeBrng    string
	jml         float64
	aturanPakai string
}

func kumpulkanItemPemberian(req RequestValidasi) []itemPemberian {
	daftar := make([]itemPemberian, 0, len(req.Obat))
	indeks := make(map[string]int)

	tambah := func(kode string, jml float64, aturan string) {
		kode = strings.TrimSpace(kode)
		if kode == "" || jml <= 0 {
			return
		}
		aturan = strings.TrimSpace(aturan)
		if idx, ada := indeks[kode]; ada {
			daftar[idx].jml += jml
			if daftar[idx].aturanPakai == "" && aturan != "" {
				daftar[idx].aturanPakai = aturan
			}
			return
		}
		indeks[kode] = len(daftar)
		daftar = append(daftar, itemPemberian{
			kodeBrng:    kode,
			jml:         jml,
			aturanPakai: aturan,
		})
	}

	for _, o := range req.Obat {
		tambah(o.KodeBarang, o.Jumlah, o.AturanPakai)
	}
	for _, rc := range req.Racikan {
		if rc.JumlahDr <= 0 {
			continue
		}
		for _, det := range rc.Detail {
			tambah(det.KodeBarang, det.Jumlah, rc.AturanPakai)
		}
	}
	return daftar
}

func (r *Repositori) ValidasiResep(ctx context.Context, req RequestValidasi) error {
	daftarPemberian := kumpulkanItemPemberian(req)
	if len(daftarPemberian) == 0 {
		return ErrTidakAdaObatValid
	}

	// 1. Cek status resep saat ini
	var belumTerlayani bool
	var noRawat, statusRawat string
	err := r.simrsDB.QueryRowContext(ctx, `
		SELECT `+kondisiBelumTerlayani+`, ro.no_rawat, ro.status
		FROM resep_obat ro
		WHERE ro.no_resep = ?
	`, req.NoResep).Scan(&belumTerlayani, &noRawat, &statusRawat)
	if err == sql.ErrNoRows {
		return ErrResepTidakDitemukan
	} else if err != nil {
		return err
	}

	if !belumTerlayani {
		return ErrSudahDivalidasi
	}

	// 2. Cek BPJS dan No. SEP
	var kdPJ, kdPoli string
	err = r.simrsDB.QueryRowContext(ctx, `
		SELECT kd_pj, kd_poli FROM reg_periksa WHERE no_rawat = ?
	`, noRawat).Scan(&kdPJ, &kdPoli)
	if err != nil {
		return fmt.Errorf("gagal membaca registrasi pasien: %w", err)
	}

	// Samakan deteksi IGD dengan daftar pasien: kode poli dapat mengandung prefiks lain.
	if strings.EqualFold(strings.TrimSpace(kdPJ), "BPJ") && !strings.Contains(strings.ToUpper(kdPoli), "IGD") {
		var noSEP string
		err = r.simrsDB.QueryRowContext(ctx, `SELECT no_sep FROM bridging_sep WHERE no_rawat = ?`, noRawat).Scan(&noSEP)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("gagal memeriksa SEP pasien: %w", err)
		}
		if strings.TrimSpace(noSEP) == "" {
			return ErrPasienBPJSTanpaSEP
		}
	}

	// 3. Cek billing
	var terkunci bool
	_ = r.simrsDB.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM billing WHERE no_rawat = ?) OR EXISTS(SELECT 1 FROM reg_periksa WHERE no_rawat = ? AND stts = 'Batal')
	`, noRawat, noRawat).Scan(&terkunci)
	if terkunci {
		return ErrBillingTerkunci
	}

	// 4. Tentukan depo/bangsal farmasi
	kdBangsal := strings.TrimSpace(req.KdBangsal)
	if kdBangsal == "" {
		kdBangsal = r.cariDepoDefault(ctx, noRawat, statusRawat)
	}

	now := time.Now()
	tglSkrg := now.Format("2006-01-02")
	jamSkrg := now.Format("15:04:05")

	tx, err := r.simrsDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Kunci baris resep_obat untuk mencegah validasi ganda bersamaan.
	var masihBelumTerlayani bool
	if err := tx.QueryRowContext(ctx, `
		SELECT `+kondisiBelumTerlayani+`
		FROM resep_obat ro
		WHERE ro.no_resep = ?
		FOR UPDATE
	`, req.NoResep).Scan(&masihBelumTerlayani); err != nil {
		return err
	}
	if !masihBelumTerlayani {
		return ErrSudahDivalidasi
	}

	// 5. Lapisan dispensing: pertahankan resep_dokter & resep_dokter_racikan asli dokter.
	//    Hanya catat obat yang benar-benar diberikan ke detail_pemberian_obat & potong stok.
	sttsLayanan := "Ralan"
	if strings.EqualFold(statusRawat, "ranap") {
		sttsLayanan = "Ranap"
	}

	for _, item := range daftarPemberian {
		if err := r.simpanPemberianDanStok(ctx, tx, tglSkrg, jamSkrg, noRawat, item.kodeBrng, item.jml, item.aturanPakai, sttsLayanan, kdBangsal, req.Petugas); err != nil {
			return err
		}
	}

	// 6. Update resep_obat menjadi 'Sudah Terlayani'
	if _, err := tx.ExecContext(ctx, `
		UPDATE resep_obat 
		SET tgl_perawatan = ?, jam = ? 
		WHERE no_resep = ?
	`, tglSkrg, jamSkrg, req.NoResep); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *Repositori) simpanPemberianDanStok(
	ctx context.Context,
	tx *sql.Tx,
	tgl, jam, noRawat, kodeBrng string,
	jml float64,
	aturanPakai, statusLayanan, kdBangsal, kdPetugas string,
) error {
	var hBeli, ralan float64
	if err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(h_beli, 0), COALESCE(ralan, 0)
		FROM databarang
		WHERE kode_brng = ?
	`, kodeBrng).Scan(&hBeli, &ralan); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("gagal membaca harga obat (%s): %w", kodeBrng, err)
	}

	// jml sudah berada dalam satuan jual/pemberian (tablet/kapsul/botol), tidak dibagi kapasitas kandungan.
	jmlPotong := jml
	total := ralan * jmlPotong

	// Insert detail_pemberian_obat
	// 14 kolom: tgl_perawatan, jam, no_rawat, kode_brng, h_beli, biaya_obat, jml, embalase, tuslah, total, status, kd_bangsal, no_batch, no_faktur
	_, err := tx.ExecContext(ctx, `
		INSERT INTO detail_pemberian_obat(
			tgl_perawatan, jam, no_rawat, kode_brng, h_beli, biaya_obat, jml, embalase, tuslah, total, status, kd_bangsal, no_batch, no_faktur
		) VALUES(?, ?, ?, ?, ?, ?, ?, 0, 0, ?, ?, ?, '', '')
	`, tgl, jam, noRawat, kodeBrng, hBeli, ralan, jmlPotong, total, statusLayanan, kdBangsal)
	if err != nil {
		return fmt.Errorf("gagal insert detail_pemberian_obat (%s): %w", kodeBrng, err)
	}

	// Simpan aturan pakai jika ada
	if strings.TrimSpace(aturanPakai) != "" {
		_, _ = tx.ExecContext(ctx, `
			INSERT IGNORE INTO aturan_pakai(tgl_perawatan, jam, no_rawat, kode_brng, aturan)
			VALUES(?, ?, ?, ?, ?)
		`, tgl, jam, noRawat, kodeBrng, aturanPakai)
	}

	// Potong stok di gudangbarang
	res, err := tx.ExecContext(ctx, `
		UPDATE gudangbarang 
		SET stok = stok - ? 
		WHERE kode_brng = ? AND kd_bangsal = ? AND no_batch = '' AND no_faktur = ''
	`, jmlPotong, kodeBrng, kdBangsal)
	if err == nil {
		rowsAff, _ := res.RowsAffected()
		if rowsAff == 0 {
			_, _ = tx.ExecContext(ctx, `
				INSERT INTO gudangbarang(kode_brng, kd_bangsal, stok, no_batch, no_faktur)
				VALUES(?, ?, -?, '', '')
			`, kodeBrng, kdBangsal, jmlPotong)
		}
	}

	// Catat riwayat barang medis
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO riwayat_barang_medis(
			kode_brng, `+"`real`"+`, stok_keluar, posisi, kd_petugas, kd_bangsal, status, tgl, jam, no_batch, no_faktur, keterangan
		) VALUES(?, 0, ?, 'Pemberian Obat', ?, ?, 'Simpan', ?, ?, '', '', ?)
	`, kodeBrng, jmlPotong, kdPetugas, kdBangsal, tgl, jam, noRawat)

	return nil
}

func (r *Repositori) cariDepoDefault(ctx context.Context, noRawat, status string) string {
	var kd string
	if strings.EqualFold(status, "ralan") || strings.EqualFold(status, "Rawat Jalan") || strings.EqualFold(status, "IGD") {
		var poli string
		_ = r.simrsDB.QueryRowContext(ctx, `SELECT kd_poli FROM reg_periksa WHERE no_rawat = ?`, noRawat).Scan(&poli)
		_ = r.simrsDB.QueryRowContext(ctx, `SELECT kd_bangsal FROM set_depo_ralan WHERE kd_poli = ? LIMIT 1`, poli).Scan(&kd)
	} else {
		var kdBangsal string
		_ = r.simrsDB.QueryRowContext(ctx, `
			SELECT k.kd_bangsal 
			FROM kamar_inap ki 
			INNER JOIN kamar k ON k.kd_kamar = ki.kd_kamar 
			WHERE ki.no_rawat = ? 
			ORDER BY ki.tgl_masuk DESC, ki.jam_masuk DESC 
			LIMIT 1
		`, noRawat).Scan(&kdBangsal)
		_ = r.simrsDB.QueryRowContext(ctx, `SELECT kd_depo FROM set_depo_ranap WHERE kd_bangsal = ? LIMIT 1`, kdBangsal).Scan(&kd)
		if kd == "" {
			kd = kdBangsal
		}
	}
	if kd == "" {
		_ = r.simrsDB.QueryRowContext(ctx, `SELECT kd_bangsal FROM set_lokasi LIMIT 1`).Scan(&kd)
	}
	return kd
}
