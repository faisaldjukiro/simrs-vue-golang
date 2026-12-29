package idrg

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Repositori struct {
	simrsDB *sql.DB
	appDB   *sql.DB
}

func NewRepositori(simrsDB, appDB *sql.DB) *Repositori {
	return &Repositori{simrsDB: simrsDB, appDB: appDB}
}

type FilterPasien struct {
	Tanggal     string `json:"tanggal"`
	JenisRawat  string `json:"jenis_rawat"`
	StatusBayar string `json:"status_bayar"`
	Pencarian   string `json:"pencarian"`
	Halaman     int    `json:"halaman"`
	Batas       int    `json:"batas"`
}

type Paginasi struct {
	Halaman      int   `json:"halaman"`
	Batas        int   `json:"batas"`
	Total        int64 `json:"total"`
	TotalHalaman int   `json:"total_halaman"`
}

type DaftarPasien struct {
	Data     []PasienKlaim `json:"data"`
	Paginasi Paginasi      `json:"paginasi"`
	Filter   FilterPasien  `json:"filter"`
}

type PasienKlaim struct {
	JenisRawatData           string         `json:"jenis_rawat_data"`
	NoRawat                  string         `json:"no_rawat"`
	NoRekamMedis             string         `json:"no_rkm_medis"`
	NamaPasien               string         `json:"nm_pasien"`
	TanggalLahir             string         `json:"tgl_lahir"`
	JenisKelamin             string         `json:"jk"`
	NoKartu                  string         `json:"no_kartu"`
	NoSEP                    string         `json:"no_sep"`
	StatusLanjut             string         `json:"status_lanjut"`
	KelasRawat               string         `json:"kelas_rawat"`
	TanggalMasuk             string         `json:"tgl_masuk"`
	TanggalKeluar            string         `json:"tgl_keluar"`
	DiagnosaAwal             string         `json:"diagnosa_awal"`
	DiagnosaAkhir            string         `json:"diagnosa_akhir"`
	NamaDokter               string         `json:"nm_dokter"`
	Kamar                    string         `json:"kamar"`
	StatusPulang             string         `json:"status_pulang"`
	LamaRawat                string         `json:"lama_rawat"`
	Penanggung               string         `json:"penanggung"`
	StatusKlaim              string         `json:"status_klaim"`
	StatusBayar              string         `json:"status_bayar"`
	BillingTersedia          bool           `json:"billing_tersedia"`
	TotalBilling             float64        `json:"total_billing"`
	BolehGrouping            bool           `json:"boleh_grouping"`
	AlasanTidakBolehGrouping string         `json:"alasan_tidak_boleh_grouping,omitempty"`
	TarifRS                  map[string]any `json:"tarif_rs"`
}

type Diagnosa struct {
	Kode       string `json:"kd_diag"`
	Nama       string `json:"nm_diag"`
	Status     string `json:"status"`
	ValidCode  string `json:"validcode"`
	AccPDX     string `json:"accpdx"`
	Asterisk   string `json:"asterisk"`
	IndonesiaM string `json:"im"`
	Valid      bool   `json:"valid"`
	BolehUtama bool   `json:"boleh_utama"`
	Penanda    string `json:"penanda,omitempty"`
	Pesan      string `json:"pesan"`
}

type Prosedur struct {
	Kode         string `json:"kd_prosedur"`
	Nama         string `json:"nm_prosedur"`
	Multiplicity int    `json:"multiplicity"`
	ValidCode    string `json:"validcode"`
	AccPDX       string `json:"accpdx"`
	IndonesiaM   string `json:"im"`
	Valid        bool   `json:"valid"`
	BolehUtama   bool   `json:"boleh_utama"`
	Penanda      string `json:"penanda,omitempty"`
	Pesan        string `json:"pesan"`
}

type HasilCoding struct {
	Sukses   bool           `json:"sukses"`
	Kode     int            `json:"kode"`
	Pesan    string         `json:"pesan"`
	Metadata map[string]any `json:"metadata"`
	Data     map[string]any `json:"data"`
	Response map[string]any `json:"response"`
}

type DaftarCodingKlaim struct {
	Diagnosa    []Diagnosa `json:"diagnosa"`
	Prosedur    []Prosedur `json:"prosedur"`
	AdaDiagnosa bool       `json:"ada_diagnosa"`
	AdaProsedur bool       `json:"ada_prosedur"`
}

type CodingKlaimTersimpan struct {
	IDRG           DaftarCodingKlaim `json:"idrg"`
	INACBG         DaftarCodingKlaim `json:"inacbg"`
	DataKlaim      map[string]any    `json:"data_klaim,omitempty"`
	Apgar          map[string]any    `json:"apgar,omitempty"`
	Persalinan     map[string]any    `json:"persalinan,omitempty"`
	SpecialCMG     []string          `json:"special_cmg"`
	OpsiSpecialCMG []SpecialCMG      `json:"opsi_special_cmg"`
}

type SpecialCMG struct {
	Kode      string `json:"code"`
	Tipe      string `json:"type"`
	Deskripsi string `json:"description"`
}

func (r *Repositori) DaftarPasien(ctx context.Context, filter FilterPasien) (DaftarPasien, error) {
	rapikanFilter(&filter)

	if filter.JenisRawat == "ralan" {
		return r.daftarPasienRawatJalan(ctx, filter)
	}
	return r.daftarPasienRawatInap(ctx, filter)
}

func (r *Repositori) AmbilDiagnosa(ctx context.Context, noRawat string) (HasilCoding, error) {
	rows, err := r.simrsDB.QueryContext(ctx, `
		SELECT
			COALESCE(dp.kd_penyakit, ''),
			COALESCE(p.nm_penyakit, ''),
			COALESCE(dp.status, ''),
			COALESCE(p.validcode, '1'),
			COALESCE(p.accpdx, 'Y'),
			COALESCE(p.asterisk, '0'),
			COALESCE(p.im, '0')
		FROM diagnosa_pasien dp
		LEFT JOIN penyakit p ON p.kd_penyakit = dp.kd_penyakit
		WHERE dp.no_rawat = ?
		ORDER BY dp.prioritas ASC
	`, noRawat)
	if err != nil {
		return HasilCoding{}, fmt.Errorf("read SIMRS diagnosa pasien: %w", err)
	}
	defer rows.Close()

	daftar := make([]Diagnosa, 0)
	for rows.Next() {
		var data Diagnosa
		if err := rows.Scan(&data.Kode, &data.Nama, &data.Status, &data.ValidCode, &data.AccPDX, &data.Asterisk, &data.IndonesiaM); err != nil {
			return HasilCoding{}, fmt.Errorf("scan SIMRS diagnosa pasien: %w", err)
		}
		if len(daftar) == 0 {
			data.Status = "primer"
		} else {
			data.Status = "sekunder"
		}
		lengkapiDiagnosa(&data, len(daftar) == 0)
		daftar = append(daftar, data)
	}
	if err := rows.Err(); err != nil {
		return HasilCoding{}, fmt.Errorf("iterate SIMRS diagnosa pasien: %w", err)
	}
	if len(daftar) == 0 {
		var err error
		daftar, err = r.ambilDiagnosaResume(ctx, noRawat)
		if err != nil {
			return HasilCoding{}, err
		}
	}

	pesan := "Ok"
	if len(daftar) == 0 {
		pesan = "Diagnosa belum ditemukan di SIMRS."
	}
	return hasilDiagnosa(daftar, pesan), nil
}

func (r *Repositori) AmbilProsedur(ctx context.Context, noRawat string) (HasilCoding, error) {
	rows, err := r.simrsDB.QueryContext(ctx, `
		SELECT
			COALESCE(pp.kode, ''),
			COALESCE(i.deskripsi_panjang, ''),
			COALESCE(NULLIF(pp.jumlah, 0), 1),
			COALESCE(i.validcode, '1'),
			COALESCE(i.accpdx, 'Y'),
			COALESCE(i.im, '0')
		FROM prosedur_pasien pp
		LEFT JOIN icd9 i ON i.kode = pp.kode
		WHERE pp.no_rawat = ?
		ORDER BY pp.prioritas ASC
	`, noRawat)
	if err != nil {
		return HasilCoding{}, fmt.Errorf("read SIMRS prosedur pasien: %w", err)
	}
	defer rows.Close()

	daftar := make([]Prosedur, 0)
	for rows.Next() {
		var data Prosedur
		if err := rows.Scan(&data.Kode, &data.Nama, &data.Multiplicity, &data.ValidCode, &data.AccPDX, &data.IndonesiaM); err != nil {
			return HasilCoding{}, fmt.Errorf("scan SIMRS prosedur pasien: %w", err)
		}
		if data.Multiplicity < 1 {
			data.Multiplicity = 1
		}
		lengkapiProsedur(&data, len(daftar) == 0)
		daftar = append(daftar, data)
	}
	if err := rows.Err(); err != nil {
		return HasilCoding{}, fmt.Errorf("iterate SIMRS prosedur pasien: %w", err)
	}

	pesan := "Ok"
	if len(daftar) == 0 {
		pesan = "Prosedur belum ditemukan di SIMRS."
	}
	return hasilProsedur(daftar, pesan), nil
}

func (r *Repositori) AmbilCodingKlaim(ctx context.Context, noSEP string) (CodingKlaimTersimpan, error) {
	var hasil CodingKlaimTersimpan
	var setDataKlaim, idrgDiagnosa, idrgProsedur, inacbgDiagnosa, inacbgProsedur, inacbgSpecialCMG []byte
	var responsInacbgDiagnosa, responsInacbgProsedur, responsInacbgSpecialCMG []byte
	err := r.simrsDB.QueryRowContext(ctx, `
		SELECT req_set_claim_data, req_idrg_diagnosa_set, req_idrg_procedure_set,
			req_inacbg_diagnosa_set, req_inacbg_procedure_set,
			res_inacbg_diagnosa_set, res_inacbg_procedure_set,
			req_inacbg_grouper_2, res_inacbg_grouper_2
		FROM inacbg_data WHERE no_sep = ? LIMIT 1
	`, noSEP).Scan(
		&setDataKlaim, &idrgDiagnosa, &idrgProsedur, &inacbgDiagnosa, &inacbgProsedur,
		&responsInacbgDiagnosa, &responsInacbgProsedur, &inacbgSpecialCMG, &responsInacbgSpecialCMG,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return hasil, nil
	}
	if err != nil {
		return hasil, fmt.Errorf("read coding klaim dari inacbg_data: %w", err)
	}
	hasil.Apgar = apgarDariRequest(setDataKlaim)
	hasil.Persalinan = persalinanDariRequest(setDataKlaim)
	hasil.DataKlaim = dataKlaimDariRequest(setDataKlaim)

	var diagnosaIDRG, prosedurIDRG, diagnosaINACBG, prosedurINACBG string
	if diagnosaIDRG, hasil.IDRG.AdaDiagnosa, err = codingDariRequest(idrgDiagnosa, "diagnosa"); err != nil {
		return hasil, fmt.Errorf("decode diagnosa IDRG tersimpan: %w", err)
	}
	if prosedurIDRG, hasil.IDRG.AdaProsedur, err = codingDariRequest(idrgProsedur, "procedure"); err != nil {
		return hasil, fmt.Errorf("decode prosedur IDRG tersimpan: %w", err)
	}
	if diagnosaINACBG, hasil.INACBG.AdaDiagnosa, err = codingDariRequest(inacbgDiagnosa, "diagnosa"); err != nil {
		return hasil, fmt.Errorf("decode diagnosa INA-CBG tersimpan: %w", err)
	}
	if prosedurINACBG, hasil.INACBG.AdaProsedur, err = codingDariRequest(inacbgProsedur, "procedure"); err != nil {
		return hasil, fmt.Errorf("decode prosedur INA-CBG tersimpan: %w", err)
	}
	specialCMG, _, err := codingDariRequest(inacbgSpecialCMG, "special_cmg")
	if err != nil {
		return hasil, fmt.Errorf("decode Special CMG INA-CBG tersimpan: %w", err)
	}
	for _, kode := range strings.Split(specialCMG, "#") {
		if kode = strings.TrimSpace(kode); kode != "" {
			hasil.SpecialCMG = append(hasil.SpecialCMG, kode)
		}
	}
	if len(strings.TrimSpace(string(responsInacbgSpecialCMG))) > 0 {
		var respons struct {
			Opsi []SpecialCMG `json:"special_cmg_option"`
		}
		if err := json.Unmarshal(responsInacbgSpecialCMG, &respons); err != nil {
			return hasil, fmt.Errorf("decode opsi Special CMG INA-CBG tersimpan: %w", err)
		}
		hasil.OpsiSpecialCMG = respons.Opsi
	}

	hasil.IDRG.Diagnosa = r.lengkapiCodingDiagnosa(ctx, diagnosaIDRG)
	hasil.IDRG.Prosedur = r.lengkapiCodingProsedur(ctx, prosedurIDRG)
	hasil.INACBG.Diagnosa = r.lengkapiCodingDiagnosa(ctx, diagnosaINACBG)
	hasil.INACBG.Prosedur = r.lengkapiCodingProsedur(ctx, prosedurINACBG)
	if responsEKlaimBerhasil(responsInacbgDiagnosa) {
		tandaiDiagnosaINACBGValid(hasil.INACBG.Diagnosa)
	}
	if responsEKlaimBerhasil(responsInacbgProsedur) {
		tandaiProsedurINACBGValid(hasil.INACBG.Prosedur)
	}
	return hasil, nil
}

func (r *Repositori) ValidasiTopupIDRGFinal(ctx context.Context, noSEP string) error {
	var request, response []byte
	err := r.simrsDB.QueryRowContext(ctx, `
		SELECT req_idrg_grouper, res_idrg_grouper
		FROM inacbg_data WHERE no_sep = ? LIMIT 1
	`, noSEP).Scan(&request, &response)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("periksa status top-up IDRG: %w", err)
	}
	return validasiTopupIDRG(request, response)
}

func validasiTopupIDRG(request, response []byte) error {
	var permintaan struct {
		Metadata struct {
			Stage string `json:"stage"`
		} `json:"metadata"`
		Data struct {
			TopupCodes string `json:"topup_codes"`
		} `json:"data"`
	}
	if json.Unmarshal(request, &permintaan) != nil || permintaan.Metadata.Stage != "2" {
		return nil
	}

	var hasil struct {
		Metadata struct {
			Code    any    `json:"code"`
			Message string `json:"message"`
		} `json:"metadata"`
		ResponseIDRG struct {
			Topup []struct {
				Code string `json:"code"`
			} `json:"topup"`
		} `json:"response_idrg"`
	}
	if err := json.Unmarshal(response, &hasil); err != nil {
		return fmt.Errorf("respons Stage 2 top-up IDRG belum valid")
	}
	if strings.TrimSpace(fmt.Sprint(hasil.Metadata.Code)) != "200" {
		pesan := strings.TrimSpace(hasil.Metadata.Message)
		if pesan == "" {
			pesan = "Stage 2 top-up IDRG belum berhasil"
		}
		return fmt.Errorf("%s; proses ulang kode top-up sebelum Final IDRG", pesan)
	}

	terpasang := make(map[string]bool, len(hasil.ResponseIDRG.Topup))
	for _, item := range hasil.ResponseIDRG.Topup {
		terpasang[strings.TrimSpace(item.Code)] = true
	}
	for _, kode := range strings.Split(permintaan.Data.TopupCodes, "#") {
		if kode = strings.TrimSpace(kode); kode != "" && !terpasang[kode] {
			return fmt.Errorf("kode top-up %s belum terpasang pada hasil IDRG; proses ulang sebelum Final IDRG", kode)
		}
	}
	return nil
}

func codingDariRequest(raw []byte, key string) (string, bool, error) {
	if len(strings.TrimSpace(string(raw))) == 0 {
		return "", false, nil
	}
	var request struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(raw, &request); err != nil {
		return "", true, err
	}
	nilai, _ := request.Data[key].(string)
	return strings.TrimSpace(nilai), true, nil
}

func apgarDariRequest(raw []byte) map[string]any {
	if len(strings.TrimSpace(string(raw))) == 0 {
		return nil
	}
	var request struct {
		Data map[string]any `json:"data"`
	}
	if json.Unmarshal(raw, &request) != nil {
		return nil
	}
	apgar, err := validasiApgar(request.Data["apgar"])
	if err != nil {
		return nil
	}
	return apgar
}

func persalinanDariRequest(raw []byte) map[string]any {
	if len(strings.TrimSpace(string(raw))) == 0 {
		return nil
	}
	var request struct {
		Data map[string]any `json:"data"`
	}
	if json.Unmarshal(raw, &request) != nil {
		return nil
	}
	persalinan, err := validasiPersalinan(request.Data["persalinan"])
	if err != nil {
		return nil
	}
	return persalinan
}

func dataKlaimDariRequest(raw []byte) map[string]any {
	if len(strings.TrimSpace(string(raw))) == 0 {
		return nil
	}
	var request struct {
		Data map[string]any `json:"data"`
	}
	if json.Unmarshal(raw, &request) != nil {
		return nil
	}
	field := []string{
		"tgl_masuk", "tgl_pulang", "cara_masuk", "jenis_rawat", "kelas_rawat", "adl_sub_acute", "adl_chronic",
		"icu_indikator", "icu_los", "ventilator_hour", "ventilator", "upgrade_class_ind", "upgrade_class_class",
		"upgrade_class_los", "upgrade_class_payor", "add_payment_pct", "birth_weight", "sistole", "diastole",
		"discharge_status", "nomor_kartu_t", "kantong_darah", "alteplase_ind", "tarif_poli_eks", "nama_dokter",
		"kode_tarif", "payor_cd", "cob_cd", "nomor_register_sitb", "dializer_single_use",
	}
	hasil := make(map[string]any, len(field))
	for _, key := range field {
		if nilai, ada := request.Data[key]; ada {
			hasil[key] = nilai
		}
	}
	if _, ada := request.Data["dializer_single_use"]; ada {
		hasil["pasien_hd"] = true
	}
	if len(hasil) == 0 {
		return nil
	}
	return hasil
}

func responsEKlaimBerhasil(raw []byte) bool {
	if len(strings.TrimSpace(string(raw))) == 0 {
		return false
	}
	var respons struct {
		Metadata map[string]any `json:"metadata"`
	}
	if json.Unmarshal(raw, &respons) != nil {
		return false
	}
	kode := strings.TrimSpace(fmt.Sprint(respons.Metadata["code"]))
	pesan := strings.ToLower(strings.TrimSpace(fmt.Sprint(respons.Metadata["message"])))
	return kode == "200" || pesan == "ok" || pesan == "success"
}

func tandaiDiagnosaINACBGValid(daftar []Diagnosa) {
	for i := range daftar {
		daftar[i].ValidCode = "1"
		daftar[i].Valid = true
		daftar[i].Pesan = "Kode diterima INA-CBG"
	}
}

func tandaiProsedurINACBGValid(daftar []Prosedur) {
	for i := range daftar {
		daftar[i].ValidCode = "1"
		daftar[i].Valid = true
		daftar[i].Pesan = "Kode diterima INA-CBG"
	}
}

func (r *Repositori) lengkapiCodingDiagnosa(ctx context.Context, payload string) []Diagnosa {
	daftar := make([]Diagnosa, 0)
	for index, kode := range kodeTerpisah(payload) {
		data, _ := r.ValidasiDiagnosa(ctx, kode, index == 0)
		data.Status = "sekunder"
		if index == 0 {
			data.Status = "primer"
		}
		daftar = append(daftar, data)
	}
	return daftar
}

func (r *Repositori) lengkapiCodingProsedur(ctx context.Context, payload string) []Prosedur {
	daftar := make([]Prosedur, 0)
	for index, nilai := range kodeTerpisah(payload) {
		kode, multiplicity, err := multiplicityDariKode(nilai)
		if err != nil {
			kode, multiplicity = nilai, 1
		}
		data, _ := r.ValidasiProsedur(ctx, kode, index == 0, multiplicity)
		daftar = append(daftar, data)
	}
	return daftar
}

func (r *Repositori) NomorSEP(ctx context.Context, noRawat string) (string, error) {
	noRawat = strings.TrimSpace(noRawat)
	if noRawat == "" {
		return "", nil
	}

	var nomorSEP string
	err := r.simrsDB.QueryRowContext(ctx, `
		SELECT COALESCE(no_sep, '')
		FROM bridging_sep
		WHERE no_rawat = ?
		ORDER BY jnspelayanan = '1' DESC, tglsep DESC, no_sep DESC
		LIMIT 1
	`, noRawat).Scan(&nomorSEP)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		}
		return "", fmt.Errorf("read SIMRS nomor SEP: %w", err)
	}
	return strings.TrimSpace(nomorSEP), nil
}

func (r *Repositori) AmbilCoderNIK(ctx context.Context, username string) (string, error) {
	username = strings.TrimSpace(username)
	if username == "" {
		return "", nil
	}

	var coderNIK string
	err := r.simrsDB.QueryRowContext(ctx, `
		SELECT COALESCE(no_ik, '')
		FROM inacbg_coder_nik
		WHERE nik = ?
		LIMIT 1
	`, username).Scan(&coderNIK)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		}
		return "", fmt.Errorf("read SIMRS coder NIK: %w", err)
	}
	return strings.TrimSpace(coderNIK), nil
}

func (r *Repositori) CariDiagnosa(ctx context.Context, kataKunci string) (HasilCoding, error) {
	kataKunci = strings.TrimSpace(kataKunci)
	if kataKunci == "" {
		return hasilDiagnosa([]Diagnosa{}, "Diagnosa tidak ditemukan."), nil
	}

	rows, err := r.simrsDB.QueryContext(ctx, `
		SELECT
			COALESCE(kd_penyakit, ''),
			COALESCE(nm_penyakit, ''),
			COALESCE(validcode, '1'),
			COALESCE(accpdx, 'Y'),
			COALESCE(asterisk, '0'),
			COALESCE(im, '0')
		FROM penyakit
		WHERE kd_penyakit LIKE ? OR nm_penyakit LIKE ?
		ORDER BY im = '1' DESC, kd_penyakit = ? DESC, kd_penyakit
		LIMIT 20
	`, "%"+kataKunci+"%", "%"+kataKunci+"%", kataKunci)
	if err != nil {
		return HasilCoding{}, fmt.Errorf("search SIMRS diagnosa: %w", err)
	}
	defer rows.Close()

	daftar := make([]Diagnosa, 0)
	for rows.Next() {
		var data Diagnosa
		if err := rows.Scan(&data.Kode, &data.Nama, &data.ValidCode, &data.AccPDX, &data.Asterisk, &data.IndonesiaM); err != nil {
			return HasilCoding{}, fmt.Errorf("scan SIMRS diagnosa: %w", err)
		}
		lengkapiDiagnosa(&data, false)
		daftar = append(daftar, data)
	}
	if err := rows.Err(); err != nil {
		return HasilCoding{}, fmt.Errorf("iterate SIMRS diagnosa: %w", err)
	}

	pesan := "Ok"
	if len(daftar) == 0 {
		pesan = "Diagnosa tidak ditemukan."
	}
	return hasilDiagnosa(daftar, pesan), nil
}

func (r *Repositori) CariProsedur(ctx context.Context, kataKunci string) (HasilCoding, error) {
	kataKunci = strings.TrimSpace(kataKunci)
	if kataKunci == "" {
		return hasilProsedur([]Prosedur{}, "Prosedur tidak ditemukan."), nil
	}

	rows, err := r.simrsDB.QueryContext(ctx, `
		SELECT
			COALESCE(kode, ''),
			COALESCE(deskripsi_panjang, ''),
			COALESCE(validcode, '1'),
			COALESCE(accpdx, 'Y'),
			COALESCE(im, '0')
		FROM icd9
		WHERE kode LIKE ? OR deskripsi_panjang LIKE ?
		ORDER BY im = '1' DESC, kode = ? DESC, kode
		LIMIT 20
	`, "%"+kataKunci+"%", "%"+kataKunci+"%", kataKunci)
	if err != nil {
		return HasilCoding{}, fmt.Errorf("search SIMRS prosedur: %w", err)
	}
	defer rows.Close()

	daftar := make([]Prosedur, 0)
	for rows.Next() {
		var data Prosedur
		if err := rows.Scan(&data.Kode, &data.Nama, &data.ValidCode, &data.AccPDX, &data.IndonesiaM); err != nil {
			return HasilCoding{}, fmt.Errorf("scan SIMRS prosedur: %w", err)
		}
		data.Multiplicity = 1
		lengkapiProsedur(&data, false)
		daftar = append(daftar, data)
	}
	if err := rows.Err(); err != nil {
		return HasilCoding{}, fmt.Errorf("iterate SIMRS prosedur: %w", err)
	}

	pesan := "Ok"
	if len(daftar) == 0 {
		pesan = "Prosedur tidak ditemukan."
	}
	return hasilProsedur(daftar, pesan), nil
}

func (r *Repositori) ValidasiDiagnosa(ctx context.Context, kode string, utama bool) (Diagnosa, error) {
	data := Diagnosa{Kode: normalisasiKode(kode)}
	err := r.simrsDB.QueryRowContext(ctx, `
		SELECT COALESCE(nm_penyakit, ''), COALESCE(validcode, '1'),
			COALESCE(accpdx, 'Y'), COALESCE(asterisk, '0'), COALESCE(im, '0')
		FROM penyakit WHERE kd_penyakit = ? LIMIT 1
	`, data.Kode).Scan(&data.Nama, &data.ValidCode, &data.AccPDX, &data.Asterisk, &data.IndonesiaM)
	if errors.Is(err, sql.ErrNoRows) {
		return data, fmt.Errorf("kode diagnosa %s tidak ditemukan pada master ICD-10 IM", data.Kode)
	}
	if err != nil {
		return data, fmt.Errorf("validasi diagnosa %s: %w", data.Kode, err)
	}
	lengkapiDiagnosa(&data, utama)
	if !data.Valid {
		return data, errors.New(data.Pesan)
	}
	if data.IndonesiaM != "1" {
		var pengganti string
		err := r.simrsDB.QueryRowContext(ctx, `
			SELECT kd_penyakit FROM penyakit
			WHERE im = '1' AND kd_penyakit LIKE CONCAT(?, '%') AND kd_penyakit <> ?
			ORDER BY CHAR_LENGTH(kd_penyakit), kd_penyakit LIMIT 1
		`, data.Kode, data.Kode).Scan(&pengganti)
		if err == nil {
			return data, fmt.Errorf("kode diagnosa %s memiliki versi IM %s; gunakan kode IM", data.Kode, pengganti)
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return data, fmt.Errorf("periksa versi IM diagnosa %s: %w", data.Kode, err)
		}
	}
	return data, nil
}

func (r *Repositori) ValidasiProsedur(ctx context.Context, kode string, utama bool, multiplicity int) (Prosedur, error) {
	data := Prosedur{Kode: normalisasiKode(kode), Multiplicity: multiplicity}
	if data.Multiplicity < 1 || data.Multiplicity > 999 {
		return data, fmt.Errorf("multiplicity prosedur %s harus antara 1 sampai 999", data.Kode)
	}
	err := r.simrsDB.QueryRowContext(ctx, `
		SELECT COALESCE(deskripsi_panjang, ''), COALESCE(validcode, '1'),
			COALESCE(accpdx, 'Y'), COALESCE(im, '0')
		FROM icd9 WHERE kode = ? LIMIT 1
	`, data.Kode).Scan(&data.Nama, &data.ValidCode, &data.AccPDX, &data.IndonesiaM)
	if errors.Is(err, sql.ErrNoRows) {
		return data, fmt.Errorf("kode prosedur %s tidak ditemukan pada master ICD-9-CM IM", data.Kode)
	}
	if err != nil {
		return data, fmt.Errorf("validasi prosedur %s: %w", data.Kode, err)
	}
	lengkapiProsedur(&data, utama)
	if !data.Valid {
		return data, errors.New(data.Pesan)
	}
	if data.IndonesiaM != "1" {
		var pengganti string
		err := r.simrsDB.QueryRowContext(ctx, `
			SELECT kode FROM icd9
			WHERE im = '1' AND kode LIKE CONCAT(?, '%') AND kode <> ?
			ORDER BY CHAR_LENGTH(kode), kode LIMIT 1
		`, data.Kode, data.Kode).Scan(&pengganti)
		if err == nil {
			return data, fmt.Errorf("kode prosedur %s memiliki versi IM %s; gunakan kode IM", data.Kode, pengganti)
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return data, fmt.Errorf("periksa versi IM prosedur %s: %w", data.Kode, err)
		}
	}
	return data, nil
}

type pertukaranEKlaim struct {
	KolomRequest  string
	KolomResponse string
	Status        string
}

var pertukaranPerMetode = map[string]pertukaranEKlaim{
	"set_claim_data":        {"req_set_claim_data", "res_set_claim_data", "set_claim_data"},
	"idrg_diagnosa_set":     {"req_idrg_diagnosa_set", "res_idrg_diagnosa_set", "diagnosa_idrg"},
	"idrg_procedure_set":    {"req_idrg_procedure_set", "res_idrg_procedure_set", "procedure_idrg"},
	"idrg_grouper":          {"req_idrg_grouper", "res_idrg_grouper", "grouping_idrg"},
	"idrg_grouper_final":    {"req_idrg_grouper_final", "res_idrg_grouper_final", "final_idrg"},
	"idrg_grouper_reedit":   {"req_idrg_grouper_reedit", "res_idrg_grouper_reedit", "grouping_idrg"},
	"idrg_to_inacbg_import": {"req_idrg_to_inacbg_import", "res_idrg_to_inacbg_import", "import_idrg"},
	"inacbg_diagnosa_set":   {"req_inacbg_diagnosa_set", "res_inacbg_diagnosa_set", "diagnosa_inacbg"},
	"inacbg_procedure_set":  {"req_inacbg_procedure_set", "res_inacbg_procedure_set", "procedure_inacbg"},
	"inacbg_grouper":        {"req_inacbg_grouper", "res_inacbg_grouper", "grouping_inacbg"},
	"inacbg_grouper_2":      {"req_inacbg_grouper_2", "res_inacbg_grouper_2", "grouping_inacbg"},
	"inacbg_grouper_final":  {"req_inacbg_grouper_final", "res_inacbg_grouper_final", "final_inacbg"},
	"inacbg_grouper_reedit": {"req_inacbg_grouper_reedit", "res_inacbg_grouper_reedit", "grouping_inacbg"},
	"claim_final":           {"req_claim_final", "res_claim_final", "final_claim"},
	"reedit_claim":          {"req_reedit_claim", "res_reedit_claim", "final_inacbg"},
	"send_claim_individual": {"req_send_claim_individual", "res_send_claim_individual", "send_claim"},
	"get_claim_data":        {"req_get_claim_data", "res_get_claim_data", ""},
}

func (r *Repositori) SimpanPertukaranEKlaim(ctx context.Context, noRawat, noSEP, metode string, sukses bool, request, response map[string]any) error {
	if strings.TrimSpace(noSEP) == "" {
		return nil
	}
	requestJSON, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("encode request E-Klaim %s: %w", metode, err)
	}
	responseJSON, err := json.Marshal(response)
	if err != nil {
		return fmt.Errorf("encode response E-Klaim %s: %w", metode, err)
	}
	if _, err := r.appDB.ExecContext(ctx, `
		INSERT INTO eklaim_pertukaran_log
			(no_rawat,no_sep,metode,sukses,request_json,response_json)
		VALUES (?,?,?,?,?,?)
	`, nullJikaKosong(noRawat), noSEP, metode, sukses, requestJSON, responseJSON); err != nil {
		return fmt.Errorf("simpan audit pertukaran E-Klaim %s: %w", metode, err)
	}

	definisi, ada := pertukaranPerMetode[metode]
	if !ada {
		return nil
	}
	query := `INSERT INTO inacbg_data (no_sep,status,` + definisi.KolomRequest + `,` + definisi.KolomResponse + `)
		VALUES (?,?,?,?) ON DUPLICATE KEY UPDATE
		status=COALESCE(VALUES(status),status), ` + definisi.KolomRequest + `=VALUES(` + definisi.KolomRequest + `),
		` + definisi.KolomResponse + `=VALUES(` + definisi.KolomResponse + `)`
	var status any
	if sukses && definisi.Status != "" {
		status = definisi.Status
	}
	if _, err := r.simrsDB.ExecContext(ctx, query, noSEP, status, requestJSON, responseJSON); err != nil {
		return fmt.Errorf("sinkronisasi %s ke inacbg_data: %w", metode, err)
	}
	if strings.TrimSpace(noRawat) != "" {
		_, err = r.simrsDB.ExecContext(ctx, `
			INSERT INTO inacbg_klaim_baru2 (no_rawat,no_sep) VALUES (?,?)
			ON DUPLICATE KEY UPDATE no_sep=VALUES(no_sep)
		`, noRawat, noSEP)
		if err != nil {
			return fmt.Errorf("sinkronisasi identitas klaim: %w", err)
		}
	}
	return nil
}

func nullJikaKosong(nilai string) any {
	if strings.TrimSpace(nilai) == "" {
		return nil
	}
	return strings.TrimSpace(nilai)
}

func (r *Repositori) SimpanIdentitasKlaim(ctx context.Context, noRawat, noSEP string) error {
	if strings.TrimSpace(noRawat) == "" || strings.TrimSpace(noSEP) == "" {
		return nil
	}
	if _, err := r.simrsDB.ExecContext(ctx, `
		INSERT INTO inacbg_klaim_baru2 (no_rawat,no_sep) VALUES (?,?)
		ON DUPLICATE KEY UPDATE no_sep=VALUES(no_sep)
	`, noRawat, noSEP); err != nil {
		return fmt.Errorf("sinkronisasi identitas klaim: %w", err)
	}
	return nil
}

func lengkapiDiagnosa(data *Diagnosa, utama bool) {
	data.Kode = normalisasiKode(data.Kode)
	data.ValidCode = strings.TrimSpace(data.ValidCode)
	data.AccPDX = strings.ToUpper(strings.TrimSpace(data.AccPDX))
	data.IndonesiaM = strings.TrimSpace(data.IndonesiaM)
	data.BolehUtama = data.AccPDX != "N"
	data.Valid = data.ValidCode != "0" && (!utama || data.BolehUtama)
	data.Pesan = "Kode valid"
	if data.ValidCode == "0" {
		data.Penanda, data.Pesan = "Header", fmt.Sprintf("Kode %s hanya berfungsi sebagai header (validcode 0)", data.Kode)
	} else if utama && !data.BolehUtama {
		data.Penanda, data.Pesan = "Tidak bisa utama", fmt.Sprintf("Kode %s tidak dapat menjadi diagnosis utama (accpdx N)", data.Kode)
	} else if data.IndonesiaM == "1" {
		data.Penanda, data.Pesan = "IM", "Kode valid untuk iDRG (Indonesia Modification)"
	}
}

func lengkapiProsedur(data *Prosedur, utama bool) {
	data.Kode = normalisasiKode(data.Kode)
	data.ValidCode = strings.TrimSpace(data.ValidCode)
	data.AccPDX = strings.ToUpper(strings.TrimSpace(data.AccPDX))
	data.IndonesiaM = strings.TrimSpace(data.IndonesiaM)
	data.BolehUtama = data.AccPDX != "N"
	data.Valid = data.ValidCode != "0" && (!utama || data.BolehUtama)
	data.Pesan = "Kode valid"
	if data.ValidCode == "0" {
		data.Penanda, data.Pesan = "Header", fmt.Sprintf("Kode %s hanya berfungsi sebagai header (validcode 0)", data.Kode)
	} else if utama && !data.BolehUtama {
		data.Penanda, data.Pesan = "Tidak bisa utama", fmt.Sprintf("Kode %s tidak dapat menjadi prosedur utama (accpdx N)", data.Kode)
	} else if data.IndonesiaM == "1" {
		data.Penanda, data.Pesan = "IM", "Kode valid untuk iDRG (Indonesia Modification)"
	}
}

func normalisasiKode(kode string) string {
	return strings.ToUpper(strings.TrimSpace(kode))
}

func multiplicityDariKode(nilai string) (string, int, error) {
	nilai = normalisasiKode(nilai)
	potongan := strings.Split(nilai, "+")
	if len(potongan) == 1 {
		return nilai, 1, nil
	}
	if len(potongan) != 2 {
		return "", 0, fmt.Errorf("format prosedur %s tidak valid", nilai)
	}
	jumlah, err := strconv.Atoi(potongan[1])
	if err != nil || jumlah < 1 || jumlah > 999 {
		return "", 0, fmt.Errorf("multiplicity prosedur %s harus antara 1 sampai 999", potongan[0])
	}
	return potongan[0], jumlah, nil
}

func (r *Repositori) daftarPasienRawatInap(ctx context.Context, filter FilterPasien) (DaftarPasien, error) {
	kondisi := []string{"r.tgl_registrasi = ?", "r.kd_pj = 'BPJ'"}
	argumen := []any{filter.Tanggal}
	tambahkanFilterStatusBayar(&kondisi, &argumen, filter.StatusBayar)
	if filter.Pencarian != "" {
		kondisi = append(kondisi, `(
			ki.no_rawat LIKE ? OR r.no_rkm_medis LIKE ? OR p.nm_pasien LIKE ?
			OR COALESCE(sep.no_sep, '') LIKE ? OR COALESCE(ki.kd_kamar, '') LIKE ?
			OR COALESCE(ki.diagnosa_awal, '') LIKE ? OR COALESCE(ki.diagnosa_akhir, '') LIKE ?
		)`)
		kataKunci := "%" + filter.Pencarian + "%"
		argumen = append(argumen, kataKunci, kataKunci, kataKunci, kataKunci, kataKunci, kataKunci, kataKunci)
	}
	kondisi = append(kondisi, `NOT EXISTS (
		SELECT 1
		FROM kamar_inap ki_lain
		WHERE ki_lain.no_rawat = ki.no_rawat
		  AND CONCAT(ki_lain.tgl_masuk, ' ', ki_lain.jam_masuk, ' ', ki_lain.kd_kamar) > CONCAT(ki.tgl_masuk, ' ', ki.jam_masuk, ' ', ki.kd_kamar)
	)`)

	total, err := r.hitungRawatInap(ctx, kondisi, argumen)
	if err != nil {
		return DaftarPasien{}, err
	}
	paginasi := paginasiDariTotal(filter.Halaman, filter.Batas, total)
	argumenData := append([]any{}, argumen...)
	argumenData = append(argumenData, paginasi.Batas, offsetPaginasi(paginasi.Halaman, paginasi.Batas))

	rows, err := r.simrsDB.QueryContext(ctx, `
		SELECT
			'ranap',
			COALESCE(ki.no_rawat, ''),
			COALESCE(r.no_rkm_medis, ''),
			COALESCE(NULLIF(p.nm_pasien, ''), CONCAT('RM ', r.no_rkm_medis), ''),
			COALESCE(DATE_FORMAT(p.tgl_lahir, '%Y-%m-%d'), ''),
			COALESCE(p.jk, ''),
			COALESCE(sep.no_kartu, p.no_peserta, ''),
			COALESCE(sep.no_sep, ''),
			'Ranap',
			COALESCE(sep.klsrawat, k.kelas, '3'),
			COALESCE(DATE_FORMAT(r.tgl_registrasi, '%Y-%m-%d'), ''),
			CASE
				WHEN ki.tgl_keluar = '0000-00-00' THEN COALESCE(DATE_FORMAT(r.tgl_registrasi, '%Y-%m-%d'), '')
				ELSE COALESCE(DATE_FORMAT(ki.tgl_keluar, '%Y-%m-%d'), '')
			END,
			COALESCE(ki.diagnosa_awal, ''),
			COALESCE(ki.diagnosa_akhir, ''),
			COALESCE((
				SELECT GROUP_CONCAT(DISTINCT d_dpjp.nm_dokter ORDER BY d_dpjp.nm_dokter SEPARATOR '#')
				FROM dpjp_ranap dp
				JOIN dokter d_dpjp ON d_dpjp.kd_dokter = dp.kd_dokter
				WHERE dp.no_rawat = ki.no_rawat
			), COALESCE(d.nm_dokter, '')),
			TRIM(CONCAT(COALESCE(b.nm_bangsal, ''), ' ', COALESCE(ki.kd_kamar, ''))),
			COALESCE(NULLIF(ki.stts_pulang, ''), 'Dirawat'),
			COALESCE(ki.lama, ''),
			COALESCE(pj.png_jawab, ''),
			COALESCE(r.status_bayar, 'Belum Bayar'),
			EXISTS (SELECT 1 FROM billing bl WHERE bl.no_rawat = r.no_rawat),
			COALESCE((SELECT SUM(bl.totalbiaya) FROM billing bl WHERE bl.no_rawat = r.no_rawat), 0),
			CASE
				WHEN COALESCE(id.status, '') <> '' THEN id.status
				WHEN EXISTS (
					SELECT 1
					FROM inacbg_klaim_baru2 kb
					WHERE kb.no_rawat = ki.no_rawat
					   OR (COALESCE(sep.no_sep, '') <> '' AND kb.no_sep = sep.no_sep)
				) THEN 'new_claim'
				ELSE 'belum'
			END
		FROM kamar_inap ki
		JOIN reg_periksa r ON r.no_rawat = ki.no_rawat
		LEFT JOIN pasien p ON p.no_rkm_medis = r.no_rkm_medis
		LEFT JOIN dokter d ON d.kd_dokter = r.kd_dokter
		LEFT JOIN penjab pj ON pj.kd_pj = r.kd_pj
		LEFT JOIN kamar k ON k.kd_kamar = ki.kd_kamar
		LEFT JOIN bangsal b ON b.kd_bangsal = k.kd_bangsal
		LEFT JOIN bridging_sep sep ON sep.no_rawat = ki.no_rawat AND sep.jnspelayanan = '1'
		LEFT JOIN inacbg_data id ON id.no_sep = sep.no_sep
		WHERE `+strings.Join(kondisi, " AND ")+`
		ORDER BY ki.tgl_masuk, ki.no_rawat
		LIMIT ? OFFSET ?
	`, argumenData...)
	if err != nil {
		return DaftarPasien{}, fmt.Errorf("read SIMRS IDRG inpatients: %w", err)
	}
	defer rows.Close()

	daftar, err := scanPasienKlaim(rows)
	if err != nil {
		return DaftarPasien{}, err
	}
	if err := r.isiTarifKlaim(ctx, daftar); err != nil {
		return DaftarPasien{}, err
	}
	return DaftarPasien{Data: daftar, Paginasi: paginasi, Filter: filter}, nil
}

func (r *Repositori) daftarPasienRawatJalan(ctx context.Context, filter FilterPasien) (DaftarPasien, error) {
	kondisi := []string{"r.tgl_registrasi = ?", "r.status_lanjut = 'Ralan'", "r.kd_poli NOT LIKE '%IGD%'", "r.kd_pj = 'BPJ'"}
	argumen := []any{filter.Tanggal}
	tambahkanFilterStatusBayar(&kondisi, &argumen, filter.StatusBayar)
	if filter.Pencarian != "" {
		kondisi = append(kondisi, "(r.no_rawat LIKE ? OR r.no_rkm_medis LIKE ? OR p.nm_pasien LIKE ? OR COALESCE(sep.no_sep, '') LIKE ?)")
		kataKunci := "%" + filter.Pencarian + "%"
		argumen = append(argumen, kataKunci, kataKunci, kataKunci, kataKunci)
	}

	total, err := r.hitungRawatJalan(ctx, kondisi, argumen)
	if err != nil {
		return DaftarPasien{}, err
	}
	paginasi := paginasiDariTotal(filter.Halaman, filter.Batas, total)
	argumenData := append([]any{}, argumen...)
	argumenData = append(argumenData, paginasi.Batas, offsetPaginasi(paginasi.Halaman, paginasi.Batas))

	rows, err := r.simrsDB.QueryContext(ctx, `
		SELECT
			'ralan',
			COALESCE(r.no_rawat, ''),
			COALESCE(r.no_rkm_medis, ''),
			COALESCE(NULLIF(p.nm_pasien, ''), CONCAT('RM ', r.no_rkm_medis), ''),
			COALESCE(DATE_FORMAT(p.tgl_lahir, '%Y-%m-%d'), ''),
			COALESCE(p.jk, ''),
			COALESCE(sep.no_kartu, p.no_peserta, ''),
			COALESCE(sep.no_sep, ''),
			'Ralan',
			'3',
			COALESCE(DATE_FORMAT(r.tgl_registrasi, '%Y-%m-%d'), ''),
			COALESCE(DATE_FORMAT(r.tgl_registrasi, '%Y-%m-%d'), ''),
			'',
			'',
			COALESCE(d.nm_dokter, ''),
			COALESCE(poly.nm_poli, r.kd_poli, ''),
			'',
			'1',
			COALESCE(pj.png_jawab, ''),
			COALESCE(r.status_bayar, 'Belum Bayar'),
			EXISTS (SELECT 1 FROM billing bl WHERE bl.no_rawat = r.no_rawat),
			COALESCE((SELECT SUM(bl.totalbiaya) FROM billing bl WHERE bl.no_rawat = r.no_rawat), 0),
			CASE
				WHEN COALESCE(id.status, '') <> '' THEN id.status
				WHEN EXISTS (
					SELECT 1
					FROM inacbg_klaim_baru2 kb
					WHERE kb.no_rawat = r.no_rawat
					   OR (COALESCE(sep.no_sep, '') <> '' AND kb.no_sep = sep.no_sep)
				) THEN 'new_claim'
				ELSE 'belum'
			END
		FROM reg_periksa r
		LEFT JOIN pasien p ON p.no_rkm_medis = r.no_rkm_medis
		LEFT JOIN dokter d ON d.kd_dokter = r.kd_dokter
		LEFT JOIN penjab pj ON pj.kd_pj = r.kd_pj
		LEFT JOIN poliklinik poly ON poly.kd_poli = r.kd_poli
		LEFT JOIN bridging_sep sep ON sep.no_rawat = r.no_rawat AND sep.jnspelayanan = '2'
		LEFT JOIN inacbg_data id ON id.no_sep = sep.no_sep
		WHERE `+strings.Join(kondisi, " AND ")+`
		ORDER BY r.jam_reg DESC
		LIMIT ? OFFSET ?
	`, argumenData...)
	if err != nil {
		return DaftarPasien{}, fmt.Errorf("read SIMRS IDRG outpatients: %w", err)
	}
	defer rows.Close()

	daftar, err := scanPasienKlaim(rows)
	if err != nil {
		return DaftarPasien{}, err
	}
	if err := r.isiTarifKlaim(ctx, daftar); err != nil {
		return DaftarPasien{}, err
	}
	return DaftarPasien{Data: daftar, Paginasi: paginasi, Filter: filter}, nil
}

func (r *Repositori) isiTarifKlaim(ctx context.Context, daftar []PasienKlaim) error {
	for index := range daftar {
		tarif, err := r.HitungTarifKlaim(ctx, daftar[index].NoRawat)
		if err != nil {
			return err
		}
		daftar[index].TarifRS = tarif
	}
	return nil
}

func (r *Repositori) HitungTarifKlaim(ctx context.Context, noRawat string) (map[string]any, error) {
	noRawat = strings.TrimSpace(noRawat)
	tarif := tarifKosongFloat()
	if noRawat == "" {
		return tarifString(tarif), nil
	}

	var biayaRegistrasi float64
	if err := r.simrsDB.QueryRowContext(ctx, `
		SELECT COALESCE(biaya_reg, 0)
		FROM reg_periksa
		WHERE no_rawat = ?
		LIMIT 1
	`, noRawat).Scan(&biayaRegistrasi); err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("read SIMRS biaya registrasi: %w", err)
	}
	tarif["kamar"] = biayaRegistrasi
	totalTerpetakan := biayaRegistrasi

	if err := r.validasiStatusBillingKlaim(ctx, noRawat); err != nil {
		return nil, err
	}

	rows, err := r.simrsDB.QueryContext(ctx, `
		SELECT
			COALESCE(status, ''),
			COALESCE(nm_perawatan, ''),
			COALESCE(SUM(totalbiaya), 0)
		FROM billing
		WHERE no_rawat = ?
		  AND status IN (
			'Ralan Dokter Paramedis',
			'Ranap Dokter Paramedis',
			'Operasi',
			'Ranap Dokter',
			'Ralan Dokter',
			'Ranap Paramedis',
			'Ralan Paramedis',
			'Radiologi',
			'Laborat',
			'Kamar',
			'Obat',
			'Retur Obat',
			'Resep Pulang',
			'Tambahan',
			'Harian',
			'Service'
		  )
		GROUP BY status, nm_perawatan
	`, noRawat)
	if err != nil {
		return nil, fmt.Errorf("read SIMRS billing klaim: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var status string
		var namaPerawatan string
		var total float64
		if err := rows.Scan(&status, &namaPerawatan, &total); err != nil {
			return nil, fmt.Errorf("scan SIMRS billing klaim: %w", err)
		}

		status = strings.TrimSpace(status)
		namaLower := strings.ToLower(namaPerawatan)
		switch status {
		case "Ralan Dokter Paramedis", "Ranap Dokter Paramedis":
			if mengandungSalahSatu(namaLower, "rehabilitasi", "fisioterapi", "terapi okupasi", "terapi wicara") {
				tarif["rehabilitasi"] += total
			} else {
				tarif["prosedur_non_bedah"] += total
			}
		case "Operasi":
			tarif["prosedur_bedah"] += total
		case "Radiologi":
			tarif["radiologi"] += total
		case "Laborat":
			tarif["laboratorium"] += total
		case "Tambahan":
			switch {
			case mengandungSalahSatu(namaLower, "pelayanan darah", "transfusi darah", "kantong darah"):
				tarif["pelayanan_darah"] += total
			case mengandungSalahSatu(namaLower, "alat kesehatan", "alkes"):
				tarif["alkes"] += total
			case mengandungSalahSatu(namaLower, "tenaga ahli"):
				tarif["tenaga_ahli"] += total
			default:
				tarif["bmhp"] += total
			}
		case "Ranap Dokter", "Ralan Dokter":
			tarif["konsultasi"] += total
		case "Ranap Paramedis", "Ralan Paramedis":
			tarif["keperawatan"] += total
		case "Kamar":
			if mengandungSalahSatu(namaLower, "intensif", "icu", "iccu", "nicu", "picu", "hcu") {
				tarif["rawat_intensif"] += total
			} else {
				tarif["kamar"] += total
			}
		case "Harian", "Service":
			tarif["sewa_alat"] += total
		case "Obat", "Retur Obat", "Resep Pulang":
			switch {
			case strings.Contains(namaLower, "kronis"):
				tarif["obat_kronis"] += total
			case strings.Contains(namaLower, "kemo"):
				tarif["obat_kemoterapi"] += total
			default:
				tarif["obat"] += total
			}
		}
		totalTerpetakan += total
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate SIMRS billing klaim: %w", err)
	}

	var totalTarif float64
	for _, nilai := range tarif {
		totalTarif += nilai
	}
	if math.Abs(totalTarif-totalTerpetakan) > 0.5 {
		return nil, fmt.Errorf("rekonsiliasi internal tarif gagal: billing terpetakan %.0f, tarif E-Klaim %.0f", totalTerpetakan, totalTarif)
	}

	return tarifString(tarif), nil
}

func (r *Repositori) validasiStatusBillingKlaim(ctx context.Context, noRawat string) error {
	rows, err := r.simrsDB.QueryContext(ctx, `
		SELECT DISTINCT COALESCE(status, '')
		FROM billing
		WHERE no_rawat = ?
		  AND status NOT LIKE 'Ttl%'
		  AND status NOT IN (
			'-', 'Registrasi', 'Potongan', 'Dokter',
			'Ralan Dokter Paramedis', 'Ranap Dokter Paramedis', 'Operasi',
			'Ranap Dokter', 'Ralan Dokter', 'Ranap Paramedis', 'Ralan Paramedis',
			'Radiologi', 'Laborat', 'Kamar', 'Obat', 'Retur Obat',
			'Resep Pulang', 'Tambahan', 'Harian', 'Service'
		  )
	`, noRawat)
	if err != nil {
		return fmt.Errorf("periksa kategori billing klaim: %w", err)
	}
	defer rows.Close()

	var tidakDikenal []string
	for rows.Next() {
		var status string
		if err := rows.Scan(&status); err != nil {
			return fmt.Errorf("baca kategori billing klaim: %w", err)
		}
		tidakDikenal = append(tidakDikenal, status)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("baca kategori billing klaim: %w", err)
	}
	if len(tidakDikenal) > 0 {
		return fmt.Errorf("kategori billing belum memiliki mapping tarif E-Klaim: %s", strings.Join(tidakDikenal, ", "))
	}
	return nil
}

func mengandungSalahSatu(teks string, kata ...string) bool {
	for _, nilai := range kata {
		if strings.Contains(teks, nilai) {
			return true
		}
	}
	return false
}

func (r *Repositori) hitungRawatInap(ctx context.Context, kondisi []string, argumen []any) (int64, error) {
	var total int64
	err := r.simrsDB.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM kamar_inap ki
		JOIN reg_periksa r ON r.no_rawat = ki.no_rawat
		LEFT JOIN pasien p ON p.no_rkm_medis = r.no_rkm_medis
		LEFT JOIN bridging_sep sep ON sep.no_rawat = ki.no_rawat AND sep.jnspelayanan = '1'
		WHERE `+strings.Join(kondisi, " AND "), argumen...).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("count SIMRS IDRG inpatients: %w", err)
	}
	return total, nil
}

func (r *Repositori) hitungRawatJalan(ctx context.Context, kondisi []string, argumen []any) (int64, error) {
	var total int64
	err := r.simrsDB.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM reg_periksa r
		LEFT JOIN pasien p ON p.no_rkm_medis = r.no_rkm_medis
		LEFT JOIN bridging_sep sep ON sep.no_rawat = r.no_rawat AND sep.jnspelayanan = '2'
		WHERE `+strings.Join(kondisi, " AND "), argumen...).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("count SIMRS IDRG outpatients: %w", err)
	}
	return total, nil
}

func (r *Repositori) ambilDiagnosaResume(ctx context.Context, noRawat string) ([]Diagnosa, error) {
	return r.ambilDiagnosaResumeDariTabel(ctx, "resume_pasien_ranap", noRawat)
}

func (r *Repositori) ambilDiagnosaResumeDariTabel(ctx context.Context, namaTabel string, noRawat string) ([]Diagnosa, error) {
	rows, err := r.simrsDB.QueryContext(ctx, `
		SELECT
			COALESCE(kd_diagnosa_utama, ''), COALESCE(diagnosa_utama, ''),
			COALESCE(kd_diagnosa_sekunder, ''), COALESCE(diagnosa_sekunder, ''),
			COALESCE(kd_diagnosa_sekunder2, ''), COALESCE(diagnosa_sekunder2, ''),
			COALESCE(kd_diagnosa_sekunder3, ''), COALESCE(diagnosa_sekunder3, ''),
			COALESCE(kd_diagnosa_sekunder4, ''), COALESCE(diagnosa_sekunder4, '')
		FROM `+namaTabel+`
		WHERE no_rawat = ?
		LIMIT 1
	`, noRawat)
	if err != nil {
		if namaTabel == "resume_pasien_ranap" {
			return r.ambilDiagnosaResumeDariTabel(ctx, "resume_pasien", noRawat)
		}
		return nil, fmt.Errorf("read SIMRS resume diagnosa: %w", err)
	}
	defer rows.Close()

	if !rows.Next() {
		if namaTabel == "resume_pasien_ranap" {
			return r.ambilDiagnosaResumeDariTabel(ctx, "resume_pasien", noRawat)
		}
		return []Diagnosa{}, nil
	}

	var nilai [10]string
	args := make([]any, 0, len(nilai))
	for i := range nilai {
		args = append(args, &nilai[i])
	}
	if err := rows.Scan(args...); err != nil {
		return nil, fmt.Errorf("scan SIMRS resume diagnosa: %w", err)
	}

	daftar := make([]Diagnosa, 0)
	for i := 0; i < len(nilai); i += 2 {
		kode := strings.TrimSpace(nilai[i])
		nama := strings.TrimSpace(nilai[i+1])
		if kode == "" || kode == "-" {
			continue
		}
		status := "sekunder"
		if len(daftar) == 0 {
			status = "primer"
		}
		if nama == "" || nama == "-" {
			nama = kode
		}
		data := Diagnosa{Kode: kode, Nama: nama, Status: status}
		if metadata, _ := r.ValidasiDiagnosa(ctx, kode, len(daftar) == 0); metadata.Kode != "" {
			metadata.Status = status
			if metadata.Nama == "" {
				metadata.Nama = nama
			}
			data = metadata
		}
		daftar = append(daftar, data)
	}
	return daftar, nil
}

func scanPasienKlaim(rows *sql.Rows) ([]PasienKlaim, error) {
	daftar := make([]PasienKlaim, 0)
	for rows.Next() {
		data := PasienKlaim{TarifRS: tarifKosong()}
		if err := rows.Scan(
			&data.JenisRawatData, &data.NoRawat, &data.NoRekamMedis, &data.NamaPasien,
			&data.TanggalLahir, &data.JenisKelamin, &data.NoKartu, &data.NoSEP,
			&data.StatusLanjut, &data.KelasRawat, &data.TanggalMasuk, &data.TanggalKeluar,
			&data.DiagnosaAwal, &data.DiagnosaAkhir, &data.NamaDokter, &data.Kamar,
			&data.StatusPulang, &data.LamaRawat, &data.Penanggung, &data.StatusBayar,
			&data.BillingTersedia, &data.TotalBilling, &data.StatusKlaim,
		); err != nil {
			return nil, fmt.Errorf("scan SIMRS IDRG patient: %w", err)
		}
		if data.StatusKlaim == "" {
			data.StatusKlaim = "belum"
		}
		data.BolehGrouping = strings.EqualFold(strings.TrimSpace(data.StatusBayar), "Sudah Bayar") && data.BillingTersedia && data.TotalBilling > 0
		switch {
		case !strings.EqualFold(strings.TrimSpace(data.StatusBayar), "Sudah Bayar"):
			data.AlasanTidakBolehGrouping = "Billing pasien belum ditutup. Status pembayaran masih Belum Bayar."
		case !data.BillingTersedia:
			data.AlasanTidakBolehGrouping = "Billing pasien belum tersedia."
		case data.TotalBilling <= 0:
			data.AlasanTidakBolehGrouping = "Total billing pasien masih kosong."
		}
		daftar = append(daftar, data)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate SIMRS IDRG patient: %w", err)
	}
	return daftar, nil
}

func rapikanFilter(filter *FilterPasien) {
	filter.JenisRawat = strings.ToLower(strings.TrimSpace(filter.JenisRawat))
	if filter.JenisRawat != "ralan" {
		filter.JenisRawat = "ranap"
	}
	filter.Pencarian = strings.TrimSpace(filter.Pencarian)
	filter.StatusBayar = strings.ToLower(strings.TrimSpace(filter.StatusBayar))
	if filter.StatusBayar != "sudah_bayar" && filter.StatusBayar != "belum_bayar" {
		filter.StatusBayar = "semua"
	}
	if filter.Halaman < 1 {
		filter.Halaman = 1
	}
	if filter.Batas < 1 {
		filter.Batas = 50
	}
	if filter.Batas > 200 {
		filter.Batas = 200
	}
}

func tambahkanFilterStatusBayar(kondisi *[]string, argumen *[]any, status string) {
	switch status {
	case "sudah_bayar":
		*kondisi = append(*kondisi, "r.status_bayar = ?")
		*argumen = append(*argumen, "Sudah Bayar")
	case "belum_bayar":
		*kondisi = append(*kondisi, "COALESCE(r.status_bayar, 'Belum Bayar') <> ?")
		*argumen = append(*argumen, "Sudah Bayar")
	}
}

func (r *Repositori) ValidasiBillingGrouping(ctx context.Context, noRawat string) error {
	var statusBayar string
	var jumlahBilling int
	var totalBilling float64
	err := r.simrsDB.QueryRowContext(ctx, `
		SELECT COALESCE(r.status_bayar, 'Belum Bayar'),
			COUNT(bl.no_rawat), COALESCE(SUM(bl.totalbiaya), 0)
		FROM reg_periksa r
		LEFT JOIN billing bl ON bl.no_rawat = r.no_rawat
		WHERE r.no_rawat = ?
		GROUP BY r.no_rawat, r.status_bayar
	`, strings.TrimSpace(noRawat)).Scan(&statusBayar, &jumlahBilling, &totalBilling)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("kunjungan pasien tidak ditemukan")
	}
	if err != nil {
		return fmt.Errorf("periksa status billing pasien: %w", err)
	}
	if !strings.EqualFold(strings.TrimSpace(statusBayar), "Sudah Bayar") {
		return fmt.Errorf("billing pasien belum ditutup; status pembayaran masih %s", statusBayar)
	}
	if jumlahBilling == 0 {
		return fmt.Errorf("billing pasien belum tersedia")
	}
	if totalBilling <= 0 {
		return fmt.Errorf("total billing pasien masih kosong")
	}
	return nil
}

func paginasiDariTotal(halaman int, batas int, total int64) Paginasi {
	totalHalaman := 0
	if batas > 0 && total > 0 {
		totalHalaman = int((total + int64(batas) - 1) / int64(batas))
	}
	return Paginasi{Halaman: halaman, Batas: batas, Total: total, TotalHalaman: totalHalaman}
}

func offsetPaginasi(halaman int, batas int) int {
	if halaman < 1 {
		halaman = 1
	}
	return (halaman - 1) * batas
}

func hasilDiagnosa(daftar []Diagnosa, pesan string) HasilCoding {
	return HasilCoding{
		Sukses:   true,
		Kode:     200,
		Pesan:    pesan,
		Metadata: map[string]any{"code": 200, "message": pesan},
		Data:     map[string]any{"diagnosa": daftar},
		Response: map[string]any{"diagnosa": daftar},
	}
}

func hasilProsedur(daftar []Prosedur, pesan string) HasilCoding {
	return HasilCoding{
		Sukses:   true,
		Kode:     200,
		Pesan:    pesan,
		Metadata: map[string]any{"code": 200, "message": pesan},
		Data:     map[string]any{"prosedur": daftar, "procedure": daftar},
		Response: map[string]any{"prosedur": daftar, "procedure": daftar},
	}
}

func tarifKosong() map[string]any {
	return map[string]any{
		"prosedur_non_bedah": "0",
		"prosedur_bedah":     "0",
		"konsultasi":         "0",
		"tenaga_ahli":        "0",
		"keperawatan":        "0",
		"penunjang":          "0",
		"radiologi":          "0",
		"laboratorium":       "0",
		"pelayanan_darah":    "0",
		"rehabilitasi":       "0",
		"kamar":              "0",
		"rawat_intensif":     "0",
		"obat":               "0",
		"obat_kronis":        "0",
		"obat_kemoterapi":    "0",
		"alkes":              "0",
		"bmhp":               "0",
		"sewa_alat":          "0",
	}
}

func tarifKosongFloat() map[string]float64 {
	return map[string]float64{
		"prosedur_non_bedah": 0,
		"prosedur_bedah":     0,
		"konsultasi":         0,
		"tenaga_ahli":        0,
		"keperawatan":        0,
		"penunjang":          0,
		"radiologi":          0,
		"laboratorium":       0,
		"pelayanan_darah":    0,
		"rehabilitasi":       0,
		"kamar":              0,
		"rawat_intensif":     0,
		"obat":               0,
		"obat_kronis":        0,
		"obat_kemoterapi":    0,
		"alkes":              0,
		"bmhp":               0,
		"sewa_alat":          0,
	}
}

func tarifString(tarif map[string]float64) map[string]any {
	hasil := make(map[string]any, len(tarif))
	for key, value := range tarif {
		angka := int64(math.Round(value))
		if angka < 0 {
			angka = 0
		}
		hasil[key] = fmt.Sprintf("%d", angka)
	}
	return hasil
}
