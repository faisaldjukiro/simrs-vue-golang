<script setup lang="ts">
import { ArrowUpRight, CheckCircle2, Eye, ListFilter, Plus, Search, X } from '@lucide/vue'
import Column from 'primevue/column'
import DataTable from '../../../Components/Ui/DataTable.vue'
import FormInput from '../../../Components/Ui/FormInput.vue'

const props = defineProps<{
  farmasi: any
}>()

function formatStokDepo(stok: number): string {
  return stok.toFixed(2).replace(/\.00$/, '')
}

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

    <p class="service-table-hint">
      Pilih nama atau baris pasien untuk membuka telaah resep. Geser tabel untuk melihat kolom lainnya.
    </p>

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

      <Column header="Status" style="width: 140px; min-width: 140px; text-align: center">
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
    <div v-if="farmasi.modalDetailPermintaan" class="farmasi-modal-backdrop" @click.self="farmasi.modalDetailPermintaan = false">
      <div class="farmasi-modal-box farmasi-modal-resep">
        <header class="farmasi-modal-header">
          <div>
            <h3>Telaah & Pelayanan Resep Dokter</h3>
            <small style="color: var(--muted)">No. Resep: <strong>{{ farmasi.permintaanTerpilih?.no_resep }}</strong></small>
          </div>
          <button
            type="button"
            class="service-filter-submit"
            style="height: 32px; width: 32px; padding: 0; background: var(--surface-soft); color: var(--text); border: 1px solid var(--line)"
            @click="farmasi.modalDetailPermintaan = false"
          >
            <X :size="16" />
          </button>
        </header>

        <div class="farmasi-modal-body" style="max-height: 75vh; overflow-y: auto;">
          <!-- Ringkasan Pasien & Resep -->
          <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 12px; margin-bottom: 16px; padding: 14px; background: var(--surface-soft); border: 1px solid var(--line); border-radius: 10px; font-size: 13px;">
            <div><span style="color: var(--muted)">Nama Pasien:</span> <strong style="display: block">{{ farmasi.permintaanTerpilih?.nm_pasien }} ({{ farmasi.permintaanTerpilih?.umur }})</strong></div>
            <div><span style="color: var(--muted)">No. Rekam Medis:</span> <strong style="display: block"><code>{{ farmasi.permintaanTerpilih?.no_rkm_medis }}</code></strong></div>
            <div><span style="color: var(--muted)">No. Rawat:</span> <strong style="display: block"><code>{{ farmasi.permintaanTerpilih?.no_rawat }}</code></strong></div>
            <div><span style="color: var(--muted)">Asal Unit:</span> <span style="display: block; font-weight: 500">{{ farmasi.permintaanTerpilih?.unit_asal }} ({{ farmasi.permintaanTerpilih?.jenis_pelayanan }})</span></div>
            <div><span style="color: var(--muted)">Dokter Peresep:</span> <span style="display: block; font-weight: 500">{{ farmasi.permintaanTerpilih?.dokter_peresep }}</span></div>
            <div><span style="color: var(--muted)">Cara Bayar / SEP:</span> <span style="display: block; font-weight: 600">{{ farmasi.permintaanTerpilih?.cara_bayar }} / <code>{{ farmasi.permintaanTerpilih?.no_sep }}</code></span></div>
          </div>

          <!-- Loading state -->
          <p v-if="farmasi.depoStok" style="font-size: 13px; color: var(--muted)">
            Depo sumber stok: <strong style="color: var(--text)">{{ farmasi.depoStok }}</strong>
          </p>

          <div v-if="farmasi.loadingDetail" style="padding: 30px; text-align: center; color: var(--muted)">
            Memuat rincian resep dan stok obat...
          </div>

          <div v-else>
            <!-- 1. OBAT NON RACIKAN -->
            <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px;">
              <h4 style="margin: 0; font-size: 14px; color: var(--text)">Rincian Obat Dokter (Non-Racikan):</h4>
              <small style="color: var(--muted)">Qty dan Aturan Pakai dapat disesuaikan petugas apotek</small>
            </div>

            <div class="patient-table-wrap" style="margin-top: 0; margin-bottom: 16px;">
              <table>
                <thead>
                  <tr>
                    <th style="width: 40px; text-align: center">No</th>
                    <th>Nama Obat / Alkes</th>
                    <th>Satuan</th>
                    <th style="width: 90px; text-align: center">Stok Depo</th>
                    <th style="width: 100px; text-align: center">Qty Beri</th>
                    <th>Aturan Pakai (Signa)</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-if="farmasi.obatTelaah.length === 0">
                    <td colspan="6" style="text-align: center; color: var(--muted); padding: 12px;">Tidak ada obat non-racikan.</td>
                  </tr>
                  <tr v-for="(item, idx) in farmasi.obatTelaah" :key="item.kode_brng">
                    <td style="text-align: center"><strong>{{ Number(idx) + 1 }}</strong></td>
                    <td>
                      <strong>{{ item.nama_brng }}</strong>
                      <div style="font-size: 11px; color: var(--muted)">Kode: {{ item.kode_brng }}</div>
                    </td>
                    <td>{{ item.satuan }}</td>
                    <td style="text-align: center">
                      <span :style="{ color: Number(item.stok) <= 0 ? 'var(--danger, #f43f5e)' : 'inherit', fontWeight: 'bold' }">
                        {{ formatStokDepo(item.stok) }}
                      </span>
                    </td>
                    <td style="text-align: center">
                      <input
                        v-if="farmasi.permintaanTerpilih?.status === 'Belum Terlayani'"
                        v-model.number="item.jml"
                        type="number"
                        min="1"
                        style="width: 70px; text-align: center; padding: 4px; border-radius: 6px; border: 1px solid var(--line); background: var(--bg); color: var(--text);"
                      />
                      <strong v-else>{{ item.jml }}</strong>
                    </td>
                    <td>
                      <input
                        v-if="farmasi.permintaanTerpilih?.status === 'Belum Terlayani'"
                        v-model="item.aturan_pakai"
                        type="text"
                        style="width: 100%; padding: 4px 8px; border-radius: 6px; border: 1px solid var(--line); background: var(--bg); color: var(--text); font-size: 12px;"
                        placeholder="Contoh: 3 x 1 tablet sesudah makan"
                      />
                      <code v-else style="font-size: 12px">{{ item.aturan_pakai }}</code>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>

            <!-- 2. OBAT RACIKAN -->
            <div v-if="farmasi.racikanTelaah.length > 0" style="margin-bottom: 16px;">
              <h4 style="margin: 0 0 8px; font-size: 14px; color: var(--text)">Resep Racikan:</h4>
              <div v-for="rc in farmasi.racikanTelaah" :key="rc.no_racik" style="padding: 12px; border: 1px solid var(--line); border-radius: 8px; margin-bottom: 10px; background: var(--surface-soft);">
                <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px;">
                  <div>
                    <strong style="color: var(--primary)">{{ rc.nama_racik }}</strong>
                    <span style="margin-left: 8px; font-size: 12px; color: var(--muted)">({{ rc.nm_metode }} - {{ rc.jml_dr }} bungkus/kapsul)</span>
                  </div>
                  <code style="font-size: 12px">{{ rc.aturan_pakai }}</code>
                </div>

                <table style="width: 100%; font-size: 12px;">
                  <thead>
                    <tr style="border-bottom: 1px solid var(--line); color: var(--muted)">
                      <th style="text-align: left; padding: 4px;">Bahan Obat</th>
                      <th style="width: 80px; text-align: center; padding: 4px;">Kandungan</th>
                      <th style="width: 80px; text-align: center; padding: 4px;">Jumlah</th>
                      <th style="width: 80px; text-align: center; padding: 4px;">Stok Depo</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="det in rc.detail" :key="det.kode_brng">
                      <td style="padding: 4px;">{{ det.nama_brng }} ({{ det.satuan }})</td>
                      <td style="text-align: center; padding: 4px;">{{ det.kandungan || '-' }}</td>
                      <td style="text-align: center; padding: 4px;"><strong>{{ det.jml }}</strong></td>
                      <td style="text-align: center; padding: 4px;">{{ formatStokDepo(det.stok) }}</td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>

            <!-- 3. CARI & TAMBAH OBAT PENGGANTI (SUBSTITUSI) -->
            <div v-if="farmasi.permintaanTerpilih?.status === 'Belum Terlayani'" style="margin-top: 16px; padding: 14px; border: 1px dashed var(--line); border-radius: 10px; background: rgba(0, 0, 0, 0.1);">
              <label style="display: block; font-size: 13px; font-weight: 600; margin-bottom: 6px; color: var(--text)">
                + Cari & Tambah Obat Pengganti (Substitusi Obat Kosong / Alkes Tambahan):
              </label>
              <div style="display: flex; gap: 8px;">
                <input
                  v-model="farmasi.keywordCariObat"
                  type="text"
                  placeholder="Ketik minimal 2 karakter nama obat / kode barang..."
                  style="flex: 1; padding: 8px 12px; border-radius: 8px; border: 1px solid var(--line); background: var(--bg); color: var(--text); font-size: 13px;"
                  @keyup.enter="farmasi.cariObatPengganti"
                />
                <button
                  type="button"
                  class="service-filter-submit"
                  style="height: 38px; padding: 0 16px;"
                  :disabled="farmasi.mencariObat"
                  @click="farmasi.cariObatPengganti"
                >
                  <Search :size="15" />
                  {{ farmasi.mencariObat ? 'Mencari...' : 'Cari Obat' }}
                </button>
              </div>

              <!-- Hasil Pencarian Dropdown/List -->
              <div v-if="farmasi.hasilCariObat.length > 0" style="margin-top: 10px; max-height: 180px; overflow-y: auto; background: var(--surface); border: 1px solid var(--line); border-radius: 8px;">
                <div
                  v-for="item in farmasi.hasilCariObat"
                  :key="item.kode_brng"
                  style="display: flex; justify-content: space-between; align-items: center; padding: 8px 12px; border-bottom: 1px solid var(--line); font-size: 12px;"
                >
                  <div>
                    <strong>{{ item.nama_brng }}</strong>
                    <span style="margin-left: 8px; color: var(--muted)">Stok: <strong :style="{ color: item.stok <= 0 ? 'red' : 'green' }">{{ item.stok }}</strong> {{ item.satuan }}</span>
                  </div>
                  <button
                    type="button"
                    class="service-filter-submit"
                    style="height: 26px; padding: 0 10px; font-size: 11px;"
                    @click="farmasi.pilihObatPengganti(item)"
                  >
                    <Plus :size="12" />
                    Pilih
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>

        <footer class="farmasi-modal-footer">
          <button
            type="button"
            class="service-filter-submit"
            style="background: transparent; color: var(--text); border: 1px solid var(--line)"
            @click="farmasi.modalDetailPermintaan = false"
          >
            Tutup
          </button>
          
          <button
            v-if="farmasi.permintaanTerpilih?.status === 'Belum Terlayani'"
            type="button"
            class="service-filter-submit"
            :disabled="farmasi.savingValidasi || farmasi.loadingDetail"
            @click="farmasi.prosesValidasiResep"
          >
            <CheckCircle2 :size="15" />
            {{ farmasi.savingValidasi ? 'Menyimpan & Memvalidasi...' : 'Simpan & Validasi Resep' }}
          </button>

          <span v-else style="font-size: 12px; color: var(--muted); align-self: center;">
            Resep tervalidasi pada {{ farmasi.permintaanTerpilih?.tgl_perawatan }} {{ farmasi.permintaanTerpilih?.jam }}
          </span>
        </footer>
      </div>
    </div>
  </div>
</template>

<style src="/src/Components/Tabs/patient-list.css" scoped></style>
