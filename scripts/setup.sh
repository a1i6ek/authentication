#!/usr/bin/env bash
#
# Prepare a fresh checkout on this machine: .env.local with its own secret key
# and MODE=dev (sign-in codes are 000000), the database and its
# migrations, and the web apps' dependencies. Safe to run again.

set -euo pipefail
. "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

need go "https://go.dev/dl"
need bun "https://bun.sh"
need node "https://nodejs.org"
need psql "install the PostgreSQL client tools"
need openssl "install openssl"

# .env.local is this machine's, with MODE=dev; .env.prod is Docker's. A plain
# .env is read by nothing: it is renamed by hand, since a new file with a new
# key could not open the signing keys its database holds.
if [[ -f .env && ! -f .env.local && ! -f .env.prod ]]; then
	die ".env is read by nothing now: rename it .env.local (this machine's) or .env.prod (Docker's)"
fi
if [[ ! -f .env.local ]]; then
	(umask 077 && sed 's/^MODE=prod$/MODE=dev/' .env.example >.env.local)
	echo "created .env.local with MODE=dev — review the database settings"
fi
file="$(env_file)"

# A key that already exists stays: the stored signing keys are sealed with it.
if ! grep -qE '^ID_SECRET_KEY=.{32,}' "$file"; then
	sed -i.bak '/^ID_SECRET_KEY=/d' "$file" && rm "$file.bak"
	echo "ID_SECRET_KEY=$(openssl rand -base64 32)" >>"$file"
	echo "wrote a new ID_SECRET_KEY to $file"
fi

# A settings file from before the server had Redis gets the Redis settings,
# copied from .env.example; one that has them keeps its own, even an empty host.
if ! grep -qE '^ID_REDIS_HOST=' "$file"; then
	{ echo; sed -n '/^# Redis:/,/^ID_REDIS_PREFIX=/p' .env.example; } >>"$file"
	echo "added the Redis settings to $file"
fi

# A Redis that is configured has to answer, or the server will not start.
redis_host="$(sed -n 's/^ID_REDIS_HOST=//p' "$file" | tail -n 1)"
redis_port="$(sed -n 's/^ID_REDIS_PORT=//p' "$file" | tail -n 1)"
if [[ -n $redis_host ]] && command -v redis-cli >/dev/null; then
	redis-cli -h "$redis_host" -p "${redis_port:-6379}" ping >/dev/null 2>&1 ||
		echo "warning: Redis at $redis_host:${redis_port:-6379} is not answering — start it (brew services start redis), or empty ID_REDIS_HOST in $file"
fi

go mod download
scripts/db.sh create
go run ./cmd/id migrate up

# The apps' dependencies.
for app in admin id docs; do (cd "web/$app" && bun install --frozen-lockfile); done

echo "Ready. Start everything with: make dev (in development, sign-in codes are 000000)"
