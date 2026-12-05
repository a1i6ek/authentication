#!/usr/bin/env bash
# Checks that each running example's API takes an Auth access token for the
# Orders API with its scope, and refuses everything else. It makes two
# service clients for the check (one allowed the scope, one not), asks Auth
# for their tokens, calls every API, and deletes the clients again.
#
#   ADMIN_URL=http://localhost:5174 ISSUER=http://localhost:5173 \
#   ADMIN_EMAIL=you@example.com ADMIN_PASSWORD=… ./check.sh
set -euo pipefail
cd "$(dirname "$0")"

: "${ADMIN_URL:?the admin panel's address}"
: "${ISSUER:?the sign-in app's address, the issuer}"
: "${ADMIN_EMAIL:?an administrator's email}"
: "${ADMIN_PASSWORD:?that administrator's password}"
API_AUDIENCE="${API_AUDIENCE:-https://orders.example.com}"
API_SCOPE="${API_SCOPE:-orders:read}"
APIS=("${GO_BASE_URL:-http://localhost:4000}" "${SPRING_BASE_URL:-http://localhost:4100}" "${SVELTEKIT_BASE_URL:-http://localhost:4200}")

jar="$(mktemp)"
made=()
other_api=""
cleanup() {
	for id in "${made[@]+"${made[@]}"}"; do admin DELETE "/applications/$id" >/dev/null || true; done
	[[ -z "$other_api" ]] || admin DELETE "/apis/$other_api" >/dev/null || true
	rm -f "$jar"
}
trap cleanup EXIT

admin() {
	local method="$1" path="$2" body="${3:-}" out status
	out="$(mktemp)"
	status="$(curl -sS -o "$out" -w '%{http_code}' -X "$method" -b "$jar" -c "$jar" \
		-H 'Content-Type: application/json' -H "Origin: $ADMIN_URL" \
		${body:+--data "$body"} "$ADMIN_URL/api/v1/admin$path")"
	if [[ "$status" != 2* ]]; then
		echo "$method $path answered $status: $(cat "$out")" >&2
		rm -f "$out"
		return 1
	fi
	cat "$out"
	rm -f "$out"
}

# service NAME SCOPES: a service client with a secret, allowed those scopes on the
# API; its client_id:secret is left in $credentials. Not run in a subshell, so
# the cleanup knows what it made.
service() {
	local made_app id
	made_app="$(admin POST /applications "$(jq -n --arg n "$1" '{profile: "machine", name: $n, token_auth_method: "client_secret_basic"}')")"
	id="$(jq -r .application.id <<<"$made_app")"
	made+=("$id")
	admin PUT "/applications/$id/apis/${3:-$api_id}" "$(jq -n --argjson s "$2" '{scopes: $s}')" >/dev/null
	credentials="$(jq -r '.application.client_id + ":" + .client_secret' <<<"$made_app")"
}

# token CLIENT:SECRET [AUDIENCE]: an access token for the API, from Auth's token
# endpoint. A service names the scopes it wants: only an API's default scopes
# come unasked.
token() {
	curl -sS -u "$1" -d grant_type=client_credentials -d resource="${2:-$API_AUDIENCE}" -d scope="$API_SCOPE" \
		"$ISSUER/oauth2/token" | jq -r '.access_token // empty'
}

admin POST /auth/login "$(jq -n --arg u "$ADMIN_EMAIL" --arg p "$ADMIN_PASSWORD" '{username: $u, password: $p}')" >/dev/null
api="$(admin GET /apis | jq -c --arg id "$API_AUDIENCE" '[.apis[] | select(.identifier == $id)][0] // empty')"
[[ -n "$api" ]] || { echo "no API $API_AUDIENCE: run ./register.sh first" >&2; exit 1; }
api_id="$(jq -r .id <<<"$api")"
scope_id="$(jq -r --arg s "$API_SCOPE" '.scopes[] | select(.name == $s) | .id' <<<"$api")"

service "Examples check (allowed)" "[\"$scope_id\"]"
allowed="$(token "$credentials")"
service "Examples check (no scope)" '[]'
unscoped="$(token "$credentials")"
# Another API with a scope of the same name: its tokens are Auth's, signed and
# scoped, but name another audience.
other="$(admin POST /apis "$(jq -n --arg scope "$API_SCOPE" '{name: "Examples check (another API)", identifier: "https://another.example.com", enforce_roles: false, signing_algorithm: "RS256", scopes: [{name: $scope}]}')")"
other_api="$(jq -r .api.id <<<"$other")"
service "Examples check (another API)" "$(jq -c '[.api.scopes[].id]' <<<"$other")" "$other_api"
elsewhere="$(token "$credentials" https://another.example.com)"
[[ -n "$allowed" && -n "$unscoped" && -n "$elsewhere" ]] || { echo "Auth gave no token" >&2; exit 1; }
# A token whose signature is not Auth's: the allowed one with its last characters changed.
forged="${allowed%?????}AAAAA"

failures=0
expect() {
	local want="$1" base="$2" label="$3" got
	shift 3
	got="$(curl -s -o /dev/null -w '%{http_code}' "$@" "$base/api/orders")"
	if [[ "$got" == "$want" ]]; then
		printf '  ok    %-4s %s\n' "$got" "$label"
	else
		printf '  FAIL  %-4s %s (want %s)\n' "$got" "$label" "$want"
		failures=$((failures + 1))
	fi
}

for base in "${APIS[@]}"; do
	echo "$base/api/orders"
	expect 200 "$base" "an Auth token with $API_SCOPE" -H "Authorization: Bearer $allowed"
	expect 403 "$base" "an Auth token without $API_SCOPE" -H "Authorization: Bearer $unscoped"
	expect 401 "$base" "an Auth token for another API" -H "Authorization: Bearer $elsewhere"
	expect 401 "$base" "no token"
	expect 401 "$base" "a forged token" -H "Authorization: Bearer $forged"
	expect 401 "$base" "the token under another scheme" -H "Authorization: DPoP $allowed"
done

if ((failures > 0)); then
	echo "$failures check(s) failed"
	exit 1
fi
echo "Every API took Auth's token and refused the rest."
