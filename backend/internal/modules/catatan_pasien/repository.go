package catatan_pasien

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrValidasiNoRM    = errors.New("nomor rekam medis tidak valid")
	ErrPasienTidakAda  = errors.New("data pasien tidak ditemukan")
	ErrCatatanTidakAda = errors.New("catatan pasien tidak ditemukan")
)

type ItemCatatanPasien struct {
	NoRkmMedis string `json:"no_rkm_medis"`
	Tanggal    string `json:"tanggal"` // YYYY-MM-DD
	Jam        string `json:"jam"`     // HH:MM:SS
	Catatan    string `json:"catatan"`
}

type ResponCatatanPasien struct {
	NoRkmMedis string              `json:"no_rkm_medis"`
	NamaPasien string              `json:"nama_pasien"`
	Daftar     []ItemCatatanPasien `json:"daftar"`
}

type Repositori struct {
	simrsDB *sql.DB
}

func NewRepositori(simrsDB *sql.DB) *Repositori {
	return &Repositori{simrsDB: simrsDB}
}

// Daftar mengambil seluruh riwayat catatan pasien diurutkan dari yang terbaru.
func (r *Repositori) Daftar(ctx context.Context, noRkmMedis, noRawat string) (ResponCatatanPasien, error) {
	norm := strings.TrimSpace(noRkmMedis)
	if norm == "" && strings.TrimSpace(noRawat) != "" {
		err := r.simrsDB.QueryRowContext(ctx, "SELECT no_rkm_medis FROM reg_periksa WHERE no_rawat = ? LIMIT 1", strings.TrimSpace(noRawat)).Scan(&norm)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ResponCatatanPasien{}, ErrPasienTidakAda
			}
			return ResponCatatanPasien{}, fmt.Errorf("cari pasien dari reg_periksa: %w", err)
		}
	}

	if norm == "" {
		return ResponCatatanPasien{}, ErrValidasiNoRM
	}

	var namaPasien string
	err := r.simrsDB.QueryRowContext(ctx, "SELECT COALESCE(nm_pasien, '') FROM pasien WHERE no_rkm_medis = ? LIMIT 1", norm).Scan(&namaPasien)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ResponCatatanPasien{}, ErrPasienTidakAda
		}
		return ResponCatatanPasien{}, fmt.Errorf("ambil data pasien: %w", err)
	}

	query := `
		SELECT 
			no_rkm_medis, 
			DATE_FORMAT(tanggal, '%Y-%m-%d') AS tanggal, 
			DATE_FORMAT(jam, '%H:%i:%s') AS jam, 
			COALESCE(catatan, '') AS catatan
		FROM catatan_pasien
		WHERE no_rkm_medis = ?
		ORDER BY tanggal DESC, jam DESC`

	rows, err := r.simrsDB.QueryContext(ctx, query, norm)
	if err != nil {
		return ResponCatatanPasien{}, fmt.Errorf("ambil daftar catatan pasien: %w", err)
	}
	defer rows.Close()

	daftar := make([]ItemCatatanPasien, 0)
	for rows.Next() {
		var item ItemCatatanPasien
		if err := rows.Scan(&item.NoRkmMedis, &item.Tanggal, &item.Jam, &item.Catatan); err != nil {
			return ResponCatatanPasien{}, fmt.Errorf("scan catatan pasien: %w", err)
		}
		daftar = append(daftar, item)
	}

	return ResponCatatanPasien{
		NoRkmMedis: norm,
		NamaPasien: namaPasien,
		Daftar:     daftar,
	}, nil
}

// Simpan menambah atau memperbarui catatan pasien berdasarkan kunci (no_rkm_medis, tanggal, jam).
func (r *Repositori) Simpan(ctx context.Context, item ItemCatatanPasien) error {
	norm := strings.TrimSpace(item.NoRkmMedis)
	if norm == "" {
		return ErrValidasiNoRM
	}

	tgl := strings.TrimSpace(item.Tanggal)
	if tgl == "" {
		tgl = time.Now().Format("2006-01-02")
	}

	jam := strings.TrimSpace(item.Jam)
	if jam == "" {
		jam = time.Now().Format("15:04:05")
	}

	var cek int
	if err := r.simrsDB.QueryRowContext(ctx, "SELECT COUNT(*) FROM pasien WHERE no_rkm_medis = ?", norm).Scan(&cek); err != nil {
		return fmt.Errorf("cek pasien: %w", err)
	}
	if cek == 0 {
		return ErrPasienTidakAda
	}

	query := `
		INSERT INTO catatan_pasien (no_rkm_medis, tanggal, jam, catatan)
		VALUES (?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE catatan = VALUES(catatan)`

	if _, err := r.simrsDB.ExecContext(ctx, query, norm, tgl, jam, item.Catatan); err != nil {
		return fmt.Errorf("simpan catatan pasien: %w", err)
	}
	return nil
}

// Ubah mengubah tanggal, jam, atau isi catatan lama pasien.
func (r *Repositori) Ubah(ctx context.Context, norm, tglLama, jamLama, tglBaru, jamBaru, catatanBaru string) error {
	norm = strings.TrimSpace(norm)
	if norm == "" {
		return ErrValidasiNoRM
	}

	tglLama = strings.TrimSpace(tglLama)
	jamLama = strings.TrimSpace(jamLama)
	tglBaru = strings.TrimSpace(tglBaru)
	jamBaru = strings.TrimSpace(jamBaru)

	if tglBaru == "" {
		tglBaru = tglLama
	}
	if jamBaru == "" {
		jamBaru = jamLama
	}

	query := `
		UPDATE catatan_pasien
		SET tanggal = ?, jam = ?, catatan = ?
		WHERE no_rkm_medis = ? AND tanggal = ? AND jam = ?`

	res, err := r.simrsDB.ExecContext(ctx, query, tglBaru, jamBaru, catatanBaru, norm, tglLama, jamLama)
	if err != nil {
		return fmt.Errorf("ubah catatan pasien: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("cek baris diubah: %w", err)
	}
	if affected == 0 {
		// Jika baris dengan kunci lama tidak ditemukan, simpan sebagai baru
		return r.Simpan(ctx, ItemCatatanPasien{
			NoRkmMedis: norm,
			Tanggal:    tglBaru,
			Jam:        jamBaru,
			Catatan:    catatanBaru,
		})
	}

	return nil
}

// Hapus menghapus catatan tertentu pasien berdasarkan no_rkm_medis, tanggal, dan jam.
func (r *Repositori) Hapus(ctx context.Context, noRkmMedis, tanggal, jam string) error {
	norm := strings.TrimSpace(noRkmMedis)
	if norm == "" {
		return ErrValidasiNoRM
	}

	query := "DELETE FROM catatan_pasien WHERE no_rkm_medis = ? AND tanggal = ? AND jam = ?"
	res, err := r.simrsDB.ExecContext(ctx, query, norm, strings.TrimSpace(tanggal), strings.TrimSpace(jam))
	if err != nil {
		return fmt.Errorf("hapus catatan pasien: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("cek baris terhapus: %w", err)
	}
	if affected == 0 {
		return ErrCatatanTidakAda
	}
	return nil
}
