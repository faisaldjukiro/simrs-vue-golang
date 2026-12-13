<script setup lang="ts">
import { computed } from 'vue'
import { Check, Plus, RefreshCw, ShoppingCart, Trash2 } from '@lucide/vue'
import FormInput from '../../../Components/Ui/FormInput.vue'

const props = defineProps<{
  farmasi: any
}>()

const opsiKategoriPembeli = [
  { value: 'Umum / Bebas', label: 'Umum / Bebas' },
  { value: 'Karyawan RS', label: 'Karyawan RS' },
  { value: 'Pasien Luar', label: 'Pasien Luar' },
  { value: 'Resep Dokter Luar', label: 'Resep Dokter Luar' },
]

const opsiMasterObat = computed(() => {
  return (props.farmasi?.masterObatSample || []).map((o: any) => ({
    value: o.kode_obat,
    label: `${o.nama_obat} (Stok: ${o.stok} | Rp ${o.harga?.toLocaleString('id-ID') || 0})`
  }))
})

function formatRupiah(val: number) {
  return new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(val || 0)
}

function handlePilihObat(val: any) {
  props.farmasi.pilihMasterObat(val)
}

function simpanPreview() {
  if (typeof window !== 'undefined') {
    window.alert('Transaksi berhasil disimpan! (Mode Frontend Preview)')
  }
}
</script>

<template>
  <div class="input-penjualan-tab">
    <div class="pos-layout">
      <!-- Sisi Kiri: Form Transaksi & Keranjang Item -->
      <div class="pos-main">
        <!-- Informasi Nota & Pembeli -->
        <div class="pos-card" style="margin-bottom: 14px;">
          <div class="pos-card-header">
            <span>Informasi Transaksi Penjualan</span>
            <span style="font-weight: 700; color: #0d9488"><code>{{ farmasi.formPenjualan.nota_penjualan }}</code></span>
          </div>

          <div class="pos-form-grid">
            <FormInput
              v-model="farmasi.formPenjualan.tgl_jual"
              type="date"
              label="Tanggal"
            />
            <FormInput
              v-model="farmasi.formPenjualan.kategori_pembeli"
              jenis="select"
              label="Kategori Pembeli"
              :options="opsiKategoriPembeli"
            />
            <FormInput
              v-model="farmasi.formPenjualan.nm_pasien"
              label="Nama Pembeli / Pasien"
              placeholder="Contoh: Ny. Ratna / Umum"
            />
            <FormInput
              v-model="farmasi.formPenjualan.petugas"
              label="Petugas Kasir"
              disabled
            />
          </div>
        </div>

        <!-- Form Tambah Item Obat -->
        <div class="pos-card" style="margin-bottom: 14px;">
          <div class="pos-card-header">
            <span>Pilih Obat & Alkes</span>
            <span class="patient-status status-selesai">Stok Tersedia: {{ farmasi.formTambahObat.stok }}</span>
          </div>

          <div style="margin-bottom: 12px;">
            <FormInput
              :model-value="farmasi.formTambahObat.kode_obat"
              jenis="select"
              label="Cari Obat / Alkes"
              :options="opsiMasterObat"
              placeholder="-- Pilih Obat dari Master --"
              @update:model-value="handlePilihObat"
            />
          </div>

          <div class="pos-form-grid" style="grid-template-columns: 140px 100px 100px 1fr auto; align-items: flex-end;">
            <FormInput
              :model-value="formatRupiah(farmasi.formTambahObat.harga)"
              label="Harga Satuan"
              disabled
            />
            <FormInput
              v-model.number="farmasi.formTambahObat.jumlah"
              type="number"
              label="Jumlah (Qty)"
              min="1"
            />
            <FormInput
              v-model.number="farmasi.formTambahObat.diskon_persen"
              type="number"
              label="Diskon (%)"
              min="0"
              max="100"
            />
            <FormInput
              v-model="farmasi.formTambahObat.aturan_pakai"
              label="Aturan Pakai (Signa)"
              placeholder="Contoh: 3 x 1 tablet sesudah makan"
            />
            <button
              type="button"
              class="service-filter-submit"
              style="margin-bottom: 2px"
              :disabled="!farmasi.formTambahObat.kode_obat"
              @click="farmasi.tambahKeKeranjang"
            >
              <Plus :size="15" />
              Tambah
            </button>
          </div>
        </div>

        <!-- Tabel Keranjang Obat (Gaya Patient Table) -->
        <div class="pos-card">
          <div class="pos-card-header">
            <span>Keranjang Belanja Obat ({{ farmasi.keranjangPenjualan.length }} item)</span>
          </div>

          <div class="patient-table-wrap" style="margin-top: 0">
            <table>
              <thead>
                <tr>
                  <th style="width: 40px; text-align: center">No</th>
                  <th>Nama Obat / Alkes</th>
                  <th style="text-align: right">Harga</th>
                  <th style="text-align: center">Qty</th>
                  <th style="text-align: center">Disc %</th>
                  <th style="text-align: right">Subtotal</th>
                  <th>Aturan Pakai</th>
                  <th style="width: 50px; text-align: center">Aksi</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(item, idx) in farmasi.keranjangPenjualan" :key="item.id">
                  <td style="text-align: center"><strong>{{ Number(idx) + 1 }}</strong></td>
                  <td>
                    <strong>{{ item.nama_obat }}</strong>
                    <span>Kode: <code>{{ item.kode_obat }}</code> &bull; Satuan: {{ item.satuan }}</span>
                  </td>
                  <td style="text-align: right">{{ formatRupiah(item.harga) }}</td>
                  <td style="text-align: center; font-weight: 600">{{ item.jumlah }}</td>
                  <td style="text-align: center">{{ item.diskon_persen }}%</td>
                  <td style="text-align: right; font-weight: 700; color: #0d9488">{{ formatRupiah(item.subtotal) }}</td>
                  <td><code style="font-size: 11px">{{ item.aturan_pakai || '-' }}</code></td>
                  <td style="text-align: center">
                    <button
                      type="button"
                      class="service-patient-link"
                      style="color: #dc2626;"
                      @click="farmasi.hapusItemKeranjang(idx)"
                    >
                      <Trash2 :size="15" />
                    </button>
                  </td>
                </tr>
                <tr v-if="farmasi.keranjangPenjualan.length === 0">
                  <td colspan="8" class="patient-empty">
                    Keranjang belanja obat masih kosong.
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <!-- Sisi Kanan: Summary & Kasir Pembayaran -->
      <div class="pos-sidebar">
        <div class="pos-card" style="position: sticky; top: 20px;">
          <div class="pos-card-header">
            <span style="display: flex; align-items: center; gap: 6px;">
              <ShoppingCart :size="16" color="#0d9488" />
              Rincian Pembayaran
            </span>
          </div>

          <div style="padding: 6px 0;">
            <div class="pos-summary-row">
              <span>Subtotal Belanja:</span>
              <strong style="color: var(--text); font-size: 15px;">{{ formatRupiah(farmasi.subtotalBelanja) }}</strong>
            </div>

            <div class="pos-summary-row" style="margin-top: 8px;">
              <span>Diskon Tambahan (Rp):</span>
              <div style="width: 130px;">
                <FormInput
                  v-model.number="farmasi.formPenjualan.diskon_tambahan"
                  type="number"
                  label=""
                  min="0"
                />
              </div>
            </div>

            <div class="pos-summary-row" style="margin-top: 8px;">
              <span>PPN (%):</span>
              <div style="width: 90px;">
                <FormInput
                  v-model.number="farmasi.formPenjualan.ppn"
                  type="number"
                  label=""
                  min="0"
                  max="100"
                />
              </div>
            </div>

            <div class="pos-summary-row pos-summary-total">
              <span>TOTAL BAYAR:</span>
              <span>{{ formatRupiah(farmasi.totalTagihanPenjualan) }}</span>
            </div>

            <div style="margin-top: 16px;">
              <FormInput
                v-model.number="farmasi.formPenjualan.nominal_bayar"
                type="number"
                label="Nominal Uang Diterima (Rp)"
                placeholder="0"
              />
            </div>

            <div class="pos-summary-row pos-summary-change" style="margin-top: 10px;">
              <span>Kembalian:</span>
              <span style="color: #059669; font-size: 16px;">{{ formatRupiah(farmasi.kembalianPenjualan) }}</span>
            </div>

            <!-- Tombol Aksi -->
            <div style="display: flex; flex-direction: column; gap: 8px; margin-top: 18px;">
              <button
                type="button"
                class="service-filter-submit"
                style="height: 44px; font-size: 14px;"
                :disabled="farmasi.keranjangPenjualan.length === 0 || farmasi.formPenjualan.nominal_bayar < farmasi.totalTagihanPenjualan"
                @click="simpanPreview"
              >
                <Check :size="16" />
                Simpan & Cetak Nota
              </button>

              <button
                type="button"
                class="service-filter-submit"
                style="height: 38px; background: transparent; color: var(--text); border: 1px solid var(--line)"
                @click="farmasi.resetFormPenjualan"
              >
                <RefreshCw :size="14" />
                Reset Form
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
