package idrg

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

type statusProsesKlaim struct {
	IDRG          map[string]any
	INACBG        map[string]any
	DataKlaimSiap bool
	KlaimFinal    bool
}

func (l *Layanan) validasiAksi(ctx context.Context, input InputProses) error {
	butuhStatus := map[string]bool{
		"atur_data_klaim": true, "idrg_diagnosa_set": true, "idrg_procedure_set": true,
		"grouping_idrg": true, "grouping_idrg_stage_1": true, "grouping_idrg_stage_2": true,
		"final_idrg": true, "reedit_idrg": true, "idrg_ke_inacbg": true,
		"grouping_inacbg": true, "grouping_inacbg_stage_2": true, "final_inacbg": true,
		"reedit_inacbg": true, "final_klaim": true, "reedit_klaim": true,
		"send_claim_individual": true, "kirim_klaim": true, "cetak_klaim": true,
	}
	if !butuhStatus[input.Aksi] {
		return nil
	}

	status, err := l.ambilStatusProses(ctx, input.NoSEP)
	if err != nil {
		return err
	}
	idrgFinal := statusFinalGrouping(status.IDRG)
	inacbgFinal := statusFinalGrouping(status.INACBG)

	if status.KlaimFinal && input.Aksi == "reedit_idrg" {
		return fmt.Errorf("%w: Edit Ulang IDRG tidak tersedia setelah Final Klaim", ErrInputTidakValid)
	}
	if idrgFinal && map[string]bool{
		"atur_data_klaim": true, "idrg_diagnosa_set": true, "idrg_procedure_set": true,
		"grouping_idrg": true, "grouping_idrg_stage_1": true, "grouping_idrg_stage_2": true,
		"final_idrg": true,
	}[input.Aksi] {
		return fmt.Errorf("%w: IDRG sudah final; jalankan Edit Ulang IDRG terlebih dahulu", ErrInputTidakValid)
	}
	if inacbgFinal && map[string]bool{
		"final_inacbg": true,
	}[input.Aksi] {
		return fmt.Errorf("%w: INA-CBG sudah final", ErrInputTidakValid)
	}

	switch input.Aksi {
	case "idrg_diagnosa_set", "idrg_procedure_set", "grouping_idrg", "grouping_idrg_stage_1", "grouping_idrg_stage_2":
		if !status.DataKlaimSiap {
			return fmt.Errorf("%w: Set Data Klaim harus berhasil sebelum coding atau Grouping IDRG", ErrInputTidakValid)
		}
	case "final_idrg":
		if !groupingValid(status.IDRG, "idrg") {
			return fmt.Errorf("%w: hasil Grouping IDRG belum valid atau ungroupable", ErrInputTidakValid)
		}
	case "reedit_idrg":
		if !idrgFinal {
			return fmt.Errorf("%w: IDRG belum final", ErrInputTidakValid)
		}
	case "idrg_ke_inacbg", "grouping_inacbg", "grouping_inacbg_stage_2":
		if !idrgFinal {
			return fmt.Errorf("%w: Final IDRG harus berhasil sebelum proses INA-CBG", ErrInputTidakValid)
		}
	case "final_inacbg":
		if !idrgFinal {
			return fmt.Errorf("%w: Final IDRG harus berhasil sebelum Final INA-CBG", ErrInputTidakValid)
		}
		if !groupingValid(status.INACBG, "inacbg") {
			return fmt.Errorf("%w: hasil Grouping INA-CBG belum valid atau ungroupable", ErrInputTidakValid)
		}
	case "reedit_inacbg":
		if status.KlaimFinal || !inacbgFinal {
			return fmt.Errorf("%w: Edit Ulang INA-CBG hanya tersedia setelah Final INA-CBG dan sebelum Final Klaim", ErrInputTidakValid)
		}
	case "final_klaim":
		if !inacbgFinal || status.KlaimFinal {
			return fmt.Errorf("%w: Final INA-CBG harus berhasil dan klaim belum final", ErrInputTidakValid)
		}
	case "reedit_klaim":
		if !status.KlaimFinal {
			return fmt.Errorf("%w: klaim belum final", ErrInputTidakValid)
		}
	case "send_claim_individual", "kirim_klaim", "cetak_klaim":
		if !status.KlaimFinal {
			return fmt.Errorf("%w: Final Klaim harus berhasil terlebih dahulu", ErrInputTidakValid)
		}
	}
	return nil
}

func (l *Layanan) ambilStatusProses(ctx context.Context, noSEP string) (statusProsesKlaim, error) {
	hasil, err := l.panggilMetodeWS(ctx, "get_claim_data", noSEP, nil, nil)
	if err != nil {
		return statusProsesKlaim{}, err
	}
	if !hasil.Sukses {
		return statusProsesKlaim{}, fmt.Errorf("%w: status klaim tidak dapat diverifikasi: %s", ErrInputTidakValid, hasil.Pesan)
	}
	data := mapDariAny(hasil.Response)
	if nested := mapDariAny(data["data"]); nested != nil {
		data = nested
	} else if rawData := mapDariAny(hasil.Data); rawData != nil {
		if nested = mapDariAny(rawData["data"]); nested != nil {
			data = nested
		} else {
			data = rawData
		}
	}
	grouper := mapDariAny(data["grouper"])
	klaimStatus := strings.ToLower(nilaiString(data, "klaim_status_cd"))
	kemenkes := strings.ToLower(fallbackString(nilaiString(data, "kemenkes_dc_status_cd"), nilaiString(data, "kemkes_dc_status_cd")))
	bpjs := strings.ToLower(nilaiString(data, "bpjs_dc_status_cd"))
	return statusProsesKlaim{
		IDRG:          mapDariAny(grouper["response_idrg"]),
		INACBG:        mapDariAny(grouper["response_inacbg"]),
		DataKlaimSiap: dataKlaimSiap(data),
		KlaimFinal:    klaimStatus == "final" || kemenkes == "sent" || bpjs == "sent",
	}, nil
}

func dataKlaimSiap(data map[string]any) bool {
	tanggalMasuk := strings.TrimSpace(nilaiString(data, "tgl_masuk"))
	jenisRawat := strings.TrimSpace(nilaiString(data, "jenis_rawat"))
	return tanggalMasuk != "" && tanggalMasuk != "00/00/0000" && (jenisRawat == "1" || jenisRawat == "2")
}

func (l *Layanan) validasiCodingIDRG(ctx context.Context, diagnosaPayload, prosedurPayload string) error {
	diagnosa := kodeTerpisah(diagnosaPayload)
	if len(diagnosa) == 0 {
		return fmt.Errorf("%w: diagnosis IDRG wajib diisi", ErrInputTidakValid)
	}
	seen := make(map[string]bool, len(diagnosa))
	for index, kode := range diagnosa {
		kode = normalisasiKode(kode)
		if seen[kode] {
			return fmt.Errorf("%w: diagnosis %s tidak boleh duplikat", ErrInputTidakValid, kode)
		}
		seen[kode] = true
		if _, err := l.repositori.ValidasiDiagnosa(ctx, kode, index == 0); err != nil {
			return fmt.Errorf("%w: %s", ErrInputTidakValid, err)
		}
	}
	return l.validasiProsedurIDRG(ctx, prosedurPayload)
}

func (l *Layanan) validasiProsedurIDRG(ctx context.Context, prosedurPayload string) error {
	for index, nilai := range kodeTerpisah(prosedurPayload) {
		kode, multiplicity, err := multiplicityDariKode(nilai)
		if err != nil {
			return fmt.Errorf("%w: %s", ErrInputTidakValid, err)
		}
		if _, err := l.repositori.ValidasiProsedur(ctx, kode, index == 0, multiplicity); err != nil {
			return fmt.Errorf("%w: %s", ErrInputTidakValid, err)
		}
	}
	return nil
}

func (l *Layanan) validasiTarifSIMRS(ctx context.Context, input InputProses) (map[string]any, error) {
	tarifSIMRS, err := l.repositori.HitungTarifKlaim(ctx, input.NoRawat)
	if err != nil {
		return nil, err
	}
	tarifKlaim := tarifRSPasien(input)
	for key, nilaiSIMRS := range tarifSIMRS {
		if angkaTarif(tarifKlaim[key]) != angkaTarif(nilaiSIMRS) {
			return nil, fmt.Errorf("%w: tarif %s berubah dari billing SIMRS (%d) menjadi %d; muat ulang data sebelum Set Data Klaim",
				ErrInputTidakValid, key, angkaTarif(nilaiSIMRS), angkaTarif(tarifKlaim[key]))
		}
	}
	return tarifSIMRS, nil
}

func validasiApgar(raw any) (map[string]any, error) {
	apgar := mapDariAny(raw)
	if apgar == nil {
		return nil, fmt.Errorf("data APGAR harus berupa objek")
	}

	komponen := []string{"appearance", "pulse", "grimace", "activity", "respiration"}
	hasil := make(map[string]any, 2)
	for _, menit := range []string{"menit_1", "menit_5"} {
		dataMenit := mapDariAny(apgar[menit])
		if dataMenit == nil {
			return nil, fmt.Errorf("APGAR %s wajib diisi lengkap", strings.ReplaceAll(menit, "_", " "))
		}
		nilaiMenit := make(map[string]int, len(komponen))
		for _, nama := range komponen {
			nilai, ada := dataMenit[nama]
			angka, err := strconv.Atoi(strings.TrimSpace(fmt.Sprint(nilai)))
			if !ada || err != nil || angka < 0 || angka > 2 {
				return nil, fmt.Errorf("APGAR %s %s harus bernilai 0, 1, atau 2", strings.ReplaceAll(menit, "_", " "), nama)
			}
			nilaiMenit[nama] = angka
		}
		hasil[menit] = nilaiMenit
	}
	return hasil, nil
}

func validasiPersalinan(raw any) (map[string]any, error) {
	persalinan := mapDariAny(raw)
	if persalinan == nil {
		return nil, fmt.Errorf("data persalinan harus berupa objek")
	}

	tipeAngka := []struct {
		key, label        string
		minimum, maksimum int
	}{
		{"usia_kehamilan", "usia kehamilan", 1, 50},
		{"gravida", "gravida", 0, 20},
		{"partus", "partus", 0, 20},
		{"abortus", "abortus", 0, 20},
	}
	hasil := make(map[string]any, 6)
	for _, field := range tipeAngka {
		nilai, ada := persalinan[field.key]
		angka, err := strconv.Atoi(strings.TrimSpace(fmt.Sprint(nilai)))
		if !ada || err != nil || angka < field.minimum || angka > field.maksimum {
			return nil, fmt.Errorf("%s harus berupa angka %d sampai %d", field.label, field.minimum, field.maksimum)
		}
		hasil[field.key] = strconv.Itoa(angka)
	}

	onset := strings.TrimSpace(fmt.Sprint(persalinan["onset_kontraksi"]))
	if onset == "" || onset == "<nil>" {
		return nil, fmt.Errorf("onset kontraksi wajib dipilih")
	}
	hasil["onset_kontraksi"] = onset

	delivery, ok := persalinan["delivery"].([]any)
	if !ok || len(delivery) < 1 || len(delivery) > 10 {
		return nil, fmt.Errorf("jumlah delivery harus antara 1 sampai 10")
	}
	hasilDelivery := make([]any, len(delivery))
	for index, item := range delivery {
		data := mapDariAny(item)
		if data == nil {
			return nil, fmt.Errorf("data delivery ke-%d tidak valid", index+1)
		}
		data["delivery_sequence"] = strconv.Itoa(index + 1)
		hasilDelivery[index] = data
	}
	hasil["delivery"] = hasilDelivery
	return hasil, nil
}

func verifikasiTarifEClaim(hasil ResponseEClaim, tarifSIMRS map[string]any) error {
	data := mapDariAny(hasil.Response)
	if nested := mapDariAny(data["data"]); nested != nil {
		data = nested
	} else if raw := mapDariAny(hasil.Data); raw != nil {
		if nested = mapDariAny(raw["data"]); nested != nil {
			data = nested
		} else {
			data = raw
		}
	}
	tarifEClaim := mapDariAny(data["tarif_rs"])
	if len(tarifEClaim) == 0 {
		return fmt.Errorf("response get_claim_data tidak memuat tarif_rs untuk rekonsiliasi")
	}
	for key, nilaiSIMRS := range tarifSIMRS {
		if angkaTarif(tarifEClaim[key]) != angkaTarif(nilaiSIMRS) {
			return fmt.Errorf("tarif %s di E-Klaim (%d) tidak sama dengan billing SIMRS (%d)",
				key, angkaTarif(tarifEClaim[key]), angkaTarif(nilaiSIMRS))
		}
	}
	return nil
}

func kodeTerpisah(payload string) []string {
	hasil := make([]string, 0)
	for _, kode := range strings.Split(strings.TrimSpace(payload), "#") {
		if kode = strings.TrimSpace(kode); kode != "" {
			hasil = append(hasil, kode)
		}
	}
	return hasil
}

func groupingValid(grouping map[string]any, jenis string) bool {
	if len(grouping) == 0 || groupingGagal(grouping) {
		return false
	}
	if jenis == "inacbg" {
		cbg := mapDariAny(grouping["cbg"])
		return strings.TrimSpace(nilaiString(cbg, "code")) != ""
	}
	return strings.TrimSpace(fallbackString(nilaiString(grouping, "drg_code"), nilaiString(grouping, "drg"))) != ""
}

func groupingGagal(grouping map[string]any) bool {
	teks := strings.ToUpper(strings.Join([]string{
		nilaiString(grouping, "status_cd"), nilaiString(grouping, "status"),
		nilaiString(grouping, "description"), nilaiString(grouping, "mdc_description"),
		nilaiString(grouping, "mdc_desc"), nilaiString(grouping, "drg_description"),
		nilaiString(grouping, "drg_desc"),
	}, " "))
	cbg := mapDariAny(grouping["cbg"])
	kode := strings.ToUpper(fallbackString(nilaiString(cbg, "code"), fallbackString(nilaiString(grouping, "drg_code"), nilaiString(grouping, "drg"))))
	return strings.HasPrefix(kode, "X-") || strings.Contains(teks, "FAILED") ||
		strings.Contains(teks, "ERROR") || strings.Contains(teks, "UNGROUP") ||
		strings.Contains(teks, "UNRELATED") || strings.Contains(teks, "GAGAL")
}

func statusFinalGrouping(grouping map[string]any) bool {
	status := strings.ToLower(fallbackString(nilaiString(grouping, "status_cd"), nilaiString(grouping, "status")))
	return status == "final"
}

func mapDariAny(nilai any) map[string]any {
	data, _ := nilai.(map[string]any)
	return data
}

func nilaiString(data map[string]any, key string) string {
	if data == nil {
		return ""
	}
	nilai, ada := data[key]
	if !ada || nilai == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(nilai))
}

func angkaTarif(nilai any) int64 {
	switch angka := nilai.(type) {
	case float64:
		return int64(angka + 0.5)
	case int:
		return int64(angka)
	case int64:
		return angka
	}
	teks := strings.TrimSpace(strings.ReplaceAll(fmt.Sprint(nilai), ",", ""))
	angka, _ := strconv.ParseFloat(teks, 64)
	return int64(angka + 0.5)
}
