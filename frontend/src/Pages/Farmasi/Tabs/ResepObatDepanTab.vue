<script setup lang="ts">
import { ArrowUpRight, CheckCircle2, ListFilter, Printer, X } from '@lucide/vue'
import Column from 'primevue/column'
import DataTable from '../../../Components/Ui/DataTable.vue'
import FormInput from '../../../Components/Ui/FormInput.vue'

const props = defineProps<{
  farmasi: any
}>()

const opsiPenyerahan = [
  { value: '', label: 'Semua Status Penyerahan' },
  { value: 'Belum Diserahkan', label: 'Belum Diserahkan' },
  { value: 'Sudah Diserahkan', label: 'Sudah Diserahkan' },
]

function formatRupiah(val: number) {
  return new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(val)
}

function cetak() {
  if (typeof window !== 'undefined') window.print()
}
</script>

<template>
  <div class="resep-depan-tab">
    <!-- Form Filter Identik 100% dengan Rawat Jalan -->
    <form class="service-filters" @submit.prevent>
      <FormInput
        v-model="farmasi.filterResepDepan.tgl_mulai"
        label="Tanggal mulai"
        type="date"
      />
      <FormInput
        v-model="farmasi.filterResepDepan.tgl_selesai"
        label="Sampai dengan"
        type="date"
      />
      <FormInput
        v-model="farmasi.filterResepDepan.dokter"
        class="service-filter-reference"
        label="Dokter"
        placeholder="Semua Dokter Spesialis"
        jenis="select"
        :options="farmasi.opsiDokter"
      />
      <FormInput
        v-model="farmasi.filterResepDepan.petugas"
        class="service-filter-reference"
        label="Petugas farmasi"
        placeholder="Semua Petugas Farmasi"
      />
      <FormInput
        v-model="farmasi.filterResepDepan.status_penyerahan"
        class="service-filter-reference"
        label="Status penyerahan"
        placeholder="Semua Status"
        jenis="select"
        :options="opsiPenyerahan"
      />
      <FormInput
        v-model="farmasi.filterResepDepan.keyword"
        class="service-filter-search"
        type="search"
        label="Pencarian resep depan"
        placeholder="Cari No. Resep, nama pasien, No. RM..."
      />
      <button type="submit" class="service-filter-submit">
        <ListFilter :size="17" />
        Tampilkan
      </button>
    </form>

    <p class="service-table-hint">
      Pilih nama pasien untuk melihat rincian etiket obat atau memproses serah terima obat. Geser tabel untuk melihat kolom lainnya.
    </p>

    <!-- Data Table Identik dengan Rawat Jalan -->
    <DataTable
      class="patient-list-table"
      :rows="farmasi.filteredResepDepan || []"
      data-key="id"
      empty-message="Data resep obat depan tidak ditemukan."
      paginator
      :rows-per-page="10"
      :rows-per-page-options="[10, 25, 50, 100]"
      clickable
      @row-click="farmasi.bukaModalEtiket($event.data)"
    >
      <Column header="No." style="width: 58px; text-align: center">
        <template #body="{ index }">
          <strong class="table-number">{{ Number(index) + 1 }}</strong>
        </template>
      </Column>

      <Column header="No. Resep" style="width: 175px">
        <template #body="{ data }">
          <strong><code>{{ data.no_resep }}</code></strong>
          <span>{{ data.tgl_perawatan }}</span>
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
            :aria-label="`Buka etiket ${data.nm_pasien}, RM ${data.no_rkm_medis}`"
            @click.stop="farmasi.bukaModalEtiket(data)"
          >
            {{ data.nm_pasien }}
            <ArrowUpRight :size="14" aria-hidden="true" />
          </button>
          <span>{{ data.umur || '-' }}</span>
        </template>
      </Column>

      <Column header="Nama Dokter">
        <template #body="{ data }">
          <span class="service-cell-primary">{{ data.dokter }}</span>
        </template>
      </Column>

      <Column header="Cara Bayar" style="width: 135px; min-width: 135px">
        <template #body="{ data }">
          <strong>{{ data.cara_bayar || '-' }}</strong>
        </template>
      </Column>

      <Column header="No. SEP" style="width: 165px; min-width: 165px">
        <template #body="{ data }">
          <strong style="white-space: nowrap"><code>{{ data.no_sep || '-' }}</code></strong>
        </template>
      </Column>

      <Column header="Petugas Farmasi">
        <template #body="{ data }">
          <span class="service-cell-primary">{{ data.petugas_farmasi }}</span>
        </template>
      </Column>

      <Column header="Total Biaya" style="width: 140px; text-align: right">
        <template #body="{ data }">
          <strong style="color: #0d9488">{{ formatRupiah(data.total_biaya) }}</strong>
        </template>
      </Column>

      <Column header="Status Penyerahan" style="width: 160px; text-align: center">
        <template #body="{ data }">
          <span
            class="patient-status"
            :class="{
              'status-selesai': data.status_penyerahan === 'Sudah Diserahkan',
              'status-menunggu': data.status_penyerahan === 'Belum Diserahkan',
            }"
          >
            {{ data.status_penyerahan }}
          </span>
          <span v-if="data.status_penyerahan === 'Sudah Diserahkan'" style="font-size: 11px; margin-top: 3px; display: block; color: var(--muted)">
            {{ data.penerima }}
          </span>
        </template>
      </Column>

      <Column header="Aksi" style="width: 130px; text-align: center">
        <template #body="{ data }">
          <button
            type="button"
            class="service-filter-submit"
            style="height: 32px; padding: 0 12px; font-size: 11px; margin: 0 auto;"
            @click.stop="farmasi.bukaModalEtiket(data)"
          >
            <Printer :size="12" />
            Etiket
          </button>
        </template>
      </Column>
    </DataTable>

    <!-- Modal Telaah Etiket & Penyerahan -->
    <div v-if="farmasi.modalEtiket" class="farmasi-modal-backdrop" @click.self="farmasi.modalEtiket = false">
      <div class="farmasi-modal-box">
        <header class="farmasi-modal-header">
          <div>
            <h3>Telaah Etiket & Penyerahan Obat</h3>
            <small style="color: var(--muted)">{{ farmasi.resepDepanTerpilih?.no_resep }} &bull; {{ farmasi.resepDepanTerpilih?.nm_pasien }}</small>
          </div>
          <button
            type="button"
            class="service-filter-submit"
            style="height: 32px; width: 32px; padding: 0; background: var(--surface-soft); color: var(--text); border: 1px solid var(--line)"
            @click="farmasi.modalEtiket = false"
          >
            <X :size="16" />
          </button>
        </header>

        <div class="farmasi-modal-body">
          <div style="padding: 14px; background: var(--surface-soft); border: 1px solid var(--line); border-radius: 10px; margin-bottom: 16px; font-size: 13px;">
            <div><span style="color: var(--muted)">Status Penyerahan:</span> <strong style="display: block">{{ farmasi.resepDepanTerpilih?.status_penyerahan }}</strong></div>
            <div v-if="farmasi.resepDepanTerpilih?.waktu_penyerahan !== '-'" style="margin-top: 6px;">
              <span style="color: var(--muted)">Waktu & Penerima:</span>
              <span style="display: block; font-weight: 500">{{ farmasi.resepDepanTerpilih?.waktu_penyerahan }} ({{ farmasi.resepDepanTerpilih?.penerima }})</span>
            </div>
          </div>

          <h4 style="margin: 0 0 12px; font-size: 14px; color: var(--text)">Label Etiket Obat:</h4>
          <div v-for="(et, i) in farmasi.resepDepanTerpilih?.etiket" :key="i" style="border: 1px solid var(--line); border-left: 4px solid #0d9488; border-radius: 8px; padding: 14px; margin-bottom: 10px; background: var(--surface-soft);">
            <div style="font-weight: 700; color: #0d9488; font-size: 14px">{{ et.obat }}</div>
            <div style="font-size: 13px; margin: 6px 0"><strong>Aturan Pakai:</strong> <code>{{ et.aturan }}</code></div>
            <div style="font-size: 12px; color: var(--muted)">Keterangan: {{ et.keterangan }}</div>
          </div>
        </div>

        <footer class="farmasi-modal-footer">
          <button
            type="button"
            class="service-filter-submit"
            style="background: transparent; color: var(--text); border: 1px solid var(--line)"
            @click="farmasi.modalEtiket = false"
          >
            Batal
          </button>
          <button
            type="button"
            class="service-filter-submit"
            style="background: transparent; color: var(--text); border: 1px solid var(--line)"
            @click="cetak"
          >
            <Printer :size="14" />
            Cetak Etiket
          </button>
          <button
            v-if="farmasi.resepDepanTerpilih?.status_penyerahan === 'Belum Diserahkan'"
            type="button"
            class="service-filter-submit"
            @click="farmasi.konfirmasiPenyerahan(farmasi.resepDepanTerpilih)"
          >
            <CheckCircle2 :size="14" />
            Konfirmasi Serah Terima
          </button>
        </footer>
      </div>
    </div>
  </div>
</template>
