<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { AlertTriangle, ArrowUpRight, Ban, CheckCircle2, Eye, ListFilter, Play, Plus, RefreshCw, RotateCcw, Search, Trash2, Upload, Volume2, VolumeX, X } from '@lucide/vue'
import Column from 'primevue/column'
import DataTable from '../../../Components/Ui/DataTable.vue'
import FormInput from '../../../Components/Ui/FormInput.vue'

const props = defineProps<{
  farmasi: any
}>()

function formatStokDepo(stok: number): string {
  return Number(stok || 0).toFixed(2).replace(/\.00$/, '')
}

function isNonFornas(kategori?: string): boolean {
  return String(kategori || '').trim().toLowerCase().includes('non')
}

function formatLabelFornas(kategori?: string): string {
  const nilai = String(kategori || '').trim()
  if (!nilai) return '-'
  if (nilai.toLowerCase().includes('non')) return 'Non-Fornas'
  if (nilai.toLowerCase() === 'fornas') return 'Fornas'
  return nilai
}

function isBpjsKesehatan(caraBayar?: string): boolean {
  const bayar = String(caraBayar || '').trim().toLowerCase()
  return bayar.includes('bpjs') && !bayar.includes('ketenagakerjaan')
}

function sepJikaBpjs(caraBayar?: string, noSep?: string): string {
  const sep = String(noSep || '').trim()
  if (!isBpjsKesehatan(caraBayar) || !sep || sep === '-') return ''
  return sep
}

const bisaDiedit = computed(() => props.farmasi.permintaanTerpilih?.status === 'Belum Terlayani')

const perluPeringatanSep = computed(() => {
  const item = props.farmasi.permintaanTerpilih
  if (!item || !bisaDiedit.value) return false
  const jenis = String(item.jenis_pelayanan || '').trim().toUpperCase()
  if (jenis === 'IGD') return false
  return isBpjsKesehatan(item.cara_bayar) && !sepJikaBpjs(item.cara_bayar, item.no_sep)
})

const totalItemAktif = computed(() => {
  const nonRacik = (props.farmasi.obatTelaah || []).filter((item: any) => Number(item.jml) > 0).length
  const racik = (props.farmasi.racikanTelaah || []).filter(
    (rc: any) => Number(rc.jml_dr) > 0 && (rc.detail || []).some((det: any) => Number(det.jml) > 0),
  ).length
  return nonRacik + racik
})

const kodeRealisasiSet = computed(() => new Set((props.farmasi.realisasiObatTelaah || []).map((item: any) => item.kode_brng)))

const tampilkanRealisasiTerpisah = computed(
  () => !bisaDiedit.value && Array.isArray(props.farmasi.realisasiObatTelaah) && props.farmasi.realisasiObatTelaah.length > 0,
)

const inputTambahObatRef = ref<HTMLInputElement | null>(null)
const dropdownRef = ref<HTMLDivElement | null>(null)
const modalBodyRef = ref<HTMLDivElement | null>(null)
const optionRefs = ref<HTMLElement[]>([])
const dropdownAktif = ref(false)
const activeOptionIndex = ref(-1)
const dropdownStyle = ref<Record<string, string>>({})
const qtyInputMap = new Map<string, HTMLInputElement>()
let debounceTimer: ReturnType<typeof setTimeout> | null = null

function setQtyInputRef(kodeBrng: string, el: unknown) {
  if (el instanceof HTMLInputElement) {
    qtyInputMap.set(kodeBrng, el)
  } else {
    qtyInputMap.delete(kodeBrng)
  }
}

function setOptionRef(el: unknown, idx: number) {
  if (el instanceof HTMLElement) {
    optionRefs.value[idx] = el
  }
}

const dropdownTambahTerbuka = computed(() => {
  if (!props.farmasi.modalDetailPermintaan || !bisaDiedit.value || !dropdownAktif.value) return false
  const kw = String(props.farmasi.keywordCariObat || '').trim()
  if (kw.length < 2) return false
  return Boolean(
    props.farmasi.mencariObat
    || (props.farmasi.hasilCariObat && props.farmasi.hasilCariObat.length > 0)
    || props.farmasi.sudahCariObat,
  )
})

const activeDescendantId = computed(() => {
  if (!dropdownTambahTerbuka.value || activeOptionIndex.value < 0) return undefined
  return `telaah-obat-opt-${activeOptionIndex.value}`
})

function perbaruiPosisiDropdown() {
  const el = inputTambahObatRef.value
  if (!el || !dropdownTambahTerbuka.value) return

  const rect = el.getBoundingClientRect()
  const bodyEl = modalBodyRef.value
  if (bodyEl) {
    const bodyRect = bodyEl.getBoundingClientRect()
    if (rect.bottom < bodyRect.top || rect.top > bodyRect.bottom) {
      dropdownAktif.value = false
      return
    }
  }

  const margin = 6
  const maxTinggiIdeal = 276
  const ruangBawah = window.innerHeight - rect.bottom - margin
  const ruangAtas = rect.top - margin
  const bukaKeAtas = ruangBawah < 210 && ruangAtas > ruangBawah
  const maxHeight = Math.max(150, Math.min(maxTinggiIdeal, (bukaKeAtas ? ruangAtas : ruangBawah) - 8))
  const lebar = Math.min(Math.max(rect.width, 520), window.innerWidth - 32)
  const kiri = Math.max(16, Math.min(rect.left, window.innerWidth - lebar - 16))

  dropdownStyle.value = bukaKeAtas
    ? {
        position: 'fixed',
        left: `${kiri}px`,
        bottom: `${window.innerHeight - rect.top + margin}px`,
        width: `${lebar}px`,
        maxHeight: `${maxHeight}px`,
      }
    : {
        position: 'fixed',
        left: `${kiri}px`,
        top: `${rect.bottom + margin}px`,
        width: `${lebar}px`,
        maxHeight: `${maxHeight}px`,
      }
}

async function scrollOptionAktifKeTampilan() {
  await nextTick()
  const el = optionRefs.value[activeOptionIndex.value]
  el?.scrollIntoView({ block: 'nearest' })
}

function tutupDropdownTambahObat() {
  dropdownAktif.value = false
  activeOptionIndex.value = -1
}

function bersihkanInputTambahObat() {
  if (debounceTimer) clearTimeout(debounceTimer)
  tutupDropdownTambahObat()
  props.farmasi.resetCariObatPengganti()
  nextTick(() => {
    inputTambahObatRef.value?.focus()
  })
}

function onFocusTambahObat() {
  const kw = String(props.farmasi.keywordCariObat || '').trim()
  if (kw.length >= 2 && ((props.farmasi.hasilCariObat || []).length > 0 || props.farmasi.sudahCariObat || props.farmasi.mencariObat)) {
    dropdownAktif.value = true
    if ((props.farmasi.hasilCariObat || []).length > 0 && activeOptionIndex.value < 0) {
      activeOptionIndex.value = 0
    }
    nextTick(perbaruiPosisiDropdown)
  }
}

function onInputTambahObat() {
  if (debounceTimer) clearTimeout(debounceTimer)
  const kw = String(props.farmasi.keywordCariObat || '').trim()
  if (kw.length < 2) {
    tutupDropdownTambahObat()
    props.farmasi.hasilCariObat = []
    props.farmasi.sudahCariObat = false
    props.farmasi.mencariObat = false
    return
  }
  dropdownAktif.value = true
  nextTick(perbaruiPosisiDropdown)
  debounceTimer = setTimeout(() => {
    props.farmasi.cariObatPengganti(true)
  }, 220)
}

async function pilihObatDariDropdown(obat: any) {
  if (!obat) return
  if (debounceTimer) clearTimeout(debounceTimer)
  const kodeTerpilih = props.farmasi.pilihObatPengganti(obat)
  tutupDropdownTambahObat()
  if (kodeTerpilih) {
    await nextTick()
    const qtyEl = qtyInputMap.get(kodeTerpilih)
    if (qtyEl) {
      qtyEl.focus()
      qtyEl.select()
      qtyEl.scrollIntoView({ block: 'nearest' })
    }
  }
}

function onKeydownTambahObat(event: KeyboardEvent) {
  const hasil: any[] = props.farmasi.hasilCariObat || []
  const kw = String(props.farmasi.keywordCariObat || '').trim()

  if (event.key === 'ArrowDown') {
    event.preventDefault()
    if (!dropdownAktif.value && kw.length >= 2) {
      if (hasil.length > 0 || props.farmasi.sudahCariObat) {
        dropdownAktif.value = true
        activeOptionIndex.value = hasil.length > 0 ? 0 : -1
        nextTick(perbaruiPosisiDropdown)
        scrollOptionAktifKeTampilan()
        return
      }
      if (!props.farmasi.mencariObat) {
        dropdownAktif.value = true
        props.farmasi.cariObatPengganti(true)
      }
      return
    }
    if (hasil.length > 0) {
      activeOptionIndex.value = (activeOptionIndex.value + 1) % hasil.length
      scrollOptionAktifKeTampilan()
    }
    return
  }

  if (event.key === 'ArrowUp') {
    if (dropdownTambahTerbuka.value && hasil.length > 0) {
      event.preventDefault()
      activeOptionIndex.value = activeOptionIndex.value <= 0 ? hasil.length - 1 : activeOptionIndex.value - 1
      scrollOptionAktifKeTampilan()
    }
    return
  }

  if (event.key === 'Enter') {
    event.preventDefault()
    event.stopPropagation()
    if (debounceTimer) {
      clearTimeout(debounceTimer)
      debounceTimer = null
    }
    if (kw.length < 2) {
      props.farmasi.cariObatPengganti(false)
      return
    }
    if (hasil.length > 0 && dropdownTambahTerbuka.value) {
      const idx = activeOptionIndex.value >= 0 && activeOptionIndex.value < hasil.length ? activeOptionIndex.value : 0
      pilihObatDariDropdown(hasil[idx])
      return
    }
    if (!props.farmasi.mencariObat) {
      dropdownAktif.value = true
      nextTick(perbaruiPosisiDropdown)
      props.farmasi.cariObatPengganti(false)
    }
    return
  }

  if (event.key === 'Escape') {
    if (dropdownTambahTerbuka.value || dropdownAktif.value) {
      event.preventDefault()
      event.stopPropagation()
      tutupDropdownTambahObat()
    }
  }
}

function onPointerDownGlobal(event: PointerEvent) {
  if (!dropdownAktif.value) return
  const target = event.target as Node | null
  if (!target) return
  const searchBox = inputTambahObatRef.value?.closest('.telaah-inline-search')
  if (searchBox?.contains(target) || dropdownRef.value?.contains(target)) {
    return
  }
  tutupDropdownTambahObat()
}

function onModalKeydown(event: KeyboardEvent) {
  if (event.key !== 'Escape') return
  if (dropdownTambahTerbuka.value || dropdownAktif.value) {
    event.preventDefault()
    tutupDropdownTambahObat()
    return
  }
  if (props.farmasi.modalDetailPermintaan && !props.farmasi.savingValidasi) {
    void props.farmasi.tutupDetailPermintaan()
  }
}

watch(
  () => props.farmasi.hasilCariObat,
  (hasil) => {
    optionRefs.value = []
    if (Array.isArray(hasil) && hasil.length > 0) {
      activeOptionIndex.value = 0
    } else {
      activeOptionIndex.value = -1
    }
    if (dropdownTambahTerbuka.value) {
      nextTick(perbaruiPosisiDropdown)
    }
  },
)

watch(dropdownTambahTerbuka, (terbuka) => {
  if (terbuka) {
    nextTick(perbaruiPosisiDropdown)
    window.addEventListener('scroll', perbaruiPosisiDropdown, true)
    window.addEventListener('resize', perbaruiPosisiDropdown)
    document.addEventListener('pointerdown', onPointerDownGlobal)
  } else {
    window.removeEventListener('scroll', perbaruiPosisiDropdown, true)
    window.removeEventListener('resize', perbaruiPosisiDropdown)
    document.removeEventListener('pointerdown', onPointerDownGlobal)
  }
})

watch(
  () => props.farmasi.modalDetailPermintaan,
  (terbuka) => {
    if (terbuka) {
      window.addEventListener('keydown', onModalKeydown)
    } else {
      if (debounceTimer) clearTimeout(debounceTimer)
      tutupDropdownTambahObat()
      qtyInputMap.clear()
      window.removeEventListener('keydown', onModalKeydown)
    }
  },
)

onBeforeUnmount(() => {
  if (debounceTimer) clearTimeout(debounceTimer)
  window.removeEventListener('keydown', onModalKeydown)
  window.removeEventListener('scroll', perbaruiPosisiDropdown, true)
  window.removeEventListener('resize', perbaruiPosisiDropdown)
  document.removeEventListener('pointerdown', onPointerDownGlobal)
})

const opsiStatus = [
  { value: '', label: 'Semua Status' },
  { value: 'Sudah Terlayani', label: 'Sudah Terlayani' },
  { value: 'Belum Terlayani', label: 'Belum Terlayani' },
]

const opsiPelayanan = [
  { value: '', label: 'Semua Pelayanan' },
  { value: 'Rawat Jalan', label: 'Rawat Jalan' },
  { value: 'Rawat Inap', label: 'Rawat Inap' },
  { value: 'IGD', label: 'IGD' },
]
</script>

<template>
  <div class="permintaan-resep-tab service-patient-module">
    <!-- Form Filter Identik dengan Rawat Jalan (PatientFilters) -->
    <form class="service-filters" @submit.prevent="farmasi.muatPermintaanResep">
      <FormInput
        v-model="farmasi.filterPermintaan.tgl_mulai"
        label="Tanggal mulai"
        type="date"
      />
      <FormInput
        v-model="farmasi.filterPermintaan.tgl_selesai"
        label="Sampai dengan"
        type="date"
      />
      <FormInput
        v-model="farmasi.filterPermintaan.dokter"
        class="service-filter-reference"
        label="Dokter"
        placeholder="Semua Dokter Spesialis"
        jenis="select"
        :options="farmasi.opsiDokter"
      />
      <FormInput
        v-model="farmasi.filterPermintaan.poly"
        class="service-filter-reference"
        label="Poliklinik"
        placeholder="Semua Poliklinik"
        jenis="select"
        :options="farmasi.opsiPoliklinik"
      />
      <FormInput
        v-model="farmasi.filterPermintaan.status"
        label="Status pelayanan"
        placeholder="Semua Status"
        jenis="select"
        :options="opsiStatus"
      />
      <FormInput
        v-model="farmasi.filterPermintaan.jenis_pelayanan"
        label="Pelayanan"
        placeholder="Semua Pelayanan"
        jenis="select"
        :options="opsiPelayanan"
      />
      <FormInput
        v-model="farmasi.filterPermintaan.keyword"
        class="service-filter-search"
        label="Pencarian resep"
        type="search"
        placeholder="Cari No. Resep, nama pasien, No. RM, dokter..."
      />
      <button type="submit" class="service-filter-submit" :disabled="farmasi.loadingPermintaan">
        <ListFilter :size="17" />
        {{ farmasi.loadingPermintaan ? 'Memuat...' : 'Tampilkan' }}
      </button>
    </form>

    <div class="service-table-toolbar">
      <p class="service-table-hint">
        Pilih nama atau baris pasien untuk membuka telaah resep. Geser tabel untuk melihat kolom lainnya.
      </p>
      <div class="service-live-status" aria-live="polite">
        <span :class="{ 'is-error': farmasi.gagalSinkronisasi }">
          <RefreshCw :size="13" :class="{ spinning: farmasi.sinkronisasiOtomatis }" />
          <template v-if="farmasi.gagalSinkronisasi">Sinkronisasi terganggu</template>
          <template v-else-if="farmasi.sinkronisasiOtomatis">Memeriksa resep baru...</template>
          <template v-else>Terakhir sinkron {{ farmasi.terakhirSinkron || '-' }}</template>
        </span>
        <div class="service-audio-controls">
          <button
            type="button"
            class="service-sound-toggle"
            :class="{ active: farmasi.suaraNotifikasiAktif }"
            :aria-pressed="farmasi.suaraNotifikasiAktif"
            @click="farmasi.toggleSuaraNotifikasi"
          >
            <Volume2 v-if="farmasi.suaraNotifikasiAktif" :size="14" />
            <VolumeX v-else :size="14" />
            Suara {{ farmasi.suaraNotifikasiAktif ? 'aktif' : 'nonaktif' }}
          </button>
          <label
            class="service-audio-button service-audio-upload"
            :title="farmasi.namaAudioKustom || 'Pilih audio notifikasi lokal'"
          >
            <Upload :size="14" />
            <span>{{ farmasi.menyimpanAudioKustom ? 'Menyimpan...' : (farmasi.namaAudioKustom || 'Pilih audio') }}</span>
            <input
              type="file"
              accept="audio/mpeg,audio/wav,audio/mp4,audio/aac,.mp3,.wav,.m4a,.aac"
              :disabled="farmasi.menyimpanAudioKustom"
              @change="farmasi.pilihAudioNotifikasi"
            />
          </label>
          <button
            type="button"
            class="service-audio-button"
            title="Dengarkan suara notifikasi"
            @click="farmasi.previewAudioNotifikasi"
          >
            <Play :size="14" />
            Dengarkan
          </button>
          <button
            v-if="farmasi.namaAudioKustom"
            type="button"
            class="service-audio-button"
            title="Hapus audio lokal dan gunakan alarm default"
            @click="farmasi.hapusAudioNotifikasi"
          >
            <RotateCcw :size="14" />
            Default
          </button>
        </div>
      </div>
    </div>

    <!-- Data Table Identik dengan Rawat Jalan -->
    <DataTable
      class="patient-list-table"
      :rows="farmasi.filteredPermintaanResep || []"
      data-key="no_resep"
      empty-message="Data antrean resep tidak ditemukan."
      paginator
      :rows-per-page="10"
      :rows-per-page-options="[10, 25, 50, 100]"
      clickable
      @row-click="farmasi.bukaDetailPermintaan($event.data)"
    >
      <Column header="No." style="width: 58px; text-align: center">
        <template #body="{ index }">
          <strong class="table-number">{{ Number(index) + 1 }}</strong>
        </template>
      </Column>

      <Column header="No. Resep" style="width: 175px">
        <template #body="{ data }">
          <strong><code>{{ data.no_resep }}</code></strong>
          <span>{{ data.tgl_permintaan }}</span>
        </template>
      </Column>

      <Column header="No. Rawat" style="width: 180px; min-width: 180px">
        <template #body="{ data }">
          <strong style="white-space: nowrap"><code>{{ data.no_rawat }}</code></strong>
        </template>
      </Column>

      <Column header="No. RM" style="width: 90px; min-width: 90px">
        <template #body="{ data }">
          <strong style="white-space: nowrap"><code>{{ data.no_rkm_medis }}</code></strong>
        </template>
      </Column>

      <Column header="Nama Pasien">
        <template #body="{ data }">
          <button
            type="button"
            class="service-patient-link"
            :aria-label="`Buka telaah resep ${data.nm_pasien}, RM ${data.no_rkm_medis}`"
            @click.stop="farmasi.bukaDetailPermintaan(data)"
          >
            {{ data.nm_pasien }}
            <ArrowUpRight :size="14" aria-hidden="true" />
          </button>
          <span>{{ data.umur || '-' }}</span>
        </template>
      </Column>

      <Column header="Nama Dokter">
        <template #body="{ data }">
          <span class="service-cell-primary">{{ data.dokter_peresep }}</span>
        </template>
      </Column>

      <Column header="Poliklinik / Asal">
        <template #body="{ data }">
          <span class="service-cell-primary">{{ data.unit_asal }}</span>
          <span class="service-cell-secondary">{{ data.jenis_pelayanan }}</span>
        </template>
      </Column>

      <Column header="Cara Bayar" style="width: 205px; min-width: 205px">
        <template #body="{ data }">
          <strong>{{ data.cara_bayar || '-' }}</strong>
          <span v-if="sepJikaBpjs(data.cara_bayar, data.no_sep)" class="service-cell-secondary">
            SEP: <code>{{ sepJikaBpjs(data.cara_bayar, data.no_sep) }}</code>
          </span>
        </template>
      </Column>

      <Column header="Status" style="width: 165px; min-width: 165px; text-align: center">
        <template #body="{ data }">
          <span
            class="patient-status"
            :class="{
              'status-selesai': data.status === 'Sudah Terlayani',
              'status-menunggu': data.status === 'Belum Terlayani',
            }"
          >
            {{ data.status }}
          </span>
        </template>
      </Column>

      <Column header="Aksi" style="width: 120px; text-align: center">
        <template #body="{ data }">
          <button
            type="button"
            class="service-filter-submit"
            style="height: 32px; padding: 0 12px; font-size: 11px; margin: 0 auto;"
            @click.stop="farmasi.bukaDetailPermintaan(data)"
          >
            <Eye :size="13" />
            Telaah
          </button>
        </template>
      </Column>
    </DataTable>

    <!-- Modal Telaah & Pelayanan Resep Interaktif -->
    <div
      v-if="farmasi.modalDetailPermintaan"
      class="farmasi-modal-backdrop"
      @click.self="!farmasi.savingValidasi && farmasi.tutupDetailPermintaan()"
    >
      <div
        class="farmasi-modal-box farmasi-modal-resep"
        role="dialog"
        aria-modal="true"
        aria-labelledby="telaah-resep-title"
      >
        <header class="farmasi-modal-header">
          <div class="telaah-header-main">
            <div class="telaah-header-title-row">
              <h3 id="telaah-resep-title">Telaah & Pelayanan Resep Dokter</h3>
              <span
                class="patient-status"
                :class="{
                  'status-selesai': farmasi.permintaanTerpilih?.status === 'Sudah Terlayani',
                  'status-menunggu': farmasi.permintaanTerpilih?.status === 'Belum Terlayani',
                }"
              >
                {{ farmasi.permintaanTerpilih?.status || '-' }}
              </span>
            </div>
            <div class="telaah-header-meta">
              <span>No. Resep: <code>{{ farmasi.permintaanTerpilih?.no_resep || '-' }}</code></span>
              <span aria-hidden="true">&bull;</span>
              <span>Permintaan: <strong>{{ farmasi.permintaanTerpilih?.tgl_permintaan || '-' }}</strong></span>
            </div>
          </div>

          <button
            type="button"
            class="telaah-close-btn"
            aria-label="Tutup modal telaah resep"
            :disabled="farmasi.savingValidasi"
            @click="farmasi.tutupDetailPermintaan"
          >
            <X :size="16" />
          </button>
        </header>

        <div ref="modalBodyRef" class="farmasi-modal-body telaah-modal-body">
          <!-- Ringkasan Pasien & Resep -->
          <section class="telaah-summary-grid" aria-label="Informasi pasien dan resep">
            <div class="telaah-summary-item">
              <span>Nama Pasien</span>
              <strong>{{ farmasi.permintaanTerpilih?.nm_pasien || '-' }} ({{ farmasi.permintaanTerpilih?.umur || '-' }})</strong>
            </div>
            <div class="telaah-summary-item">
              <span>No. Rekam Medis</span>
              <strong><code>{{ farmasi.permintaanTerpilih?.no_rkm_medis || '-' }}</code></strong>
            </div>
            <div class="telaah-summary-item">
              <span>No. Rawat</span>
              <strong><code>{{ farmasi.permintaanTerpilih?.no_rawat || '-' }}</code></strong>
            </div>
            <div class="telaah-summary-item">
              <span>Asal Unit</span>
              <strong>{{ farmasi.permintaanTerpilih?.unit_asal || '-' }}</strong>
              <small>{{ farmasi.permintaanTerpilih?.jenis_pelayanan || '-' }}</small>
            </div>
            <div class="telaah-summary-item">
              <span>Dokter Peresep</span>
              <strong>{{ farmasi.permintaanTerpilih?.dokter_peresep || '-' }}</strong>
            </div>
            <div class="telaah-summary-item">
              <span>Cara Bayar</span>
              <strong>{{ farmasi.permintaanTerpilih?.cara_bayar || '-' }}</strong>
              <small v-if="sepJikaBpjs(farmasi.permintaanTerpilih?.cara_bayar, farmasi.permintaanTerpilih?.no_sep)">
                SEP: <code>{{ sepJikaBpjs(farmasi.permintaanTerpilih?.cara_bayar, farmasi.permintaanTerpilih?.no_sep) }}</code>
              </small>
            </div>
            <div class="telaah-summary-item">
              <span>Depo Sumber Stok</span>
              <strong>{{ farmasi.depoStok || (farmasi.loadingDetail ? 'Memuat...' : '-') }}</strong>
              <small v-if="farmasi.kodeDepoStok">Kode: <code>{{ farmasi.kodeDepoStok }}</code></small>
            </div>
          </section>

          <div v-if="perluPeringatanSep" class="telaah-alert telaah-alert-warning" role="status">
            <AlertTriangle :size="16" />
            <div>
              <strong>No. SEP belum tersedia untuk pasien BPJS Kesehatan.</strong>
              <span>Validasi resep non-IGD memerlukan No. SEP aktif sebelum obat dapat diserahkan.</span>
            </div>
          </div>

          <!-- Loading / Error state -->
          <div v-if="farmasi.loadingDetail" class="telaah-state-box">
            Memuat rincian resep dan stok depo...
          </div>

          <div v-else-if="farmasi.detailError" class="telaah-alert telaah-alert-error" role="alert">
            <AlertTriangle :size="16" />
            <div>
              <strong>Rincian resep gagal dimuat.</strong>
              <span>{{ farmasi.detailError }}</span>
            </div>
          </div>

          <div v-else class="telaah-sections">
            <!-- SAAT SUDAH TERLAYANI: Tampilkan Realisasi Obat Diberikan Apotek terlebih dahulu -->
            <section v-if="tampilkanRealisasiTerpisah" class="telaah-section-card">
              <header class="telaah-section-header">
                <div>
                  <h4>Realisasi Obat Diberikan Apotek</h4>
                  <p>Daftar obat yang tercatat diberikan ke pasien, memotong stok depo, dan masuk ke billing.</p>
                </div>
                <span class="telaah-count-pill">{{ farmasi.realisasiObatTelaah.length }} item</span>
              </header>

              <div class="patient-table-wrap telaah-table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th class="col-center" style="width: 46px">No</th>
                      <th>Nama Obat / Alkes</th>
                      <th class="col-center" style="width: 112px">Fornas</th>
                      <th style="width: 96px">Satuan</th>
                      <th class="col-center" style="width: 110px">Qty Diberikan</th>
                      <th style="min-width: 220px">Aturan Pakai (Signa)</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="(item, idx) in farmasi.realisasiObatTelaah" :key="`real-${item.kode_brng}`">
                      <td class="col-center"><strong>{{ Number(idx) + 1 }}</strong></td>
                      <td>
                        <strong class="telaah-item-name">{{ item.nama_brng }}</strong>
                        <span class="telaah-item-code">Kode: <code>{{ item.kode_brng }}</code></span>
                      </td>
                      <td class="col-center">
                        <span
                          v-if="item.kategori_fornas"
                          class="telaah-fornas-badge"
                          :class="isNonFornas(item.kategori_fornas) ? 'is-non-fornas' : 'is-fornas'"
                        >
                          {{ formatLabelFornas(item.kategori_fornas) }}
                        </span>
                        <span v-else class="telaah-fornas-empty">-</span>
                      </td>
                      <td>{{ item.satuan || '-' }}</td>
                      <td class="col-center"><strong>{{ item.jml }}</strong></td>
                      <td><code class="telaah-signa-readonly">{{ item.aturan_pakai || '-' }}</code></td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </section>

            <!-- 1. OBAT NON RACIKAN (Resep Dokter / Editor Telaah) -->
            <section class="telaah-section-card">
              <header class="telaah-section-header">
                <div>
                  <h4>{{ tampilkanRealisasiTerpisah ? 'Resep Awal Dokter — Non-Racikan (Arsip)' : 'Obat Non-Racikan' }}</h4>
                  <p v-if="bisaDiedit">
                    Stok depo: <strong>{{ farmasi.depoStok || 'default' }}</strong>. Ketik obat di baris <code>+</code> paling bawah (pilih pakai &uarr;/&darr; lalu Enter).
                  </p>
                  <p v-else-if="tampilkanRealisasiTerpisah">
                    Permintaan asli dari dokter (tidak diubah/ditimpa oleh apotek).
                  </p>
                  <p v-else>
                    Rincian obat non-racikan yang sudah terlayani.
                  </p>
                </div>
                <span class="telaah-count-pill">{{ farmasi.obatTelaah.length }} item</span>
              </header>

              <div class="patient-table-wrap telaah-table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th class="col-center" style="width: 46px">No</th>
                      <th>Nama Obat / Alkes</th>
                      <th class="col-center" style="width: 112px">Fornas</th>
                      <th style="width: 96px">Satuan</th>
                      <th v-if="bisaDiedit" class="col-center" style="width: 112px">Stok Depo</th>
                      <th class="col-center" style="width: 110px">{{ bisaDiedit ? 'Qty Beri' : 'Qty Resep' }}</th>
                      <th style="min-width: 210px">Aturan Pakai (Signa)</th>
                      <th v-if="bisaDiedit" class="col-center" style="width: 126px">Aksi</th>
                      <th v-else-if="tampilkanRealisasiTerpisah" class="col-center" style="width: 145px">Keterangan</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-if="farmasi.obatTelaah.length === 0">
                      <td :colspan="bisaDiedit ? 8 : tampilkanRealisasiTerpisah ? 7 : 6" class="telaah-empty-cell">
                        Tidak ada obat non-racikan pada resep awal dokter.
                      </td>
                    </tr>
                    <tr
                      v-for="(item, idx) in farmasi.obatTelaah"
                      :key="item.kode_brng"
                      :class="{ 'telaah-row-skipped': bisaDiedit && Number(item.jml) === 0 }"
                    >
                      <td class="col-center"><strong>{{ Number(idx) + 1 }}</strong></td>
                      <td>
                        <strong class="telaah-item-name">{{ item.nama_brng }}</strong>
                        <span class="telaah-item-code">Kode: <code>{{ item.kode_brng }}</code></span>
                        <span v-if="item.asal_resep === false" class="telaah-origin-pill is-added">
                          Substitusi / Tambahan Apotek
                        </span>
                        <span v-else-if="bisaDiedit && Number(item.jml) === 0" class="telaah-origin-pill is-skipped">
                          Tidak dilayani (arsip dokter tetap tersimpan)
                        </span>
                      </td>
                      <td class="col-center">
                        <span
                          v-if="item.kategori_fornas"
                          class="telaah-fornas-badge"
                          :class="isNonFornas(item.kategori_fornas) ? 'is-non-fornas' : 'is-fornas'"
                        >
                          {{ formatLabelFornas(item.kategori_fornas) }}
                        </span>
                        <span v-else class="telaah-fornas-empty">-</span>
                      </td>
                      <td>{{ item.satuan || '-' }}</td>
                      <td v-if="bisaDiedit" class="col-center">
                        <span
                          class="telaah-stock-badge"
                          :class="{
                            'is-empty': Number(item.stok) <= 0,
                            'is-short': Number(item.stok) > 0 && Number(item.jml) > Number(item.stok),
                          }"
                        >
                          {{ formatStokDepo(item.stok) }}
                        </span>
                        <small
                          v-if="Number(item.stok) <= 0 && Number(item.jml) > 0"
                          class="telaah-stock-note is-empty"
                        >
                          Stok habis
                        </small>
                        <small
                          v-else-if="Number(item.jml) > Number(item.stok)"
                          class="telaah-stock-note is-short"
                        >
                          Kurang stok
                        </small>
                      </td>
                      <td class="col-center">
                        <input
                          v-if="bisaDiedit"
                          :ref="(el) => setQtyInputRef(item.kode_brng, el)"
                          v-model.number="item.jml"
                          type="number"
                          :min="item.asal_resep === false ? 1 : 0"
                          step="any"
                          class="form-input-element telaah-qty-input"
                          :aria-label="`Qty beri ${item.nama_brng}`"
                        />
                        <strong v-else>{{ item.jml }}</strong>
                      </td>
                      <td>
                        <input
                          v-if="bisaDiedit"
                          v-model="item.aturan_pakai"
                          type="text"
                          class="form-input-element telaah-signa-input"
                          :disabled="Number(item.jml) === 0"
                          placeholder="Contoh: 3 x 1 tablet sesudah makan"
                          :aria-label="`Aturan pakai ${item.nama_brng}`"
                        />
                        <code v-else class="telaah-signa-readonly">{{ item.aturan_pakai || '-' }}</code>
                      </td>
                      <td v-if="bisaDiedit" class="col-center">
                        <button
                          v-if="item.asal_resep === false"
                          type="button"
                          class="telaah-delete-btn"
                          :title="`Hapus tambahan ${item.nama_brng}`"
                          :aria-label="`Hapus obat tambahan ${item.nama_brng}`"
                          @click="farmasi.hapusObatTelaah(Number(idx))"
                        >
                          <Trash2 :size="14" />
                          <span>Hapus</span>
                        </button>
                        <button
                          v-else-if="Number(item.jml) > 0"
                          type="button"
                          class="telaah-skip-btn"
                          title="Tandai obat ini tidak dilayani (Qty menjadi 0)"
                          :aria-label="`Tandai ${item.nama_brng} tidak dilayani`"
                          @click="farmasi.toggleTidakDilayani(Number(idx))"
                        >
                          <Ban :size="13" />
                          <span>Tidak dilayani</span>
                        </button>
                        <button
                          v-else
                          type="button"
                          class="telaah-restore-btn"
                          title="Aktifkan kembali pelayanan obat ini"
                          :aria-label="`Layani kembali ${item.nama_brng}`"
                          @click="farmasi.toggleTidakDilayani(Number(idx))"
                        >
                          <RotateCcw :size="13" />
                          <span>Layani lagi</span>
                        </button>
                      </td>
                      <td v-else-if="tampilkanRealisasiTerpisah" class="col-center">
                        <span
                          class="telaah-origin-pill"
                          :class="kodeRealisasiSet.has(item.kode_brng) ? 'is-served' : 'is-skipped'"
                        >
                          {{ kodeRealisasiSet.has(item.kode_brng) ? 'Dilayani' : 'Tidak dilayani / diganti' }}
                        </span>
                      </td>
                    </tr>
                    <!-- Baris Kosong Otomatis untuk Tambah / Pengganti Obat -->
                    <tr v-if="bisaDiedit" class="telaah-add-row">
                      <td class="col-center" title="Baris tambah obat otomatis">
                        <span class="telaah-add-plus"><Plus :size="14" /></span>
                      </td>
                      <td colspan="7" class="telaah-add-cell">
                        <div class="telaah-inline-search">
                          <Search :size="14" class="telaah-inline-search-icon" />
                          <input
                            ref="inputTambahObatRef"
                            v-model="farmasi.keywordCariObat"
                            type="text"
                            class="form-input-element telaah-inline-search-input"
                            placeholder="Ketik nama / kode obat untuk tambah atau pengganti (↑↓ lalu Enter)..."
                            aria-label="Tambah obat pengganti atau tambahan"
                            autocomplete="off"
                            role="combobox"
                            :aria-expanded="dropdownTambahTerbuka"
                            aria-controls="telaah-obat-autocomplete-list"
                            :aria-activedescendant="activeDescendantId"
                            @input="onInputTambahObat"
                            @keydown="onKeydownTambahObat"
                            @focus="onFocusTambahObat"
                          />
                          <span v-if="farmasi.mencariObat" class="telaah-inline-search-status">Mencari...</span>
                          <button
                            v-else-if="farmasi.keywordCariObat"
                            type="button"
                            class="telaah-inline-clear-btn"
                            tabindex="-1"
                            aria-label="Bersihkan pencarian obat"
                            @mousedown.prevent="bersihkanInputTambahObat"
                          >
                            <X :size="13" />
                          </button>
                        </div>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </section>

            <!-- 2. OBAT RACIKAN -->
            <section v-if="farmasi.racikanTelaah.length > 0" class="telaah-section-card">
              <header class="telaah-section-header">
                <div>
                  <h4>{{ tampilkanRealisasiTerpisah ? 'Resep Awal Dokter — Racikan (Arsip)' : 'Resep Racikan' }}</h4>
                  <p>Periksa komposisi bahan, stok depo masing-masing bahan, dan aturan pakai racikan.</p>
                </div>
                <span class="telaah-count-pill">{{ farmasi.racikanTelaah.length }} racikan</span>
              </header>

              <div class="telaah-racikan-list">
                <article v-for="rc in farmasi.racikanTelaah" :key="rc.no_racik" class="telaah-racikan-card">
                  <div class="telaah-racikan-head">
                    <div>
                      <strong class="telaah-racikan-title">{{ rc.nama_racik }}</strong>
                      <span class="telaah-racikan-meta">
                        {{ rc.nm_metode || 'Racikan' }} &bull; {{ rc.jml_dr }} bungkus/kapsul
                      </span>
                    </div>
                    <div class="telaah-racikan-signa">
                      <span class="telaah-racikan-signa-label">Aturan Pakai:</span>
                      <input
                        v-if="bisaDiedit"
                        v-model="rc.aturan_pakai"
                        type="text"
                        class="form-input-element telaah-signa-input"
                        placeholder="Contoh: 3 x 1 bungkus sesudah makan"
                        :aria-label="`Aturan pakai ${rc.nama_racik}`"
                      />
                      <code v-else class="telaah-signa-readonly">{{ rc.aturan_pakai || '-' }}</code>
                    </div>
                  </div>

                  <p v-if="rc.keterangan" class="telaah-racikan-note">
                    Catatan: {{ rc.keterangan }}
                  </p>

                  <div class="patient-table-wrap telaah-table-wrap telaah-racikan-table-wrap">
                    <table>
                      <thead>
                        <tr>
                          <th>Bahan Obat</th>
                          <th class="col-center" style="width: 112px">Fornas</th>
                          <th class="col-center" style="width: 110px">Kandungan</th>
                          <th class="col-center" style="width: 110px">Jumlah</th>
                          <th class="col-center" style="width: 110px">Stok Depo</th>
                        </tr>
                      </thead>
                      <tbody>
                        <tr v-for="det in rc.detail" :key="det.kode_brng">
                          <td>
                            <strong class="telaah-item-name">{{ det.nama_brng }}</strong>
                            <span class="telaah-item-code">{{ det.satuan || '-' }}</span>
                          </td>
                          <td class="col-center">
                            <span
                              v-if="det.kategori_fornas"
                              class="telaah-fornas-badge"
                              :class="isNonFornas(det.kategori_fornas) ? 'is-non-fornas' : 'is-fornas'"
                            >
                              {{ formatLabelFornas(det.kategori_fornas) }}
                            </span>
                            <span v-else class="telaah-fornas-empty">-</span>
                          </td>
                          <td class="col-center">{{ det.kandungan || '-' }}</td>
                          <td class="col-center">
                            <input
                              v-if="bisaDiedit"
                              v-model.number="det.jml"
                              type="number"
                              min="0"
                              step="any"
                              class="form-input-element telaah-qty-input"
                              :aria-label="`Jumlah bahan ${det.nama_brng}`"
                            />
                            <strong v-else>{{ det.jml }}</strong>
                          </td>
                          <td class="col-center">
                            <span
                              class="telaah-stock-badge"
                              :class="{
                                'is-empty': Number(det.stok) <= 0,
                                'is-short': Number(det.stok) > 0 && bisaDiedit && Number(det.jml) > Number(det.stok),
                              }"
                            >
                              {{ formatStokDepo(det.stok) }}
                            </span>
                          </td>
                        </tr>
                      </tbody>
                    </table>
                  </div>
                </article>
              </div>
            </section>
          </div>
        </div>

        <footer class="farmasi-modal-footer telaah-modal-footer">
          <div class="telaah-footer-info">
            <span v-if="bisaDiedit">
              Item aktif dilayani: <strong>{{ totalItemAktif }}</strong>
            </span>
            <span v-else>
              Resep tervalidasi pada <strong>{{ farmasi.permintaanTerpilih?.tgl_perawatan }} {{ farmasi.permintaanTerpilih?.jam }}</strong>
            </span>
          </div>

          <div class="telaah-footer-actions">
            <button
              type="button"
              class="telaah-btn-secondary"
              :disabled="farmasi.savingValidasi"
              @click="farmasi.tutupDetailPermintaan"
            >
              Tutup
            </button>

            <button
              v-if="bisaDiedit"
              type="button"
              class="service-filter-submit"
              :disabled="farmasi.savingValidasi || farmasi.loadingDetail || Boolean(farmasi.detailError)"
              @click="farmasi.prosesValidasiResep"
            >
              <CheckCircle2 :size="15" />
              {{ farmasi.savingValidasi ? 'Menyimpan & Memvalidasi...' : 'Simpan & Validasi Resep' }}
            </button>
          </div>
        </footer>
      </div>

      <!-- Dropdown Autocomplete Baris Tambah Obat -->
      <div
        v-if="dropdownTambahTerbuka"
        id="telaah-obat-autocomplete-list"
        ref="dropdownRef"
        class="telaah-autocomplete-dropdown"
        :style="dropdownStyle"
        role="listbox"
        aria-label="Pilihan obat pengganti atau tambahan"
      >
        <div v-if="farmasi.mencariObat && farmasi.hasilCariObat.length === 0" class="telaah-autocomplete-state">
          Mencari obat pada depo {{ farmasi.depoStok || 'default' }}...
        </div>

        <template v-else-if="farmasi.hasilCariObat.length > 0">
          <div class="telaah-autocomplete-list">
            <button
              v-for="(item, idx) in farmasi.hasilCariObat"
              :id="`telaah-obat-opt-${idx}`"
              :key="item.kode_brng"
              :ref="(el) => setOptionRef(el, Number(idx))"
              type="button"
              role="option"
              :aria-selected="Number(idx) === activeOptionIndex"
              class="telaah-autocomplete-item"
              :class="{ 'is-active': Number(idx) === activeOptionIndex }"
              @mousemove="activeOptionIndex = Number(idx)"
              @mousedown.prevent="pilihObatDariDropdown(item)"
            >
              <div class="telaah-autocomplete-main">
                <strong>{{ item.nama_brng }}</strong>
                <span class="telaah-autocomplete-code">Kode: <code>{{ item.kode_brng }}</code></span>
              </div>
              <div class="telaah-autocomplete-aside">
                <span
                  v-if="item.kategori_fornas"
                  class="telaah-fornas-badge"
                  :class="isNonFornas(item.kategori_fornas) ? 'is-non-fornas' : 'is-fornas'"
                >
                  {{ formatLabelFornas(item.kategori_fornas) }}
                </span>
                <span class="telaah-autocomplete-stok">
                  Stok:
                  <strong :class="Number(item.stok) <= 0 ? 'telaah-stok-habis' : 'telaah-stok-tersedia'">
                    {{ formatStokDepo(item.stok) }}
                  </strong>
                  {{ item.satuan }}
                </span>
              </div>
            </button>
          </div>
          <div class="telaah-autocomplete-hint">
            <span>&uarr;&darr; pilih obat</span>
            <span>Enter tambah</span>
            <span>Esc tutup daftar</span>
          </div>
        </template>

        <div v-else class="telaah-autocomplete-state">
          Tidak ada obat yang cocok dengan kata kunci tersebut.
        </div>
      </div>
    </div>
  </div>
</template>

<style src="/src/Components/Tabs/patient-list.css" scoped></style>
