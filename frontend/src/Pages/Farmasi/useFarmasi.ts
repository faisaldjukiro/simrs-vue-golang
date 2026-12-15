import { ref, computed, onBeforeUnmount, onMounted, watch } from 'vue'
import {
  fetchDaftarPermintaanResep,
  fetchDetailPermintaanResep,
  cariObatFarmasi,
  simpanValidasiResep,
  type DetailPermintaanResepDto,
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

interface AudioNotifikasiTersimpan {
  blob: Blob
  nama: string
}

const databaseAudio = 'sirapi-pengaturan-lokal'
const penyimpananAudio = 'audio-notifikasi'
const kunciAudioResep = 'farmasi-resep-baru'

function bukaDatabaseAudio(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const request = indexedDB.open(databaseAudio, 1)
    request.onupgradeneeded = () => {
      if (!request.result.objectStoreNames.contains(penyimpananAudio)) {
        request.result.createObjectStore(penyimpananAudio)
      }
    }
    request.onsuccess = () => resolve(request.result)
    request.onerror = () => reject(request.error || new Error('IndexedDB tidak tersedia'))
  })
}

async function bacaAudioLokal(): Promise<AudioNotifikasiTersimpan | null> {
  const db = await bukaDatabaseAudio()
  return new Promise((resolve, reject) => {
    const request = db.transaction(penyimpananAudio).objectStore(penyimpananAudio).get(kunciAudioResep)
    request.onsuccess = () => {
      db.close()
      resolve(request.result || null)
    }
    request.onerror = () => {
      db.close()
      reject(request.error)
    }
  })
}

async function simpanAudioLokal(data: AudioNotifikasiTersimpan | null): Promise<void> {
  const db = await bukaDatabaseAudio()
  return new Promise((resolve, reject) => {
    const transaksi = db.transaction(penyimpananAudio, 'readwrite')
    const store = transaksi.objectStore(penyimpananAudio)
    if (data) store.put(data, kunciAudioResep)
    else store.delete(kunciAudioResep)
    transaksi.oncomplete = () => {
      db.close()
      resolve()
    }
    transaksi.onerror = () => {
      db.close()
      reject(transaksi.error)
    }
  })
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
  const sinkronisasiOtomatis = ref(false)
  const terakhirSinkron = ref('')
  const gagalSinkronisasi = ref('')
  const suaraNotifikasiAktif = ref(
    typeof window === 'undefined' || localStorage.getItem('farmasi_suara_resep') !== 'mati',
  )
  const namaAudioKustom = ref('')
  const menyimpanAudioKustom = ref(false)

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
  const resepDikenal = new Set<string>()
  const intervalPolling = 5000
  let baselineResepSiap = false
  let timerPolling: number | undefined
  let pollingBerjalan = false
  let urutanMuatDaftar = 0
  let urutanMuatDetail = 0
  let konteksAudio: AudioContext | null = null
  let urlAudioKustom = ''
  let pemutarAudioKustom: HTMLAudioElement | null = null
  let audioSedangBerbunyi = false
  let oscillatorAlarmAktif: OscillatorNode | null = null
  let gainAlarmAktif: GainNode | null = null

  function sinkronkanBarisPermintaan(header: ItemPermintaanResepDto) {
    const index = daftarPermintaanResep.value.findIndex(item => item.no_resep === header.no_resep)
    if (index >= 0) {
      daftarPermintaanResep.value.splice(index, 1, { ...daftarPermintaanResep.value[index], ...header })
    }
  }

  function siapkanAudioNotifikasi(paksa = false) {
    if ((!suaraNotifikasiAktif.value && !paksa) || typeof window === 'undefined') return
    const AudioContextClass = window.AudioContext || (window as any).webkitAudioContext
    if (!AudioContextClass) return
    if (!konteksAudio) konteksAudio = new AudioContextClass()
    if (konteksAudio.state === 'suspended') void konteksAudio.resume()
  }

  function saatInteraksiPertama() {
    siapkanAudioNotifikasi()
  }

  function hentikanAudioNotifikasi() {
    pemutarAudioKustom?.pause()
    if (pemutarAudioKustom) pemutarAudioKustom.currentTime = 0
    if (oscillatorAlarmAktif) {
      oscillatorAlarmAktif.onended = null
      try { oscillatorAlarmAktif.stop() } catch { /* oscillator sudah berhenti */ }
      oscillatorAlarmAktif.disconnect()
    }
    gainAlarmAktif?.disconnect()
    oscillatorAlarmAktif = null
    gainAlarmAktif = null
    audioSedangBerbunyi = false
  }

  function bunyikanAlarmDefault(paksa = false) {
    if (audioSedangBerbunyi) return
    siapkanAudioNotifikasi(paksa)
    if (!konteksAudio || konteksAudio.state !== 'running') return

    const mulai = konteksAudio.currentTime
    const oscillator = konteksAudio.createOscillator()
    const gain = konteksAudio.createGain()
    oscillator.type = 'square'
    oscillator.frequency.setValueAtTime(880, mulai)
    oscillator.frequency.setValueAtTime(660, mulai + 0.28)
    oscillator.frequency.setValueAtTime(880, mulai + 0.56)
    oscillator.frequency.setValueAtTime(660, mulai + 0.84)
    oscillator.frequency.setValueAtTime(880, mulai + 1.12)
    gain.gain.setValueAtTime(0.0001, mulai)
    gain.gain.exponentialRampToValueAtTime(0.26, mulai + 0.03)
    gain.gain.setValueAtTime(0.26, mulai + 1.25)
    gain.gain.exponentialRampToValueAtTime(0.0001, mulai + 1.38)
    oscillator.connect(gain)
    gain.connect(konteksAudio.destination)
    audioSedangBerbunyi = true
    oscillatorAlarmAktif = oscillator
    gainAlarmAktif = gain
    oscillator.onended = () => {
      if (oscillatorAlarmAktif !== oscillator) return
      oscillator.disconnect()
      gain.disconnect()
      oscillatorAlarmAktif = null
      gainAlarmAktif = null
      audioSedangBerbunyi = false
    }
    oscillator.start(mulai)
    oscillator.stop(mulai + 1.4)
  }

  function pasangAudioKustom(blob: Blob, nama: string) {
    hentikanAudioNotifikasi()
    if (urlAudioKustom) URL.revokeObjectURL(urlAudioKustom)
    urlAudioKustom = URL.createObjectURL(blob)
    pemutarAudioKustom = new Audio(urlAudioKustom)
    pemutarAudioKustom.preload = 'auto'
    pemutarAudioKustom.volume = 0.85
    namaAudioKustom.value = nama
  }

  function putarAudioKustom() {
    if (!pemutarAudioKustom) return false
    if (audioSedangBerbunyi) return true
    const pemutar = pemutarAudioKustom
    audioSedangBerbunyi = true
    pemutar.currentTime = 0
    pemutar.onended = () => {
      if (pemutarAudioKustom === pemutar) audioSedangBerbunyi = false
    }
    pemutar.onpause = () => {
      if (pemutarAudioKustom === pemutar && !pemutar.ended) audioSedangBerbunyi = false
    }
    void pemutar.play().catch(() => {
      if (pemutarAudioKustom !== pemutar) return
      pemutar.onended = null
      audioSedangBerbunyi = false
      bunyikanAlarmDefault()
    })
    return true
  }

  function bunyikanResepBaru() {
    if (!suaraNotifikasiAktif.value) return
    if (!putarAudioKustom()) bunyikanAlarmDefault()
  }

  function bacaDurasiAudio(blob: Blob): Promise<number> {
    return new Promise((resolve, reject) => {
      const url = URL.createObjectURL(blob)
      const audio = new Audio(url)
      const selesai = () => URL.revokeObjectURL(url)
      audio.preload = 'metadata'
      audio.onloadedmetadata = () => {
        const durasi = audio.duration
        selesai()
        if (Number.isFinite(durasi)) resolve(durasi)
        else reject(new Error('Durasi audio tidak dapat dibaca'))
      }
      audio.onerror = () => {
        selesai()
        reject(new Error('Format audio tidak didukung browser'))
      }
    })
  }

  async function pilihAudioNotifikasi(event: Event) {
    const input = event.target as HTMLInputElement
    const file = input.files?.[0]
    input.value = ''
    if (!file) return

    const formatDidukung = file.type.startsWith('audio/') || /\.(mp3|wav|m4a|aac)$/i.test(file.name)
    if (!formatDidukung) {
      notifikasi.peringatan('Pilih file audio MP3, WAV, M4A, atau AAC.')
      return
    }
    if (file.size > 2 * 1024 * 1024) {
      notifikasi.peringatan('Ukuran audio maksimal 2 MB.')
      return
    }

    menyimpanAudioKustom.value = true
    try {
      const durasi = await bacaDurasiAudio(file)
      if (durasi > 10) {
        notifikasi.peringatan('Durasi audio maksimal 10 detik.')
        return
      }
      await simpanAudioLokal({ blob: file, nama: file.name })
      pasangAudioKustom(file, file.name)
      if (navigator.storage?.persist) void navigator.storage.persist()
      notifikasi.sukses('Audio notifikasi tersimpan hanya di perangkat ini.')
      putarAudioKustom()
    } catch (err: any) {
      notifikasi.gagal(err?.message || 'Gagal menyimpan audio notifikasi.')
    } finally {
      menyimpanAudioKustom.value = false
    }
  }

  function previewAudioNotifikasi() {
    if (!putarAudioKustom()) bunyikanAlarmDefault(true)
  }

  async function hapusAudioNotifikasi() {
    try {
      await simpanAudioLokal(null)
      hentikanAudioNotifikasi()
      pemutarAudioKustom = null
      if (urlAudioKustom) URL.revokeObjectURL(urlAudioKustom)
      urlAudioKustom = ''
      namaAudioKustom.value = ''
      notifikasi.sukses('Audio dikembalikan ke alarm default.')
      bunyikanAlarmDefault(true)
    } catch (err: any) {
      notifikasi.gagal(err?.message || 'Gagal menghapus audio lokal.')
    }
  }

  async function muatAudioNotifikasi() {
    try {
      const tersimpan = await bacaAudioLokal()
      if (tersimpan?.blob) pasangAudioKustom(tersimpan.blob, tersimpan.nama)
    } catch (err: any) {
      console.warn('Audio notifikasi lokal tidak dapat dimuat:', err?.message)
    }
  }

  function toggleSuaraNotifikasi() {
    suaraNotifikasiAktif.value = !suaraNotifikasiAktif.value
    localStorage.setItem('farmasi_suara_resep', suaraNotifikasiAktif.value ? 'aktif' : 'mati')
    if (suaraNotifikasiAktif.value) {
      siapkanAudioNotifikasi()
      bunyikanResepBaru()
    } else {
      hentikanAudioNotifikasi()
    }
  }

  function catatResepBaru(data: ItemPermintaanResepDto[], deteksiBaru: boolean) {
    const baru = baselineResepSiap && deteksiBaru
      ? data.filter(item => item.status === 'Belum Terlayani' && !resepDikenal.has(item.no_resep))
      : []

    data.forEach(item => resepDikenal.add(item.no_resep))
    baselineResepSiap = true
    if (!baru.length) return

    bunyikanResepBaru()
    notifikasi.info(baru.length === 1
      ? `Resep baru ${baru[0].no_resep} masuk ke antrean farmasi.`
      : `${baru.length} resep baru masuk ke antrean farmasi.`)
  }

  async function muatPermintaanResep(opsi: { silent?: boolean; deteksiBaru?: boolean } = {}) {
    const silent = Boolean(opsi?.silent)
    const urutan = ++urutanMuatDaftar
    if (!silent) loadingPermintaan.value = true
    try {
      const data = await fetchDaftarPermintaanResep({
        tgl_mulai: filterPermintaan.value.tgl_mulai,
        tgl_selesai: filterPermintaan.value.tgl_selesai,
        status: filterPermintaan.value.status,
        jenis_pelayanan: filterPermintaan.value.jenis_pelayanan,
        keyword: filterPermintaan.value.keyword,
      }, props?.token)
      if (urutan === urutanMuatDaftar && Array.isArray(data)) {
        catatResepBaru(data, Boolean(opsi?.deteksiBaru))
        daftarPermintaanResep.value = data
        terakhirSinkron.value = new Date().toLocaleTimeString('id-ID', {
          hour: '2-digit', minute: '2-digit', second: '2-digit',
        })
        gagalSinkronisasi.value = ''
      }
    } catch (e: any) {
      console.warn('Gagal memuat dari API farmasi:', e?.message)
      gagalSinkronisasi.value = e?.message || 'Koneksi terputus'
      if (!silent) {
        notifikasi.peringatan('Tidak dapat memuat antrean resep dari server: ' + gagalSinkronisasi.value)
      }
    } finally {
      if (!silent && urutan === urutanMuatDaftar) loadingPermintaan.value = false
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

  function terapkanDetailPermintaan(res: DetailPermintaanResepDto) {
    kodeDepoStok.value = res.kode_depo || ''
    depoStok.value = res.nama_depo || res.kode_depo || 'Informasi depo belum tersedia dari server'
    permintaanTerpilih.value = res.header
    sinkronkanBarisPermintaan(res.header)
    const daftarObat = Array.isArray(res.obat) ? JSON.parse(JSON.stringify(res.obat)) : []
    obatTelaah.value = daftarObat.map((o: ObatItemDto) => ({
      ...o,
      asal_resep: o.asal_resep ?? true,
      jml_awal: Number(o.jml || 0),
    }))
    racikanTelaah.value = res.racikan ? JSON.parse(JSON.stringify(res.racikan)) : []
    realisasiObatTelaah.value = Array.isArray(res.realisasi_obat) ? JSON.parse(JSON.stringify(res.realisasi_obat)) : []
  }

  async function bukaDetailPermintaan(item: ItemPermintaanResepDto) {
    const urutan = ++urutanMuatDetail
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
      if (urutan !== urutanMuatDetail) return
      if (res && res.header) {
        terapkanDetailPermintaan(res)
      }
    } catch (err: any) {
      if (urutan !== urutanMuatDetail) return
      const msg = err?.message || 'Gagal memuat rincian resep dari server.'
      console.warn('Gagal fetch detail obat dari API:', msg)
      detailError.value = msg
      obatTelaah.value = []
      racikanTelaah.value = []
      realisasiObatTelaah.value = []
    } finally {
      if (urutan === urutanMuatDetail) loadingDetail.value = false
    }
  }

  async function periksaStatusDetailTerbuka() {
    const terpilih = permintaanTerpilih.value
    if (!modalDetailPermintaan.value || !terpilih || terpilih.status !== 'Belum Terlayani' || savingValidasi.value) return

    try {
      const res = await fetchDetailPermintaanResep(terpilih.no_resep, props?.token)
      if (!modalDetailPermintaan.value || permintaanTerpilih.value?.no_resep !== terpilih.no_resep) return
      if (!res?.header || res.header.status === terpilih.status) return

      notifikasi.peringatan('Status resep berubah di server. Detail dimuat ulang dalam mode baca.')
      terapkanDetailPermintaan(res)
    } catch (err: any) {
      console.warn('Gagal memeriksa status detail resep:', err?.message)
    }
  }

  async function tutupDetailPermintaan() {
    urutanMuatDetail++
    modalDetailPermintaan.value = false
    loadingDetail.value = false
    resetCariObatPengganti()
    await muatPermintaanResep({ silent: true, deteksiBaru: true })
  }

  function bolehPolling() {
    return tabAktif.value === 'permintaan_resep'
      && typeof document !== 'undefined'
      && document.visibilityState === 'visible'
  }

  function hentikanPolling() {
    if (timerPolling !== undefined) window.clearTimeout(timerPolling)
    timerPolling = undefined
  }

  function jadwalkanPolling(jeda = intervalPolling) {
    hentikanPolling()
    if (!bolehPolling()) return
    timerPolling = window.setTimeout(async () => {
      if (!pollingBerjalan && !savingValidasi.value && !loadingPermintaan.value) {
        pollingBerjalan = true
        sinkronisasiOtomatis.value = true
        try {
          await muatPermintaanResep({ silent: true, deteksiBaru: true })
          await periksaStatusDetailTerbuka()
        } finally {
          sinkronisasiOtomatis.value = false
          pollingBerjalan = false
        }
      }
      jadwalkanPolling()
    }, jeda)
  }

  function saatVisibilitasBerubah() {
    if (bolehPolling()) jadwalkanPolling(0)
    else hentikanPolling()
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
      await tutupDetailPermintaan()
    } catch (err: any) {
      const msg = err?.message || 'Gagal memvalidasi resep.'
      notifikasi.gagal(msg)
    } finally {
      savingValidasi.value = false
    }
  }

  watch(tabAktif, () => saatVisibilitasBerubah())

  onMounted(async () => {
    document.addEventListener('visibilitychange', saatVisibilitasBerubah)
    document.addEventListener('pointerdown', saatInteraksiPertama, { once: true })
    await muatAudioNotifikasi()
    await muatPermintaanResep()
    jadwalkanPolling()
  })

  onBeforeUnmount(() => {
    hentikanPolling()
    document.removeEventListener('visibilitychange', saatVisibilitasBerubah)
    document.removeEventListener('pointerdown', saatInteraksiPertama)
    hentikanAudioNotifikasi()
    if (urlAudioKustom) URL.revokeObjectURL(urlAudioKustom)
    if (konteksAudio) void konteksAudio.close()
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
    sinkronisasiOtomatis,
    terakhirSinkron,
    gagalSinkronisasi,
    suaraNotifikasiAktif,
    namaAudioKustom,
    menyimpanAudioKustom,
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
    tutupDetailPermintaan,
    toggleSuaraNotifikasi,
    pilihAudioNotifikasi,
    previewAudioNotifikasi,
    hapusAudioNotifikasi,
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
