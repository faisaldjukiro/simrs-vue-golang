// @ts-nocheck -- migrasi TypeScript bertahap; kontrak data modul lama belum sepenuhnya bertipe.
import { computed, onMounted, reactive, ref, watch } from "vue"
import { CheckCircle2, ClipboardList, FileText, Send, Settings, Users } from "@lucide/vue"
import { idrgData, idrgDiagnosa, idrgProsedur, prosesIdrg } from "../../../lib/faisal/api"
import { request } from "../../../lib/shared/http"
import { useNotifikasi } from "../../../lib/shared/useNotifikasi"

export function useIdrg(props) {
  const buatApgarKosong = () => ({
    menit_1: { appearance: null, pulse: null, grimace: null, activity: null, respiration: null },
    menit_5: { appearance: null, pulse: null, grimace: null, activity: null, respiration: null },
  })
  const buatDeliveryKosong = (urutan = 1) => ({
    delivery_sequence: String(urutan), delivery_method: 'vaginal', delivery_dttm: '', letak_janin: 'kepala',
    kondisi: 'livebirth', use_manual: '0', use_forcep: '0', use_vacuum: '0', shk_spesimen_ambil: 'tidak',
    shk_lokasi: 'tumit', shk_alasan: '', shk_spesimen_dttm: '',
  })
  const buatPersalinanKosong = () => ({
    usia_kehamilan: null, gravida: null, partus: null, abortus: null, onset_kontraksi: 'spontan',
    delivery: [buatDeliveryKosong()],
  })
  const notifikasi = useNotifikasi()
  const hariIni = new Date().toLocaleDateString('en-CA')
  const loadingDaftar = ref(false)
  const loadingDetail = ref(false)
  const loadingCodingIdrg = ref('')
  const loadingCodingInacbg = ref('')
  const loadingProses = ref('')
  const loadingImportInacbg = ref(false)
  const loadingNewClaimOtomatis = ref(false)
  const pasienTerpilih = ref(null)
  const menuSidebarAktif = ref('pengajuan')
  const tabAktif = ref('data-pasien')
  const sidebarTertutup = ref(localStorage.getItem('idrg_sidebar_tertutup') === 'true')
  const diagnosa = ref([])
  const prosedur = ref([])
  const diagnosaInacbg = ref([])
  const prosedurInacbg = ref([])
  const hasilProses = ref(null)
  const hasilGroupingIdrg = ref(null)
  const pilihanTopupIdrg = ref([])
  const errorTopupIdrg = ref([])
  const hasilGroupingInacbg = ref(null)
  const modalApgar = ref(false)
  const draftApgar = ref(buatApgarKosong())
  const apgarAktifSebelumModal = ref(false)
  const modalPersalinan = ref(false)
  const draftPersalinan = ref(buatPersalinanKosong())
  const jumlahDeliveryPersalinan = ref(1)
  const persalinanAktifSebelumModal = ref(false)
  const opsiSpecialCmg = ref([])
  const sedangEditGroupingInacbg = ref(false)
  const kategoriSpecialCmg = ['Special Procedure', 'Special Prosthesis', 'Special Investigation', 'Special Drug']
  const pilihanSpecialCmg = reactive(Object.fromEntries(kategoriSpecialCmg.map((tipe) => [tipe, ''])))
  const dataKlaimEclaim = ref(null)
  let dataKlaimFormDipulihkan = false
  const waktuGroupingIdrg = ref('')
  const waktuGroupingInacbg = ref('')
  const daftarPasien = ref([])
  const paginasi = ref({ halaman: 1, batas: 50, total: 0, total_halaman: 0 })
  const filter = reactive({
    tanggal: hariIni,
    jenis_rawat: 'ranap',
    status_bayar: 'sudah_bayar',
    cari: '',
  })
  const formKlaim = reactive({
    jaminan: 'JKN',
    nomor_kartu_t: 'kartu_jkn',
    cob_cd: '0',
    jenis_rawat: '1',
    kelas_rawat: '3',
    tgl_masuk: hariIni,
    jam_masuk: '08:00',
    tgl_pulang: hariIni,
    jam_pulang: '09:00',
    cara_masuk: 'gp',
    discharge_status: '1',
    adl_sub_acute: '0',
    adl_chronic: '0',
    birth_weight: '0',
    sistole: '110',
    diastole: '60',
    pasien_hd: false,
    dializer_single_use: '1',
    kantong_darah: '0',
    alteplase_ind: '0',
    icu_indikator: false,
    icu_los: '0',
    ventilator_use_ind: false,
    ventilator_hour: '0',
    ventilator_start_dttm: '',
    ventilator_stop_dttm: '',
    upgrade_class_ind: false,
    upgrade_class_class: 'vip',
    upgrade_class_los: '0',
    upgrade_class_payor: 'peserta',
    add_payment_pct: '0',
    tarif_poli_eks: '0',
    topup_codes: '',
    nama_dokter: '',
    kode_tarif: 'BP',
    pasien_tb: false,
    nomor_register_sitb: '',
    tarif_dikonfirmasi: true,
    tampilkan_apgar: false,
    apgar: buatApgarKosong(),
    tampilkan_persalinan: false,
    persalinan: buatPersalinanKosong(),
  })
  
  const menuSidebar = [
    { id: 'pengajuan', label: 'Pengajuan Klaim', icon: ClipboardList, badge: true },
    { id: 'final', label: 'Klaim Final', icon: CheckCircle2 },
    { id: 'kirim', label: 'Pengiriman Klaim', icon: Send },
    { id: 'laporan', label: 'Laporan', icon: FileText },
    { id: 'personel', label: 'Personel (DPJP)', icon: Users },
    { id: 'konfigurasi', label: 'Konfigurasi', icon: Settings },
  ]
  
  const opsiJenisRawat = [
    { label: 'Rawat Inap', value: 'ranap' },
    { label: 'Rawat Jalan', value: 'ralan' },
  ]

  const opsiStatusBayar = [
    { label: 'Sudah Bayar', value: 'sudah_bayar' },
    { label: 'Semua Status', value: 'semua' },
    { label: 'Belum Bayar', value: 'belum_bayar' },
  ]

  const komponenApgar = [
    { key: 'appearance', label: 'Appearance' },
    { key: 'pulse', label: 'Pulse' },
    { key: 'grimace', label: 'Grimace' },
    { key: 'activity', label: 'Activity' },
    { key: 'respiration', label: 'Respiration' },
  ]
  const opsiSkorApgar = [0, 1, 2].map((nilai) => ({ label: String(nilai), value: nilai }))
  const opsiOnsetKontraksi = [
    { label: 'Spontan', value: 'spontan' },
    { label: 'Induksi', value: 'induksi' },
  ]
  const opsiDializer = [
    { label: 'Single Use', value: '1' },
    { label: 'Reuse', value: '0' },
  ]

  function apgarMenitLengkap(menit, apgar) {
    return komponenApgar.every(({ key }) => {
      const nilai = apgar?.[menit]?.[key]
      if (nilai === null || nilai === undefined || nilai === '') return false
      return Number.isInteger(Number(nilai)) && Number(nilai) >= 0 && Number(nilai) <= 2
    })
  }

  function apgarLengkap(apgar = draftApgar.value) {
    return ['menit_1', 'menit_5'].every((menit) => apgarMenitLengkap(menit, apgar))
  }

  function totalApgar(menit, apgar = formKlaim.apgar) {
    if (!apgarMenitLengkap(menit, apgar)) return '-'
    return komponenApgar.reduce((total, { key }) => total + Number(apgar[menit][key]), 0)
  }

  function terapkanApgarTersimpan(apgar) {
    if (!apgarLengkap(apgar)) return false
    formKlaim.apgar = Object.fromEntries(['menit_1', 'menit_5'].map((menit) => [
      menit,
      Object.fromEntries(komponenApgar.map(({ key }) => [key, Number(apgar[menit][key])])),
    ]))
    formKlaim.tampilkan_apgar = true
    return true
  }

  function bukaModalApgar() {
    apgarAktifSebelumModal.value = formKlaim.tampilkan_apgar
    draftApgar.value = JSON.parse(JSON.stringify(formKlaim.apgar || buatApgarKosong()))
    modalApgar.value = true
  }

  function ubahStatusApgar(aktif) {
    if (aktif) {
      apgarAktifSebelumModal.value = false
      formKlaim.tampilkan_apgar = true
      draftApgar.value = JSON.parse(JSON.stringify(formKlaim.apgar || buatApgarKosong()))
      modalApgar.value = true
      return
    }
    formKlaim.tampilkan_apgar = false
    formKlaim.apgar = buatApgarKosong()
  }

  function batalApgar() {
    modalApgar.value = false
    if (!apgarAktifSebelumModal.value) formKlaim.tampilkan_apgar = false
  }

  function simpanApgar() {
    if (!apgarLengkap()) {
      notifikasi.peringatan('Lengkapi seluruh skor APGAR menit 1 dan menit 5.', 'APGAR Belum Lengkap')
      return
    }
    formKlaim.apgar = JSON.parse(JSON.stringify(draftApgar.value))
    formKlaim.tampilkan_apgar = true
    modalApgar.value = false
  }

  function persalinanLengkap(persalinan = draftPersalinan.value, jumlahDelivery = jumlahDeliveryPersalinan.value) {
    const angka = (nilai, minimum, maksimum) => nilai !== null && nilai !== '' && Number.isInteger(Number(nilai)) && Number(nilai) >= minimum && Number(nilai) <= maksimum
    return angka(persalinan?.usia_kehamilan, 1, 50)
      && angka(persalinan?.gravida, 0, 20)
      && angka(persalinan?.partus, 0, 20)
      && angka(persalinan?.abortus, 0, 20)
      && Boolean(String(persalinan?.onset_kontraksi || '').trim())
      && angka(jumlahDelivery, 1, 10)
  }

  function normalisasiPersalinan(persalinan, jumlahDelivery = persalinan?.delivery?.length) {
    if (!persalinanLengkap(persalinan, jumlahDelivery)) return null
    const jumlah = Number(jumlahDelivery)
    const deliveryLama = Array.isArray(persalinan.delivery) ? persalinan.delivery : []
    return {
      usia_kehamilan: String(Number(persalinan.usia_kehamilan)),
      gravida: String(Number(persalinan.gravida)),
      partus: String(Number(persalinan.partus)),
      abortus: String(Number(persalinan.abortus)),
      onset_kontraksi: String(persalinan.onset_kontraksi).trim(),
      delivery: Array.from({ length: jumlah }, (_, index) => ({
        ...buatDeliveryKosong(index + 1),
        ...(deliveryLama[index] || {}),
        delivery_sequence: String(index + 1),
      })),
    }
  }

  function terapkanPersalinanTersimpan(persalinan) {
    const hasil = normalisasiPersalinan(persalinan)
    if (!hasil) return false
    formKlaim.persalinan = hasil
    formKlaim.tampilkan_persalinan = true
    return true
  }

  function terapkanFormKlaimTersimpan(data) {
    if (!data || typeof data !== 'object') return false
    let diterapkan = false
    const ada = (key) => Object.prototype.hasOwnProperty.call(data, key) && data[key] !== null
    const isiTeks = (target, key = target) => {
      if (!ada(key)) return
      formKlaim[target] = String(data[key])
      diterapkan = true
    }
    const aktif = (nilai) => nilai === true || ['1', 'true', 'ya'].includes(String(nilai ?? '').toLowerCase())
    const isiTanggalWaktu = (key, targetTanggal, targetWaktu) => {
      if (!ada(key)) return
      const cocok = String(data[key]).trim().match(/^(\d{4}-\d{2}-\d{2})(?:[ T](\d{2}:\d{2}))?/)
      if (!cocok) return
      formKlaim[targetTanggal] = cocok[1]
      if (cocok[2]) formKlaim[targetWaktu] = cocok[2]
      diterapkan = true
    }
    const tanggalWaktu = (nilai) => {
      if (!nilai) return ''
      const tanggal = new Date(String(nilai).replace(' ', 'T'))
      return Number.isNaN(tanggal.getTime()) ? '' : tanggal
    }

    isiTeks('jaminan', 'payor_cd')
    const fieldTeks = ['nomor_kartu_t', 'cob_cd', 'jenis_rawat', 'kelas_rawat', 'cara_masuk', 'discharge_status', 'adl_sub_acute',
      'adl_chronic', 'birth_weight', 'sistole', 'diastole', 'kantong_darah', 'alteplase_ind', 'icu_los',
      'ventilator_hour', 'upgrade_class_class', 'upgrade_class_los', 'upgrade_class_payor', 'add_payment_pct',
      'tarif_poli_eks', 'nama_dokter', 'kode_tarif']
    fieldTeks.forEach((key) => isiTeks(key))
    isiTanggalWaktu('tgl_masuk', 'tgl_masuk', 'jam_masuk')
    isiTanggalWaktu('tgl_pulang', 'tgl_pulang', 'jam_pulang')

    if (ada('icu_indikator')) {
      formKlaim.icu_indikator = aktif(data.icu_indikator)
      diterapkan = true
    }
    if (ada('upgrade_class_ind')) {
      formKlaim.upgrade_class_ind = aktif(data.upgrade_class_ind)
      diterapkan = true
    }
    const ventilator = data.ventilator && typeof data.ventilator === 'object' ? data.ventilator : {}
    if (Object.prototype.hasOwnProperty.call(ventilator, 'use_ind') || ada('ventilator_use_ind')) {
      formKlaim.ventilator_use_ind = aktif(ventilator.use_ind ?? data.ventilator_use_ind)
      formKlaim.ventilator_start_dttm = tanggalWaktu(ventilator.start_dttm ?? data.ventilator_start_dttm)
      formKlaim.ventilator_stop_dttm = tanggalWaktu(ventilator.stop_dttm ?? data.ventilator_stop_dttm)
      diterapkan = true
    }
    if (ada('nomor_register_sitb') && String(data.nomor_register_sitb).trim()) {
      formKlaim.pasien_tb = true
      formKlaim.nomor_register_sitb = String(data.nomor_register_sitb).trim()
      diterapkan = true
    }
    return diterapkan
  }

  function terapkanStatusHDTersimpan(data, dariRequestLokal = false) {
    if (!data || typeof data !== 'object') return false
    const adaDializer = Object.prototype.hasOwnProperty.call(data, 'dializer_single_use')
    const pasienHD = data.pasien_hd === true || String(data.pasien_hd || '') === '1'
      || (!dariRequestLokal && adaDializer && String(data.dializer_single_use) === '1')
    if (!pasienHD) {
      if (!dariRequestLokal) return false
      formKlaim.pasien_hd = false
      formKlaim.dializer_single_use = '1'
      return true
    }
    formKlaim.pasien_hd = true
    formKlaim.dializer_single_use = String(data.dializer_single_use) === '0' ? '0' : '1'
    if (Object.prototype.hasOwnProperty.call(data, 'kantong_darah')) {
      formKlaim.kantong_darah = String(data.kantong_darah)
    }
    return true
  }

  function ubahStatusPasienHD(aktif) {
    formKlaim.pasien_hd = aktif
    if (aktif) return
    formKlaim.dializer_single_use = '1'
    formKlaim.kantong_darah = '0'
  }

  function bukaModalPersalinan() {
    persalinanAktifSebelumModal.value = formKlaim.tampilkan_persalinan
    draftPersalinan.value = JSON.parse(JSON.stringify(formKlaim.persalinan || buatPersalinanKosong()))
    jumlahDeliveryPersalinan.value = draftPersalinan.value.delivery?.length || 1
    modalPersalinan.value = true
  }

  function ubahStatusPersalinan(aktif) {
    if (aktif) {
      persalinanAktifSebelumModal.value = false
      formKlaim.tampilkan_persalinan = true
      draftPersalinan.value = JSON.parse(JSON.stringify(formKlaim.persalinan || buatPersalinanKosong()))
      jumlahDeliveryPersalinan.value = draftPersalinan.value.delivery?.length || 1
      modalPersalinan.value = true
      return
    }
    formKlaim.tampilkan_persalinan = false
    formKlaim.persalinan = buatPersalinanKosong()
  }

  function batalPersalinan() {
    modalPersalinan.value = false
    if (!persalinanAktifSebelumModal.value) formKlaim.tampilkan_persalinan = false
  }

  function simpanPersalinan() {
    const hasil = normalisasiPersalinan(draftPersalinan.value, jumlahDeliveryPersalinan.value)
    if (!hasil) {
      notifikasi.peringatan('Lengkapi seluruh parameter persalinan dengan nilai yang valid.', 'Data Persalinan Belum Lengkap')
      return
    }
    formKlaim.persalinan = hasil
    formKlaim.tampilkan_persalinan = true
    modalPersalinan.value = false
  }
  
  const opsiJenisRawatKlaim = [
    { label: 'Rawat Inap', value: '1' },
    { label: 'Rawat Jalan', value: '2' },
  ]
  
  const opsiKelasRawat = [
    { label: 'Kelas 3', value: '3' },
    { label: 'Kelas 2', value: '2' },
    { label: 'Kelas 1', value: '1' },
  ]
  
  const opsiKelasPelayanan = [
    { label: 'Kelas 3', value: 'kelas_3' },
    { label: 'Kelas 2', value: 'kelas_2' },
    { label: 'Kelas 1', value: 'kelas_1' },
    { label: 'Diatas Kelas 1 / VIP', value: 'vip' },
  ]
  
  const opsiCaraMasuk = [
    { label: 'Rujukan FKTP', value: 'gp' },
    { label: 'Rujukan RS', value: 'hosp-trans' },
    { label: 'Datang Sendiri', value: 'mp' },
    { label: 'Dari Rawat Jalan', value: 'outp' },
    { label: 'Dari Rawat Inap', value: 'inp' },
    { label: 'Dari IGD', value: 'emd' },
  ]
  
  const opsiCaraPulang = [
    { label: 'Atas Persetujuan Dokter', value: '1' },
    { label: 'Dirujuk', value: '2' },
    { label: 'Pulang Paksa / APS', value: '3' },
    { label: 'Meninggal', value: '4' },
    { label: 'Lain-lain', value: '5' },
  ]
  
  const opsiCob = [
    { label: '-', value: '0' },
    { label: 'COB', value: '1' },
  ]
  
  const opsiKodeTarif = [
    { label: 'Tarif RS Kelas B Pemerintah', value: 'BP' },
    { label: 'Tarif RS Kelas A Pemerintah', value: 'AP' },
    { label: 'Tarif RS Kelas C Pemerintah', value: 'CP' },
    { label: 'Tarif RS Kelas D Pemerintah', value: 'DP' },
  ]
  
  const definisiTarifRS = [
    ['prosedur_non_bedah', 'Prosedur Non Bedah'],
    ['prosedur_bedah', 'Prosedur Bedah'],
    ['konsultasi', 'Konsultasi'],
    ['tenaga_ahli', 'Tenaga Ahli'],
    ['keperawatan', 'Keperawatan'],
    ['penunjang', 'Penunjang'],
    ['radiologi', 'Radiologi'],
    ['laboratorium', 'Laboratorium'],
    ['pelayanan_darah', 'Pelayanan Darah'],
    ['rehabilitasi', 'Rehabilitasi'],
    ['kamar', 'Kamar / Akomodasi'],
    ['rawat_intensif', 'Rawat Intensif'],
    ['obat', 'Obat'],
    ['obat_kronis', 'Obat Kronis'],
    ['obat_kemoterapi', 'Obat Kemoterapi'],
    ['alkes', 'Alkes'],
    ['bmhp', 'BMHP'],
    ['sewa_alat', 'Sewa Alat'],
  ]
  const formTarifRS = reactive(tarifKosong())
  
  const tanggalFilter = computed({
    get: () => parseTanggal(filter.tanggal),
    set: (tanggal) => {
      filter.tanggal = formatTanggal(tanggal)
    },
  })
  
  const daftarTarifRS = computed(() => {
    return definisiTarifRS.map(([key, label]) => ({ key, label, nilai: formTarifRS[key] ?? 0 }))
  })
  
  const responseIdrgTerakhir = computed(() => {
    return hasilGroupingIdrg.value
      || hasilProses.value?.hasil?.raw?.response_idrg
      || hasilProses.value?.hasil?.data?.response_idrg
      || hasilProses.value?.hasil?.response?.response_idrg
      || null
  })
  
  const responseInacbgTerakhir = computed(() => {
    return hasilGroupingInacbg.value
      || hasilProses.value?.hasil?.raw?.response_inacbg
      || hasilProses.value?.hasil?.data?.response_inacbg
      || hasilProses.value?.hasil?.response?.response_inacbg
      || dataKlaimEclaim.value?.grouper?.response_inacbg
      || null
  })
  
  const opsiTopupIdrg = computed(() => {
    const daftar = responseIdrgTerakhir.value?.topup_options
    return Array.isArray(daftar) ? daftar : []
  })

  const topupIdrgTerpasang = computed(() => {
    const daftar = responseIdrgTerakhir.value?.topup
    return Array.isArray(daftar) ? daftar : []
  })

  const bisaProsesTopupIdrg = computed(() => pilihanTopupIdrg.value.length > 0 && !idrgSudahFinal.value)

  const idrgBisaFinal = computed(() => idrgGroupingValid.value && errorTopupIdrg.value.length === 0)

  function errorTopupUntuk(kode) {
    return errorTopupIdrg.value.find((item) => String(item?.code) === String(kode))?.error || ''
  }
  
  const statusIdrgEclaim = computed(() => {
    return String(responseIdrgTerakhir.value?.status_cd || responseIdrgTerakhir.value?.status || '').toLowerCase()
  })
  
  const statusKlaimSaatIni = computed(() => normalisasiStatusKlaim(pasienTerpilih.value?.status_klaim))
  
  const setKlaimSudahDilakukan = computed(() => {
    return !['belum', 'new_claim'].includes(statusKlaimSaatIni.value)
  })
  
  const statusSesudahFinalIdrg = new Set([
    'final_idrg',
    'import_idrg',
    'grouping_inacbg',
    'final_inacbg',
    'final_claim',
    'send_claim_individual',
  ])
  
  const statusInacbgEclaim = computed(() => {
    return String(responseInacbgTerakhir.value?.status_cd || responseInacbgTerakhir.value?.status || '').toLowerCase()
  })
  
  const klaimStatusEclaim = computed(() => {
    return String(
      dataKlaimEclaim.value?.klaim_status_cd
      || hasilProses.value?.hasil?.response?.data?.klaim_status_cd
      || hasilProses.value?.hasil?.data?.data?.klaim_status_cd
      || '',
    ).toLowerCase()
  })
  
  const statusKemenkesEclaim = computed(() => {
    return String(
      dataKlaimEclaim.value?.kemenkes_dc_status_cd
      || dataKlaimEclaim.value?.kemkes_dc_status_cd
      || '',
    ).toLowerCase()
  })
  
  const statusBpjsEclaim = computed(() => {
    return String(dataKlaimEclaim.value?.bpjs_dc_status_cd || '').toLowerCase()
  })
  
  const idrgSudahFinal = computed(() => {
    return statusIdrgEclaim.value === 'final'
      || statusInacbgEclaim.value === 'final'
      || statusSesudahFinalIdrg.has(statusKlaimSaatIni.value)
  })
  
  const bolehBukaIdrg = computed(() => setKlaimSudahDilakukan.value)
  const bolehBukaInacbg = computed(() => idrgSudahFinal.value)
  
  const idrgBisaEditUlang = computed(() => {
    return idrgSudahFinal.value && !klaimSudahFinal.value
  })
  
  const inacbgSudahFinal = computed(() => {
    return statusInacbgEclaim.value === 'final' || klaimStatusEclaim.value === 'final'
  })
  
  const klaimSudahTerkirim = computed(() => {
    return statusKlaimSaatIni.value === 'send_claim_individual'
      || ['sent', 'terkirim'].includes(statusKemenkesEclaim.value)
      || ['sent', 'terkirim'].includes(statusBpjsEclaim.value)
  })
  
  const klaimSudahFinal = computed(() => {
    return klaimSudahTerkirim.value
      || statusKlaimSaatIni.value === 'final_claim'
      || klaimStatusEclaim.value === 'final'
  })
  
  const inacbgBisaEditUlang = computed(() => {
    return inacbgSudahFinal.value && !klaimSudahFinal.value
  })
  
  const codingInacbgTidakValid = computed(() => {
    return [...diagnosaInacbg.value, ...prosedurInacbg.value].filter((item) => String(item?.validcode ?? '1') === '0')
  })

  const codingIdrgTidakValid = computed(() => {
    const tidakValid = (item, index) => item?.valid === false
      || String(item?.validcode ?? '1') === '0'
      || (index === 0 && item?.boleh_utama === false)
    return [
      ...diagnosa.value.filter(tidakValid),
      ...prosedur.value.filter(tidakValid),
    ]
  })
  
  const idrgGroupingFinal = computed(() => {
    return idrgBisaEditUlang.value || String(hasilGroupingIdrgTabel.value.status || '').toLowerCase() === 'final'
  })
  
  const inacbgGroupingFinal = computed(() => {
    return inacbgBisaEditUlang.value || String(hasilGroupingInacbgTabel.value.status || '').toLowerCase() === 'final'
  })
  
  const hasilGroupingIdrgTabel = computed(() => {
    const data = responseIdrgTerakhir.value || {}
    const scriptVersion = ambilNilai(data, ['script_version'], '')
    const logicVersion = ambilNilai(data, ['logic_version'], '')
    const version = [
      scriptVersion ? `Script V.${scriptVersion}` : '',
      logicVersion ? `Logic V.${logicVersion}` : '',
    ].filter(Boolean).join(' / ')
    const petugas = props.user?.name || props.user?.username || 'Petugas'
    const waktu = waktuGroupingIdrg.value || waktuIndoLengkap(new Date())
    const jenisRawat = `${formKlaim.jenis_rawat === '1' ? 'Rawat Inap' : 'Rawat Jalan'}${formKlaim.jenis_rawat === '1' ? ` (${losHari()})` : ''}`
  
    return {
      info: `${petugas} @ ${waktu}${version ? ` - ${version}` : ''}`,
      jenisRawat,
      mdcNomor: ambilNilai(data, ['mdc_number', 'mdc_no', 'mdc']),
      mdcDeskripsi: ambilNilai(data, ['mdc_description', 'mdc_desc', 'mdc_name']),
      drgKode: ambilNilai(data, ['drg_code', 'drg']),
      drgDeskripsi: ambilNilai(data, ['drg_description', 'drg_desc', 'drg_name']),
      drgCostWeight: formatBobotGrouping(ambilNilai(data, ['cost_weight', 'drg_cost_weight'])),
      kris: ambilNilai(data, ['kris', 'kris_code', 'kelas_rs'], dataKlaimEclaim.value?.kelas_rs || 'A'),
      krisCostWeight: formatBobotGrouping(ambilNilai(data, ['kris_cost_weight', 'kris_weight'])),
      nbr: ambilNilai(data, ['nbr', 'national_base_rate']),
      totalCostWeight: formatBobotGrouping(ambilNilai(data, ['total_cost_weight', 'total_weight'])),
      totalKlaim: ambilRupiahGrouping(data, ['total_tarif', 'total_claim', 'total_klaim', 'claim_amount', 'tariff']),
      status: ambilNilai(data, ['status_cd', 'status', 'status_klaim'], 'normal'),
    }
  })
  
  const hasilGroupingInacbgTabel = computed(() => {
    const data = responseInacbgTerakhir.value || {}
    const cbg = data.cbg || {}
    const specialRows = daftarSpecialCmgTampil(data)
    const subAcute = angkaDariNilai(data.sub_acute_tariff || data.sub_acute || 0)
    const chronic = angkaDariNilai(data.chronic_tariff || data.chronic || 0)
    const tarifDasar = angkaDariNilai(data.base_tariff || data.tariff || 0)
    const totalKlaim = angkaDariNilai(data.tariff || data.total_tarif || data.total_claim || data.total_klaim || data.base_tariff || 0)
    const petugas = props.user?.name || props.user?.username || 'Petugas'
    const waktu = waktuGroupingInacbg.value || waktuIndoLengkap(new Date())
    const kelas = String(data.kelas || dataKlaimEclaim.value?.kelas || '').replace('_', ' ').toUpperCase()
  
    return {
      info: `${petugas} @ ${waktu}${data.inacbg_version ? ` - Versi Grouper: ${data.inacbg_version}` : ''}${kelas ? ` • ${kelas}` : ''}`,
      kode: cbg.code || data.cbg_code || '-',
      deskripsi: cbg.description || data.cbg_description || '-',
      tarifDasar,
      totalKlaim,
      subAcute,
      chronic,
      specialRows,
      status: data.status_cd || data.status || 'normal',
    }
  })
  
  const opsiSpecialCmgPerKategori = computed(() => Object.fromEntries(
    kategoriSpecialCmg.map((tipe) => [
      tipe,
      [
        { label: 'None', value: '' },
        ...opsiSpecialCmg.value
          .filter((item) => item.type === tipe)
          .map((item) => ({ label: item.description || item.code, value: item.code })),
      ],
    ]),
  ))
  
  const adaOpsiSpecialCmg = computed(() => opsiSpecialCmg.value.length > 0)
  
  const inacbgGroupingGagal = computed(() => {
    const kode = String(hasilGroupingInacbgTabel.value.kode || '').toUpperCase()
    const deskripsi = String(hasilGroupingInacbgTabel.value.deskripsi || '').toUpperCase()
    return kode.startsWith('X-') || deskripsi.includes('FAILED') || deskripsi.includes('ERROR')
  })

  const inacbgHasilGroupingSiap = computed(() => {
    return Boolean(responseInacbgTerakhir.value)
      && !inacbgGroupingGagal.value
      && !inacbgGroupingFinal.value
  })

  const inacbgGroupingTerkunci = computed(() => {
    return inacbgSudahFinal.value
      || (inacbgHasilGroupingSiap.value && !sedangEditGroupingInacbg.value)
  })

  const inacbgBisaFinal = computed(() => {
    return inacbgHasilGroupingSiap.value && !sedangEditGroupingInacbg.value
  })

  const idrgGroupingGagal = computed(() => {
    const data = responseIdrgTerakhir.value || {}
    const kode = String(data.drg_code || data.drg || '').toUpperCase()
    const teks = [
      data.status_cd,
      data.status,
      data.mdc_description,
      data.mdc_desc,
      data.drg_description,
      data.drg_desc,
      data.description,
    ].join(' ').toUpperCase()
    return kode.startsWith('X-') || ['FAILED', 'ERROR', 'UNGROUP', 'UNRELATED', 'GAGAL'].some((penanda) => teks.includes(penanda))
  })

  const idrgGroupingValid = computed(() => {
    if (!responseIdrgTerakhir.value || idrgGroupingGagal.value) return false
    return Boolean(String(responseIdrgTerakhir.value?.drg_code || responseIdrgTerakhir.value?.drg || '').trim())
  })
  
  onMounted(muatDaftar)
  watch(() => props.token, () => {
    pasienTerpilih.value = null
    muatDaftar()
  })
  watch(() => formKlaim.jenis_rawat, (jenisRawat) => {
    if (jenisRawat === '2') {
      formKlaim.upgrade_class_ind = false
      formKlaim.icu_indikator = false
      formKlaim.ventilator_use_ind = false
      return
    }
    formKlaim.tarif_poli_eks = '0'
  })
  watch(() => formKlaim.upgrade_class_ind, (aktif) => {
    if (aktif) {
      if (!formKlaim.upgrade_class_class) formKlaim.upgrade_class_class = 'kelas_1'
      return
    }
    formKlaim.upgrade_class_class = ''
    formKlaim.upgrade_class_los = '0'
    formKlaim.upgrade_class_payor = 'peserta'
    formKlaim.add_payment_pct = '0'
  })
  watch(() => formKlaim.icu_indikator, (aktif) => {
    if (aktif) return
    formKlaim.icu_los = '0'
    formKlaim.ventilator_use_ind = false
  })
  watch(() => formKlaim.ventilator_use_ind, (aktif) => {
    if (aktif) return
    formKlaim.ventilator_hour = '0'
    formKlaim.ventilator_start_dttm = ''
    formKlaim.ventilator_stop_dttm = ''
  })
  
  async function muatDaftar() {
    if (!props.token || loadingDaftar.value) return
  
    loadingDaftar.value = true
    try {
      const data = await idrgData(props.token, {
        tanggal: filter.tanggal,
        jenis_rawat: filter.jenis_rawat,
        status_bayar: filter.status_bayar,
        cari: filter.cari,
        page: paginasi.value.halaman,
        limit: paginasi.value.batas,
      })
      daftarPasien.value = data.data ?? []
      paginasi.value = data.paginasi ?? paginasi.value
      if (daftarPasien.value.length === 0) {
        notifikasi.peringatan('Data pasien IDRG tidak ditemukan untuk filter ini.', 'Data Kosong')
      }
    } catch (error) {
      daftarPasien.value = []
      notifikasi.gagal(error.message || 'Data IDRG tidak dapat dimuat.')
    } finally {
      loadingDaftar.value = false
    }
  }
  
  function terapkanFilter() {
    paginasi.value = { ...paginasi.value, halaman: 1 }
    pasienTerpilih.value = null
    muatDaftar()
  }
  
  function gantiHalaman(event) {
    paginasi.value = {
      ...paginasi.value,
      halaman: Math.floor(event.first / event.rows) + 1,
      batas: event.rows,
    }
    muatDaftar()
  }
  
  function toggleSidebar() {
    sidebarTertutup.value = !sidebarTertutup.value
    localStorage.setItem('idrg_sidebar_tertutup', String(sidebarTertutup.value))
  }
  
  async function pilihPasien(pasien) {
    const perluKirimNewClaim = Boolean(pasien?.no_rawat)
  
    loadingProses.value = ''
    loadingCodingInacbg.value = ''
    pasienTerpilih.value = pasien
    isiFormKlaim(pasien)
    menuSidebarAktif.value = 'pengajuan'
    tabAktif.value = 'data-pasien'
    diagnosa.value = []
    prosedur.value = []
    diagnosaInacbg.value = []
    prosedurInacbg.value = []
    hasilProses.value = null
    hasilGroupingIdrg.value = null
    pilihanTopupIdrg.value = []
    errorTopupIdrg.value = []
    hasilGroupingInacbg.value = null
    opsiSpecialCmg.value = []
    sedangEditGroupingInacbg.value = false
    kategoriSpecialCmg.forEach((tipe) => { pilihanSpecialCmg[tipe] = '' })
    dataKlaimEclaim.value = null
    waktuGroupingIdrg.value = ''
    waktuGroupingInacbg.value = ''
    if (perluKirimNewClaim) {
      await Promise.all([
        kirimNewClaimOtomatis(),
        muatCodingPasien(),
      ])
    } else {
      await muatCodingPasien()
    }
    if (pasien?.no_sep) {
      await muatDataKlaimEclaim({ diam: true, bukaTabJikaAda: true })
      await muatCodingKlaimTersimpan()
    }
  }
  
  function pilihMenuSidebar(menuId) {
    menuSidebarAktif.value = menuId
    if (menuId !== 'pengajuan') {
      pasienTerpilih.value = null
      tabAktif.value = 'data-pasien'
      hasilProses.value = null
    }
  }
  
  async function muatCodingPasien() {
    if (!props.token || !pasienTerpilih.value) return
  
    loadingDetail.value = true
    try {
      const [hasilDiagnosa, hasilProsedur] = await Promise.all([
        idrgDiagnosa(props.token, pasienTerpilih.value.no_rawat),
        idrgProsedur(props.token, pasienTerpilih.value.no_rawat),
      ])
      diagnosa.value = hasilDiagnosa?.data?.diagnosa ?? []
      prosedur.value = hasilProsedur?.data?.prosedur ?? []
      validasiInputDiagnosa.value = {}
      validasiInputProsedur.value = {}
    } catch (error) {
      notifikasi.gagal(error.message || 'Coding pasien tidak dapat dimuat.')
    } finally {
      loadingDetail.value = false
    }
  }

  async function muatCodingKlaimTersimpan() {
    if (!props.token || !pasienTerpilih.value?.no_sep) return

    try {
      const query = new URLSearchParams({ no_sep: pasienTerpilih.value.no_sep }).toString()
      const hasil = await request(`/api/idrg/coding-klaim?${query}`, {
        headers: { Authorization: `Bearer ${props.token}` },
      })
      const coding = hasil || {}
      if (!dataKlaimFormDipulihkan) terapkanFormKlaimTersimpan(coding.data_klaim)
      terapkanStatusHDTersimpan(coding.data_klaim, true)
      if (coding.idrg?.ada_diagnosa) diagnosa.value = coding.idrg.diagnosa || []
      if (coding.idrg?.ada_prosedur) prosedur.value = coding.idrg.prosedur || []
      if (coding.inacbg?.ada_diagnosa) {
        diagnosaInacbg.value = (coding.inacbg.diagnosa || []).map((item) => normalisasiCodingInacbg(item, 'diagnosa'))
      }
      if (coding.inacbg?.ada_prosedur) {
        prosedurInacbg.value = (coding.inacbg.prosedur || []).map((item) => normalisasiCodingInacbg(item, 'prosedur'))
      }
      if (Array.isArray(coding.opsi_special_cmg)) {
        coding.opsi_special_cmg.forEach((item) => tambahOpsiSpecialCmg(item))
      }
      terapkanPilihanSpecialCmgTersimpan(coding.special_cmg)
      if (!formKlaim.tampilkan_apgar) terapkanApgarTersimpan(coding.apgar)
      if (!formKlaim.tampilkan_persalinan) terapkanPersalinanTersimpan(coding.persalinan)
      validasiInputDiagnosa.value = {}
      validasiInputProsedur.value = {}
      validasiInputDiagnosaInacbg.value = {}
      validasiInputProsedurInacbg.value = {}
    } catch (error) {
      notifikasi.peringatan(error.message || 'Coding klaim tersimpan tidak dapat dimuat; daftar dari SIMRS tetap ditampilkan.')
    }
  }
  
  function hapusDiagnosa(index) {
    if (idrgSudahFinal.value) return
    diagnosa.value.splice(index, 1)
    if (diagnosa.value.length > 0) diagnosa.value[0].status = 'Primary'
    activeSubstitusiDiagnosa.value = null
    validasiInputDiagnosa.value = {}
  }
  function hapusProsedur(index) {
    if (idrgSudahFinal.value) return
    prosedur.value.splice(index, 1)
    activeSubstitusiProsedur.value = null
    validasiInputProsedur.value = {}
  }

  function tambahDiagnosa() {
    if (idrgSudahFinal.value) return
    diagnosa.value.push({
      kd_diag: '',
      nm_diag: '',
      status: diagnosa.value.length === 0 ? 'Primary' : 'Secondary',
      valid: false,
      validcode: '0',
      boleh_utama: true,
      pesan: 'Pilih kode diagnosis dari hasil pencarian.',
    })
    bukaEditorDiagnosa(diagnosa.value.length - 1)
  }

  function tambahProsedur() {
    if (idrgSudahFinal.value) return
    prosedur.value.push({
      kd_prosedur: '',
      nm_prosedur: '',
      multiplicity: 1,
      setting: 1,
      valid: false,
      validcode: '0',
      boleh_utama: true,
      pesan: 'Pilih kode prosedur dari hasil pencarian.',
    })
    bukaEditorProsedur(prosedur.value.length - 1)
  }
  
  const searchHasilDiagnosa = ref([])
  const activeSubstitusiDiagnosa = ref(null)
  const substitusiKeyword = ref('')
  const debounceTimeout = ref(null)
  const loadingPencarian = ref('')
  let urutanPencarian = 0
  
  const searchHasilProsedur = ref([])
  const activeSubstitusiProsedur = ref(null)
  const searchHasilDiagnosaInacbg = ref([])
  const searchHasilProsedurInacbg = ref([])
  const validasiInputDiagnosa = ref({})
  const validasiInputProsedur = ref({})
  const validasiInputDiagnosaInacbg = ref({})
  const validasiInputProsedurInacbg = ref({})
  const substitusiDiagnosaInacbg = ref(null)
  const substitusiProsedurInacbg = ref(null)
  const activeSubstitusiDiagnosaInacbg = ref(null)
  const activeSubstitusiProsedurInacbg = ref(null)

  function aturValidasiInput(target, index, pesan = '') {
    const berikut = { ...target.value }
    if (pesan) berikut[index] = pesan
    else delete berikut[index]
    target.value = berikut
  }
  
  async function muatCodingIdrg(jenis) {
    if (!props.token || !pasienTerpilih.value || loadingCodingIdrg.value || idrgSudahFinal.value) return
  
    loadingCodingIdrg.value = jenis
    try {
      if (jenis === 'diagnosa') {
        const hasil = await idrgDiagnosa(props.token, pasienTerpilih.value.no_rawat)
        diagnosa.value = hasil?.data?.diagnosa ?? []
        validasiInputDiagnosa.value = {}
        return
      }
      const hasil = await idrgProsedur(props.token, pasienTerpilih.value.no_rawat)
      prosedur.value = hasil?.data?.prosedur ?? []
      validasiInputProsedur.value = {}
    } catch (error) {
      notifikasi.gagal(error.message || `Coding ${jenis} pasien tidak dapat dimuat.`)
    } finally {
      loadingCodingIdrg.value = ''
    }
  }
  
  async function onSearchProsedur(event) {
    if (debounceTimeout.value) clearTimeout(debounceTimeout.value)
    const urutan = ++urutanPencarian
    loadingPencarian.value = 'idrg-prosedur'
    debounceTimeout.value = setTimeout(async () => {
      try {
        const res = await prosesIdrg(props.token, { 
          aksi: 'search_procedures_idrg', 
          no_rawat: pasienTerpilih.value.no_rawat, 
          no_sep: pasienTerpilih.value.no_sep, 
          pasien: pasienTerpilih.value,
          klaim: { keyword: event.query }
        })
        searchHasilProsedur.value = hasilPencarianEclaim(res)
      } catch (e) {
        searchHasilProsedur.value = []
      } finally {
        if (urutan === urutanPencarian) loadingPencarian.value = ''
      }
    }, 400)
  }
  
  function applySubstitusiProsedur(index, event) {
    if (idrgSudahFinal.value) return
    const pilihan = event?.value
    if (!pilihan?.kode || !prosedur.value[index]) return
    if (pilihan.valid === false || String(pilihan.validcode ?? '1') === '0' || (index === 0 && pilihan.boleh_utama === false)) {
      const pesan = pilihan.pesan || `Prosedur ${pilihan.kode} tidak valid pada posisi ini.`
      aturValidasiInput(validasiInputProsedur, index, pesan)
      notifikasi.peringatan(pesan, 'ICD-9-CM IM Tidak Valid')
      return
    }
    Object.assign(prosedur.value[index], pilihan, { kd_prosedur: pilihan.kode, nm_prosedur: pilihan.deskripsi })
    aturValidasiInput(validasiInputProsedur, index)
    activeSubstitusiProsedur.value = null
  }
  
  async function onSearchDiagnosa(event) {
    if (debounceTimeout.value) clearTimeout(debounceTimeout.value)
    const urutan = ++urutanPencarian
    loadingPencarian.value = 'idrg-diagnosa'
    debounceTimeout.value = setTimeout(async () => {
      try {
        const res = await prosesIdrg(props.token, { 
          aksi: 'search_diagnosis_idrg', 
          no_rawat: pasienTerpilih.value.no_rawat, 
          no_sep: pasienTerpilih.value.no_sep, 
          pasien: pasienTerpilih.value,
          klaim: { keyword: event.query }
        })
        searchHasilDiagnosa.value = hasilPencarianEclaim(res)
      } catch (e) {
        searchHasilDiagnosa.value = []
      } finally {
        if (urutan === urutanPencarian) loadingPencarian.value = ''
      }
    }, 400)
  }
  
  function applySubstitusi(index, event) {
    if (idrgSudahFinal.value) return
    const pilihan = event?.value
    if (!pilihan?.kode || !diagnosa.value[index]) return
    if (pilihan.valid === false || String(pilihan.validcode ?? '1') === '0' || (index === 0 && pilihan.boleh_utama === false)) {
      const pesan = pilihan.pesan || `Diagnosis ${pilihan.kode} tidak valid pada posisi ini.`
      aturValidasiInput(validasiInputDiagnosa, index, pesan)
      notifikasi.peringatan(pesan, 'ICD-10 IM Tidak Valid')
      return
    }
    const kodePilihan = String(pilihan.kode).trim().toUpperCase()
    const sudahAda = diagnosa.value.some((item, posisi) => {
      return posisi !== index && String(item.kd_diag || '').trim().toUpperCase() === kodePilihan
    })
    if (sudahAda) {
      substitusiKeyword.value = ''
      const pesan = `Diagnosis ${pilihan.kode} sudah ada pada daftar pasien.`
      aturValidasiInput(validasiInputDiagnosa, index, pesan)
      notifikasi.peringatan(pesan, 'Duplikat Diagnosa')
      return
    }
    Object.assign(diagnosa.value[index], pilihan, { kd_diag: pilihan.kode, nm_diag: pilihan.deskripsi })
    aturValidasiInput(validasiInputDiagnosa, index)
    activeSubstitusiDiagnosa.value = null
  }
  
  function setPrimaryDiagnosa(index) {
    if (idrgSudahFinal.value) return
    if (index === 0) return
    if (diagnosa.value[index]?.boleh_utama === false) {
      notifikasi.peringatan(diagnosa.value[index]?.pesan || 'Kode ini tidak dapat menjadi diagnosis utama.', 'Diagnosis Utama Tidak Valid')
      return
    }
    const item = diagnosa.value.splice(index, 1)[0]
    diagnosa.value.unshift(item)
    diagnosa.value.forEach((d, i) => d.status = i === 0 ? 'Primary' : 'Secondary')
    activeSubstitusiDiagnosa.value = null
    validasiInputDiagnosa.value = {}
  }

  function tambahSettingProsedur(index) {
    if (idrgSudahFinal.value || !prosedur.value[index]) return
    const sumber = prosedur.value[index]
    const jumlahSetting = prosedur.value.filter((item) => item.kd_prosedur === sumber.kd_prosedur).length
    prosedur.value.splice(index + 1, 0, {
      ...sumber,
      multiplicity: 1,
      setting: jumlahSetting + 1,
    })
  }
  
  function aksiInacbg(aksi) {
    return ['idrg_ke_inacbg', 'inacbg_diagnosa_get', 'inacbg_procedure_get', 'grouping_inacbg', 'grouping_inacbg_stage_2', 'final_inacbg', 'reedit_inacbg', 'final_klaim', 'reedit_klaim', 'send_claim_individual', 'kirim_klaim'].includes(aksi)
  }
  
  function bukaEditorDiagnosa(index) {
    if (idrgSudahFinal.value) return
    activeSubstitusiDiagnosa.value = activeSubstitusiDiagnosa.value === index ? null : index
    activeSubstitusiProsedur.value = null
    substitusiKeyword.value = ''
  }
  
  function bukaEditorProsedur(index) {
    if (idrgSudahFinal.value) return
    activeSubstitusiProsedur.value = activeSubstitusiProsedur.value === index ? null : index
    activeSubstitusiDiagnosa.value = null
    substitusiKeyword.value = ''
  }

  function batalkanPencarian() {
    if (debounceTimeout.value) clearTimeout(debounceTimeout.value)
    debounceTimeout.value = null
    urutanPencarian += 1
    loadingPencarian.value = ''
  }

  function batalEditorDiagnosa(index) {
    if (!String(diagnosa.value[index]?.kd_diag || '').trim()) {
      diagnosa.value.splice(index, 1)
      if (diagnosa.value.length > 0) diagnosa.value[0].status = 'Primary'
    }
    activeSubstitusiDiagnosa.value = null
    substitusiKeyword.value = ''
    validasiInputDiagnosa.value = {}
    batalkanPencarian()
  }

  function batalEditorProsedur(index) {
    if (!String(prosedur.value[index]?.kd_prosedur || '').trim()) prosedur.value.splice(index, 1)
    activeSubstitusiProsedur.value = null
    substitusiKeyword.value = ''
    validasiInputProsedur.value = {}
    batalkanPencarian()
  }
  
  function pilihTabDetail(tab) {
    if (tab === 'idrg' && !bolehBukaIdrg.value) return
    if (tab === 'inacbg' && !bolehBukaInacbg.value) return
    tabAktif.value = tab
  }
  
  function dataResponsEclaim(hasil) {
    return hasil?.hasil?.raw?.data
      || hasil?.hasil?.data
      || hasil?.hasil?.response?.data
      || null
  }
  
  function normalisasiCodingInacbg(item, jenis) {
    return {
      ...item,
      code: String(item?.code || (jenis === 'diagnosa' ? item?.kd_diag || item?.kd_penyakit : item?.kd_prosedur || item?.kode) || '').trim(),
      display: String(item?.display || (jenis === 'diagnosa' ? item?.nm_diag || item?.nm_penyakit : item?.nm_prosedur || item?.deskripsi) || '').trim(),
      validcode: String(item?.validcode ?? '1'),
      multiplicity: Number(item?.multiplicity || item?.jumlah || 1),
    }
  }
  
  function terapkanHasilImportInacbg(hasil) {
    const data = dataResponsEclaim(hasil)
    const daftarDiagnosa = data?.diagnosa?.expanded
    const daftarProsedur = data?.procedure?.expanded
    if (!Array.isArray(daftarDiagnosa) && !Array.isArray(daftarProsedur)) return false
  
    diagnosaInacbg.value = (daftarDiagnosa || []).map((item) => normalisasiCodingInacbg(item, 'diagnosa'))
    prosedurInacbg.value = (daftarProsedur || []).map((item) => normalisasiCodingInacbg(item, 'prosedur'))
    validasiInputDiagnosaInacbg.value = {}
    validasiInputProsedurInacbg.value = {}
    return true
  }
  
  function terapkanDaftarCodingInacbg(hasil, jenis) {
    const daftar = dataResponsEclaim(hasil)?.expanded
    if (!Array.isArray(daftar)) return false
    if (jenis === 'diagnosa') diagnosaInacbg.value = daftar.map((item) => normalisasiCodingInacbg(item, jenis))
    else prosedurInacbg.value = daftar.map((item) => normalisasiCodingInacbg(item, jenis))
    if (jenis === 'diagnosa') validasiInputDiagnosaInacbg.value = {}
    else validasiInputProsedurInacbg.value = {}
    return true
  }
  
  async function muatCodingInacbg(jenis) {
    if (!pasienTerpilih.value?.no_sep || loadingCodingInacbg.value || inacbgGroupingTerkunci.value) return
    const aksi = jenis === 'diagnosa' ? 'inacbg_diagnosa_get' : 'inacbg_procedure_get'
    loadingCodingInacbg.value = jenis
    try {
      const hasil = await prosesIdrg(props.token, {
        aksi,
        no_rawat: pasienTerpilih.value.no_rawat,
        no_sep: pasienTerpilih.value.no_sep,
        pasien: pasienTerpilih.value,
        klaim: payloadKlaim(aksi),
      })
      if (!terapkanDaftarCodingInacbg(hasil, jenis)) {
        notifikasi.peringatan(`Daftar ${jenis} INA-CBG belum tersedia. Klik Import IDRG terlebih dahulu.`)
      }
    } catch (error) {
      notifikasi.gagal(error.message || `Coding ${jenis} INA-CBG tidak dapat dibaca.`)
    } finally {
      loadingCodingInacbg.value = ''
    }
  }
  
  function kodeCodingTidakValid() {
    return codingInacbgTidakValid.value.map((item) => item.code).filter(Boolean).join(', ')
  }
  
  async function importIdrgKeInacbg() {
    if (!pasienTerpilih.value?.no_sep || loadingImportInacbg.value || inacbgGroupingTerkunci.value) return
  
    loadingImportInacbg.value = true
    try {
      const hasil = await prosesIdrg(props.token, {
        aksi: 'idrg_ke_inacbg',
        no_rawat: pasienTerpilih.value.no_rawat,
        no_sep: pasienTerpilih.value.no_sep,
        pasien: pasienTerpilih.value,
        klaim: payloadKlaim('idrg_ke_inacbg'),
      })
      hasilProses.value = hasil
      if (!prosesBerhasil(hasil)) {
        tampilkanNotifikasiProses(hasil, 'Import IDRG ke INA-CBG gagal.')
        return
      }
  
      pasienTerpilih.value.status_klaim = 'import_idrg'
      if (!terapkanHasilImportInacbg(hasil)) {
        notifikasi.peringatan('Import berhasil, tetapi daftar coding belum ditemukan dalam respons E-Klaim.')
        return
      }
  
      notifikasi.sukses('Coding IDRG berhasil diimpor ke INA-CBG.')
      if (codingInacbgTidakValid.value.length > 0) {
        notifikasi.peringatan(`Kode ${kodeCodingTidakValid()} tidak berlaku di INA-CBG. Silakan lakukan substitusi atau hapus sebelum Grouping.`, 'IM Tidak Berlaku')
      }
    } catch (error) {
      if (errorKlaimSudahFinal(error)) {
        notifikasi.peringatan('Coding INA-CBG sudah final dan perlu dibuka kembali sebelum import.', 'INA-CBG Sudah Final')
        return
      }
      notifikasi.gagal(error.message || 'Import IDRG ke INA-CBG gagal.')
    } finally {
      loadingImportInacbg.value = false
    }
  }
  
  async function tandaiCodingSudahFinal(aksi) {
    if (aksiInacbg(aksi)) {
      pasienTerpilih.value.status_klaim = 'final_inacbg'
      notifikasi.peringatan('INA-CBG sudah final. Tombol saya ubah ke Edit INA-CBG.', 'Sudah Final')
    } else {
      pasienTerpilih.value.status_klaim = 'final_idrg'
      notifikasi.peringatan('iDRG sudah final. Tombol saya ubah ke Edit Ulang IDRG.', 'Sudah Final')
    }
    // Status final sudah cukup untuk membuka tombol re-edit. Detail dibaca di
    // belakang agar tombol tidak ikut terkunci menunggu respons E-Klaim.
    muatDataKlaimEclaim({ diam: true })
  }
  
  function hasilPencarianEclaim(res) {
    const wadah = res?.hasil?.data?.data
      || res?.hasil?.data
      || res?.hasil?.response?.data
      || res?.hasil?.raw?.data
      || res?.hasil?.raw?.response?.data
      || []
    const daftar = Array.isArray(wadah) ? wadah : (wadah?.diagnosa || wadah?.prosedur || wadah?.procedure || [])
    if (!Array.isArray(daftar)) return []
  
    return daftar.map((item) => {
      const deskripsi = Array.isArray(item) ? String(item[0] || '') : String(item?.display || item?.description || item?.nm_diag || item?.nm_prosedur || '')
      const kode = Array.isArray(item) ? String(item[1] || '') : String(item?.code || item?.kode || item?.kd_diag || item?.kd_prosedur || '')
      return {
        ...item,
        kode,
        deskripsi,
        label: `${kode} - ${deskripsi}${item?.penanda ? ` [${item.penanda}]` : ''}`,
      }
    }).filter((item) => item.kode)
  }
  
  async function onSearchDiagnosaInacbg(event) {
    if (debounceTimeout.value) clearTimeout(debounceTimeout.value)
    const urutan = ++urutanPencarian
    loadingPencarian.value = 'inacbg-diagnosa'
    debounceTimeout.value = setTimeout(async () => {
      try {
        const res = await prosesIdrg(props.token, {
          aksi: 'search_diagnosis',
          no_rawat: pasienTerpilih.value.no_rawat,
          no_sep: pasienTerpilih.value.no_sep,
          pasien: pasienTerpilih.value,
          klaim: { keyword: event.query },
        })
        searchHasilDiagnosaInacbg.value = hasilPencarianEclaim(res)
      } catch {
        searchHasilDiagnosaInacbg.value = []
      } finally {
        if (urutan === urutanPencarian) loadingPencarian.value = ''
      }
    }, 350)
  }
  
  async function onSearchProsedurInacbg(event) {
    if (debounceTimeout.value) clearTimeout(debounceTimeout.value)
    const urutan = ++urutanPencarian
    loadingPencarian.value = 'inacbg-prosedur'
    debounceTimeout.value = setTimeout(async () => {
      try {
        const res = await prosesIdrg(props.token, {
          aksi: 'search_procedures',
          no_rawat: pasienTerpilih.value.no_rawat,
          no_sep: pasienTerpilih.value.no_sep,
          pasien: pasienTerpilih.value,
          klaim: { keyword: event.query },
        })
        searchHasilProsedurInacbg.value = hasilPencarianEclaim(res)
      } catch {
        searchHasilProsedurInacbg.value = []
      } finally {
        if (urutan === urutanPencarian) loadingPencarian.value = ''
      }
    }, 350)
  }
  
  function terapkanSubstitusiDiagnosaInacbg(index, event) {
    if (inacbgGroupingTerkunci.value) return
    const pilihan = event?.value
    if (!pilihan?.kode || !diagnosaInacbg.value[index]) return
    if (pilihan.valid === false || String(pilihan.validcode ?? '1') === '0') {
      const pesan = pilihan.pesan || pilihan.metadata?.message || `Diagnosis ${pilihan.kode} tidak berlaku di INA-CBG.`
      aturValidasiInput(validasiInputDiagnosaInacbg, index, pesan)
      notifikasi.peringatan(pesan, 'Diagnosis INA-CBG Tidak Valid')
      return
    }
    const kodePilihan = String(pilihan.kode).trim().toUpperCase()
    const sudahAda = diagnosaInacbg.value.some((item, posisi) => {
      return posisi !== index && String(item.code || '').trim().toUpperCase() === kodePilihan
    })
    if (sudahAda) {
      substitusiDiagnosaInacbg.value = null
      const pesan = `Diagnosis ${pilihan.kode} sudah ada pada daftar pasien.`
      aturValidasiInput(validasiInputDiagnosaInacbg, index, pesan)
      notifikasi.peringatan(pesan, 'Duplikat Diagnosa')
      return
    }
    diagnosaInacbg.value[index] = {
      ...diagnosaInacbg.value[index],
      code: pilihan.kode,
      display: pilihan.deskripsi,
      validcode: '1',
      metadata: { code: 200, message: 'Ok' },
    }
    aturValidasiInput(validasiInputDiagnosaInacbg, index)
    substitusiDiagnosaInacbg.value = null
    activeSubstitusiDiagnosaInacbg.value = null
  }
  
  function terapkanSubstitusiProsedurInacbg(index, event) {
    if (inacbgGroupingTerkunci.value) return
    const pilihan = event?.value
    if (!pilihan?.kode || !prosedurInacbg.value[index]) return
    if (pilihan.valid === false || String(pilihan.validcode ?? '1') === '0') {
      const pesan = pilihan.pesan || pilihan.metadata?.message || `Prosedur ${pilihan.kode} tidak berlaku di INA-CBG.`
      aturValidasiInput(validasiInputProsedurInacbg, index, pesan)
      notifikasi.peringatan(pesan, 'Prosedur INA-CBG Tidak Valid')
      return
    }
    prosedurInacbg.value[index] = {
      ...prosedurInacbg.value[index],
      code: pilihan.kode,
      display: pilihan.deskripsi,
      validcode: '1',
      metadata: { code: 200, message: 'Ok' },
    }
    aturValidasiInput(validasiInputProsedurInacbg, index)
    substitusiProsedurInacbg.value = null
    activeSubstitusiProsedurInacbg.value = null
  }
  
  function hapusDiagnosaInacbg(index) {
    if (inacbgGroupingTerkunci.value) return
    diagnosaInacbg.value.splice(index, 1)
    activeSubstitusiDiagnosaInacbg.value = null
    validasiInputDiagnosaInacbg.value = {}
  }
  
  function hapusProsedurInacbg(index) {
    if (inacbgGroupingTerkunci.value) return
    prosedurInacbg.value.splice(index, 1)
    activeSubstitusiProsedurInacbg.value = null
    validasiInputProsedurInacbg.value = {}
  }

  function tambahDiagnosaInacbg() {
    if (inacbgGroupingTerkunci.value) return
    diagnosaInacbg.value.push({
      code: '',
      display: '',
      validcode: '0',
      metadata: { message: 'Pilih kode diagnosis' },
    })
    bukaEditorDiagnosaInacbg(diagnosaInacbg.value.length - 1)
  }

  function tambahProsedurInacbg() {
    if (inacbgGroupingTerkunci.value) return
    prosedurInacbg.value.push({
      code: '',
      display: '',
      validcode: '0',
      multiplicity: 1,
      metadata: { message: 'Pilih kode prosedur' },
    })
    bukaEditorProsedurInacbg(prosedurInacbg.value.length - 1)
  }
  
  function setPrimaryDiagnosaInacbg(index) {
    if (inacbgGroupingTerkunci.value || index === 0) return
    const item = diagnosaInacbg.value.splice(index, 1)[0]
    diagnosaInacbg.value.unshift(item)
    activeSubstitusiDiagnosaInacbg.value = null
    validasiInputDiagnosaInacbg.value = {}
  }
  
  function bukaEditorDiagnosaInacbg(index) {
    if (inacbgGroupingTerkunci.value) return
    activeSubstitusiDiagnosaInacbg.value = activeSubstitusiDiagnosaInacbg.value === index ? null : index
    activeSubstitusiProsedurInacbg.value = null
    substitusiDiagnosaInacbg.value = null
  }
  
  function bukaEditorProsedurInacbg(index) {
    if (inacbgGroupingTerkunci.value) return
    activeSubstitusiProsedurInacbg.value = activeSubstitusiProsedurInacbg.value === index ? null : index
    activeSubstitusiDiagnosaInacbg.value = null
    substitusiProsedurInacbg.value = null
  }

  function batalEditorDiagnosaInacbg(index) {
    if (!String(diagnosaInacbg.value[index]?.code || '').trim()) diagnosaInacbg.value.splice(index, 1)
    activeSubstitusiDiagnosaInacbg.value = null
    substitusiDiagnosaInacbg.value = null
    validasiInputDiagnosaInacbg.value = {}
    batalkanPencarian()
  }

  function batalEditorProsedurInacbg(index) {
    if (!String(prosedurInacbg.value[index]?.code || '').trim()) prosedurInacbg.value.splice(index, 1)
    activeSubstitusiProsedurInacbg.value = null
    substitusiProsedurInacbg.value = null
    validasiInputProsedurInacbg.value = {}
    batalkanPencarian()
  }

  function bukaEditGroupingInacbg() {
    if (!inacbgHasilGroupingSiap.value || inacbgSudahFinal.value) return
    sedangEditGroupingInacbg.value = true
  }
  
  async function jalankanProses(aksi) {
    // Satu proses lama dari tab lain tidak boleh mengunci seluruh aksi INA-CBG.
    // Cegah hanya klik ganda pada aksi yang sama; aksi baru mengambil alih
    // indikator loading dan respons proses lama tidak akan mematikannya.
    if (!pasienTerpilih.value || loadingProses.value === aksi) {
      return
    }

    if (aksi === 'atur_data_klaim' && formKlaim.tampilkan_apgar && !apgarLengkap(formKlaim.apgar)) {
      notifikasi.peringatan('Lengkapi seluruh skor APGAR sebelum Set Data Klaim.', 'APGAR Belum Lengkap')
      bukaModalApgar()
      return
    }
    if (aksi === 'atur_data_klaim' && formKlaim.tampilkan_persalinan && !persalinanLengkap(formKlaim.persalinan, formKlaim.persalinan?.delivery?.length)) {
      notifikasi.peringatan('Lengkapi seluruh parameter persalinan sebelum Set Data Klaim.', 'Data Persalinan Belum Lengkap')
      bukaModalPersalinan()
      return
    }
  
    if (idrgSudahFinal.value && ['idrg_diagnosa_set', 'idrg_procedure_set', 'grouping_idrg', 'grouping_idrg_stage_1', 'grouping_idrg_stage_2', 'final_idrg'].includes(aksi)) {
      return
    }

    if (aksi === 'grouping_idrg' && codingIdrgTidakValid.value.length > 0) {
      notifikasi.gagal('Masih ada diagnosis/prosedur IDRG yang berupa header atau tidak boleh menjadi kode utama.', 'Coding IDRG Belum Valid')
      return
    }

    if (aksi === 'final_idrg' && !idrgBisaFinal.value) {
      const pesan = errorTopupIdrg.value.length
        ? 'Top-up IDRG yang dipilih belum berhasil. Perbaiki pilihan dan proses ulang sebelum Final IDRG.'
        : 'Final IDRG hanya tersedia setelah Grouping menghasilkan DRG yang valid.'
      notifikasi.peringatan(pesan, 'Final IDRG Belum Tersedia')
      return
    }

    if (aksi === 'reedit_idrg' && (!idrgBisaEditUlang.value || klaimSudahFinal.value)) {
      notifikasi.peringatan('Edit Ulang IDRG tidak tersedia setelah Final Klaim.', 'Proses Dikunci')
      return
    }
  
    if (inacbgSudahFinal.value && ['idrg_ke_inacbg', 'inacbg_diagnosa_get', 'inacbg_procedure_get', 'grouping_inacbg', 'grouping_inacbg_stage_2', 'final_inacbg'].includes(aksi)) {
      return
    }
  
    if (aksi === 'final_klaim' && (!inacbgSudahFinal.value || klaimSudahFinal.value)) {
      notifikasi.peringatan('Final INA-CBG harus berhasil dan klaim belum boleh berstatus final.', 'Final Klaim Belum Tersedia')
      return
    }

    if (aksi === 'final_inacbg' && !inacbgBisaFinal.value) {
      notifikasi.peringatan('Selesaikan Grouping Ulang terlebih dahulu sebelum Final INA-CBG.', 'Grouping Belum Dikunci')
      return
    }
  
    if (aksi === 'reedit_klaim' && !klaimSudahFinal.value) {
      notifikasi.peringatan('Klaim belum berstatus final.', 'Edit Ulang Belum Tersedia')
      return
    }
  
    if (['send_claim_individual', 'kirim_klaim', 'cetak_klaim'].includes(aksi) && !klaimSudahFinal.value) {
      notifikasi.peringatan('Final Klaim harus berhasil terlebih dahulu.', 'Proses Belum Tersedia')
      return
    }
  
    if (aksi === 'grouping_inacbg') {
      if (codingInacbgTidakValid.value.length > 0) {
        notifikasi.gagal(`Kode ${kodeCodingTidakValid()} bertanda IM tidak berlaku untuk INA-CBG. Ganti melalui Substitusi atau hapus dahulu.`, 'Coding Belum Valid')
        return
      }
      if (diagnosaInacbg.value.length === 0) {
        notifikasi.peringatan('Import IDRG ke INA-CBG terlebih dahulu sebelum grouping.', 'Coding INA-CBG Kosong')
        return
      }
    }
  
    const pilihanSpecialCmgTerkirim = aksi === 'grouping_inacbg' ? snapshotPilihanSpecialCmg() : null
    const pilihanTopupTerkirim = aksi === 'grouping_idrg_stage_2' ? [...pilihanTopupIdrg.value] : []
    loadingProses.value = aksi
    try {
      const hasil = await prosesIdrg(props.token, {
        aksi,
        no_rawat: pasienTerpilih.value.no_rawat,
        no_sep: pasienTerpilih.value.no_sep,
        pasien: pasienTerpilih.value,
        klaim: payloadKlaim(aksi),
      })
      hasilProses.value = hasil
      const sukses = prosesBerhasil(hasil)
      terapkanHasilGroupingIdrg(hasil)
      terapkanHasilGroupingInacbg(hasil)
      if (aksi === 'grouping_idrg') errorTopupIdrg.value = []
      if (aksi === 'grouping_idrg_stage_2') {
        errorTopupIdrg.value = ekstrakErrorTopupIdrg(hasil)
        if (sukses) {
          const terpasang = new Set(topupIdrgTerpasang.value.map((item) => String(item?.code)))
          pilihanTopupTerkirim.forEach((kode) => {
            if (!terpasang.has(String(kode))) {
              errorTopupIdrg.value.push({ code: kode, error: 'Kode belum terpasang pada hasil Stage 2.' })
            }
          })
        }
      }
      if (sukses && pilihanSpecialCmgTerkirim) pertahankanPilihanSpecialCmg(pilihanSpecialCmgTerkirim)
      if (!sukses && hasilKlaimSudahFinal(hasil)) {
        await tandaiCodingSudahFinal(aksi)
        return
      }
      if (sukses && aksi === 'buat_klaim_baru') pasienTerpilih.value.status_klaim = 'new_claim'
      if (sukses && aksi === 'atur_data_klaim') {
        pasienTerpilih.value.status_klaim = 'set_claim_data'
        tabAktif.value = 'idrg'
        await muatCodingPasien()
      }
      if (sukses && aksi === 'final_idrg') {
        pasienTerpilih.value.status_klaim = 'final_idrg'
        if (hasilGroupingIdrg.value) hasilGroupingIdrg.value = { ...hasilGroupingIdrg.value, status_cd: 'final' }
      }
      if (sukses && aksi === 'reedit_idrg') {
        // Respons re-edit berarti kunci E-Klaim sudah terbuka. Lepaskan indikator
        // proses sebelum UI berpindah ke mode edit agar tombol Grouping langsung aktif.
        loadingProses.value = ''
        pasienTerpilih.value.status_klaim = 'set_claim_data'
        if (responseIdrgTerakhir.value) {
          hasilGroupingIdrg.value = { ...responseIdrgTerakhir.value, status_cd: 'normal', status: 'normal' }
        }
      }
      if (sukses && aksi === 'idrg_ke_inacbg') {
        pasienTerpilih.value.status_klaim = 'import_idrg'
        sedangEditGroupingInacbg.value = true
        terapkanHasilImportInacbg(hasil)
      }
      if (sukses && ['grouping_inacbg', 'grouping_inacbg_stage_2'].includes(aksi)) {
        pasienTerpilih.value.status_klaim = 'grouping_inacbg'
        sedangEditGroupingInacbg.value = inacbgGroupingGagal.value
        if (!inacbgGroupingGagal.value) {
          activeSubstitusiDiagnosaInacbg.value = null
          activeSubstitusiProsedurInacbg.value = null
        }
      }
      if (sukses && aksi === 'final_inacbg') {
        pasienTerpilih.value.status_klaim = 'final_inacbg'
        if (hasilGroupingInacbg.value) hasilGroupingInacbg.value = { ...hasilGroupingInacbg.value, status_cd: 'final' }
      }
      if (sukses && aksi === 'reedit_inacbg') {
        loadingProses.value = ''
        pasienTerpilih.value.status_klaim = 'grouping_inacbg'
        sedangEditGroupingInacbg.value = true
        if (responseInacbgTerakhir.value) {
          hasilGroupingInacbg.value = { ...responseInacbgTerakhir.value, status_cd: 'normal', status: 'normal' }
        }
      }
      if (sukses && aksi === 'final_klaim') {
        pasienTerpilih.value.status_klaim = 'final_claim'
        dataKlaimEclaim.value = {
          ...(dataKlaimEclaim.value || {}),
          klaim_status_cd: 'final',
        }
      }
      if (sukses && aksi === 'reedit_klaim') {
        pasienTerpilih.value.status_klaim = 'final_inacbg'
        dataKlaimEclaim.value = {
          ...(dataKlaimEclaim.value || {}),
          klaim_status_cd: 'normal',
          kemenkes_dc_status_cd: 'unsent',
          kemkes_dc_status_cd: 'unsent',
          bpjs_dc_status_cd: 'unsent',
        }
      }
      if (sukses && ['send_claim_individual', 'kirim_klaim'].includes(aksi)) {
        pasienTerpilih.value.status_klaim = 'send_claim_individual'
        dataKlaimEclaim.value = {
          ...(dataKlaimEclaim.value || {}),
          klaim_status_cd: 'final',
          kemenkes_dc_status_cd: 'sent',
          kemkes_dc_status_cd: 'sent',
        }
      }
      if (sukses && aksi === 'cetak_klaim') {
        const base64Data = hasil?.hasil?.data || hasil?.hasil?.response?.data || hasil?.hasil?.response
        if (!unduhPdfKlaim(base64Data)) {
          notifikasi.gagal('Servis E-Klaim tidak mengembalikan berkas PDF yang valid.', 'Cetak Klaim Gagal')
          return
        }
      }
      tampilkanNotifikasiProses(hasil, pesanSuksesProses(aksi))
      if (sukses && aksi === 'idrg_ke_inacbg' && codingInacbgTidakValid.value.length > 0) {
        notifikasi.peringatan(`Kode ${kodeCodingTidakValid()} tidak berlaku di INA-CBG. Silakan lakukan substitusi atau hapus sebelum Grouping.`, 'IM Tidak Berlaku')
      }
    } catch (error) {
      if (errorKlaimSudahFinal(error)) {
        await tandaiCodingSudahFinal(aksi)
        return
      }
      notifikasi.gagal(error.message || 'Proses E-Klaim belum aktif di backend Go.')
    } finally {
      if (loadingProses.value === aksi) loadingProses.value = ''
    }
  
    if (aksi === 'final_inacbg' && inacbgGroupingGagal.value) {
      notifikasi.peringatan('Hasil grouper masih gagal. Edit diagnosis/prosedur lalu jalankan Grouping kembali.', 'INA-CBG Belum Dapat Difinalkan')
      return
    }
  }
  
  async function muatDataKlaimEclaim(opsi = {}) {
    if (!props.token || !pasienTerpilih.value?.no_rawat) return false
  
    try {
      const hasil = await prosesIdrg(props.token, {
        aksi: 'get_claim_data',
        no_rawat: pasienTerpilih.value.no_rawat,
        no_sep: pasienTerpilih.value.no_sep,
        pasien: pasienTerpilih.value,
        klaim: payloadKlaim(),
      })
      hasilProses.value = hasil
      terapkanStatusDariDataKlaim(hasil)
      terapkanHasilGroupingIdrg(hasil)
      terapkanHasilGroupingInacbg(hasil)
      if (opsi.bukaTabJikaAda) {
        if (bolehBukaInacbg.value) tabAktif.value = 'inacbg'
        else if (bolehBukaIdrg.value) tabAktif.value = 'idrg'
        else tabAktif.value = 'data-pasien'
      }
      return true
    } catch (error) {
      if (opsi.diam) return false
      notifikasi.peringatan('Status final terbaca, tapi detail grouping belum bisa dibaca dari E-Klaim.', 'Detail Belum Tampil')
      return false
    }
  }
  
  async function kirimNewClaimOtomatis() {
    if (!props.token || !pasienTerpilih.value || loadingNewClaimOtomatis.value) return
  
    loadingNewClaimOtomatis.value = true
    try {
      const hasil = await prosesIdrg(props.token, {
        aksi: 'buat_klaim_baru',
        no_rawat: pasienTerpilih.value.no_rawat,
        no_sep: pasienTerpilih.value.no_sep,
        pasien: pasienTerpilih.value,
      })
      hasilProses.value = hasil
      if (prosesBerhasil(hasil) && !idrgSudahFinal.value) pasienTerpilih.value.status_klaim = 'new_claim'
      tampilkanNotifikasiProses(hasil, 'New Claim otomatis berhasil dikirim.')
    } catch (error) {
      notifikasi.gagal(error.message || 'New Claim otomatis belum berhasil dikirim.')
    } finally {
      loadingNewClaimOtomatis.value = false
    }
  }
  
  function parseTanggal(nilai) {
    if (!nilai) return null
    const tanggal = new Date(`${nilai}T00:00:00`)
    return Number.isNaN(tanggal.getTime()) ? null : tanggal
  }
  
  function formatTanggal(nilai) {
    if (!nilai) return ''
    const tanggal = nilai instanceof Date ? nilai : new Date(nilai)
    if (Number.isNaN(tanggal.getTime())) return ''
    const tahun = tanggal.getFullYear()
    const bulan = String(tanggal.getMonth() + 1).padStart(2, '0')
    const hari = String(tanggal.getDate()).padStart(2, '0')
    return `${tahun}-${bulan}-${hari}`
  }
  
  function formatTanggalWaktu(nilai) {
    if (!nilai) return ''
    const t = nilai instanceof Date ? nilai : new Date(nilai)
    if (Number.isNaN(t.getTime())) return ''
    const pad = (n) => String(n).padStart(2, '0')
    return `${t.getFullYear()}-${pad(t.getMonth() + 1)}-${pad(t.getDate())} ${pad(t.getHours())}:${pad(t.getMinutes())}:${pad(t.getSeconds())}`
  }
  
  function parseWaktu(nilai) {
    if (!nilai) return null
    const [j, m] = String(nilai).split(':')
    const t = new Date()
    t.setHours(Number(j || 0), Number(m || 0), 0, 0)
    return t
  }
  
  function formatWaktu(nilai) {
    if (!nilai) return ''
    const t = nilai instanceof Date ? nilai : new Date(nilai)
    if (Number.isNaN(t.getTime())) return ''
    const pad = (n) => String(n).padStart(2, '0')
    return `${pad(t.getHours())}:${pad(t.getMinutes())}`
  }
  
  function unduhPdfKlaim(dataPdf) {
    if (typeof dataPdf !== 'string') return false
  
    const base64 = dataPdf
      .replace(/^data:application\/pdf;base64,/i, '')
      .replace(/\s/g, '')
  
    if (base64.length < 100) return false
  
    try {
      const biner = window.atob(base64)
      const potongan = []
      const ukuranPotongan = 8192
  
      for (let awal = 0; awal < biner.length; awal += ukuranPotongan) {
        const bagian = biner.slice(awal, awal + ukuranPotongan)
        const byte = new Uint8Array(bagian.length)
        for (let index = 0; index < bagian.length; index += 1) {
          byte[index] = bagian.charCodeAt(index)
        }
        potongan.push(byte)
      }
  
      const url = URL.createObjectURL(new Blob(potongan, { type: 'application/pdf' }))
      const tautan = document.createElement('a')
      tautan.href = url
      tautan.download = `Klaim_${pasienTerpilih.value.no_sep}.pdf`
      document.body.appendChild(tautan)
      tautan.click()
      document.body.removeChild(tautan)
      window.setTimeout(() => URL.revokeObjectURL(url), 1000)
      return true
    } catch {
      return false
    }
  }
  
  function labelJenisKelamin(jk) {
    return String(jk).toUpperCase() === 'L' ? 'Laki-laki' : 'Perempuan'
  }
  
  function normalisasiStatusKlaim(status) {
    const nilai = String(status || 'belum')
      .trim()
      .toLowerCase()
      .replaceAll('-', '_')
      .replaceAll(' ', '_')
  
    const peta = {
      '': 'belum',
      belum: 'belum',
      new_claim: 'new_claim',
      set_klaim: 'set_claim_data',
      set_claim: 'set_claim_data',
      set_claim_data: 'set_claim_data',
      final: 'final_idrg',
      final_idrg: 'final_idrg',
      import_idrg: 'import_idrg',
      grouping_inacbg: 'grouping_inacbg',
      grouping_ina_cbg: 'grouping_inacbg',
      final_inacbg: 'final_inacbg',
      final_ina_cbg: 'final_inacbg',
      final_klaim: 'final_claim',
      final_claim: 'final_claim',
      sent: 'send_claim_individual',
      terkirim: 'send_claim_individual',
      send_claim: 'send_claim_individual',
      send_claim_individual: 'send_claim_individual',
    }
  
    return peta[nilai] || nilai
  }
  
  function statusKlaimLabel(status) {
    const daftar = {
      belum: 'Belum',
      new_claim: 'New Claim',
      set_claim_data: 'Set Klaim',
      final_idrg: 'Final IDRG',
      import_idrg: 'Import IDRG',
      grouping_inacbg: 'Grouping INA-CBG',
      final_inacbg: 'Final INA-CBG',
      final_claim: 'Final Klaim',
      send_claim_individual: 'Terkirim',
    }
    const statusNormal = normalisasiStatusKlaim(status)
    return daftar[statusNormal] || status || 'Belum'
  }
  
  function statusKlaimHeader(status) {
    return status && status !== 'belum' ? statusKlaimLabel(status) : 'Belum Klaim'
  }
  
  function pesanSuksesProses(aksi) {
    const daftar = {
      buat_klaim_baru: 'New Claim berhasil dikirim.',
      atur_data_klaim: 'Set Data Klaim berhasil dikirim.',
      idrg_diagnosa_set: 'Diagnosa IDRG berhasil dikirim.',
      idrg_diagnosa_get: 'Diagnosa IDRG berhasil dibaca.',
      idrg_procedure_set: 'Prosedur IDRG berhasil dikirim.',
      idrg_procedure_get: 'Prosedur IDRG berhasil dibaca.',
      grouping_idrg: 'Grouping IDRG berhasil dijalankan.',
      grouping_idrg_stage_1: 'Grouping IDRG Stage 1 berhasil dijalankan.',
      grouping_idrg_stage_2: 'Grouping IDRG Stage 2 berhasil dijalankan.',
      final_idrg: 'Final IDRG berhasil dijalankan.',
      reedit_idrg: 'Re-edit IDRG berhasil dijalankan.',
      idrg_ke_inacbg: 'Import IDRG ke INA-CBG berhasil dijalankan.',
      grouping_inacbg: 'Grouping INA-CBG berhasil dijalankan.',
      grouping_inacbg_stage_2: 'Grouping INA-CBG Tahap 2 berhasil dijalankan.',
      final_inacbg: 'Final INA-CBG berhasil dijalankan.',
      reedit_inacbg: 'Re-edit INA-CBG berhasil dijalankan.',
      final_klaim: 'Final Klaim berhasil dijalankan.',
      reedit_klaim: 'Edit ulang klaim berhasil dijalankan.',
      send_claim_individual: 'Kirim Klaim berhasil dijalankan.',
      kirim_klaim: 'Kirim Klaim berhasil dijalankan.',
      cetak_klaim: 'Cetak Klaim berhasil diproses.',
      validasi_sitb: 'Validasi SITB berhasil.',
    }
    return daftar[aksi] || 'Proses IDRG berhasil dijalankan.'
  }
  
  function pesanDariEclaim(hasil, fallback) {
    return hasil?.hasil?.pesan || hasil?.pesan || fallback
  }
  
  function tampilkanNotifikasiProses(hasil, fallback) {
    const pesan = pesanDariEclaim(hasil, fallback)
    if (!prosesBerhasil(hasil)) {
      notifikasi.gagal(pesan)
      return
    }
    notifikasi.sukses(pesan)
  }
  
  function prosesBerhasil(hasil) {
    return hasil?.sukses !== false && hasil?.hasil?.sukses !== false
  }
  
  function errorKlaimSudahFinal(error) {
    const pesan = String(error?.message || '').toLowerCase()
    return pesan.includes('sudah final') || pesan.includes('coding sudah final')
  }
  
  function hasilKlaimSudahFinal(hasil) {
    return kumpulkanPesanProses(hasil).some((pesan) => {
      const teks = String(pesan || '').toLowerCase()
      return teks.includes('sudah final') || teks.includes('coding sudah final')
    })
  }
  
  function kumpulkanPesanProses(hasil) {
    const pesan = [
      hasil?.pesan,
      hasil?.hasil?.pesan,
      hasil?.hasil?.metadata?.message,
      hasil?.hasil?.raw?.metadata?.message,
    ]
  
    if (Array.isArray(hasil?.tahapan)) {
      ;[...hasil.tahapan].reverse().forEach((tahap) => {
        pesan.push(tahap?.hasil?.pesan)
        pesan.push(tahap?.hasil?.metadata?.message)
        pesan.push(tahap?.hasil?.raw?.metadata?.message)
      })
    }
  
    return pesan.filter(Boolean)
  }
  
  function terapkanHasilGroupingIdrg(hasil) {
    const responseIdrg = ekstrakResponseIdrg(hasil)
    if (!responseIdrg) return null
  
    hasilGroupingIdrg.value = responseIdrg
    if (Array.isArray(responseIdrg.topup) && responseIdrg.topup.length > 0) {
      pilihanTopupIdrg.value = responseIdrg.topup.map((item) => String(item.code)).filter(Boolean)
    } else if (hasil?.aksi === 'grouping_idrg' && Array.isArray(responseIdrg.topup_options)) {
      pilihanTopupIdrg.value = []
    }
    waktuGroupingIdrg.value = waktuIndoLengkap(new Date())
    return responseIdrg
  }
  
  function terapkanHasilGroupingInacbg(hasil) {
    const responseInacbg = ekstrakResponseInacbg(hasil)
    const opsi = ekstrakOpsiSpecialCmg(hasil)
    if (opsi.length > 0) {
      opsiSpecialCmg.value = opsi
      kategoriSpecialCmg.forEach((tipe) => {
        const masihTersedia = opsi.some((item) => item.type === tipe && item.code === pilihanSpecialCmg[tipe])
        if (!masihTersedia) pilihanSpecialCmg[tipe] = ''
      })
    }
    if (!responseInacbg) return null
  
    hasilGroupingInacbg.value = responseInacbg
    if (Array.isArray(responseInacbg.special_cmg)) {
      responseInacbg.special_cmg.forEach((item) => {
        const opsiAktif = cariOpsiSpecialCmg(item, opsiSpecialCmg.value)
        if (opsiAktif) pilihanSpecialCmg[opsiAktif.type] = opsiAktif.code
      })
    }
    waktuGroupingInacbg.value = waktuIndoLengkap(new Date())
    return responseInacbg
  }

  function kodeSpecialCmgKanonik(kode) {
    const nilai = String(kode || '').trim()
    const hasilStage2 = nilai.match(/^([a-z]{2})-(\d{2})-(?:i|ii|iii)(?:-(.+))?$/i)
    const dasar = hasilStage2 ? `${hasilStage2[1]}${hasilStage2[2]}${hasilStage2[3] || ''}` : nilai
    return dasar.replace(/[^a-z0-9]/gi, '').toUpperCase()
  }

  function teksSpecialCmgKanonik(teks) {
    return String(teks || '').replace(/[^a-z0-9]/gi, '').toUpperCase()
  }

  function cariOpsiSpecialCmg(item, daftar = opsiSpecialCmg.value) {
    const tipe = String(item?.type || '').trim()
    const kode = kodeSpecialCmgKanonik(item?.code)
    const deskripsi = teksSpecialCmgKanonik(item?.description)
    return daftar.find((opsi) => {
      if (tipe && opsi.type !== tipe) return false
      return kodeSpecialCmgKanonik(opsi.code) === kode
        || (deskripsi && teksSpecialCmgKanonik(opsi.description) === deskripsi)
    })
  }

  function tambahOpsiSpecialCmg(item) {
    const code = String(item?.code || '').trim()
    const type = String(item?.type || '').trim()
    if (!code || !kategoriSpecialCmg.includes(type)) return
    if (opsiSpecialCmg.value.some((opsi) => opsi.type === type && opsi.code === code)) return
    opsiSpecialCmg.value.push({ code, type, description: String(item?.description || code).trim() })
  }

  function terapkanPilihanSpecialCmgTersimpan(daftar) {
    if (!Array.isArray(daftar)) return
    daftar.forEach((code) => {
      const opsi = cariOpsiSpecialCmg({ code })
      if (opsi) pilihanSpecialCmg[opsi.type] = opsi.code
    })
  }

  function snapshotPilihanSpecialCmg() {
    return Object.fromEntries(kategoriSpecialCmg.map((tipe) => {
      const code = String(pilihanSpecialCmg[tipe] || '').trim()
      const opsi = opsiSpecialCmg.value.find((item) => item.type === tipe && item.code === code)
      return [tipe, { code, opsi }]
    }))
  }

  function pertahankanPilihanSpecialCmg(snapshot) {
    kategoriSpecialCmg.forEach((tipe) => {
      const pilihan = snapshot?.[tipe]
      if (!pilihan?.code) return
      const masihAda = opsiSpecialCmg.value.some((item) => item.type === tipe && item.code === pilihan.code)
      if (!masihAda && pilihan.opsi) opsiSpecialCmg.value.push(pilihan.opsi)
      pilihanSpecialCmg[tipe] = pilihan.code
    })
  }
  
  function terapkanStatusDariDataKlaim(hasil) {
    const dataKlaim = hasil?.hasil?.response?.data || hasil?.hasil?.data?.data || hasil?.hasil?.data
    if (dataKlaim && typeof dataKlaim === 'object') {
      dataKlaimEclaim.value = dataKlaim
      dataKlaimFormDipulihkan = terapkanFormKlaimTersimpan(dataKlaim)
      terapkanStatusHDTersimpan(dataKlaim)
      terapkanApgarTersimpan(dataKlaim.apgar)
      terapkanPersalinanTersimpan(dataKlaim.persalinan)
    }
    const statusIdrg = dataKlaim?.grouper?.response_idrg?.status_cd
    const statusInacbg = dataKlaim?.grouper?.response_inacbg?.status_cd
    const statusKlaim = dataKlaim?.klaim_status_cd
    const statusKemenkes = dataKlaim?.kemenkes_dc_status_cd || dataKlaim?.kemkes_dc_status_cd
    const statusBpjs = dataKlaim?.bpjs_dc_status_cd
    const sudahTerkirim = [statusKemenkes, statusBpjs]
      .some((status) => ['sent', 'terkirim'].includes(String(status || '').toLowerCase()))
    if (sudahTerkirim) {
      pasienTerpilih.value.status_klaim = 'send_claim_individual'
      return
    }
    if (String(statusKlaim || '').toLowerCase() === 'final') {
      pasienTerpilih.value.status_klaim = 'final_claim'
      return
    }
    if (String(statusInacbg || '').toLowerCase() === 'final') {
      pasienTerpilih.value.status_klaim = 'final_inacbg'
      return
    }
    if (String(statusIdrg || '').toLowerCase() === 'final') {
      pasienTerpilih.value.status_klaim = 'final_idrg'
      return
    }
    if (dataKlaim?.grouper?.response_inacbg) {
      pasienTerpilih.value.status_klaim = 'grouping_inacbg'
      return
    }
    if (dataKlaim?.grouper?.response_idrg) {
      pasienTerpilih.value.status_klaim = 'grouping_idrg'
      return
    }
    if (dataKlaim?.tgl_masuk || dataKlaim?.jenis_rawat || dataKlaim?.tarif_rs) {
      pasienTerpilih.value.status_klaim = 'set_claim_data'
    }
  }
  
  function kelasStatusKlaim(status) {
    return normalisasiStatusKlaim(status).replaceAll('_', '-')
  }
  
  function aksiKlaimDaftar(pasien) {
    if (!pasien?.boleh_grouping) {
      if (String(pasien?.status_bayar || '').toLowerCase() !== 'sudah bayar') return 'Belum Closing'
      return pasien?.billing_tersedia ? 'Tarif Kosong' : 'Billing Kosong'
    }
    const status = normalisasiStatusKlaim(pasien?.status_klaim)
    return status && status !== 'belum' ? 'Ulangi' : 'Grouping'
  }
  
  function kelasAksiKlaimDaftar(pasien) {
    return aksiKlaimDaftar(pasien) === 'Ulangi' ? 'warning' : ''
  }

  function tooltipAksiKlaimDaftar(pasien) {
    const aksi = aksiKlaimDaftar(pasien)
    if (aksi === 'Grouping') return 'Mulai menyiapkan data pasien untuk proses coding dan grouping IDRG.'
    if (aksi === 'Ulangi') return 'Buka kembali klaim yang sudah pernah diproses untuk melihat atau melanjutkan tahap berikutnya.'
    if (aksi === 'Belum Closing') return 'Billing belum ditutup. Ubah status pembayaran menjadi Sudah Bayar terlebih dahulu.'
    if (aksi === 'Billing Kosong') return 'Status pembayaran sudah ditutup, tetapi rincian billing pasien belum tersedia.'
    if (aksi === 'Tarif Kosong') return 'Billing tersedia, tetapi total tarif masih kosong. Periksa kembali rincian billing pasien.'
    return pasien?.alasan_tidak_boleh_grouping || ''
  }

  function bolehPilihPasien(pasien) {
    return pasien?.boleh_grouping === true
  }
  
  function labelTanggalPulang(pasien) {
    const tanggalKeluar = pasien?.tgl_keluar || ''
    const statusPulang = pasien?.status_pulang || ''
    if (pasien?.jenis_rawat_data === 'ralan') return tanggalKeluar
    if (!statusPulang || statusPulang === '-') return tanggalKeluar
    return `${tanggalKeluar} - ${statusPulang}`
  }
  
  function labelJenisRawat(pasien) {
    return pasien?.jenis_rawat_data === 'ralan' ? 'Rawat Jalan' : 'Rawat Inap'
  }
  
  function labelDiagnosa(pasien) {
    return pasien?.diagnosa_akhir || pasien?.diagnosa_awal || '-'
  }
  
  function labelCodingDiagnosa(item) {
    const kode = String(item?.kd_diag || item?.kd_penyakit || item?.kode || item?.code || '').trim()
    const nama = String(item?.nm_diag || item?.nama || item?.deskripsi || item?.display || '').trim()
    if (!kode && !nama) return '-'
    return nama ? `${kode || '-'} - ${nama}` : kode
  }
  
  function labelCodingProsedur(item) {
    const kode = String(item?.kd_prosedur || item?.kode || item?.code || '').trim()
    const nama = String(item?.nm_prosedur || item?.nama || item?.deskripsi || item?.display || '').trim()
    if (!kode && !nama) return '-'
    return nama ? `${kode || '-'} - ${nama}` : kode
  }
  
  function ubahCodingDiagnosaInacbg(item, nilai) {
    const [kode, ...nama] = String(nilai || '').split(' - ')
    item.kd_diag = kode.trim().toUpperCase()
    if (nama.length) item.nm_diag = nama.join(' - ').trim()
  }
  
  function ubahCodingProsedurInacbg(item, nilai) {
    const [kode, ...nama] = String(nilai || '').split(' - ')
    item.kd_prosedur = kode.trim().toUpperCase()
    if (nama.length) item.nm_prosedur = nama.join(' - ').trim()
  }
  
  function rupiah(nilai) {
    const angka = Number(nilai || 0)
    return new Intl.NumberFormat('id-ID').format(Number.isNaN(angka) ? 0 : angka)
  }
  
  function ubahTarifRS(key, nilai) {
    const angka = Number(String(nilai || '').replace(/[^\d]/g, ''))
    formTarifRS[key] = Number.isNaN(angka) ? 0 : angka
  }
  
  function labelOpsi(daftar, nilai, fallback = '-') {
    return daftar.find((item) => String(item.value) === String(nilai))?.label || fallback
  }
  
  function tanggalIndo(nilai) {
    if (!nilai) return '-'
    const tanggal = new Date(`${String(nilai).slice(0, 10)}T00:00:00`)
    if (Number.isNaN(tanggal.getTime())) return nilai
    return new Intl.DateTimeFormat('id-ID', {
      day: '2-digit',
      month: 'short',
      year: 'numeric',
    }).format(tanggal).replaceAll('.', '')
  }
  
  function tanggalWaktuIndo(tanggal, jam) {
    return `${tanggalIndo(tanggal)} ${jam || '00:00'}`
  }
  
  function waktuIndoLengkap(nilai) {
    const tanggal = nilai instanceof Date ? nilai : new Date(nilai)
    if (Number.isNaN(tanggal.getTime())) return '-'
    const pad = (n) => String(n).padStart(2, '0')
    return `${tanggalIndo(formatTanggal(tanggal))} ${pad(tanggal.getHours())}:${pad(tanggal.getMinutes())}`
  }
  
  function ambilNilai(data, daftarKey, fallback = '-') {
    for (const key of daftarKey) {
      const nilai = data?.[key]
      if (nilai !== undefined && nilai !== null && String(nilai).trim() !== '') return nilai
    }
    return fallback
  }
  
  function ambilRupiahGrouping(data, daftarKey) {
    const nilai = ambilNilai(data, daftarKey, '')
    if (nilai === '') return '-'
    if (typeof nilai === 'string' && nilai.toLowerCase().includes('rp')) return nilai
    return `Rp ${rupiah(String(nilai).replace(/[^\d.-]/g, ''))}`
  }
  
  function angkaDariNilai(nilai) {
    if (nilai === null || nilai === undefined || nilai === '-') return 0
    const angka = Number(String(nilai).replace(/[^\d.-]/g, ''))
    return Number.isNaN(angka) ? 0 : angka
  }
  
  function daftarSpecialCmgTampil(data) {
    const daftarAktif = Array.isArray(data?.special_cmg) ? data.special_cmg : []
    const kategori = ['Special Procedure', 'Special Prosthesis', 'Special Investigation', 'Special Drug']
  
    return kategori.map((tipe) => {
      const aktif = daftarAktif.find((item) => item.type === tipe)
      const kodeDipilih = String(pilihanSpecialCmg[tipe] || '').trim()
      const opsiDipilih = opsiSpecialCmg.value.find((item) => item.type === tipe && item.code === kodeDipilih)
      return {
        type: tipe,
        code: aktif?.code || kodeDipilih || '-',
        description: aktif?.description || opsiDipilih?.description || 'None',
        tariff: angkaDariNilai(aktif?.tariff),
      }
    })
  }
  
  function formatBobotGrouping(nilai) {
    if (nilai === '-' || nilai === '' || nilai === null || nilai === undefined) return '-'
    const angka = Number(String(nilai).replace(',', '.'))
    if (Number.isNaN(angka)) return nilai
    return angka.toLocaleString('en-US', {
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    })
  }
  
  function ekstrakResponseIdrg(hasil) {
    const daftarKandidat = [
      hasil,
      hasil?.hasil,
      hasil?.hasil?.raw,
      hasil?.hasil?.data,
      hasil?.hasil?.response,
      hasil?.hasil?.response?.data,
      hasil?.hasil?.response?.data?.grouper,
    ]
  
    if (Array.isArray(hasil?.tahapan)) {
      ;[...hasil.tahapan].reverse().forEach((tahap) => {
        daftarKandidat.push(tahap?.hasil)
        daftarKandidat.push(tahap?.hasil?.raw)
        daftarKandidat.push(tahap?.hasil?.data)
        daftarKandidat.push(tahap?.hasil?.response)
        daftarKandidat.push(tahap?.hasil?.response?.data)
        daftarKandidat.push(tahap?.hasil?.response?.data?.grouper)
      })
    }
  
    for (const kandidat of daftarKandidat) {
      const responseIdrg = kandidat?.response_idrg || kandidat?.grouper?.response_idrg
      if (responseIdrg) return responseIdrg
    }
  
    return null
  }

  function ekstrakErrorTopupIdrg(hasil) {
    const kandidat = [hasil, hasil?.hasil, hasil?.hasil?.raw]
    if (Array.isArray(hasil?.tahapan)) {
      hasil.tahapan.forEach((tahap) => kandidat.push(tahap?.hasil, tahap?.hasil?.raw))
    }
    for (const item of kandidat) {
      if (Array.isArray(item?.topup_error)) return item.topup_error
    }
    return []
  }
  
  function ekstrakResponseInacbg(hasil) {
    const daftarKandidat = [
      hasil,
      hasil?.hasil,
      hasil?.hasil?.raw,
      hasil?.hasil?.data,
      hasil?.hasil?.response,
      hasil?.hasil?.response?.data,
      hasil?.hasil?.response?.data?.grouper,
    ]
  
    if (Array.isArray(hasil?.tahapan)) {
      ;[...hasil.tahapan].reverse().forEach((tahap) => {
        daftarKandidat.push(tahap?.hasil)
        daftarKandidat.push(tahap?.hasil?.raw)
        daftarKandidat.push(tahap?.hasil?.data)
        daftarKandidat.push(tahap?.hasil?.response)
        daftarKandidat.push(tahap?.hasil?.response?.data)
        daftarKandidat.push(tahap?.hasil?.response?.data?.grouper)
      })
    }
  
    for (const kandidat of daftarKandidat) {
      const responseInacbg = kandidat?.response_inacbg || kandidat?.grouper?.response_inacbg
      if (responseInacbg) return responseInacbg
    }
  
    return null
  }
  
  function ekstrakOpsiSpecialCmg(hasil) {
    const daftarKandidat = [
      hasil,
      hasil?.hasil,
      hasil?.hasil?.raw,
      hasil?.hasil?.data,
      hasil?.hasil?.response,
      hasil?.hasil?.response?.data,
      dataKlaimEclaim.value,
      dataKlaimEclaim.value?.grouper,
    ]
  
    const daftarTahapan = [
      ...(Array.isArray(hasil?.tahapan) ? hasil.tahapan : []),
      ...(Array.isArray(hasil?.hasil?.tahapan) ? hasil.hasil.tahapan : []),
    ]
    daftarTahapan.forEach((tahap) => {
      daftarKandidat.push(tahap?.hasil)
      daftarKandidat.push(tahap?.hasil?.raw)
      daftarKandidat.push(tahap?.hasil?.data)
      daftarKandidat.push(tahap?.hasil?.response)
      daftarKandidat.push(tahap?.hasil?.response?.data)
    })
  
    const hasilOpsi = new Map()
    daftarKandidat.forEach((kandidat) => {
      const sumber = [
        kandidat?.special_cmg_option,
        kandidat?.data?.special_cmg_option,
        kandidat?.response?.special_cmg_option,
        kandidat?.grouper?.special_cmg_option,
        kandidat?.response_inacbg?.special_cmg_option,
        kandidat?.data?.response_inacbg?.special_cmg_option,
        kandidat?.response?.response_inacbg?.special_cmg_option,
        kandidat?.grouper?.response_inacbg?.special_cmg_option,
      ]
      sumber.forEach((daftar) => {
        if (!Array.isArray(daftar)) return
        daftar.forEach((item) => {
          const code = String(item?.code || '').trim()
          const type = String(item?.type || '').trim()
          if (!code || !kategoriSpecialCmg.includes(type)) return
          hasilOpsi.set(`${type}:${code}`, {
            code,
            type,
            description: String(item?.description || code).trim(),
          })
        })
      })
    })
  
    return [...hasilOpsi.values()]
  }
  
  function tipeKlaim() {
    return formKlaim.jenis_rawat === '1' ? 'RI' : 'RJ'
  }
  
  function umurPasien() {
    const lahir = new Date(`${pasienTerpilih.value?.tgl_lahir || ''}T00:00:00`)
    const rawat = new Date(`${formKlaim.tgl_masuk || hariIni}T00:00:00`)
    if (Number.isNaN(lahir.getTime()) || Number.isNaN(rawat.getTime())) return '-'
  
    let umur = rawat.getFullYear() - lahir.getFullYear()
    const belumUlangTahun = rawat.getMonth() < lahir.getMonth() || (rawat.getMonth() === lahir.getMonth() && rawat.getDate() < lahir.getDate())
    if (belumUlangTahun) umur -= 1
    return `${Math.max(umur, 0)} tahun`
  }
  
  function losHari() {
    const masuk = new Date(`${formKlaim.tgl_masuk || ''}T00:00:00`)
    const pulang = new Date(`${formKlaim.tgl_pulang || formKlaim.tgl_masuk || ''}T00:00:00`)
    if (Number.isNaN(masuk.getTime()) || Number.isNaN(pulang.getTime())) return '-'
  
    const selisih = Math.floor((pulang - masuk) / 86400000) + 1
    return `${Math.max(selisih, 1)} hari`
  }
  
  function tanggalJamKlaim(tanggal, jam) {
    if (!tanggal) return null
    let waktu = jam || '00:00'
    if (waktu.length === 5) waktu = `${waktu}:00`
    const hasil = new Date(`${tanggal}T${waktu}`)
    return Number.isNaN(hasil.getTime()) ? null : hasil
  }
  
  function losJam() {
    const masuk = tanggalJamKlaim(formKlaim.tgl_masuk, formKlaim.jam_masuk)
    const pulang = tanggalJamKlaim(formKlaim.tgl_pulang || formKlaim.tgl_masuk, formKlaim.jam_pulang)
    if (!masuk || !pulang) return '( - jam )'
  
    const totalMenit = Math.max(0, Math.round((pulang - masuk) / 60000))
    const jam = Math.floor(totalMenit / 60)
    const menit = String(totalMenit % 60).padStart(2, '0')
    return `( ${jam}:${menit} jam )`
  }
  
  function totalTarifRS() {
    return daftarTarifRS.value.reduce((total, item) => total + (Number(item.nilai || 0) || 0), 0)
  }
  
  function tarifKosong() {
    return definisiTarifRS.reduce((hasil, [key]) => {
      hasil[key] = 0
      return hasil
    }, {})
  }
  
  function isiFormKlaim(pasien) {
    dataKlaimFormDipulihkan = false
    const tanggalMasuk = pasien?.tgl_masuk || hariIni
    const tanggalPulang = pasien?.tgl_keluar || tanggalMasuk
    formKlaim.jaminan = 'JKN'
    formKlaim.nomor_kartu_t = 'kartu_jkn'
    formKlaim.cob_cd = '0'
    formKlaim.jenis_rawat = pasien?.jenis_rawat_data === 'ralan' ? '2' : '1'
    formKlaim.kelas_rawat = String(pasien?.kelas_rawat || '3')
    formKlaim.tgl_masuk = tanggalMasuk
    formKlaim.jam_masuk = '08:00'
    formKlaim.tgl_pulang = tanggalPulang
    formKlaim.jam_pulang = '09:00'
    formKlaim.cara_masuk = 'gp'
    formKlaim.discharge_status = statusPulangEklaim(pasien?.status_pulang)
    formKlaim.adl_sub_acute = '0'
    formKlaim.adl_chronic = '0'
    formKlaim.birth_weight = '0'
    formKlaim.sistole = '110'
    formKlaim.diastole = '60'
    formKlaim.pasien_hd = false
    formKlaim.dializer_single_use = '1'
    formKlaim.kantong_darah = '0'
    formKlaim.alteplase_ind = '0'
    formKlaim.icu_indikator = false
    formKlaim.icu_los = '0'
    formKlaim.ventilator_use_ind = false
    formKlaim.ventilator_hour = '0'
    formKlaim.ventilator_start_dttm = ''
    formKlaim.ventilator_stop_dttm = ''
    formKlaim.upgrade_class_ind = false
    formKlaim.upgrade_class_class = ''
    formKlaim.upgrade_class_los = '0'
    formKlaim.upgrade_class_payor = 'peserta'
    formKlaim.add_payment_pct = '0'
    formKlaim.tarif_poli_eks = '0'
    formKlaim.topup_codes = ''
    formKlaim.nama_dokter = pasien?.nm_dokter || '-'
    formKlaim.kode_tarif = 'BP'
    formKlaim.pasien_tb = false
    formKlaim.nomor_register_sitb = ''
    formKlaim.tarif_dikonfirmasi = true
  
    const tarif = pasien?.tarif_rs || {}
    definisiTarifRS.forEach(([key]) => {
      formTarifRS[key] = Number(tarif[key] || 0)
    })
  
    formKlaim.tampilkan_apgar = false
    formKlaim.apgar = buatApgarKosong()
    modalApgar.value = false
    formKlaim.tampilkan_persalinan = false
    formKlaim.persalinan = buatPersalinanKosong()
    modalPersalinan.value = false
  }
  
  function statusPulangEklaim(status) {
    const nilai = String(status || '').toLowerCase()
    if (nilai.includes('rujuk')) return '2'
    if (nilai.includes('paksa') || nilai.includes('aps') || nilai.includes('permintaan sendiri')) return '3'
    if (nilai.includes('meninggal')) return '4'
    if (nilai.includes('lain')) return '5'
    return '1'
  }
  
  function stringDiagnosaKlaim(daftar = diagnosa.value) {
    return daftar
      .map((item) => String(item.kd_diag || item.kd_penyakit || item.kode || item.code || '').trim())
      .filter(Boolean)
      .join('#')
  }
  
  function stringProsedurKlaim(daftar = prosedur.value) {
    return daftar
      .map((item) => {
        const kode = String(item.kd_prosedur || item.kode || item.code || '').trim()
        if (!kode) return ''
        const jumlah = Number(item.multiplicity || item.jumlah || 1)
        return jumlah > 1 ? `${kode}+${jumlah}` : kode
      })
      .filter(Boolean)
      .join('#')
  }
  
  function payloadKlaim(aksi = '') {
    const payload = { ...formKlaim, tarif_rs: { ...formTarifRS } }
    if (!payload.pasien_hd) delete payload.dializer_single_use
    if (!payload.tampilkan_apgar) delete payload.apgar
    if (!payload.tampilkan_persalinan) delete payload.persalinan
    payload.ventilator_start_dttm = formatTanggalWaktu(payload.ventilator_start_dttm)
    payload.ventilator_stop_dttm = formatTanggalWaktu(payload.ventilator_stop_dttm)
    const memakaiCodingInacbg = String(aksi).startsWith('grouping_inacbg')
    payload.diagnosa = memakaiCodingInacbg ? stringDiagnosaKlaim(diagnosaInacbg.value) : stringDiagnosaKlaim()
    payload.prosedur = memakaiCodingInacbg ? (stringProsedurKlaim(prosedurInacbg.value) || '#') : stringProsedurKlaim()
    if (memakaiCodingInacbg) {
      payload.special_cmg = kategoriSpecialCmg
        .map((tipe) => String(pilihanSpecialCmg[tipe] || '').trim())
        .filter(Boolean)
        .join('#') || '#'
    }
    if (aksi === 'grouping_idrg') payload.topup_codes = ''
    if (aksi === 'grouping_idrg_stage_2') payload.topup_codes = pilihanTopupIdrg.value.join('#')
    return payload
  }
  return {
    loadingDaftar,
    loadingDetail,
    loadingCodingIdrg,
    loadingCodingInacbg,
    loadingProses,
    loadingImportInacbg,
    loadingNewClaimOtomatis,
    loadingPencarian,
    pasienTerpilih,
    menuSidebarAktif,
    tabAktif,
    sidebarTertutup,
    diagnosa,
    prosedur,
    diagnosaInacbg,
    prosedurInacbg,
    pilihanSpecialCmg,
    modalApgar,
    draftApgar,
    komponenApgar,
    opsiSkorApgar,
    modalPersalinan,
    draftPersalinan,
    jumlahDeliveryPersalinan,
    opsiOnsetKontraksi,
    opsiDializer,
    daftarPasien,
    paginasi,
    filter,
    formKlaim,
    menuSidebar,
    opsiJenisRawat,
    opsiStatusBayar,
    opsiKelasRawat,
    opsiKelasPelayanan,
    opsiCaraMasuk,
    opsiCaraPulang,
    opsiCob,
    opsiKodeTarif,
    formTarifRS,
    tanggalFilter,
    daftarTarifRS,
    responseIdrgTerakhir,
    responseInacbgTerakhir,
    opsiTopupIdrg,
    pilihanTopupIdrg,
    errorTopupIdrg,
    topupIdrgTerpasang,
    bisaProsesTopupIdrg,
    idrgBisaFinal,
    errorTopupUntuk,
    totalApgar,
    apgarLengkap,
    bukaModalApgar,
    ubahStatusApgar,
    batalApgar,
    simpanApgar,
    persalinanLengkap,
    bukaModalPersalinan,
    ubahStatusPersalinan,
    batalPersalinan,
    simpanPersalinan,
    ubahStatusPasienHD,
    idrgSudahFinal,
    bolehBukaIdrg,
    bolehBukaInacbg,
    idrgBisaEditUlang,
    inacbgSudahFinal,
    sedangEditGroupingInacbg,
    inacbgGroupingTerkunci,
    inacbgHasilGroupingSiap,
    inacbgBisaFinal,
    klaimSudahTerkirim,
    klaimSudahFinal,
    inacbgBisaEditUlang,
    idrgGroupingFinal,
    inacbgGroupingFinal,
    hasilGroupingIdrgTabel,
    hasilGroupingInacbgTabel,
    opsiSpecialCmgPerKategori,
    adaOpsiSpecialCmg,
    inacbgGroupingGagal,
    idrgGroupingGagal,
    idrgGroupingValid,
    codingIdrgTidakValid,
    terapkanFilter,
    gantiHalaman,
    toggleSidebar,
    pilihPasien,
    pilihMenuSidebar,
    muatCodingPasien,
    hapusDiagnosa,
    hapusProsedur,
    tambahDiagnosa,
    tambahProsedur,
    searchHasilDiagnosa,
    activeSubstitusiDiagnosa,
    substitusiKeyword,
    searchHasilProsedur,
    activeSubstitusiProsedur,
    searchHasilDiagnosaInacbg,
    searchHasilProsedurInacbg,
    validasiInputDiagnosa,
    validasiInputProsedur,
    validasiInputDiagnosaInacbg,
    validasiInputProsedurInacbg,
    substitusiDiagnosaInacbg,
    substitusiProsedurInacbg,
    activeSubstitusiDiagnosaInacbg,
    activeSubstitusiProsedurInacbg,
    muatCodingIdrg,
    onSearchProsedur,
    applySubstitusiProsedur,
    onSearchDiagnosa,
    applySubstitusi,
    setPrimaryDiagnosa,
    tambahSettingProsedur,
    bukaEditorDiagnosa,
    bukaEditorProsedur,
    batalEditorDiagnosa,
    batalEditorProsedur,
    pilihTabDetail,
    muatCodingInacbg,
    importIdrgKeInacbg,
    onSearchDiagnosaInacbg,
    onSearchProsedurInacbg,
    terapkanSubstitusiDiagnosaInacbg,
    terapkanSubstitusiProsedurInacbg,
    hapusDiagnosaInacbg,
    hapusProsedurInacbg,
    tambahDiagnosaInacbg,
    tambahProsedurInacbg,
    setPrimaryDiagnosaInacbg,
    bukaEditorDiagnosaInacbg,
    bukaEditorProsedurInacbg,
    batalEditorDiagnosaInacbg,
    batalEditorProsedurInacbg,
    bukaEditGroupingInacbg,
    jalankanProses,
    parseTanggal,
    formatTanggal,
    parseWaktu,
    formatWaktu,
    labelJenisKelamin,
    statusKlaimLabel,
    statusKlaimHeader,
    kelasStatusKlaim,
    aksiKlaimDaftar,
    kelasAksiKlaimDaftar,
    tooltipAksiKlaimDaftar,
    bolehPilihPasien,
    labelTanggalPulang,
    labelJenisRawat,
    labelDiagnosa,
    rupiah,
    ubahTarifRS,
    tanggalIndo,
    tipeKlaim,
    umurPasien,
    losHari,
    losJam,
    totalTarifRS,
  }
}
