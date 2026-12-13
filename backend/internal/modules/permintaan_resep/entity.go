package permintaan_resep

type FilterPermintaan struct {
	TglMulai       string `json:"tgl_mulai"`
	TglSelesai     string `json:"tgl_selesai"`
	KdDokter       string `json:"kd_dokter"`
	KdPoli         string `json:"kd_poli"`
	Status         string `json:"status"`
	JenisPelayanan string `json:"jenis_pelayanan"`
	Keyword        string `json:"keyword"`
}

type ItemPermintaanResep struct {
	NoResep        string `json:"no_resep"`
	TglPermintaan  string `json:"tgl_permintaan"`
	TglPeresepan   string `json:"tgl_peresepan"`
	JamPeresepan   string `json:"jam_peresepan"`
	NoRawat        string `json:"no_rawat"`
	NoRKM          string `json:"no_rkm_medis"`
	NamaPasien     string `json:"nm_pasien"`
	Umur           string `json:"umur"`
	KdDokter       string `json:"kd_dokter"`
	DokterPeresep  string `json:"dokter_peresep"`
	UnitAsal       string `json:"unit_asal"`
	KdPoli         string `json:"kd_poli"`
	JenisPelayanan string `json:"jenis_pelayanan"`
	CaraBayar      string `json:"cara_bayar"`
	NoSEP          string `json:"no_sep"`
	TglPerawatan   string `json:"tgl_perawatan"`
	Jam            string `json:"jam"`
	TglPenyerahan  string `json:"tgl_penyerahan"`
	JamPenyerahan  string `json:"jam_penyerahan"`
	Status         string `json:"status"`
	TotalObat      int    `json:"total_obat"`
	TotalRacik     int    `json:"total_racik"`
}

type ObatItem struct {
	KodeBarang     string  `json:"kode_brng"`
	NamaBarang     string  `json:"nama_brng"`
	Satuan         string  `json:"satuan"`
	Jumlah         float64 `json:"jml"`
	AturanPakai    string  `json:"aturan_pakai"`
	Harga          float64 `json:"harga"`
	HBeli          float64 `json:"h_beli"`
	Stok           float64 `json:"stok"`
	Kapasitas      float64 `json:"kapasitas"`
	Racikan        bool    `json:"racikan"`
	AsalResep      bool    `json:"asal_resep,omitempty"`
	KategoriFornas string  `json:"kategori_fornas"`
}

type RacikanBahan struct {
	KodeBarang     string  `json:"kode_brng"`
	NamaBarang     string  `json:"nama_brng"`
	Satuan         string  `json:"satuan"`
	Jumlah         float64 `json:"jml"`
	Kandungan      string  `json:"kandungan"`
	P1             float64 `json:"p1"`
	P2             float64 `json:"p2"`
	Harga          float64 `json:"harga"`
	HBeli          float64 `json:"h_beli"`
	Stok           float64 `json:"stok"`
	Kapasitas      float64 `json:"kapasitas"`
	KategoriFornas string  `json:"kategori_fornas"`
}

type RacikanItem struct {
	NoRacik     string         `json:"no_racik"`
	NamaRacik   string         `json:"nama_racik"`
	KdRacik     string         `json:"kd_racik"`
	NmMetode    string         `json:"nm_metode"`
	JumlahDr    float64        `json:"jml_dr"`
	AturanPakai string         `json:"aturan_pakai"`
	Keterangan  string         `json:"keterangan"`
	Detail      []RacikanBahan `json:"detail"`
}

type DetailPermintaanResep struct {
	KodeDepo      string              `json:"kode_depo"`
	NamaDepo      string              `json:"nama_depo"`
	Header        ItemPermintaanResep `json:"header"`
	Obat          []ObatItem          `json:"obat"`
	Racikan       []RacikanItem       `json:"racikan"`
	RealisasiObat []ObatItem          `json:"realisasi_obat"`
}

type RequestValidasi struct {
	NoResep   string        `json:"no_resep" binding:"required"`
	NoRawat   string        `json:"no_rawat" binding:"required"`
	KdBangsal string        `json:"kd_bangsal"`
	Petugas   string        `json:"petugas"`
	Obat      []ObatItem    `json:"obat"`
	Racikan   []RacikanItem `json:"racikan"`
}
