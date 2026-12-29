#!/usr/bin/env bash
set -euo pipefail

: "${SIRAPI_API_BASE:?Isi SIRAPI_API_BASE, contoh http://localhost:8080}"
: "${SIRAPI_TOKEN:?Isi SIRAPI_TOKEN dari login development}"
: "${IDRG_UAT_NO_RAWAT:?Isi IDRG_UAT_NO_RAWAT pasien development}"

api_base="${SIRAPI_API_BASE%/}"
auth_header="Authorization: Bearer ${SIRAPI_TOKEN}"

assert_success() {
  local label="$1"
  local response="$2"
  if [[ "$response" != *'"success":true'* && "$response" != *'"sukses":true'* ]]; then
    echo "GAGAL: ${label}"
    echo "$response"
    exit 1
  fi
  echo "OK: ${label}"
}

post_process() {
  local action="$1"
  local claim="$2"
  curl --fail-with-body --silent --show-error \
    -X POST "${api_base}/api/idrg/proses" \
    -H "$auth_header" \
    -H 'Content-Type: application/json' \
    --data "{\"aksi\":\"${action}\",\"no_rawat\":\"${IDRG_UAT_NO_RAWAT}\",\"no_sep\":\"${IDRG_UAT_NO_SEP:-}\",\"pasien\":{},\"klaim\":${claim}}"
}

diagnosis_response="$(post_process search_diagnosis_idrg '{"keyword":"C64"}')"
assert_success 'Pencarian ICD-10 IM lokal' "$diagnosis_response"
[[ "$diagnosis_response" == *'"validcode"'* && "$diagnosis_response" == *'"accpdx"'* && "$diagnosis_response" == *'"im"'* ]] || {
  echo 'GAGAL: metadata ICD-10 IM tidak lengkap'
  exit 1
}

procedure_response="$(post_process search_procedures_idrg '{"keyword":"86.2"}')"
assert_success 'Pencarian ICD-9-CM IM lokal' "$procedure_response"
[[ "$procedure_response" == *'"validcode"'* && "$procedure_response" == *'"accpdx"'* && "$procedure_response" == *'"im"'* ]] || {
  echo 'GAGAL: metadata ICD-9-CM IM tidak lengkap'
  exit 1
}

if [[ "${IDRG_UAT_MUTATION:-no}" != "yes" ]]; then
  echo 'Pemeriksaan aman selesai. Set IDRG_UAT_MUTATION=yes dan IDRG_UAT_NO_SEP untuk menguji Grouping pada server development.'
  exit 0
fi

: "${IDRG_UAT_NO_SEP:?Wajib diisi untuk Grouping development}"
grouping_response="$(post_process grouping_idrg '{}')"
assert_success 'Grouping IDRG development' "$grouping_response"
[[ "$grouping_response" == *'"response_idrg"'* ]] || {
  echo 'GAGAL: response_idrg tidak ditemukan'
  echo "$grouping_response"
  exit 1
}

status_response="$(post_process get_claim_data '{}')"
assert_success 'Baca ulang status E-Klaim' "$status_response"
echo 'Integration test IDRG selesai. Lanjutkan checklist Final/Import/INA-CBG secara manual pada pasien uji.'
