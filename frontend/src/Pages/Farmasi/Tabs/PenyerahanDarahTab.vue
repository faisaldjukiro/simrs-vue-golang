<script setup lang="ts">
import { Droplet, ListFilter, Printer } from '@lucide/vue'
import Column from 'primevue/column'
import DataTable from '../../../Components/Ui/DataTable.vue'
import FormInput from '../../../Components/Ui/FormInput.vue'

const props = defineProps<{
  farmasi: any
}>()

const opsiGolongan = [
  { value: '', label: 'Semua Golongan' },
  { value: 'A', label: 'Golongan A' },
  { value: 'B', label: 'Golongan B' },
  { value: 'AB', label: 'Golongan AB' },
  { value: 'O', label: 'Golongan O' },
]

const opsiRhesus = [
  { value: '', label: 'Semua Rhesus' },
  { value: '+', label: 'Positif (+)' },
  { value: '-', label: 'Negatif (-)' },
]

const opsiKomponen = [
  { value: '', label: 'Semua Komponen' },
  { value: 'PRC', label: 'PRC (Packed Red Cell)' },
  { value: 'WB', label: 'WB (Whole Blood)' },
  { value: 'TC', label: 'TC (Thrombocyte Concentrate)' },
  { value: 'FFP', label: 'FFP (Fresh Frozen Plasma)' },
]

const opsiStatusDarah = [
  { value: '', label: 'Semua Status Penyerahan' },
  { value: 'Selesai Diserahkan', label: 'Selesai Diserahkan' },
  { value: 'Proses Crossmatch', label: 'Proses Crossmatch' },
]

function cetak() {
  if (typeof window !== 'undefined') window.print()
}
</script>

<template>
  <div class="penyerahan-darah-tab">
    <!-- Form Filter Identik 100% dengan Rawat Jalan -->
    <form class="service-filters" @submit.prevent>
      <FormInput
        v-model="farmasi.filterDarah.tgl_mulai"
        label="Tanggal mulai"
        type="date"
      />
      <FormInput
        v-model="farmasi.filterDarah.tgl_selesai"
        label="Sampai dengan"
        type="date"
      />
      <FormInput
        v-model="farmasi.filterDarah.golongan"
        jenis="select"
        label="Gol. Darah"
        placeholder="Semua Golongan"
        :options="opsiGolongan"
      />
      <FormInput
        v-model="farmasi.filterDarah.rhesus"
        jenis="select"
        label="Rhesus"
        placeholder="Semua Rhesus"
        :options="opsiRhesus"
      />
      <FormInput
        v-model="farmasi.filterDarah.komponen"
        class="service-filter-reference"
        jenis="select"
        label="Komponen darah"
        placeholder="Semua Komponen"
        :options="opsiKomponen"
      />
      <FormInput
        v-model="farmasi.filterDarah.status"
        class="service-filter-reference"
        jenis="select"
        label="Status penyerahan"
        placeholder="Semua Status"
        :options="opsiStatusDarah"
      />
      <FormInput
        v-model="farmasi.filterDarah.keyword"
        class="service-filter-search"
        type="search"
        label="Pencarian kantong darah"
        placeholder="Cari No. Kantong, nama pasien, ruangan..."
      />
      <button type="submit" class="service-filter-submit">
        <ListFilter :size="17" />
        Tampilkan
      </button>
    </form>

    <p class="service-table-hint">
      Daftar penyerahan dan distribusi kantong darah UTD / BDRS ke ruangan rawat dan pasien. Geser tabel untuk melihat kolom lainnya.
    </p>

    <!-- Data Table Identik dengan Rawat Jalan -->
    <DataTable
      class="patient-list-table"
      :rows="farmasi.filteredPenyerahanDarah || []"
      data-key="id"
      empty-message="Data penyerahan darah tidak ditemukan."
      paginator
      :rows-per-page="10"
      :rows-per-page-options="[10, 25, 50, 100]"
      clickable
    >
      <Column header="No." style="width: 58px; text-align: center">
        <template #body="{ index }">
          <strong class="table-number">{{ Number(index) + 1 }}</strong>
        </template>
      </Column>

      <Column header="No. Penyerahan" style="width: 175px">
        <template #body="{ data }">
          <strong><code>{{ data.no_penyerahan }}</code></strong>
          <span>{{ data.tgl_penyerahan }}</span>
        </template>
      </Column>

      <Column header="No. Kantong & Golongan" style="min-width: 200px">
        <template #body="{ data }">
          <div style="display: flex; align-items: center; gap: 6px;">
            <Droplet :size="14" color="#dc2626" />
            <strong><code>{{ data.no_kantong }}</code></strong>
          </div>
          <span style="color: #dc2626; font-weight: 600">Golongan {{ data.golongan }} &bull; Rhesus {{ data.rhesus }}</span>
        </template>
      </Column>

      <Column header="Komponen & Volume" style="min-width: 190px">
        <template #body="{ data }">
          <span class="service-cell-primary">{{ data.komponen }}</span>
          <span class="service-cell-secondary">Volume: {{ data.volume_ml }} ml</span>
        </template>
      </Column>

      <Column header="Pasien / Ruangan" style="min-width: 220px">
        <template #body="{ data }">
          <span class="service-cell-primary" style="font-weight: 650">{{ data.nm_pasien }}</span>
          <span class="service-cell-secondary">{{ data.ruangan }} &bull; DPJP: {{ data.dokter_dpjp }}</span>
        </template>
      </Column>

      <Column header="Petugas / Penerima" style="min-width: 200px">
        <template #body="{ data }">
          <span class="service-cell-primary">BDRS: {{ data.petugas_bdrs }}</span>
          <span class="service-cell-secondary">Penerima: {{ data.penerima_ruangan }}</span>
        </template>
      </Column>

      <Column header="Status" style="width: 150px; text-align: center">
        <template #body="{ data }">
          <span
            class="patient-status"
            :class="{
              'status-selesai': data.status === 'Selesai Diserahkan',
              'status-proses': data.status === 'Proses Crossmatch',
            }"
          >
            {{ data.status }}
          </span>
        </template>
      </Column>

      <Column header="Aksi" style="width: 110px; text-align: center">
        <template #body>
          <button
            type="button"
            class="service-filter-submit"
            style="height: 32px; padding: 0 12px; font-size: 11px; margin: 0 auto;"
            @click="cetak"
          >
            <Printer :size="12" />
            Bukti
          </button>
        </template>
      </Column>
    </DataTable>
  </div>
</template>
