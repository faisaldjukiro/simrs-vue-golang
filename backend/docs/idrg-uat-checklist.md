# Checklist UAT 25 Kriteria iDRG

Dokumen ini dipakai hanya pada server E-Klaim development dengan pasien uji.
Jangan menjalankan Final/Kirim Klaim pada server production.

## Persiapan

Tambahkan konfigurasi berikut pada `.env` backend:

```env
EKLAIM_MODE=development
EKLAIM_ALLOW_PRODUCTION=no
# Isi hanya bila development memakai hostname, bukan localhost/IP private.
EKLAIM_DEVELOPMENT_HOSTS=
```

Siapkan satu pasien rawat inap dan satu rawat jalan development yang memiliki
SEP, NIK coder, diagnosis, prosedur, dan billing. Catat `no_rawat` serta
`no_sep`. Ambil tangkapan layar dan response API untuk setiap hasil uji.

## Checklist

| No. | Skenario | Hasil yang wajib diperoleh | Status/Bukti |
|---:|---|---|---|
| 1 | Jalankan backend dengan `EKLAIM_MODE=development` menuju IP private, lalu coba URL publik yang tidak diizinkan. | IP private diterima; host publik ditolak sebelum request dikirim. | ☐ |
| 2 | Cari ICD-10 `C64`, `Z99`, dan `D63.8`; coba header dan kode `accpdx=N` sebagai diagnosis utama. | Metadata `validcode`, `accpdx`, `im` tampil; header dan kode yang tidak boleh utama ditolak. | ☐ |
| 3 | Cari ICD-9-CM `90.09`, `90.090`, dan `86.2`; coba kode header. | Master SIMRS digunakan; kode yang tidak ditemukan/header ditolak. | ☐ |
| 4 | Tambahkan kode prosedur sama pada dua setting dengan multiplicity berbeda, misalnya `86.28+2` dan `86.28+4`. | Keduanya tetap menjadi record payload terpisah dan tidak digabung/hilang. | ☐ |
| 5 | Buka pasien baru setelah Set Data Klaim. | Tab iDRG tersedia lebih dahulu; tab INA-CBG masih terkunci. | ☐ |
| 6 | Grouping rawat inap `S73.02#S87.9#E11.9` + `81.53#86.28+2#91.799#86.28+4`, lalu rawat jalan `D56.1`. | Stage 1 berjalan; stage 2 hanya berjalan bila ada top-up; kedua jenis rawat memberi response yang sesuai. | ☐ |
| 7 | Sebelum dan sesudah grouping iDRG valid. | Tombol Final iDRG hanya muncul setelah DRG valid tersedia. | ☐ |
| 8 | Grouping diagnosis/prosedur ungroupable, termasuk `I50.0` dan `06.2` sesuai data uji resmi. | Peringatan ungroupable tampil dan Final iDRG tidak muncul. | ☐ |
| 9 | Klik Final iDRG. | `idrg_grouper_final` berhasil dan status lokal menjadi `final_idrg`. | ☐ |
| 10 | Setelah Final iDRG, buka Data Pasien dan coding iDRG. | Seluruh form Data Pasien/tarif dan coding iDRG terkunci. | ☐ |
| 11 | Setelah Final iDRG. | Grouping/Final diganti Edit Ulang IDRG. | ☐ |
| 12 | Sebelum dan sesudah Final iDRG. | Tab INA-CBG baru dapat dibuka setelah Final iDRG. | ☐ |
| 13 | Klik Import IDRG ke INA-CBG. | Semua diagnosis dan prosedur hasil `idrg_to_inacbg_import` tampil. | ☐ |
| 14 | Import kode IM yang tidak berlaku di INA-CBG. | Kode bertanda tidak berlaku dan Grouping INA-CBG diblokir sampai diganti/dihapus. | ☐ |
| 15 | Grouping INA-CBG tanpa dan dengan Special CMG. | Stage 1 dan stage 2 berjalan; pilihan top-up memengaruhi hasil/tarif sesuai E-Klaim. | ☐ |
| 16 | Sebelum dan sesudah grouping INA-CBG valid. | Final INA-CBG hanya muncul setelah CBG valid tersedia. | ☐ |
| 17 | Gunakan kombinasi INA-CBG ungroupable. | Kode `X-*`/FAILED/ERROR memberi peringatan dan Final tidak muncul. | ☐ |
| 18 | Klik Final INA-CBG. | `inacbg_grouper_final` berhasil dan status menjadi `final_inacbg`. | ☐ |
| 19 | Setelah Final INA-CBG dan sebelum Final Klaim. | Tombol Edit Ulang INA-CBG tersedia menggantikan tombol final. | ☐ |
| 20 | Periksa sebelum dan sesudah Final INA-CBG. | Final Klaim hanya tersedia setelah Final INA-CBG. | ☐ |
| 21 | Klik Final Klaim menggunakan coder valid. | `claim_final` berhasil dan status menjadi `final_claim`. | ☐ |
| 22 | Periksa sebelum dan sesudah Final Klaim. | Kirim Klaim hanya tersedia setelah Final Klaim. | ☐ |
| 23 | Periksa sebelum dan sesudah Final Klaim. | Cetak hanya muncul setelah Final Klaim dan menghasilkan PDF valid. | ☐ |
| 24 | Setelah Final Klaim. | Edit Ulang IDRG dan Edit Ulang INA-CBG tidak tersedia; request langsung ke backend juga ditolak. | ☐ |
| 25 | Selesaikan satu alur, lalu cocokkan billing, E-Klaim, dan tabel SIMRS. | Tarif sama; `inacbg_data` menyimpan request/response tiap tahap dan status terakhir; `inacbg_klaim_baru2` memuat pasangan rawat/SEP. | ☐ |

## Pemeriksaan sinkronisasi

Jalankan query baca-saja berikut setelah alur pasien uji selesai:

```sql
SELECT no_sep, status,
       JSON_VALID(req_set_claim_data) AS req_set_valid,
       JSON_VALID(res_set_claim_data) AS res_set_valid,
       JSON_VALID(req_idrg_grouper) AS req_idrg_valid,
       JSON_VALID(res_idrg_grouper) AS res_idrg_valid,
       JSON_VALID(req_inacbg_grouper) AS req_inacbg_valid,
       JSON_VALID(res_inacbg_grouper) AS res_inacbg_valid,
       JSON_VALID(req_claim_final) AS req_final_valid,
       JSON_VALID(res_claim_final) AS res_final_valid
FROM inacbg_data
WHERE no_sep = '<NO_SEP_UJI>';

SELECT no_rawat, no_sep
FROM inacbg_klaim_baru2
WHERE no_rawat = '<NO_RAWAT_UJI>';

SELECT metode, sukses,
       JSON_VALID(request_json) AS request_valid,
       JSON_VALID(response_json) AS response_valid,
       created_at
FROM eklaim_pertukaran_log
WHERE no_sep = '<NO_SEP_UJI>'
ORDER BY id;
```

Semua kolom JSON yang tahapnya sudah dijalankan harus bernilai `1`. Tahap yang
belum dijalankan boleh `NULL`. Tabel `eklaim_pertukaran_log` berada pada
database aplikasi lokal `DB_*`; dua tabel lainnya berada pada `SIMRS_DB_*`.

## Bukti kelulusan

UAT dinyatakan selesai hanya jika seluruh 25 baris dicentang, response gagal
disimpan sebagai bukti, tidak ada data production yang tersentuh, dan hasil
tarif SIMRS sama dengan `tarif_rs` hasil `get_claim_data`.
