package idrg

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type prosedurFinal struct {
	Kode   string
	Jumlah int
}

func (r *Repositori) ValidasiCodingFinalINACBG(ctx context.Context, noRawat, noSEP string) error {
	return r.prosesCodingFinalINACBG(ctx, noRawat, noSEP, false)
}

// SinkronkanCodingFinalINACBG mengganti coding klinis kunjungan dengan coding
// INA-CBG terakhir hanya setelah finalisasi E-Klaim berhasil.
func (r *Repositori) SinkronkanCodingFinalINACBG(ctx context.Context, noRawat, noSEP string) error {
	return r.prosesCodingFinalINACBG(ctx, noRawat, noSEP, true)
}

func (r *Repositori) prosesCodingFinalINACBG(ctx context.Context, noRawat, noSEP string, simpan bool) error {
	tx, err := r.simrsDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("mulai sinkronisasi coding final INA-CBG: %w", err)
	}
	defer tx.Rollback()

	var rawDiagnosa, rawProsedur []byte
	err = tx.QueryRowContext(ctx, `
		SELECT req_inacbg_diagnosa_set, req_inacbg_procedure_set
		FROM inacbg_data WHERE no_sep=? LIMIT 1 FOR UPDATE
	`, noSEP).Scan(&rawDiagnosa, &rawProsedur)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("coding final INA-CBG untuk SEP %s belum tersimpan", noSEP)
	}
	if err != nil {
		return fmt.Errorf("baca coding final INA-CBG: %w", err)
	}

	diagnosaPayload, adaDiagnosa, err := codingDariRequest(rawDiagnosa, "diagnosa")
	if err != nil {
		return fmt.Errorf("decode diagnosa final INA-CBG: %w", err)
	}
	prosedurPayload, adaProsedur, err := codingDariRequest(rawProsedur, "procedure")
	if err != nil {
		return fmt.Errorf("decode prosedur final INA-CBG: %w", err)
	}
	diagnosa := kodeTerpisah(diagnosaPayload)
	if !adaDiagnosa || len(diagnosa) == 0 {
		return errors.New("diagnosa final INA-CBG masih kosong")
	}
	if !adaProsedur {
		return errors.New("prosedur final INA-CBG belum tersimpan")
	}

	status, err := statusPelayananKlaim(ctx, tx, noRawat)
	if err != nil {
		return err
	}
	statusPenyakit := make([]string, len(diagnosa))
	terpakai := make(map[string]struct{}, len(diagnosa))
	for i, kode := range diagnosa {
		kode = normalisasiKode(kode)
		if _, ada := terpakai[kode]; ada {
			return fmt.Errorf("diagnosa final INA-CBG %s duplikat", kode)
		}
		terpakai[kode] = struct{}{}
		diagnosa[i] = kode
		if err := validasiMasterDiagnosa(ctx, tx, kode); err != nil {
			return err
		}
		statusPenyakit[i], err = statusPenyakitFinal(ctx, tx, noRawat, kode)
		if err != nil {
			return err
		}
	}

	prosedur := make([]prosedurFinal, 0)
	for _, nilai := range kodeTerpisah(prosedurPayload) {
		kode, jumlah, err := multiplicityDariKode(nilai)
		if err != nil {
			return err
		}
		if err := validasiMasterProsedur(ctx, tx, kode); err != nil {
			return err
		}
		prosedur = append(prosedur, prosedurFinal{Kode: kode, Jumlah: jumlah})
	}
	if !simpan {
		return nil
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM diagnosa_pasien WHERE no_rawat=? AND status=?`, noRawat, status); err != nil {
		return fmt.Errorf("hapus diagnosa pasien lama: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM prosedur_pasien WHERE no_rawat=? AND status=?`, noRawat, status); err != nil {
		return fmt.Errorf("hapus prosedur pasien lama: %w", err)
	}
	for i, kode := range diagnosa {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO diagnosa_pasien (no_rawat,kd_penyakit,status,prioritas,status_penyakit)
			VALUES (?,?,?,?,?)
		`, noRawat, kode, status, i+1, statusPenyakit[i]); err != nil {
			return fmt.Errorf("simpan diagnosa final %s: %w", kode, err)
		}
	}
	for i, item := range prosedur {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO prosedur_pasien (no_rawat,kode,status,prioritas,jumlah)
			VALUES (?,?,?,?,?)
		`, noRawat, item.Kode, status, i+1, item.Jumlah); err != nil {
			return fmt.Errorf("simpan prosedur final %s: %w", item.Kode, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit sinkronisasi coding final INA-CBG: %w", err)
	}
	return nil
}

func statusPelayananKlaim(ctx context.Context, tx *sql.Tx, noRawat string) (string, error) {
	var status string
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(status_lanjut,'') FROM reg_periksa WHERE no_rawat=? LIMIT 1`, noRawat).Scan(&status); err != nil {
		return "", fmt.Errorf("baca status pelayanan pasien: %w", err)
	}
	return normalisasiStatusPelayanan(status)
}

func normalisasiStatusPelayanan(status string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "ranap", "rawat inap":
		return "Ranap", nil
	case "ralan", "rawat jalan":
		return "Ralan", nil
	default:
		return "", fmt.Errorf("status pelayanan %q tidak dapat disinkronkan", status)
	}
}

func validasiMasterDiagnosa(ctx context.Context, tx *sql.Tx, kode string) error {
	var ada int
	err := tx.QueryRowContext(ctx, `SELECT 1 FROM penyakit WHERE kd_penyakit=? LIMIT 1`, kode).Scan(&ada)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("diagnosa final %s tidak ditemukan pada master penyakit", kode)
	}
	if err != nil {
		return fmt.Errorf("validasi diagnosa final %s: %w", kode, err)
	}
	return nil
}

func validasiMasterProsedur(ctx context.Context, tx *sql.Tx, kode string) error {
	var ada int
	err := tx.QueryRowContext(ctx, `SELECT 1 FROM icd9 WHERE kode=? LIMIT 1`, kode).Scan(&ada)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("prosedur final %s tidak ditemukan pada master ICD-9-CM", kode)
	}
	if err != nil {
		return fmt.Errorf("validasi prosedur final %s: %w", kode, err)
	}
	return nil
}

func statusPenyakitFinal(ctx context.Context, tx *sql.Tx, noRawat, kode string) (string, error) {
	var status string
	err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(status_penyakit,'') FROM diagnosa_pasien
		WHERE no_rawat=? AND kd_penyakit=? LIMIT 1
	`, noRawat, kode).Scan(&status)
	if err == nil && strings.TrimSpace(status) != "" {
		return status, nil
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("baca status penyakit %s: %w", kode, err)
	}

	var pernah int
	err = tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM diagnosa_pasien dp
		JOIN reg_periksa lama ON lama.no_rawat=dp.no_rawat
		JOIN reg_periksa sekarang ON sekarang.no_rawat=?
		WHERE lama.no_rkm_medis=sekarang.no_rkm_medis
			AND dp.kd_penyakit=? AND dp.no_rawat<>?
	`, noRawat, kode, noRawat).Scan(&pernah)
	if err != nil {
		return "", fmt.Errorf("periksa riwayat diagnosa %s: %w", kode, err)
	}
	if pernah > 0 {
		return "Lama", nil
	}
	return "Baru", nil
}
