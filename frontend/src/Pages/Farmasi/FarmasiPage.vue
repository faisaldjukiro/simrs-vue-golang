<script setup lang="ts">
import { reactive } from 'vue'
import { ClipboardList, Droplet, FileText, History, Pill, ShoppingCart } from '@lucide/vue'
import DataPenjualanTab from './Tabs/DataPenjualanTab.vue'
import InputPenjualanTab from './Tabs/InputPenjualanTab.vue'
import PenyerahanDarahTab from './Tabs/PenyerahanDarahTab.vue'
import PermintaanResepTab from './Tabs/PermintaanResepTab.vue'
import ResepObatDepanTab from './Tabs/ResepObatDepanTab.vue'
import { useFarmasi } from './useFarmasi'

const props = defineProps<{
  token?: string
  user?: any
}>()

const farmasi = reactive(useFarmasi(props))

const daftarSubMenu = [
  {
    key: 'permintaan_resep',
    label: 'Daftar Permintaan Resep',
    icon: ClipboardList,
    desc: 'Antrean e-resep dokter dari poli, IGD, dan bangsal',
  },
  {
    key: 'resep_depan',
    label: 'Resep Obat Depan',
    icon: FileText,
    desc: 'Pelayanan etiket & penyerahan obat rawat jalan',
  },
  {
    key: 'input_penjualan',
    label: 'Input Penjualan',
    icon: ShoppingCart,
    desc: 'Kasir penjualan obat langsung & pasien luar',
  },
  {
    key: 'data_penjualan',
    label: 'Data Penjualan',
    icon: History,
    desc: 'Riwayat transaksi nota penjualan obat & rekap',
  },
  {
    key: 'penyerahan_darah',
    label: 'Penyerahan Darah',
    icon: Droplet,
    desc: 'Pelayanan & serah terima darah UTD / BDRS',
  },
]
</script>

<template>
  <section class="patient-module service-patient-module farmasi-module">
    <!-- Header Modul seragam dengan Rawat Jalan & Rawat Inap -->
    <header class="patient-module-header">
      <div>
        <span>Pelayanan & Penunjang Medis</span>
        <h1>Instalasi Farmasi & Apotek</h1>
        <p>Pengelolaan antrean e-resep dokter, dispensing, pelayanan obat kasir, dan penyerahan darah.</p>
      </div>
    </header>

    <!-- Sub-menu Navigasi Farmasi (Segmented Tabs) -->
    <nav class="farmasi-nav-bar" aria-label="Submenu Farmasi">
      <button
        v-for="sub in daftarSubMenu"
        :key="sub.key"
        type="button"
        class="farmasi-nav-btn"
        :class="{ active: farmasi.tabAktif === sub.key }"
        @click="farmasi.tabAktif = sub.key as any"
      >
        <component :is="sub.icon" :size="16" />
        <span>{{ sub.label }}</span>
      </button>
    </nav>

    <!-- Konten Tab Aktif -->
    <div class="farmasi-content-body">
      <PermintaanResepTab
        v-if="farmasi.tabAktif === 'permintaan_resep'"
        :farmasi="farmasi"
      />

      <ResepObatDepanTab
        v-else-if="farmasi.tabAktif === 'resep_depan'"
        :farmasi="farmasi"
      />

      <InputPenjualanTab
        v-else-if="farmasi.tabAktif === 'input_penjualan'"
        :farmasi="farmasi"
      />

      <DataPenjualanTab
        v-else-if="farmasi.tabAktif === 'data_penjualan'"
        :farmasi="farmasi"
      />

      <PenyerahanDarahTab
        v-else-if="farmasi.tabAktif === 'penyerahan_darah'"
        :farmasi="farmasi"
      />
    </div>
  </section>
</template>

<style src="/src/Components/Tabs/patient-list.css" scoped></style>
<style src="./farmasi.css"></style>
