#!/usr/bin/env bash
#
# Prepare a fresh checkout for this machine: .env.dev (development mode)
# with its own secret key, the database and its migrations, and the web apps'
# dependencies. Safe to run again. The server's .env.prod is
# `scripts/env.sh prod`.

set -euo pipefail
. "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

need go "https://go.dev/dl"
need bun "https://bun.sh"
need node "https://nodejs.org"
need psql "install the PostgreSQL client tools"
need openssl "install openssl"

# From an existing .env, so its database and key carry over; a file that
# exists is left as it is (its key seals what the database holds).
scripts/env.sh dev
export ID_ENV_FILE=.env.dev
settings=.env.dev

# A file from before the server had Redis gets the Redis settings, copied from
# .env.example; one that has them keeps its own, even an empty host.
if ! grep -qE '^ID_REDIS_HOST=' "$settings"; then
	{ echo; sed -n '/^# Redis:/,/^ID_REDIS_PREFIX=/p' .env.example; } >>"$settings"
	echo "added the Redis settings to $settings"
fi

# A Redis that is configured has to answer, or the server will not start.
redis_host="$(sed -n 's/^ID_REDIS_HOST=//p' "$settings" | tail -n 1)"
redis_port="$(sed -n 's/^ID_REDIS_PORT=//p' "$settings" | tail -n 1)"
if [[ -n $redis_host ]] && command -v redis-cli >/dev/null; then
	redis-cli -h "$redis_host" -p "${redis_port:-6379}" ping >/dev/null 2>&1 ||
		echo "warning: Redis at $redis_host:${redis_port:-6379} is not answering — start it (brew services start redis), or empty ID_REDIS_HOST in $settings"
fi

go mod download
scripts/db.sh create
go run ./cmd/id migrate up

# The apps' dependencies.
for app in admin id docs; do (cd "web/$app" && bun install --frozen-lockfile); done

echo "Ready. Start everything with: make start-local (sign-in codes are 000000)"
