#!/usr/bin/env bash
#
# Run the whole stack: the ID API and the id, admin and docs apps. Each app
# renders its pages and passes its API paths on to the API
# (src/hooks.server.ts), so the browser talks to one origin per app:
#
#   http://localhost:5173  the sign-in pages, the provider, the account API
#   http://localhost:5174  the panel and the admin API
#   http://localhost:5175  the API documentation
#
#   scripts/start.sh dev   the apps as Vite dev servers, with hot reload
#   scripts/start.sh prod  the API and the apps built, and run as they are
#                          deployed: bin/id and `node build`
#
# The production containers are docker-compose.yml, on a server (DEPLOY.md).
#
# The API logs to this terminal; the apps log to .logs/<name>.log.
# Ctrl-C stops everything.

set -euo pipefail
. "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

mode="${1:-dev}"
[[ $mode == dev || $mode == prod ]] || die "usage: scripts/start.sh dev|prod"

need go "https://go.dev/dl"
need node "https://nodejs.org"
need bun "https://bun.sh"

# The settings: .env.dev under make start-local, which runs in development
# mode (fixed sign-in codes); .env without a profile.
settings="${ID_ENV_FILE:-.env}"
[[ -f $settings ]] || die "$settings is missing — make it with: scripts/env.sh dev"

# These are the stack's addresses whatever .env says: the API builds every URL
# it hands out, and decides which origins it believes, from them. The apps'
# servers, on this machine, are the one proxy it trusts: they send it the
# caller's address.
#
# ID_PUBLIC_ID_URL, from the command line, is where browsers and phones reach
# the sign-in app instead, through a tunnel to port 5173 (ngrok, say): it is
# then the issuer, the sign-in app's origin, and a host its dev server takes.
id_url="${ID_PUBLIC_ID_URL:-http://localhost:5173}"
id_url="${id_url%/}"
host_of() { local rest="${1#*://}"; rest="${rest%%/*}"; echo "${rest%%:*}"; }
export ID_ISSUER="$id_url"
export ID_ACCOUNT_URL="$id_url"
export ID_ADMIN_URL=http://localhost:5174
export ID_TRUSTED_PROXIES=127.0.0.1/32,::1/128
load_env

# One port serves every API, the admin API included, and only the apps' servers
# call it: whatever interface .env names, it stays on this machine.
api_port="${ID_ADDR:-:8080}" api_port="${api_port##*:}"
export ID_ADDR="127.0.0.1:$api_port"
export API_URL="http://$ID_ADDR"

# name  port
apps=(
	"id      5173"
	"admin 5174"
	"docs  5175"
)

logs="$root/.logs"
mkdir -p "$logs" bin

# A port is taken when anything at all answers on it (curl exit 7: refused).
for port in "$api_port" 5173 5174 5175; do
	code=0 && curl -s -o /dev/null --max-time 1 "http://localhost:$port" || code=$?
	[[ $code == 7 ]] || die "port $port is already in use"
done

for app in "${apps[@]}"; do
	read -r name _ <<<"$app"
	[[ -d web/$name/node_modules ]] || die "web/$name has no dependencies — run make setup"
done

# Background jobs ignore Ctrl-C, so stopping is done here, for all of them.
pids=()
trap 'trap - EXIT; kill ${pids[@]+"${pids[@]}"} 2>/dev/null; wait' EXIT
trap 'exit 0' INT TERM # stopping on purpose is not a failure

# ready <name> <url> <pid>: report once it answers, or show why it died.
ready() {
	for _ in $(seq 240); do
		kill -0 "$3" 2>/dev/null || { printf '\n✗ %s stopped — .logs/%s.log:\n' "$1" "$1"; tail -n 20 "$logs/$1.log"; return; }
		curl -s -o /dev/null --max-time 2 "$2" && { echo "✓ $1 on $2"; return; }
		sleep 0.5
	done
}

echo "==> building ($mode)"
if [[ $mode == prod ]]; then
	go build -trimpath -o bin/id ./cmd/id
	for app in "${apps[@]}"; do
		read -r name port _ <<<"$app"
		# The app's own address is built into it (vite.config.ts).
		origin="http://localhost:$port"
		[[ $name == id ]] && origin="$id_url"
		(cd "web/$name" && ORIGIN="$origin" bun run build) >"$logs/$name.log" 2>&1 || {
			tail -n 20 "$logs/$name.log"
			die "web/$name did not build — .logs/$name.log"
		}
	done
else
	go build -o bin/id ./cmd/id
fi

for app in "${apps[@]}"; do
	read -r name port <<<"$app"
	if [[ $mode == prod ]]; then
		# adapter-node's server, on loopback like the dev server, taking a
		# body as large as the API does (a logo, a SAML response): its own
		# default is 512K.
		(cd "web/$name" && NODE_ENV=production HOST=127.0.0.1 PORT=$port \
			BODY_SIZE_LIMIT=1M exec node build) >>"$logs/$name.log" 2>&1 &
	else
		# Vite's dev server answers only the hosts it knows: the tunnel's too.
		hosts=""
		[[ $name == id && $id_url != http://localhost:* ]] && hosts="$(host_of "$id_url")"
		(cd "web/$name" && __VITE_ADDITIONAL_SERVER_ALLOWED_HOSTS="$hosts" exec node_modules/.bin/vite dev) >"$logs/$name.log" 2>&1 &
	fi
	pids+=($!)
	ready "$name" "http://localhost:$port" $! &
	pids+=($!)
done

echo "==> ID ($mode, $settings, ${ID_ENV:-production} mode) — open http://localhost:5174/login — logs in .logs/"
bin/id &
pids+=($!)
wait $!
