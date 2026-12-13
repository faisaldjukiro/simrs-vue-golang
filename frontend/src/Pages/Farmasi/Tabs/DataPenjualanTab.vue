<script setup lang="ts">
import { ArrowUpRight, CreditCard, DollarSign, Eye, ListFilter, Printer, ShoppingBag, X } from '@lucide/vue'
import Column from 'primevue/column'
import DataTable from '../../../Components/Ui/DataTable.vue'
import FormInput from '../../../Components/Ui/FormInput.vue'

const props = defineProps<{
  farmasi: any
}>()

const opsiStatusBayar = [
  { value: '', label: 'Semua Status Bayar' },
  { value: 'Lunas', label: 'Lunas' },
  { value: 'Piutang', label: 'Piutang' },
]

const opsiKategori = [
  { value: '', label: 'Semua Kategori Pembeli' },
  { value: 'Umum / Bebas', label: 'Umum / Bebas' },
  { value: 'Karyawan RS', label: 'Karyawan RS' },
  { value: 'Mitra Luar', label: 'Mitra Luar' },
]

function formatRupiah(val: number) {
  return new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(val || 0)
}

function cetak() {
  if (typeof window !== 'undefined') window.print()
}
</script>

<template>
  <div class="data-penjualan-tab">
    <!-- Tiga Kartu Ringkasan Omset & Transaksi -->
    <div class="farmasi-metrics">
      <div class="farmasi-metric-card">
        <div>
          <div class="farmasi-metric-label">TOTAL TRANSAKSI</div>
          <div class="farmasi-metric-val">{{ (farmasi.daftarRiwayatPenjualan || []).length }} Nota</div>
        </div>
        <ShoppingBag :size="32" color="#0d9488" />
      </div>

      <div class="farmasi-metric-card">
        <div>
          <div class="farmasi-metric-label">TOTAL OMSET PENJUALAN</div>
          <div class="farmasi-metric-val" style="color: #0d9488">
            {{ formatRupiah((farmasi.daftarRiwayatPenjualan || []).reduce((a: number, b: any) => a + (b.total_belanja || 0), 0)) }}
          </div>
        </div>
        <DollarSign :size="32" color="#0d9488" />
      </div>

      <div class="farmasi-metric-card">
        <div>
          <div class="farmasi-metric-label">PIUTANG BELUM LUNAS</div>
          <div class="farmasi-metric-val" style="color: #dc2626">
            {{ formatRupiah((farmasi.daftarRiwayatPenjualan || []).filter((r: any) => r.status_bayar === 'Piutang').reduce((a: number, b: any) => a + (b.total_belanja || 0), 0)) }}
          </div>
        </div>
        <CreditCard :size="32" color="#dc2626" />
      </div>
    </div>

    <!-- Form Filter Identik 100% dengan Rawat Jalan -->
    <form class="service-filters" @submit.prevent>
      <FormInput
        v-model="farmasi.filterDataPenjualan.tgl_mulai"
        label="Tanggal mulai"
        type="date"
      />
      <FormInput
        v-model="farmasi.filterDataPenjualan.tgl_selesai"
        label="Sampai dengan"
        type="date"
      />
      <FormInput
        v-model="farmasi.filterDataPenjualan.kategori"
        class="service-filter-reference"
        label="Kategori pembeli"
        placeholder="Semua Kategori"
        jenis="select"
        :options="opsiKategori"
      />
      <FormInput
        v-model="farmasi.filterDataPenjualan.petugas"
        class="service-filter-reference"
        label="Petugas kasir"
        placeholder="Semua Petugas Kasir"
      />
      <FormInput
        v-model="farmasi.filterDataPenjualan.status_bayar"
        class="service-filter-reference"
        label="Status bayar"
        placeholder="Semua Status"
        jenis="select"
        :options="opsiStatusBayar"
      />
      <FormInput
        v-model="farmasi.filterDataPenjualan.keyword"
        class="service-filter-search"
        type="search"
        label="Pencarian nota penjualan"
        placeholder="Cari No. Nota, nama pembeli, kasir..."
      />
      <button type="submit" class="service-filter-submit">
        <ListFilter :size="17" />
        Tampilkan
      </button>
    </form>

    <p class="service-table-hint">
      Pilih baris atau klik nama pembeli untuk melihat rincian nota dan opsi cetak ulang. Geser tabel untuk melihat kolom lainnya.
    </p>

    <!-- Data Table Identik dengan Rawat Jalan -->
    <DataTable
      class="patient-list-table"
      :rows="farmasi.filteredDataPenjualan || []"
      data-key="id"
      empty-message="Data penjualan obat tidak ditemukan."
      paginator
      :rows-per-page="10"
      :rows-per-page-options="[10, 25, 50, 100]"
      clickable
      @row-click="farmasi.bukaDetailNota($event.data)"
    >
      <Column header="No." style="width: 58px; text-align: center">
        <template #body="{ index }">
          <strong class="table-number">{{ Number(index) + 1 }}</strong>
        </template>
      </Column>

      <Column header="No. Nota" style="width: 175px">
        <template #body="{ data }">
          <strong><code>{{ data.no_nota }}</code></strong>
          <span>{{ data.tgl_jual }}</span>
        </template>
      </Column>

      <Column header="Nama Pembeli" style="min-width: 220px">
        <template #body="{ data }">
          <button
            type="button"
            class="service-patient-link"
            @click.stop="farmasi.bukaDetailNota(data)"
          >
            {{ data.nama_pembeli }}
            <ArrowUpRight :size="14" aria-hidden="true" />
          </button>
          <span>Kategori: {{ data.kategori }}</span>
        </template>
      </Column>

      <Column header="Petugas Kasir">
        <template #body="{ data }">
          <span class="service-cell-primary">{{ data.petugas }}</span>
        </template>
      </Column>

      <Column header="Total Tagihan" style="width: 150px; text-align: right">
        <template #body="{ data }">
          <strong style="color: #0d9488">{{ formatRupiah(data.total_belanja) }}</strong>
        </template>
      </Column>

      <Column header="Status Bayar" style="width: 140px; text-align: center">
        <template #body="{ data }">
          <span
            class="patient-status"
            :class="{
              'status-lunas': data.status_bayar === 'Lunas',
              'status-piutang': data.status_bayar === 'Piutang',
            }"
          >
            {{ data.status_bayar }}
          </span>
        </template>
      </Column>

      <Column header="Aksi" style="width: 110px; text-align: center">
        <template #body="{ data }">
          <button
            type="button"
            class="service-filter-submit"
            style="height: 32px; padding: 0 12px; font-size: 11px; margin: 0 auto;"
            @click.stop="farmasi.bukaDetailNota(data)"
          >
            <Eye :size="13" />
            Detail
          </button>
        </template>
      </Column>
    </DataTable>

    <!-- Modal Detail Nota Penjualan -->
    <div v-if="farmasi.modalDetailNota" class="farmasi-modal-backdrop" @click.self="farmasi.modalDetailNota = false">
      <div class="farmasi-modal-box">
        <header class="farmasi-modal-header">
          <div>
            <h3>Rincian Nota Penjualan</h3>
            <small style="color: var(--muted)">No. Nota: {{ farmasi.notaTerpilih?.no_nota }}</small>
          </div>
          <button
            type="button"
            class="service-filter-submit"
            style="height: 32px; width: 32px; padding: 0; background: var(--surface-soft); color: var(--text); border: 1px solid var(--line)"
            @click="farmasi.modalDetailNota = false"
          >
            <X :size="16" />
          </button>
        </header>

        <div class="farmasi-modal-body">
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 10px; margin-bottom: 16px; padding: 14px; background: var(--surface-soft); border: 1px solid var(--line); border-radius: 10px; font-size: 13px;">
            <div><span style="color: var(--muted)">Waktu Transaksi:</span> <strong style="display: block">{{ farmasi.notaTerpilih?.tgl_jual }}</strong></div>
            <div><span style="color: var(--muted)">Nama Pembeli:</span> <strong style="display: block">{{ farmasi.notaTerpilih?.nama_pembeli }}</strong></div>
            <div><span style="color: var(--muted)">Kasir:</span> <span style="display: block; font-weight: 500">{{ farmasi.notaTerpilih?.petugas }}</span></div>
            <div><span style="color: var(--muted)">Status Bayar:</span> <span class="patient-status" :class="farmasi.notaTerpilih?.status_bayar === 'Lunas' ? 'status-lunas' : 'status-piutang'">{{ farmasi.notaTerpilih?.status_bayar }}</span></div>
          </div>

          <h4 style="margin: 0 0 10px; font-size: 14px; color: var(--text)">Item Obat Terjual:</h4>
          <div class="patient-table-wrap" style="margin-top: 0">
            <table>
              <thead>
                <tr>
                  <th style="width: 40px; text-align: center">No</th>
                  <th>Nama Obat</th>
                  <th>Satuan</th>
                  <th style="text-align: right">Harga</th>
                  <th style="text-align: center">Qty</th>
                  <th style="text-align: right">Subtotal</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(it, idx) in farmasi.notaTerpilih?.items" :key="idx">
                  <td style="text-align: center"><strong>{{ Number(idx) + 1 }}</strong></td>
                  <td><strong>{{ it.nama_obat }}</strong></td>
                  <td>{{ it.satuan }}</td>
                  <td style="text-align: right">{{ formatRupiah(it.harga) }}</td>
                  <td style="text-align: center; font-weight: 600">{{ it.jumlah }}</td>
                  <td style="text-align: right; font-weight: 700; color: #0d9488">{{ formatRupiah(it.subtotal) }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <footer class="farmasi-modal-footer">
          <button
            type="button"
            class="service-filter-submit"
            style="background: transparent; color: var(--text); border: 1px solid var(--line)"
            @click="farmasi.modalDetailNota = false"
          >
            Tutup
          </button>
          <button
            type="button"
            class="service-filter-submit"
            @click="cetak"
          >
            <Printer :size="14" />
            Cetak Ulang Nota
          </button>
        </footer>
      </div>
    </div>
  </div>
</template>
