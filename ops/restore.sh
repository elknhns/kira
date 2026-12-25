#!/usr/bin/env bash
# Memulihkan database dari cadangan, lalu menghapus ulang akun yang dihapus user setelah cadangan itu
# dibuat. Semuanya satu transaksi: gagal di mana pun = target tidak berubah, dan akun yang sudah
# dihapus tidak pernah hidup lagi walau sebentar. Baca docs/BACKUP.md dulu.
#
#   SOURCE_URL  branch cadangan      TARGET_URL  database yang DITIMPA
set -euo pipefail

: "${SOURCE_URL:?wajib diisi}" "${TARGET_URL:?wajib diisi}"
[[ $SOURCE_URL != "$TARGET_URL" ]] || { echo "Sumber dan target sama."; exit 1; }
host() { local h=${1##*@}; echo "${h%%\?*}"; }
q() { psql "$1" -X -v ON_ERROR_STOP=1 -Atc "$2"; }

dir=$(mktemp -d) # berisi data user
trap 'rm -rf "$dir"' EXIT
chmod 700 "$dir"

# Schema milik app saja; schema bawaan Postgres/Neon dan milik extension tidak disentuh.
schemas_sql="SELECT quote_ident(nspname) FROM pg_namespace n
  WHERE nspname !~ '^pg_' AND nspname NOT IN ('information_schema', 'public')
    AND pg_has_role(nspowner, 'USAGE')
    AND NOT EXISTS (SELECT 1 FROM pg_depend d WHERE d.classid = 'pg_namespace'::regclass
                     AND d.objid = n.oid AND d.deptype = 'e') ORDER BY 1"

pg_dump "$SOURCE_URL" --no-owner --no-privileges -f "$dir/dump.sql"
q "$SOURCE_URL" 'SELECT id FROM auth."user" ORDER BY 1' >"$dir/source"
q "$TARGET_URL" 'SELECT id FROM auth."user" ORDER BY 1' >"$dir/target"
LC_ALL=C sort -o "$dir/source" "$dir/source"
LC_ALL=C sort -o "$dir/target" "$dir/target"
purge=$(LC_ALL=C comm -23 "$dir/source" "$dir/target")
n=$(grep -c . <<<"$purge" || true)

{
  echo 'SET client_min_messages = warning;'
  while IFS= read -r s; do echo "DROP SCHEMA $s CASCADE;"; done < <(q "$TARGET_URL" "$schemas_sql")
  echo 'DROP TABLE IF EXISTS public.goose_db_version CASCADE;'
  cat "$dir/dump.sql"
  while IFS= read -r id; do [[ -z $id ]] || echo "SELECT privacy.purge_user('$id');"; done <<<"$purge"
} >"$dir/restore.sql"

cat <<MSG
Sumber : $(host "$SOURCE_URL")  ($(grep -c . "$dir/source" || true) akun)
Target : $(host "$TARGET_URL")  ($(grep -c . "$dir/target" || true) akun) <- DITIMPA
Akun yang ada di cadangan tetapi tidak di target, jadi akan DIHAPUS ULANG: $n
Akun baru sejak cadangan yang akan HILANG: $(LC_ALL=C comm -13 "$dir/source" "$dir/target" | grep -c . || true)
Kalau angka hapus ulang tidak wajar (mis. tabel user target ikut rusak), batalkan.
MSG
read -rp "Ketik PULIHKAN $n untuk lanjut: " answer
[[ $answer == "PULIHKAN $n" ]] || { echo "Dibatalkan, tidak ada yang berubah."; exit 1; }

psql "$TARGET_URL" -X -q -1 -v ON_ERROR_STOP=1 -f "$dir/restore.sql" >/dev/null
echo "Selesai. Versi migrasi: $(q "$TARGET_URL" 'SELECT max(version_id) FROM public.goose_db_version WHERE is_applied')"
