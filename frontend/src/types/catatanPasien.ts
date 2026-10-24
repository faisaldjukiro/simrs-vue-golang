export interface ItemCatatanPasien {
  no_rkm_medis: string
  tanggal: string
  jam: string
  catatan: string
}

export interface ResponCatatanPasien {
  no_rkm_medis: string
  nama_pasien: string
  daftar: ItemCatatanPasien[]
}

export interface PropsCatatanPasien {
  token: string
  patient: Record<string, any>
  moduleName?: string
}
