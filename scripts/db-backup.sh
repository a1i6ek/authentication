#!/usr/bin/env bash
#
# Dump the database the settings file (ID_ENV_FILE, else .env) names into backups (make db-backup), keeping the
# newest $KEEP dumps (14 by default). Safe while the server runs: pg_dump
# reads one consistent snapshot. It connects as the schema owner
# (ID_DB_MIGRATE_DSN) when .env names one, else as ID_DB_DSN.
#
# Restore one with the API stopped:
#   docker compose stop api
#   pg_restore -d "<the owner's DSN>" --clean --if-exists backups/id-….dump
#   docker compose start api
#
# A dump holds every user and every sealed secret: keep it as carefully as
# .env, and away from this machine too.

set -euo pipefail
. "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

need pg_dump "install the PostgreSQL client tools"
load_env

dsn="${ID_DB_MIGRATE_DSN:-${ID_DB_DSN:-}}"
[[ -n $dsn ]] || die "neither ID_DB_MIGRATE_DSN nor ID_DB_DSN is set in ${ID_ENV_FILE:-.env}"

keep="${KEEP:-14}"
[[ $keep =~ ^[1-9][0-9]*$ ]] || die "KEEP must be a whole number of dumps, at least 1"

umask 077
mkdir -p backups

dump="backups/id-$(date -u +%Y%m%dT%H%M%SZ).dump"
partial="$dump.partial"

# Written under another name first, so an interrupted dump is never mistaken
# for a whole one, nor counted among those kept.
pg_dump --dbname="$dsn" --format=custom --no-owner >"$partial"
mv "$partial" "$dump"

echo "==> $dump ($(du -h "$dump" | cut -f1))"

# The oldest beyond $keep go.
ls -1t backups/id-*.dump | tail -n +"$((keep + 1))" | while IFS= read -r old; do
	rm -f -- "$old"
	echo "    removed $old"
done
