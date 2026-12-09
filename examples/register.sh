#!/usr/bin/env bash
# Registers the examples with a running ID, through its admin panel's
# address, and writes each app's .env. For a development server: it signs in
# with an administrator's email and password, which a server requiring a
# second factor for administrators refuses — register them in the admin panel
# then (README.md).
#
#   ADMIN_URL=http://localhost:5174 ISSUER=http://localhost:5173 \
#   ADMIN_EMAIL=you@example.com ADMIN_PASSWORD=… ./register.sh
#
# Run it again and it makes new applications (and new secrets).
set -euo pipefail
cd "$(dirname "$0")"

: "${ADMIN_URL:?the admin panel's address, such as http://localhost:5174}"
: "${ISSUER:?the sign-in app's address, the issuer, such as http://localhost:5173}"
: "${ADMIN_EMAIL:?an administrator's email}"
: "${ADMIN_PASSWORD:?that administrator's password}"
API_AUDIENCE="${API_AUDIENCE:-https://orders.example.com}"
API_SCOPE="${API_SCOPE:-orders:read}"
DEMO_EMAIL="${DEMO_EMAIL:-demo@example.com}"
DEMO_PASSWORD="${DEMO_PASSWORD:-demo-password-1}"

jar="$(mktemp)"
trap 'rm -f "$jar"' EXIT

# admin METHOD PATH [JSON]: the admin API, as the panel calls it.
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

echo "Signing in to $ADMIN_URL as $ADMIN_EMAIL"
admin POST /auth/login "$(jq -n --arg u "$ADMIN_EMAIL" --arg p "$ADMIN_PASSWORD" '{username: $u, password: $p}')" >/dev/null

echo "The Orders API ($API_AUDIENCE, scope $API_SCOPE)"
api="$(admin GET "/apis?search=$(jq -rn --arg s "$API_AUDIENCE" '$s|@uri')" | jq -c --arg id "$API_AUDIENCE" '[.apis[] | select(.identifier == $id)][0] // empty')"
if [[ -z "$api" ]]; then
	# Role checks off: the scopes an application is allowed decide, so the demo
	# user needs no role. Turn them on to grant scopes by role instead. Refresh
	# tokens allowed, so a session outlives its first access token.
	api="$(admin POST /apis "$(jq -n --arg id "$API_AUDIENCE" --arg scope "$API_SCOPE" \
		'{name: "Orders API", identifier: $id, enforce_roles: false, allow_offline_access: true, signing_algorithm: "RS256", scopes: [{name: $scope, description: "Read orders"}]}')" | jq -c .api)"
fi
api_id="$(jq -r .id <<<"$api")"
scope_id="$(jq -r --arg s "$API_SCOPE" '.scopes[] | select(.name == $s) | .id' <<<"$api")"
[[ -n "$scope_id" ]] || { echo "the API has no scope $API_SCOPE" >&2; exit 1; }

# register DIR NAME BASE_URL: a web application, allowed the API, and its .env.
register() {
	local dir="$1" name="$2" base="$3" made id
	echo "$name at $base"
	made="$(admin POST /applications "$(jq -n --arg n "$name" --arg b "$base" \
		'{profile: "web", name: $n, redirect_uris: [$b + "/callback"], post_logout_redirect_uris: [$b + "/"], scopes: ["openid", "profile", "email", "offline_access"]}')")"
	id="$(jq -r .application.id <<<"$made")"
	admin PUT "/applications/$id/apis/$api_id" "$(jq -n --arg s "$scope_id" '{scopes: [$s]}')" >/dev/null
	umask 077
	cat >"$dir/.env" <<EOF
ISSUER=$ISSUER
CLIENT_ID=$(jq -r .application.client_id <<<"$made")
CLIENT_SECRET=$(jq -r .client_secret <<<"$made")
BASE_URL=$base
API_AUDIENCE=$API_AUDIENCE
API_SCOPE=$API_SCOPE
# Sessions sealed with this key; set REDIS_URL to share them between instances.
SESSION_KEY=$(openssl rand -base64 32)
EOF
	echo "  wrote $dir/.env"
}

register go-app "Go example" "${GO_BASE_URL:-http://localhost:4000}"
register spring-app "Spring Boot example" "${SPRING_BASE_URL:-http://localhost:4100}"
register sveltekit-app "SvelteKit example" "${SVELTEKIT_BASE_URL:-http://localhost:4200}"

# native NAME REDIRECT: a mobile application (public: PKCE and no secret),
# allowed the API; its client ID is left in $client_id.
native() {
	local name="$1" redirect="$2" made id
	echo "$name, back to $redirect"
	made="$(admin POST /applications "$(jq -n --arg n "$name" --arg r "$redirect" \
		'{profile: "native", name: $n, redirect_uris: [$r], post_logout_redirect_uris: [$r], scopes: ["openid", "profile", "email", "offline_access"]}')")"
	id="$(jq -r .application.id <<<"$made")"
	admin PUT "/applications/$id/apis/$api_id" "$(jq -n --arg s "$scope_id" '{scopes: [$s]}')" >/dev/null
	client_id="$(jq -r .application.client_id <<<"$made")"
}

# The API the mobile apps call: the Go example's, as the simulator reaches it.
MOBILE_API_URL="${MOBILE_API_URL:-${GO_BASE_URL:-http://localhost:4000}}"

native "Flutter example" com.example.ordersflutter:/callback
jq -n --arg issuer "$ISSUER" --arg id "$client_id" --arg aud "$API_AUDIENCE" --arg scope "$API_SCOPE" --arg api "$MOBILE_API_URL" \
	'{ISSUER: $issuer, CLIENT_ID: $id, REDIRECT_URI: "com.example.ordersflutter:/callback", API_AUDIENCE: $aud, API_SCOPE: $scope, API_URL: $api}' \
	>flutter_app/config.json
echo "  wrote flutter_app/config.json"

native "Expo example" com.example.ordersexpo:/callback
cat >expo-app/.env <<ENV
EXPO_PUBLIC_ISSUER=$ISSUER
EXPO_PUBLIC_CLIENT_ID=$client_id
EXPO_PUBLIC_REDIRECT_URI=com.example.ordersexpo:/callback
EXPO_PUBLIC_API_AUDIENCE=$API_AUDIENCE
EXPO_PUBLIC_API_SCOPE=$API_SCOPE
EXPO_PUBLIC_API_URL=$MOBILE_API_URL
ENV
echo "  wrote expo-app/.env"

echo "A person to sign in as: $DEMO_EMAIL"
if ! admin POST /users "$(jq -n --arg e "$DEMO_EMAIL" --arg p "$DEMO_PASSWORD" \
	'{email: $e, first_name: "Demo", last_name: "User", password: $p, confirm_password: $p, is_email_verified: true}')" >/dev/null 2>&1; then
	echo "  (already there, or refused: sign in with an account of your own)"
fi

echo "Done. Start each app (README.md) and sign in as $DEMO_EMAIL / $DEMO_PASSWORD."
