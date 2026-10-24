import { computed, reactive, ref, watch } from 'vue'
import { request } from '../../../lib/shared/http'
import { useNotifikasi } from '../../../lib/shared/useNotifikasi'
import type { ItemCatatanPasien, PropsCatatanPasien, ResponCatatanPasien } from '../../../types/catatanPasien'

function getWaktuSekarang() {
  const now = new Date()
  const tahun = now.getFullYear()
  const bulan = String(now.getMonth() + 1).padStart(2, '0')
  const hari = String(now.getDate()).padStart(2, '0')
  const jam = String(now.getHours()).padStart(2, '0')
  const menit = String(now.getMinutes()).padStart(2, '0')
  const detik = String(now.getSeconds()).padStart(2, '0')

  return {
    tanggal: `${tahun}-${bulan}-${hari}`,
    jam: `${jam}:${menit}:${detik}`,
  }
}

export function useCatatanPasien(props: PropsCatatanPasien) {
  const notifikasi = useNotifikasi()

  const loading = ref(false)
  const saving = ref(false)
  const deleting = ref(false)
  const error = ref('')

  const records = ref<ItemCatatanPasien[]>([])
  const searchKeyword = ref('')
  const formVisible = ref(true)
  const editingKey = ref<{ tanggal: string; jam: string } | null>(null)
  const deleteTarget = ref<ItemCatatanPasien | null>(null)

  const waktuAwal = getWaktuSekarang()
  const form = reactive({
    tanggal: waktuAwal.tanggal,
    jam: waktuAwal.jam,
    catatan: '',
  })

  const noRkmMedis = computed(() => {
    return String(props.patient?.no_rkm_medis || props.patient?.no_rekam_medis || '').trim()
  })

  const namaPasien = computed(() => {
    return String(props.patient?.nm_pasien || props.patient?.nama_pasien || '').trim()
  })

  const noRawat = computed(() => {
    return String(props.patient?.no_rawat || '').trim()
  })

  const filteredRecords = computed(() => {
    const q = searchKeyword.value.trim().toLowerCase()
    if (!q) return records.value
    return records.value.filter((item) => {
      return (
        item.catatan.toLowerCase().includes(q) ||
        item.tanggal.includes(q) ||
        item.jam.includes(q)
      )
    })
  })

  const berubah = computed(() => {
    if (editingKey.value) return true
    return form.catatan.trim().length > 0
  })

  function resetForm() {
    editingKey.value = null
    const waktu = getWaktuSekarang()
    form.tanggal = waktu.tanggal
    form.jam = waktu.jam
    form.catatan = ''
  }

  function editCatatan(item: ItemCatatanPasien) {
    editingKey.value = { tanggal: item.tanggal, jam: item.jam }
    form.tanggal = item.tanggal
    form.jam = item.jam
    form.catatan = item.catatan
    formVisible.value = true
  }

  function formatDate(tglStr: string) {
    if (!tglStr) return '-'
    const parts = tglStr.split('-')
    if (parts.length === 3) {
      return `${parts[2]}/${parts[1]}/${parts[0]}`
    }
    return tglStr
  }

  async function muatCatatan() {
    if (!noRkmMedis.value && !noRawat.value) {
      error.value = 'Nomor rekam medis atau nomor rawat pasien tidak tersedia.'
      records.value = []
      return
    }

    loading.value = true
    error.value = ''

    try {
      const query = new URLSearchParams()
      if (noRkmMedis.value) query.set('no_rkm_medis', noRkmMedis.value)
      if (noRawat.value) query.set('no_rawat', noRawat.value)

      const res = await request<ResponCatatanPasien>(`/api/catatan-pasien?${query.toString()}`, {
        headers: {
          Authorization: `Bearer ${props.token}`,
        },
      })

      records.value = res.daftar || []
    } catch (err: any) {
      const pesan = err?.message || 'Gagal memuat catatan pasien dari server.'
      error.value = pesan
      notifikasi.gagal(pesan)
    } finally {
      loading.value = false
    }
  }

  async function simpanCatatan() {
    if (!noRkmMedis.value && !noRawat.value) {
      notifikasi.peringatan('Nomor rekam medis pasien tidak ditemukan.')
      return
    }

    if (!form.catatan.trim()) {
      notifikasi.peringatan('Isi catatan pasien tidak boleh kosong.')
      return
    }

    saving.value = true
    error.value = ''

    try {
      if (editingKey.value) {
        await request('/api/catatan-pasien', {
          method: 'PUT',
          headers: {
            Authorization: `Bearer ${props.token}`,
          },
          body: JSON.stringify({
            no_rkm_medis: noRkmMedis.value,
            no_rawat: noRawat.value,
            tanggal_lama: editingKey.value.tanggal,
            jam_lama: editingKey.value.jam,
            tanggal: form.tanggal,
            jam: form.jam,
            catatan: form.catatan.trim(),
          }),
        })
        notifikasi.sukses('Perubahan catatan pasien berhasil disimpan.')
      } else {
        await request('/api/catatan-pasien', {
          method: 'POST',
          headers: {
            Authorization: `Bearer ${props.token}`,
          },
          body: JSON.stringify({
            no_rkm_medis: noRkmMedis.value,
            no_rawat: noRawat.value,
            tanggal: form.tanggal,
            jam: form.jam,
            catatan: form.catatan.trim(),
          }),
        })
        notifikasi.sukses('Catatan pasien baru berhasil ditambahkan ke SIMRS.')
      }

      resetForm()
      await muatCatatan()
    } catch (err: any) {
      const pesan = err?.message || 'Gagal menyimpan catatan pasien.'
      notifikasi.gagal(pesan)
    } finally {
      saving.value = false
    }
  }

  async function hapusCatatan() {
    if (!deleteTarget.value) return
    const target = deleteTarget.value

    deleting.value = true
    try {
      const query = new URLSearchParams({
        no_rkm_medis: target.no_rkm_medis,
        tanggal: target.tanggal,
        jam: target.jam,
      })

      await request(`/api/catatan-pasien?${query.toString()}`, {
        method: 'DELETE',
        headers: {
          Authorization: `Bearer ${props.token}`,
        },
      })

      deleteTarget.value = null
      notifikasi.sukses('Catatan pasien berhasil dihapus dari SIMRS.')

      if (
        editingKey.value &&
        editingKey.value.tanggal === target.tanggal &&
        editingKey.value.jam === target.jam
      ) {
        resetForm()
      }

      await muatCatatan()
    } catch (err: any) {
      const pesan = err?.message || 'Gagal menghapus catatan pasien.'
      notifikasi.gagal(pesan)
    } finally {
      deleting.value = false
    }
  }

  watch(
    [() => props.patient?.no_rawat, () => props.patient?.no_rkm_medis],
    () => {
      resetForm()
      muatCatatan()
    },
    { immediate: true }
  )

  return {
    loading,
    saving,
    deleting,
    error,
    noRkmMedis,
    namaPasien,
    noRawat,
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
  }
}
