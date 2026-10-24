<script setup lang="ts">
import {
  ChevronDown,
  ChevronUp,
  FileText,
  LoaderCircle,
  Pencil,
  RefreshCw,
  Save,
  Trash2,
  X,
} from '@lucide/vue'
import PrimeColumn from 'primevue/column'
import DataTable from '../../../Components/Ui/DataTable.vue'
import FormInput from '../../../Components/Ui/FormInput.vue'
import TableSearch from '../../../Components/Ui/TableSearch.vue'
import { useCatatanPasien } from './useCatatanPasien'
import './catatan-pasien.css'

const props = defineProps<{
  token: string
  patient: Record<string, any>
  moduleName?: string
}>()

const {
  loading,
  saving,
  deleting,
  error,
  noRkmMedis,
  namaPasien,
  records,
  filteredRecords,
  searchKeyword,
  form,
  formVisible,
  editingKey,
  deleteTarget,
  berubah,
  resetForm,
  editCatatan,
  formatDate,
  muatCatatan,
  simpanCatatan,
  hapusCatatan,
} = useCatatanPasien(props)
</script>

<template>
  <section class="clinical-page">
    <!-- Card Form Input Sesuai Pola CPPT/SOAP -->
    <article class="clinical-form-card">
      <header class="clinical-section-header">
        <div>
          <span>Catatan Pasien Terintegrasi</span>
          <h3>{{ editingKey ? 'Edit Catatan Pasien' : 'Input Catatan Pasien' }}</h3>
          <p>Catatan khusus rekam medis yang berlaku lintas pelayanan di SIMRS.</p>
        </div>

        <div class="clinical-section-tools">
          <button
            v-if="editingKey"
            type="button"
            class="clinical-button secondary"
            :disabled="saving || deleting"
            @click="resetForm"
          >
            <X :size="15" /> Batal Edit
          </button>

          <button
            type="button"
            class="clinical-button secondary"
            :disabled="loading || saving || deleting"
            title="Segarkan data catatan dari SIMRS"
            @click="muatCatatan"
          >
            <RefreshCw :size="15" :class="{ spin: loading }" /> Segarkan
          </button>

          <button
            type="button"
            class="clinical-button toggle icon-only"
            :title="formVisible ? 'Sembunyikan Form Input' : 'Tampilkan Form Input'"
            :aria-label="formVisible ? 'Sembunyikan Form Input' : 'Tampilkan Form Input'"
            @click="formVisible = !formVisible"
          >
            <ChevronUp v-if="formVisible" :size="15" />
            <ChevronDown v-else :size="15" />
          </button>
        </div>
      </header>

      <form v-show="formVisible" class="clinical-form" @submit.prevent="simpanCatatan">
        <fieldset class="form-compact" :disabled="saving || deleting">
          <div class="clinical-time-grid" style="grid-template-columns: 150px 140px 1fr;">
            <FormInput
              v-model="form.tanggal"
              label="Tanggal Catatan"
              type="date"
              required
            />
            <FormInput
              v-model="form.jam"
              label="Jam (WITA)"
              type="time"
              step="1"
              required
            />
          </div>

          <div class="catatan-pasien-grid" style="margin-top: 8px;">
            <FormInput
              v-model="form.catatan"
              label="Isi Catatan Pasien (Tabel catatan_pasien SIMRS Khanza)"
              jenis="textarea"
              :rows="5"
              maxlength="5000"
              placeholder="Tuliskan catatan khusus pasien (misal: riwayat alergi obat/makanan berat, catatan penting perilaku, instruksi khusus pelayanan lintas kunjungan)..."
              required
            />
          </div>

          <footer class="clinical-form-actions">
            <button
              v-if="berubah"
              type="button"
              class="clinical-button secondary"
              :disabled="saving || deleting"
              @click="resetForm"
            >
              <X :size="15" /> Batal / Reset
            </button>

            <button
              type="submit"
              class="clinical-button primary"
              :disabled="saving || deleting || !form.catatan.trim()"
            >
              <LoaderCircle v-if="saving" class="spin" :size="15" />
              <Save v-else :size="15" />
              {{ saving ? 'Menyimpan...' : editingKey ? 'Simpan Perubahan' : 'Simpan Catatan Pasien' }}
            </button>
          </footer>
        </fieldset>
      </form>
    </article>

    <!-- Card Tabel Riwayat Catatan Sesuai Pola CPPT .clinical-history-card -->
    <article class="clinical-history-card">
      <header class="clinical-section-header">
        <div>
          <span>Riwayat Catatan Pasien</span>
          <h3>Daftar Catatan Pasien</h3>
          <p>
            <template v-if="searchKeyword">{{ filteredRecords.length }} dari {{ records.length }} catatan ditampilkan</template>
            <template v-else>{{ records.length }} catatan tersimpan di SIMRS</template>
          </p>
        </div>

        <TableSearch
          v-if="records.length > 0"
          v-model="searchKeyword"
          placeholder="Cari catatan pasien..."
          :total="records.length"
          :filtered="filteredRecords.length"
        />
      </header>

      <div v-if="loading" class="clinical-state">
        <LoaderCircle class="spin" :size="25" />
        <strong>Menarik catatan pasien dari SIMRS...</strong>
      </div>

      <div v-else-if="error" class="clinical-state error">
        <strong>{{ error }}</strong>
        <button type="button" @click="muatCatatan">Coba Lagi</button>
      </div>

      <div v-else-if="records.length === 0" class="clinical-state">
        <FileText :size="24" />
        <strong>Belum ada catatan untuk pasien ini. Silakan tambahkan melalui form di atas.</strong>
      </div>

      <DataTable
        v-else
        :rows="filteredRecords"
        data-key="jam"
        empty-message="Catatan pasien tidak ditemukan."
      >
        <PrimeColumn header="TANGGAL / JAM" style="min-width: 140px; width: 170px;">
          <template #body="{ data }">
            <div class="clinical-table-main">
              <strong>{{ formatDate(data.tanggal) }}</strong>
              <span>{{ data.jam }} WITA</span>
            </div>
          </template>
        </PrimeColumn>

        <PrimeColumn header="ISI CATATAN PASIEN" style="min-width: 320px;">
          <template #body="{ data }">
            <div class="clinical-table-note">{{ data.catatan }}</div>
          </template>
        </PrimeColumn>

        <PrimeColumn header="AKSI" style="width: 130px; text-align: center;">
          <template #body="{ data }">
            <div class="clinical-table-actions">
              <button
                type="button"
                title="Edit catatan ini"
                :disabled="saving || deleting"
                @click="editCatatan(data)"
              >
                <Pencil :size="13" /> Edit
              </button>
              <button
                type="button"
                class="danger"
                title="Hapus catatan ini"
                :disabled="saving || deleting"
                @click="deleteTarget = data"
              >
                <Trash2 :size="13" /> Hapus
              </button>
            </div>
          </template>
        </PrimeColumn>
      </DataTable>
    </article>

    <!-- Modal Konfirmasi Hapus Mengikuti Pola CPPT .clinical-confirm-dialog -->
    <div v-if="deleteTarget" class="clinical-confirm-backdrop" @click.self="deleteTarget = null">
      <section class="clinical-confirm-dialog" role="dialog" aria-modal="true">
        <h3>Hapus Catatan Pasien?</h3>
        <p>
          Catatan tanggal <strong>{{ formatDate(deleteTarget.tanggal) }}</strong> pukul <strong>{{ deleteTarget.jam }}</strong>
          akan dihapus dari tabel <code>catatan_pasien</code> SIMRS Khanza.
        </p>
        <div>
          <button
            type="button"
            class="clinical-button secondary"
            :disabled="deleting"
            @click="deleteTarget = null"
          >
            Batal
          </button>
          <button
            type="button"
            class="clinical-button danger"
            :disabled="deleting"
            @click="hapusCatatan"
          >
            <LoaderCircle v-if="deleting" class="spin" :size="15" />
            <Trash2 v-else :size="15" />
            {{ deleting ? 'Menghapus...' : 'Ya, Hapus' }}
          </button>
        </div>
      </section>
    </div>
  </section>
</template>
