#!/usr/bin/env bash
# Cadangan harian database production: satu branch Neon per hari, terhapus sendiri setelah 7 hari.
# Dipanggil .github/workflows/backup.yml; panduan & cara memulihkan: docs/BACKUP.md.
#
# Repo ini publik, jadi log-nya juga publik: JANGAN mencetak respons API mentah. Respons membuat
# branch dapat memuat URL koneksi beserta password.
set -euo pipefail

: "${NEON_API_KEY:?wajib diisi}" "${NEON_PROJECT_ID:?wajib diisi}"
API="${NEON_API_URL:-https://console.neon.tech/api/v2}/projects/$NEON_PROJECT_ID/branches"
RETENTION_DAYS=7 # Dijanjikan di /privacy: ubah di sini = ubah juga namespace Privacy.
MAX_BYTES=$((1024 * 1024 * 1024)) # Paket Free: 1 GB per project, dihitung dari jumlah semua branch.

body=$(mktemp)
trap 'rm -f "$body"' EXIT

call() { # metode, data JSON (opsional)
  local status
  status=$(curl -sS --max-time 60 -o "$body" -w '%{http_code}' -X "$1" "$API" \
    -H "Authorization: Bearer $NEON_API_KEY" -H 'Content-Type: application/json' ${2:+--data "$2"})
  if [[ $status != 2* ]]; then
    echo "::error::Neon API $1 gagal ($status): $(jq -r '.message // "tanpa pesan"' "$body" 2>/dev/null || echo 'respons bukan JSON')"
    exit 1
  fi
}

call GET
name="backup-$(date -u +%F)"
if jq -e --arg n "$name" 'any(.branches[]; .name == $n)' "$body" >/dev/null; then
  echo "$name sudah ada."
  exit 0
fi
parent=$(jq -r '[.branches[] | select(.default == true) | .id] | first // empty' "$body")
[[ -n $parent ]] || { echo "::error::Branch default tidak ditemukan"; exit 1; }

bytes=$(jq '[.branches[].logical_size // 0] | add' "$body")
if ((bytes > MAX_BYTES * 7 / 10)); then
  echo "::warning::Semua branch memakai $((bytes / 1048576)) MB dari 1024 MB. Kurangi masa simpan atau naik paket (docs/BACKUP.md)."
fi

expires=$(jq -rn --argjson d "$RETENTION_DAYS" 'now + $d * 86400 | floor | todate')
# Tanpa "endpoints": cadangan tidak punya compute, jadi tidak memakai kuota compute.
call POST "$(jq -cn --arg n "$name" --arg p "$parent" --arg e "$expires" \
  '{branch: {name: $n, parent_id: $p, expires_at: $e}}')"

# Cadangan tanpa tanggal hapus melanggar janji di /privacy, jadi diperiksa, bukan diasumsikan.
jq -e --arg n "$name" '.branch.name == $n and (.branch.expires_at // "") != ""' "$body" >/dev/null ||
  { echo "::error::$name dibuat tanpa tanggal hapus otomatis. Periksa di Neon."; exit 1; }
echo "$name dibuat, terhapus otomatis $(jq -r '.branch.expires_at' "$body")."
