<script setup lang="ts">
// @ts-nocheck -- migrasi TypeScript bertahap; kontrak data modul lama belum sepenuhnya bertipe.
import * as LucideIcons from '@lucide/vue'
import { computed, ref, watch } from 'vue'
import PatientIdentityHeader from './PatientIdentityHeader.vue'
import FormInput from '../Ui/FormInput.vue'
import CpptPage from '../../Pages/RawatInap/Cppt/CpptPage.vue'
import SbarPage from '../../Pages/RawatInap/Sbar/SbarPage.vue'
import PenangananDokterPetugasPage from '../../Pages/Pasien/PenangananDokterPetugas/PenangananDokterPetugasPage.vue'
import PermintaanRadiologiPage from '../../Pages/Pasien/PermintaanRadiologi/PermintaanRadiologiPage.vue'
import PermintaanLaboratoriumPage from '../../Pages/Pasien/PermintaanLaboratorium/PermintaanLaboratoriumPage.vue'
import RiwayatPerawatanPage from '../../Pages/Pasien/RiwayatPerawatan/RiwayatPerawatanPage.vue'
import TriaseIgdPage from '../../Pages/IGD/TriaseIgd/TriaseIgdPage.vue'
import AwalKeperawatanIgdPage from '../../Pages/IGD/AwalKeperawatanIgd/AwalKeperawatanIgdPage.vue'
import ResumePasienRanapPage from '../../Pages/RawatInap/ResumePasienRanap/ResumePasienRanapPage.vue'
import EwsRanapPage from '../../Pages/RawatInap/EwsRanap/EwsRanapPage.vue'
import ResumePasienRalanPage from '../../Pages/RawatJalan/ResumePasienRalan/ResumePasienRalanPage.vue'
import DiagnosaPasienPage from '../../Pages/Pasien/DiagnosaPasien/DiagnosaPasienPage.vue'
import AwalMedisUmumPage from '../../Pages/RawatJalan/AwalMedisUmum/AwalMedisUmumPage.vue'
import AwalMedisRanapPage from '../../Pages/RawatInap/AwalMedisRanap/AwalMedisRanapPage.vue'
import AwalMedisIgdPage from '../../Pages/IGD/AwalMedisIgd/AwalMedisIgdPage.vue'
import InputResepPage from '../../Pages/Pasien/InputResep/InputResepPage.vue'
import CopyResepPage from '../../Pages/Pasien/CopyResep/CopyResepPage.vue'
import BerkasDigitalPage from '../../Pages/Pasien/BerkasDigital/BerkasDigitalPage.vue'
import ImplementasiKeperawatanPage from '../../Pages/RawatInap/ImplementasiKeperawatan/ImplementasiKeperawatanPage.vue'
import VentilatorPage from '../../Pages/RawatInap/Ventilator/VentilatorPage.vue'
import RujukanInternalPage from '../../Pages/Pasien/RujukanInternal/RujukanInternalPage.vue'
import ChecklistPreOperasiPage from '../../Pages/Pasien/ChecklistPreOperasi/ChecklistPreOperasiPage.vue'
import TabOperasiPage from '../../Pages/Pasien/JadwalOperasi/TabOperasiPage.vue'
import RisikoJatuhDewasaPage from '../../Pages/Pasien/RisikoJatuhDewasa/RisikoJatuhDewasaPage.vue'
import RisikoJatuhAnakPage from '../../Pages/Pasien/RisikoJatuhAnak/RisikoJatuhAnakPage.vue'
import ObservasiRanapPage from '../../Pages/RawatInap/ObservasiRanap/ObservasiRanapPage.vue'
import PewsAnakPage from '../../Pages/RawatInap/PewsAnak/PewsAnakPage.vue'
import NewsAnakPage from '../../Pages/RawatInap/NewsAnak/NewsAnakPage.vue'
import DataHaisPage from '../../Pages/RawatInap/DataHais/DataHaisPage.vue'
import PerencanaanPemulanganPage from '../../Pages/RawatInap/PerencanaanPemulangan/PerencanaanPemulanganPage.vue'
import KardeksPage from '../../Pages/RawatInap/Kardeks/KardeksPage.vue'
import RingkasanPage from '../../Pages/Pasien/Ringkasan/RingkasanPage.vue'
import EdukasiPasienPage from '../../Pages/RawatInap/EdukasiPasien/EdukasiPasienPage.vue'
import CatatanPasienPage from '../../Pages/Pasien/CatatanPasien/CatatanPasienPage.vue'

const { ArrowLeft, LayoutDashboard, PanelLeftClose, PanelLeftOpen, Search, ShieldX, WifiOff } = LucideIcons

const props = defineProps({
  moduleName: { type: String, required: true },
  patient: { type: Object, required: true },
  sidebar: { type: Array, default: () => [] },
  sidebarLoading: Boolean,
  sidebarError: { type: String, default: '' },
  token: { type: String, required: true },
})

const emit = defineEmits(['back'])
const kodeSidebarAktif = ref('ringkasan')
const pencarianSidebar = ref('')
const sidebarCollapsed = ref(localStorage.getItem('sirapi.patient_sidebar.collapsed') === '1')
const copyResepDraft = ref(null)

function kunciSidebarAktif() {
  const nomorRawat = String(props.patient?.no_rawat || '').trim()
  if (!nomorRawat || !props.moduleName) return ''
  return `sirapi.patient_sidebar.active.${props.moduleName}.${nomorRawat}`
}

function pulihkanSidebarAktif() {
  if (!aksesSidebarTersedia.value) {
    kodeSidebarAktif.value = ''
    return
  }

  const kunci = kunciSidebarAktif()
  const tersimpan = kunci ? localStorage.getItem(kunci) : ''
  kodeSidebarAktif.value = daftarSidebarAktif.value.some((item) => item.kode === tersimpan)
    ? tersimpan
    : 'ringkasan'
}

const halamanSidebar = {
  sbar: SbarPage,
  lanjutan_risiko_jatuh_dewasa: RisikoJatuhDewasaPage,
  lanjutan_risiko_jatuh_anak: RisikoJatuhAnakPage,
  observasi_ranap: ObservasiRanapPage,
  pews_anak: PewsAnakPage,
  news_anak: NewsAnakPage,
  data_hais: DataHaisPage,
  perencanaan_pemulangan: PerencanaanPemulanganPage,
  kardeks: KardeksPage,
  edukasi_pasien: EdukasiPasienPage,
  jadwal_operasi: TabOperasiPage,
  checklist_pre_operasi: ChecklistPreOperasiPage,
  cppt_soap: CpptPage,
  penanganan_dokter_petugas: PenangananDokterPetugasPage,
  permintaan_radiologi: PermintaanRadiologiPage,
  permintaan_laboratorium: PermintaanLaboratoriumPage,
  riwayat_perawatan: RiwayatPerawatanPage,
  triase_igd: TriaseIgdPage,
  awal_keperawatan_igd: AwalKeperawatanIgdPage,
  ews_ranap: EwsRanapPage,
  diagnosa: DiagnosaPasienPage,
  awal_medis_igd: AwalMedisIgdPage,
  sidebar_0031: AwalMedisUmumPage,
  input_resep: InputResepPage,
  copy_resep: CopyResepPage,
  sidebar_0007: CopyResepPage,
  berkas_digital: BerkasDigitalPage,
  implementasi_keperawatan: ImplementasiKeperawatanPage,
  ventilator: VentilatorPage,
  rujukan_internal_poli: RujukanInternalPage,
  rujukan_internal_ranap: RujukanInternalPage,
  catatan_pasien: CatatanPasienPage,
}

const daftarSidebarAktif = computed(() => {
  const sumberModul = props.sidebar.filter((item) => {
    if (item.kode === 'sbar' && props.moduleName !== 'Rawat Inap') return false
    if (item.kode === 'rujukan_internal_poli' && !['Rawat Jalan', 'IGD/UGD'].includes(props.moduleName)) return false
    if (item.kode === 'rujukan_internal_ranap' && props.moduleName !== 'Rawat Inap') return false
    const daftarModul = Array.isArray(item.daftar_modul) ? item.daftar_modul : []
    return item.kode && daftarModul.includes(props.moduleName)
  })
  if (sumberModul.length === 0) return []

  const daftar = [{ kode: 'ringkasan', nama: 'Ringkasan', ikon: 'LayoutDashboard' }]
  const kodeTerpakai = new Set(['ringkasan'])
  sumberModul.forEach((item) => {
    if (kodeTerpakai.has(item.kode)) return
    kodeTerpakai.add(item.kode)
    daftar.push(item)
  })

  return daftar.map((item) => ({
    ...item,
    iconComponent: LucideIcons[item.ikon] || LayoutDashboard,
  }))
})

const aksesSidebarTersedia = computed(() => !props.sidebarLoading && !props.sidebarError && daftarSidebarAktif.value.length > 0)
const statusSidebar = computed(() => {
  if (props.sidebarLoading) return { judul: 'Memeriksa akses sidebar', pesan: 'Mohon tunggu sebentar.', ikon: Search }
  if (props.sidebarError) return { judul: 'Koneksi jaringan bermasalah', pesan: 'Daftar sidebar pasien tidak dapat dimuat. Silakan kembali dan coba lagi.', ikon: WifiOff }
  return { judul: 'Tidak memiliki akses', pesan: 'Akun Anda belum memiliki akses ke menu pelayanan pasien ini.', ikon: ShieldX }
})

const daftarSidebarTersaring = computed(() => {
  const kata = pencarianSidebar.value.trim().toLowerCase()
  if (!kata) return daftarSidebarAktif.value
  return daftarSidebarAktif.value.filter((item) => item.nama.toLowerCase().includes(kata))
})

const sidebarAktif = computed(() => daftarSidebarAktif.value.find((item) => item.kode === kodeSidebarAktif.value))
const komponenSidebarAktif = computed(() => {
  if (kodeSidebarAktif.value === 'sidebar_0031') {
    return props.moduleName === 'Rawat Inap' ? AwalMedisRanapPage : AwalMedisUmumPage
  }
  if (kodeSidebarAktif.value === 'resume_pasien') {
    return props.moduleName === 'Rawat Inap' ? ResumePasienRanapPage : ResumePasienRalanPage
  }
  return halamanSidebar[kodeSidebarAktif.value] || null
})
const propertiHalamanAktif = computed(() => {
  const properti = { token: props.token, patient: props.patient }
  if (kodeSidebarAktif.value === 'jadwal_operasi') {
    properti.moduleName = props.moduleName
    properti.kodeSidebar = daftarSidebarAktif.value.map(item => item.kode)
  }
  if (['cppt_soap', 'penanganan_dokter_petugas'].includes(kodeSidebarAktif.value)) {
    properti.jenisRawat = props.moduleName === 'Rawat Inap' ? 'ranap' : 'ralan'
    properti.namaModul = props.moduleName
  }
  if (kodeSidebarAktif.value === 'diagnosa') properti.moduleName = props.moduleName
  if (kodeSidebarAktif.value === 'catatan_pasien') properti.moduleName = props.moduleName
  if (['rujukan_internal_poli', 'rujukan_internal_ranap'].includes(kodeSidebarAktif.value)) properti.moduleName = props.moduleName
  if (['input_resep', 'copy_resep', 'sidebar_0007'].includes(kodeSidebarAktif.value)) properti.moduleName = props.moduleName
  if (kodeSidebarAktif.value === 'input_resep') properti.copiedResep = copyResepDraft.value
  return properti
})

function bukaDariRingkasan(kode: string) {
  if (aksesSidebarTersedia.value && daftarSidebarAktif.value.some(item => item.kode === kode)) {
    kodeSidebarAktif.value = kode
  }
}

function toggleSidebar() {
  sidebarCollapsed.value = !sidebarCollapsed.value
}

function terimaCopyResep(payload) {
  copyResepDraft.value = { ...payload, copied_at: Date.now() }
  kodeSidebarAktif.value = 'input_resep'
}

watch(sidebarCollapsed, (collapsed) => {
  localStorage.setItem('sirapi.patient_sidebar.collapsed', collapsed ? '1' : '0')
})

watch(() => props.patient.no_rawat, () => {
  pencarianSidebar.value = ''
  copyResepDraft.value = null
})

watch(
  [
    () => props.patient.no_rawat,
    () => props.moduleName,
    () => daftarSidebarAktif.value.map((item) => item.kode).join('|'),
    aksesSidebarTersedia,
  ],
  pulihkanSidebarAktif,
  { immediate: true },
)

watch(kodeSidebarAktif, (kode) => {
  const kunci = kunciSidebarAktif()
  if (!kunci || !kode || !daftarSidebarAktif.value.some((item) => item.kode === kode)) return
  localStorage.setItem(kunci, kode)
})
</script>

<template>
  <section class="patient-workspace" :class="{ collapsed: sidebarCollapsed }">
    <aside class="patient-workspace-sidebar">
      <div class="patient-workspace-sidebar-tools">
        <button
          type="button"
          title="Kembali ke daftar pasien"
          aria-label="Kembali ke daftar pasien"
          @click="emit('back')"
        >
          <ArrowLeft :size="17" />
          <span>Daftar Pasien</span>
        </button>
        <button
          type="button"
          :title="sidebarCollapsed ? 'Besarkan sidebar' : 'Perkecil sidebar'"
          :aria-label="sidebarCollapsed ? 'Besarkan sidebar' : 'Perkecil sidebar'"
          :aria-expanded="!sidebarCollapsed"
          @click="toggleSidebar"
        >
          <PanelLeftOpen v-if="sidebarCollapsed" :size="18" />
          <PanelLeftClose v-else :size="18" />
        </button>
      </div>

      <FormInput
        v-if="aksesSidebarTersedia"
        v-model="pencarianSidebar"
        class="patient-navigation-search"
        label="Menu pelayanan"
        type="search"
        placeholder="Cari menu pelayanan..."
      />

      <nav v-if="aksesSidebarTersedia" class="patient-workspace-menu" aria-label="Menu pelayanan pasien">
        <button
          v-for="item in daftarSidebarTersaring"
          :key="item.kode"
          type="button"
          :class="{ active: kodeSidebarAktif === item.kode }"
          :title="item.nama"
          :aria-label="item.nama"
          :aria-current="kodeSidebarAktif === item.kode ? 'page' : undefined"
          @click="kodeSidebarAktif = item.kode"
        >
          <i><component :is="item.iconComponent" :size="17" /></i>
          <span>{{ item.nama }}</span>
        </button>
        <p v-if="daftarSidebarTersaring.length === 0" role="status">Menu tidak ditemukan. Coba kata lain.</p>
      </nav>

      <div v-else class="patient-workspace-menu-state">
        <i><component :is="statusSidebar.ikon" :size="22" /></i>
        <strong>{{ statusSidebar.judul }}</strong>
        <p>{{ statusSidebar.pesan }}</p>
      </div>
    </aside>

    <main class="patient-workspace-content">
      <section v-if="!aksesSidebarTersedia" class="patient-workspace-access-state" role="status">
        <i><component :is="statusSidebar.ikon" :size="34" /></i>
        <span>Akses Pelayanan Pasien</span>
        <h3>{{ statusSidebar.judul }}</h3>
        <p>{{ statusSidebar.pesan }}</p>
      </section>

      <template v-else>
        <PatientIdentityHeader
          :active-section="sidebarAktif?.nama || 'Ringkasan'"
          :module-name="moduleName"
          :patient="patient"
        />

        <RingkasanPage
          v-if="kodeSidebarAktif === 'ringkasan'"
          :token="token"
          :patient="patient"
          :module-name="moduleName"
          :kode-sidebar="daftarSidebarAktif.map(item => item.kode)"
          @buka="bukaDariRingkasan"
        />

        <component
          :is="komponenSidebarAktif"
          v-else-if="komponenSidebarAktif"
          v-bind="propertiHalamanAktif"
          @copy-resep="terimaCopyResep"
        />

        <section v-else class="patient-workspace-placeholder">
          <component :is="sidebarAktif?.iconComponent || LayoutDashboard" :size="32" />
          <span>Sidebar Pasien</span>
          <h3>{{ sidebarAktif?.nama }}</h3>
          <p>
            Ruang kerja {{ sidebarAktif?.nama }} untuk pasien ini sudah disiapkan.
            Form dan prosesnya akan dipindahkan bertahap dari SIMRS lama.
          </p>
        </section>
      </template>
    </main>
  </section>
</template>

<style src="./patient-workspace.css" scoped></style>
