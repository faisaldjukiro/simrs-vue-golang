import { request } from '../../lib/shared/http'

function getToken(customToken?: string): string {
  if (customToken) return customToken
  if (typeof window !== 'undefined') {
    return (
      localStorage.getItem('simrs_access_token') ||
      sessionStorage.getItem('simrs_access_token') ||
      ''
    )
  }
  return ''
}

function authHeaders(customToken?: string) {
  const token = getToken(customToken)
  return token ? { Authorization: `Bearer ${token}` } : {}
}

export interface FilterPermintaanResepParams {
  tgl_mulai?: string
  tgl_selesai?: string
  kd_dokter?: string
  kd_poli?: string
  status?: string
  jenis_pelayanan?: string
  keyword?: string
}

export interface ItemPermintaanResepDto {
  no_resep: string
  tgl_permintaan: string
  tgl_peresepan: string
  jam_peresepan: string
  no_rawat: string
  no_rkm_medis: string
  nm_pasien: string
  umur: string
  kd_dokter: string
  dokter_peresep: string
  unit_asal: string
  kd_poli: string
  jenis_pelayanan: string
  cara_bayar: string
  no_sep: string
  tgl_perawatan: string
  jam: string
  tgl_penyerahan: string
  jam_penyerahan: string
  status: string
  total_obat: number
  total_racik: number
}

export interface ObatItemDto {
  kode_brng: string
  nama_brng: string
  satuan: string
  jml: number
  aturan_pakai: string
  harga: number
  h_beli: number
  stok: number
  kapasitas: number
  racikan?: boolean
  asal_resep?: boolean
  kategori_fornas?: string
}

export interface RacikanBahanDto {
  kode_brng: string
  nama_brng: string
  satuan: string
  jml: number
  kandungan: string
  p1: number
  p2: number
  harga: number
  h_beli: number
  stok: number
  kapasitas: number
  kategori_fornas?: string
}

export interface RacikanItemDto {
  no_racik: string
  nama_racik: string
  kd_racik: string
  nm_metode: string
  jml_dr: number
  aturan_pakai: string
  keterangan: string
  detail: RacikanBahanDto[]
}

export interface DetailPermintaanResepDto {
  kode_depo: string
  nama_depo: string
  header: ItemPermintaanResepDto
  obat: ObatItemDto[]
  racikan: RacikanItemDto[]
  realisasi_obat?: ObatItemDto[]
}

export interface ValidasiResepPayload {
  no_resep: string
  no_rawat: string
  kd_bangsal?: string
  petugas?: string
  obat: ObatItemDto[]
  racikan: RacikanItemDto[]
}

export function fetchDaftarPermintaanResep(params: FilterPermintaanResepParams = {}, token?: string) {
  const query = new URLSearchParams()
  if (params.tgl_mulai) query.set('tgl_mulai', params.tgl_mulai)
  if (params.tgl_selesai) query.set('tgl_selesai', params.tgl_selesai)
  if (params.kd_dokter) query.set('kd_dokter', params.kd_dokter)
  if (params.kd_poli) query.set('kd_poli', params.kd_poli)
  if (params.status) query.set('status', params.status)
  if (params.jenis_pelayanan) query.set('jenis_pelayanan', params.jenis_pelayanan)
  if (params.keyword) query.set('keyword', params.keyword)

  const qs = query.toString()
  return request<ItemPermintaanResepDto[]>(`/api/farmasi/permintaan-resep${qs ? `?${qs}` : ''}`, {
    headers: authHeaders(token),
  })
}

export function fetchDetailPermintaanResep(noResep: string, token?: string) {
  return request<DetailPermintaanResepDto>(`/api/farmasi/permintaan-resep/detail/${encodeURIComponent(noResep)}`, {
    headers: authHeaders(token),
  })
}

export interface CariObatFarmasiOpsi {
  kdBangsal?: string
  posisi?: string
  kdPoli?: string
}

export function cariObatFarmasi(
  q: string,
  kdBangsalOrOpsi: string | CariObatFarmasiOpsi = '',
  token?: string,
) {
  const query = new URLSearchParams({ q })
  if (typeof kdBangsalOrOpsi === 'string') {
    if (kdBangsalOrOpsi) query.set('kd_bangsal', kdBangsalOrOpsi)
  } else if (kdBangsalOrOpsi) {
    if (kdBangsalOrOpsi.kdBangsal) query.set('kd_bangsal', kdBangsalOrOpsi.kdBangsal)
    if (kdBangsalOrOpsi.posisi) query.set('posisi', kdBangsalOrOpsi.posisi)
    if (kdBangsalOrOpsi.kdPoli) query.set('kd_poli', kdBangsalOrOpsi.kdPoli)
  }
  return request<ObatItemDto[]>(`/api/farmasi/permintaan-resep/cari-obat?${query.toString()}`, {
    headers: authHeaders(token),
  })
}

export function simpanValidasiResep(payload: ValidasiResepPayload, token?: string) {
  return request<{ pesan: string }>('/api/farmasi/permintaan-resep/validasi', {
    method: 'POST',
    headers: authHeaders(token),
    body: JSON.stringify(payload),
  })
}
