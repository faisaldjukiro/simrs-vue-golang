import { ref, computed, onMounted } from 'vue'
import {
  fetchDaftarPermintaanResep,
  fetchDetailPermintaanResep,
  cariObatFarmasi,
  simpanValidasiResep,
  type ItemPermintaanResepDto,
  type ObatItemDto,
  type RacikanItemDto,
} from './api'
import { useNotifikasi } from '../../lib/shared/useNotifikasi'

export interface ObatTelaahItem extends ObatItemDto {
  asal_resep?: boolean
  jml_awal?: number
}

export interface ItemObatKeranjang {
  id: string
  kode_obat: string
  nama_obat: string
  satuan: string
  harga: number
  jumlah: number
  diskon_persen: number
  subtotal: number
  aturan_pakai?: string
}

export function useFarmasi(props?: { token?: string; user?: any }) {
  const notifikasi = useNotifikasi()
  const tabAktif = ref<'permintaan_resep' | 'resep_depan' | 'input_penjualan' | 'data_penjualan' | 'penyerahan_darah'>('permintaan_resep')
  const hariIni = new Date().toLocaleDateString('en-CA')

  // Opsi Dokter & Poliklinik ala Rawat Jalan
  const opsiDokter = [
    { value: '', label: 'Semua Dokter Spesialis' },
    { value: 'dr. H. Ahmad Fauzi, Sp.PD', label: 'dr. H. Ahmad Fauzi, Sp.PD' },
    { value: 'dr. Nurul Hidayah, Sp.OG', label: 'dr. Nurul Hidayah, Sp.OG' },
    { value: 'dr. Ratna Dewi, Sp.A', label: 'dr. Ratna Dewi, Sp.A' },
    { value: 'dr. Eko Prasetyo', label: 'dr. Eko Prasetyo (IGD)' },
  ]

  const opsiPoliklinik = [
    { value: '', label: 'Semua Poliklinik' },
    { value: 'Poli Penyakit Dalam', label: 'Poli Penyakit Dalam' },
    { value: 'Poli Kandungan (Obgyn)', label: 'Poli Kandungan (Obgyn)' },
    { value: 'Poli Anak', label: 'Poli Anak' },
    { value: 'IGD (Gawat Darurat)', label: 'IGD (Gawat Darurat)' },
  ]

  // ==========================================
  // TAB 1: DAFTAR PERMINTAAN RESEP
  // ==========================================
  const filterPermintaan = ref({
    tgl_mulai: hariIni,
    tgl_selesai: hariIni,
    dokter: '',
    poly: '',
    status: '',
    jenis_pelayanan: '',
    keyword: '',
  })

  const loadingPermintaan = ref(false)
  const loadingDetail = ref(false)
  const savingValidasi = ref(false)
  const modalDetailPermintaan = ref(false)
  const permintaanTerpilih = ref<ItemPermintaanResepDto | null>(null)

  // State Form Telaah / Edit Obat Apotek
  const obatTelaah = ref<ObatTelaahItem[]>([])
  const racikanTelaah = ref<RacikanItemDto[]>([])
  const realisasiObatTelaah = ref<ObatItemDto[]>([])
  const depoStok = ref('')
  const kodeDepoStok = ref('')
  const detailError = ref('')

  // State Live Search Obat Pengganti
  const keywordCariObat = ref('')
  const hasilCariObat = ref<ObatItemDto[]>([])
  const mencariObat = ref(false)
  const sudahCariObat = ref(false)

  const daftarPermintaanResep = ref<ItemPermintaanResepDto[]>([])

  async function muatPermintaanResep() {
    loadingPermintaan.value = true
    try {
      const data = await fetchDaftarPermintaanResep({
        tgl_mulai: filterPermintaan.value.tgl_mulai,
        tgl_selesai: filterPermintaan.value.tgl_selesai,
        status: filterPermintaan.value.status,
        jenis_pelayanan: filterPermintaan.value.jenis_pelayanan,
        keyword: filterPermintaan.value.keyword,
      }, props?.token)
      if (Array.isArray(data)) {
        daftarPermintaanResep.value = data
      }
    } catch (e: any) {
      console.warn('Gagal memuat dari API farmasi:', e?.message)
      notifikasi.peringatan('Tidak dapat memuat antrean resep dari server: ' + (e?.message || 'Koneksi terputus'))
    } finally {
      loadingPermintaan.value = false
    }
  }

  const filteredPermintaanResep = computed(() => {
    return daftarPermintaanResep.value.filter(item => {
      if (filterPermintaan.value.dokter && item.dokter_peresep !== filterPermintaan.value.dokter) return false
      if (filterPermintaan.value.poly && item.unit_asal !== filterPermintaan.value.poly) return false
      if (filterPermintaan.value.status && item.status !== filterPermintaan.value.status) return false
      if (filterPermintaan.value.jenis_pelayanan && item.jenis_pelayanan !== filterPermintaan.value.jenis_pelayanan) return false
      if (filterPermintaan.value.keyword) {
        const kw = filterPermintaan.value.keyword.toLowerCase()
        const match = item.no_resep.toLowerCase().includes(kw) ||
          item.nm_pasien.toLowerCase().includes(kw) ||
          item.no_rkm_medis.toLowerCase().includes(kw) ||
          item.dokter_peresep.toLowerCase().includes(kw) ||
          item.unit_asal.toLowerCase().includes(kw) ||
          (item.cara_bayar && item.cara_bayar.toLowerCase().includes(kw)) ||
          (item.no_sep && item.no_sep.toLowerCase().includes(kw))
        if (!match) return false
      }
      return true
    })
  })

  async function bukaDetailPermintaan(item: ItemPermintaanResepDto) {
    depoStok.value = ''
    kodeDepoStok.value = ''
    detailError.value = ''
    permintaanTerpilih.value = { ...item }
    modalDetailPermintaan.value = true
    loadingDetail.value = true
    resetCariObatPengganti()
    realisasiObatTelaah.value = []

    try {
      const res = await fetchDetailPermintaanResep(item.no_resep, props?.token)
      if (res && res.header) {
        kodeDepoStok.value = res.kode_depo || ''
        depoStok.value = res.nama_depo || res.kode_depo || 'Informasi depo belum tersedia dari server'
        permintaanTerpilih.value = res.header
        const daftarObat = Array.isArray(res.obat) ? JSON.parse(JSON.stringify(res.obat)) : []
        obatTelaah.value = daftarObat.map((o: ObatItemDto) => ({
          ...o,
          asal_resep: o.asal_resep ?? true,
          jml_awal: Number(o.jml || 0),
        }))
        racikanTelaah.value = res.racikan ? JSON.parse(JSON.stringify(res.racikan)) : []
        realisasiObatTelaah.value = Array.isArray(res.realisasi_obat) ? JSON.parse(JSON.stringify(res.realisasi_obat)) : []
      }
    } catch (err: any) {
      const msg = err?.message || 'Gagal memuat rincian resep dari server.'
      console.warn('Gagal fetch detail obat dari API:', msg)
      detailError.value = msg
      obatTelaah.value = []
      racikanTelaah.value = []
      realisasiObatTelaah.value = []
    } finally {
      loadingDetail.value = false
    }
  }

  // Aksi Telaah Obat
  let cariObatSeq = 0

  async function cariObatPengganti(silentShortKeyword = false) {
    const keyword = keywordCariObat.value.trim()
    const seq = ++cariObatSeq
    if (keyword.length < 2) {
      hasilCariObat.value = []
      sudahCariObat.value = false
      mencariObat.value = false
      if (keyword.length > 0 && !silentShortKeyword) {
        notifikasi.peringatan('Ketik minimal 2 karakter nama obat atau kode barang.')
      }
      return
    }
    mencariObat.value = true
    sudahCariObat.value = false
    try {
      const posisi = permintaanTerpilih.value?.jenis_pelayanan === 'Rawat Inap' ? 'ranap' : 'ralan'
      const kdPoli = permintaanTerpilih.value?.kd_poli || ''
      const list = await cariObatFarmasi(
        keyword,
        {
          kdBangsal: kodeDepoStok.value,
          posisi,
          kdPoli,
        },
        props?.token,
      )
      if (seq !== cariObatSeq) return
      hasilCariObat.value = Array.isArray(list) ? list : []
      sudahCariObat.value = true
    } catch (err: any) {
      if (seq !== cariObatSeq) return
      console.error('Gagal cari obat:', err)
      hasilCariObat.value = []
      sudahCariObat.value = true
      notifikasi.gagal(err?.message || 'Gagal mencari obat pengganti.')
    } finally {
      if (seq === cariObatSeq) {
        mencariObat.value = false
      }
    }
  }

  function resetCariObatPengganti() {
    cariObatSeq++
    keywordCariObat.value = ''
    hasilCariObat.value = []
    sudahCariObat.value = false
    mencariObat.value = false
  }

  function pilihObatPengganti(obat: ObatItemDto): string | null {
    const existing = obatTelaah.value.find(item => item.kode_brng === obat.kode_brng)
    if (existing) {
      if (Number(existing.jml) <= 0) {
        existing.jml = existing.jml_awal && existing.jml_awal > 0 ? existing.jml_awal : 1
        resetCariObatPengganti()
        notifikasi.sukses(`Obat ${obat.nama_brng} diaktifkan kembali pada daftar pelayanan.`)
        return existing.kode_brng
      }
      notifikasi.peringatan(`Obat ${obat.nama_brng} sudah ada di daftar telaah. Silakan ubah Qty langsung pada tabel.`)
      return null
    }

    obatTelaah.value.push({
      ...obat,
      jml: 1,
      jml_awal: 1,
      aturan_pakai: '3 x 1 sesudah makan',
      racikan: false,
      asal_resep: false,
      kategori_fornas: obat.kategori_fornas || '',
    })
    resetCariObatPengganti()
    notifikasi.sukses(`Obat ${obat.nama_brng} berhasil ditambahkan ke daftar pelayanan.`)
    return obat.kode_brng
  }

  function toggleTidakDilayani(index: number) {
    const target = obatTelaah.value[index]
    if (!target) return
    if (Number(target.jml) > 0) {
      target.jml = 0
    } else {
      target.jml = target.jml_awal && target.jml_awal > 0 ? target.jml_awal : 1
    }
  }

  function hapusObatTelaah(index: number) {
    const target = obatTelaah.value[index]
    if (!target || target.asal_resep !== false) return
    obatTelaah.value.splice(index, 1)
    notifikasi.info(`Obat tambahan ${target.nama_brng} dihapus dari daftar telaah.`)
  }

  async function prosesValidasiResep() {
    if (!permintaanTerpilih.value) return

    const adaQtyNegatif = obatTelaah.value.some(item => !Number.isFinite(Number(item.jml)) || Number(item.jml) < 0)
      || racikanTelaah.value.some(rc => (rc.detail || []).some(det => !Number.isFinite(Number(det.jml)) || Number(det.jml) < 0))
    if (adaQtyNegatif) {
      notifikasi.peringatan('Jumlah obat tidak boleh negatif.')
      return
    }

    const adaObatAktif = obatTelaah.value.some(item => Number(item.jml) > 0)
    const adaRacikanAktif = racikanTelaah.value.some(
      rc => Number(rc.jml_dr) > 0 && (rc.detail || []).some(det => Number(det.jml) > 0),
    )
    if (!adaObatAktif && !adaRacikanAktif) {
      notifikasi.peringatan('Minimal harus ada 1 obat atau racikan dengan jumlah lebih dari 0 untuk validasi resep!')
      return
    }

    savingValidasi.value = true
    try {
      const res = await simpanValidasiResep({
        no_resep: permintaanTerpilih.value.no_resep,
        no_rawat: permintaanTerpilih.value.no_rawat,
        kd_bangsal: kodeDepoStok.value || undefined,
        obat: obatTelaah.value,
        racikan: racikanTelaah.value,
      }, props?.token)

      notifikasi.sukses(res?.pesan || 'Resep berhasil divalidasi dan obat telah dicatat!')
      modalDetailPermintaan.value = false
      // Refresh daftar permintaan
      await muatPermintaanResep()
    } catch (err: any) {
      const msg = err?.message || 'Gagal memvalidasi resep.'
      notifikasi.gagal(msg)
    } finally {
      savingValidasi.value = false
    }
  }

  onMounted(() => {
    muatPermintaanResep()
  })

  // ==========================================
  // TAB 2: RESEP OBAT DEPAN
  // ==========================================
  const filterResepDepan = ref({
    tgl_mulai: hariIni,
    tgl_selesai: hariIni,
    dokter: '',
    petugas: '',
    status_penyerahan: '',
    keyword: '',
  })
  const modalEtiket = ref(false)
  const resepDepanTerpilih = ref<any>(null)

  const daftarResepDepan = ref([
    {
      id: 'RD001',
      no_resep: 'RSP-20261029-004',
      tgl_perawatan: `${hariIni} 09:25:00`,
      no_rawat: '2026/10/28/000089',
      no_rkm_medis: '456789',
      nm_pasien: 'ANANDA BAGAS PRATAMA',
      umur: '7 Th',
      dokter: 'dr. Ratna Dewi, Sp.A',
      status_penyerahan: 'Sudah Diserahkan',
      waktu_penyerahan: `${hariIni} 09:45:00`,
      penerima: 'Ibu Pasien (Ny. Rina)',
      petugas_farmasi: 'Apt. Farida, S.Farm',
      total_biaya: 45000,
      etiket: [
        { obat: 'Pulveres Batuk Anak', aturan: '3 x 1 bungkus sesudah makan', keterangan: 'Habiskan' }
      ]
    },
  ])

  const filteredResepDepan = computed(() => {
    return daftarResepDepan.value.filter(item => {
      if (filterResepDepan.value.dokter && item.dokter !== filterResepDepan.value.dokter) return false
      if (filterResepDepan.value.status_penyerahan && item.status_penyerahan !== filterResepDepan.value.status_penyerahan) return false
      if (filterResepDepan.value.keyword) {
        const kw = filterResepDepan.value.keyword.toLowerCase()
        const match = item.no_resep.toLowerCase().includes(kw) ||
          item.nm_pasien.toLowerCase().includes(kw) ||
          item.no_rkm_medis.toLowerCase().includes(kw) ||
          item.dokter.toLowerCase().includes(kw)
        if (!match) return false
      }
      return true
    })
  })

  function bukaModalEtiket(item: any) {
    resepDepanTerpilih.value = item
    modalEtiket.value = true
  }

  function konfirmasiPenyerahan(item: any) {
    item.status_penyerahan = 'Sudah Diserahkan'
    item.waktu_penyerahan = new Date().toLocaleTimeString('id-ID')
    item.penerima = 'Pasien / Keluarga'
    modalEtiket.value = false
  }

  // ==========================================
  // TAB 3: INPUT PENJUALAN OBAT
  // ==========================================
  const formPenjualan = ref({
    nota_penjualan: `JL-${new Date().getTime().toString().slice(-8)}`,
    tgl_jual: hariIni,
    jam_jual: new Date().toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' }),
    kategori_pembeli: 'Umum / Bebas',
    nm_pasien: '',
    no_telp: '',
    petugas: 'Petugas Kasir Apotek',
    catatan: '',
    diskon_tambahan: 0,
    ppn: 0,
    nominal_bayar: 0,
  })

  const formTambahObat = ref({
    kode_obat: '',
    nama_obat: '',
    satuan: 'Tablet',
    harga: 0,
    stok: 100,
    jumlah: 1,
    diskon_persen: 0,
    aturan_pakai: '',
  })

  const masterObatSample = [
    { kode_obat: 'OBT001', nama_obat: 'Paracetamol 500mg Kimia Farma', satuan: 'Tablet', harga: 1500, stok: 350 },
    { kode_obat: 'OBT002', nama_obat: 'Amoxicillin 500mg Bernofarm', satuan: 'Tablet', harga: 2500, stok: 200 },
  ]

  const keranjangPenjualan = ref<ItemObatKeranjang[]>([])

  function pilihMasterObat(kode: string) {
    const selected = masterObatSample.find(o => o.kode_obat === kode)
    if (selected) {
      formTambahObat.value.kode_obat = selected.kode_obat
      formTambahObat.value.nama_obat = selected.nama_obat
      formTambahObat.value.satuan = selected.satuan
      formTambahObat.value.harga = selected.harga
      formTambahObat.value.stok = selected.stok
      formTambahObat.value.jumlah = 1
    }
  }

  function tambahKeKeranjang() {
    if (!formTambahObat.value.kode_obat || formTambahObat.value.jumlah <= 0) return
    const diskon = (formTambahObat.value.harga * formTambahObat.value.jumlah) * (formTambahObat.value.diskon_persen / 100)
    const subtotal = (formTambahObat.value.harga * formTambahObat.value.jumlah) - diskon

    keranjangPenjualan.value.push({
      id: Date.now().toString(),
      kode_obat: formTambahObat.value.kode_obat,
      nama_obat: formTambahObat.value.nama_obat,
      satuan: formTambahObat.value.satuan,
      harga: formTambahObat.value.harga,
      jumlah: formTambahObat.value.jumlah,
      diskon_persen: formTambahObat.value.diskon_persen,
      subtotal,
      aturan_pakai: formTambahObat.value.aturan_pakai,
    })

    formTambahObat.value = {
      kode_obat: '',
      nama_obat: '',
      satuan: 'Tablet',
      harga: 0,
      stok: 0,
      jumlah: 1,
      diskon_persen: 0,
      aturan_pakai: '',
    }
  }

  function hapusItemKeranjang(index: number) {
    keranjangPenjualan.value.splice(index, 1)
  }

  const subtotalBelanja = computed(() => {
    return keranjangPenjualan.value.reduce((acc, item) => acc + item.subtotal, 0)
  })

  const totalTagihanPenjualan = computed(() => {
    const setelahDiskon = Math.max(0, subtotalBelanja.value - formPenjualan.value.diskon_tambahan)
    const ppnNominal = setelahDiskon * (formPenjualan.value.ppn / 100)
    return Math.round(setelahDiskon + ppnNominal)
  })

  const kembalianPenjualan = computed(() => {
    if (!formPenjualan.value.nominal_bayar) return 0
    return Math.max(0, formPenjualan.value.nominal_bayar - totalTagihanPenjualan.value)
  })

  function resetFormPenjualan() {
    formPenjualan.value = {
      nota_penjualan: `JL-${new Date().getTime().toString().slice(-8)}`,
      tgl_jual: hariIni,
      jam_jual: new Date().toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' }),
      kategori_pembeli: 'Umum / Bebas',
      nm_pasien: '',
      no_telp: '',
      petugas: 'Petugas Kasir Apotek',
      catatan: '',
      diskon_tambahan: 0,
      ppn: 0,
      nominal_bayar: 0,
    }
    keranjangPenjualan.value = []
  }

  // ==========================================
  // TAB 4: DATA PENJUALAN OBAT
  // ==========================================
  const filterDataPenjualan = ref({
    tgl_mulai: hariIni,
    tgl_selesai: hariIni,
    petugas: '',
    kategori: '',
    status_bayar: '',
    keyword: '',
  })
  const modalDetailNota = ref(false)
  const notaTerpilih = ref<any>(null)
  const daftarRiwayatPenjualan = ref<any[]>([])

  const filteredDataPenjualan = computed(() => {
    return daftarRiwayatPenjualan.value.filter(item => {
      if (filterDataPenjualan.value.status_bayar && item.status_bayar !== filterDataPenjualan.value.status_bayar) return false
      if (filterDataPenjualan.value.kategori && item.kategori !== filterDataPenjualan.value.kategori) return false
      if (filterDataPenjualan.value.keyword) {
        const kw = filterDataPenjualan.value.keyword.toLowerCase()
        const match = item.no_nota.toLowerCase().includes(kw) ||
          item.nama_pembeli.toLowerCase().includes(kw) ||
          item.petugas.toLowerCase().includes(kw)
        if (!match) return false
      }
      return true
    })
  })

  function bukaDetailNota(item: any) {
    notaTerpilih.value = item
    modalDetailNota.value = true
  }

  // ==========================================
  // TAB 5: DATA PENYERAHAN DARAH (UTD/BDRS)
  // ==========================================
  const filterDarah = ref({
    tgl_mulai: hariIni,
    tgl_selesai: hariIni,
    golongan: '',
    rhesus: '',
    komponen: '',
    status: '',
    keyword: '',
  })

  const daftarPenyerahanDarah = ref<any[]>([])

  const filteredPenyerahanDarah = computed(() => {
    return daftarPenyerahanDarah.value.filter(item => {
      if (filterDarah.value.golongan && item.golongan !== filterDarah.value.golongan) return false
      if (filterDarah.value.rhesus && !item.rhesus.includes(filterDarah.value.rhesus)) return false
      if (filterDarah.value.komponen && !item.komponen.toLowerCase().includes(filterDarah.value.komponen.toLowerCase())) return false
      if (filterDarah.value.status && item.status !== filterDarah.value.status) return false
      if (filterDarah.value.keyword) {
        const kw = filterDarah.value.keyword.toLowerCase()
        const match = item.no_penyerahan.toLowerCase().includes(kw) ||
          item.no_kantong.toLowerCase().includes(kw) ||
          item.nm_pasien.toLowerCase().includes(kw) ||
          item.ruangan.toLowerCase().includes(kw)
        if (!match) return false
      }
      return true
    })
  })

  return {
    tabAktif,
    opsiDokter,
    opsiPoliklinik,
    // Tab 1
    filterPermintaan,
    daftarPermintaanResep,
    filteredPermintaanResep,
    loadingPermintaan,
    loadingDetail,
    savingValidasi,
    modalDetailPermintaan,
    permintaanTerpilih,
    obatTelaah,
    racikanTelaah,
    realisasiObatTelaah,
    depoStok,
    kodeDepoStok,
    detailError,
    keywordCariObat,
    hasilCariObat,
    mencariObat,
    sudahCariObat,
    muatPermintaanResep,
    bukaDetailPermintaan,
    cariObatPengganti,
    resetCariObatPengganti,
    pilihObatPengganti,
    toggleTidakDilayani,
    hapusObatTelaah,
    prosesValidasiResep,
    // Tab 2
    filterResepDepan,
    daftarResepDepan,
    filteredResepDepan,
    modalEtiket,
    resepDepanTerpilih,
    bukaModalEtiket,
    konfirmasiPenyerahan,
    // Tab 3
    formPenjualan,
    formTambahObat,
    masterObatSample,
    keranjangPenjualan,
    pilihMasterObat,
    tambahKeKeranjang,
    hapusItemKeranjang,
    subtotalBelanja,
    totalTagihanPenjualan,
    kembalianPenjualan,
    resetFormPenjualan,
    // Tab 4
    filterDataPenjualan,
    daftarRiwayatPenjualan,
    filteredDataPenjualan,
    modalDetailNota,
    notaTerpilih,
    bukaDetailNota,
    // Tab 5
    filterDarah,
    daftarPenyerahanDarah,
    filteredPenyerahanDarah,
  }
}
