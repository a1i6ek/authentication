#!/usr/bin/env bash
#
# Write a profile's settings file from .env.example, with its own secret key:
#
#   scripts/env.sh dev    .env.dev   this machine: development mode, fixed
#                                    sign-in codes, the Docker apps' addresses
#   scripts/env.sh prod   .env.prod  the server: production mode, https
#                                    addresses to fill in
#
# An existing file is never overwritten: its secret key seals what the
# database holds. .env.dev starts from an existing .env, so the database and
# key it names carry over.

set -euo pipefail
. "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

profile="${1:-}"
[[ $profile == dev || $profile == prod ]] || die "usage: scripts/env.sh dev|prod"
file=".env.$profile"
[[ -e $file ]] && { echo "$file exists; left as it is"; exit 0; }

need openssl "install openssl"

base=.env.example
[[ $profile == dev && -f .env ]] && base=.env

# set <name> <value>: the file's first line for the name, or a new one.
set_value() {
	local name="$1" value="$2" tmp
	tmp="$(mktemp)"
	NAME="$name" VALUE="$value" awk '
		BEGIN { done = 0 }
		$0 ~ "^" ENVIRON["NAME"] "=" {
			if (!done) { print ENVIRON["NAME"] "=" ENVIRON["VALUE"]; done = 1 }
			next
		}
		{ print }
		END { if (!done && ENVIRON["VALUE"] != "") print ENVIRON["NAME"] "=" ENVIRON["VALUE"] }
	' "$file" >"$tmp"
	cat "$tmp" >"$file" && rm "$tmp"
}

# A copy is made with no permissions for anybody else from the start.
(umask 077 && cp "$base" "$file")
chmod 600 "$file"

if ! grep -qE '^ID_SECRET_KEY=.{43,}' "$file"; then
	set_value ID_SECRET_KEY "$(openssl rand -base64 32)"
fi

case $profile in
dev)
	set_value ID_ENV development
	# make start-dev serves the Docker apps here; make start-local
	# replaces these with the Vite servers' (scripts/start.sh).
	set_value ID_ISSUER http://localhost:3000
	set_value ID_ACCOUNT_URL ""
	set_value ID_ADMIN_URL http://localhost:3001
	set_value ID_ALLOW_INSECURE_HTTP false
	set_value ID_ADMIN_MFA optional
	set_value ID_RATE_LIMIT 0
	set_value ID_LOG_LEVEL debug
	set_value ID_PWNED_PASSWORDS_URL ""
	;;
prod)
	set_value ID_ENV production
	set_value ID_ISSUER https://id.example.com
	set_value ID_ACCOUNT_URL ""
	set_value ID_ADMIN_URL https://admin.example.com
	set_value ID_ALLOW_INSECURE_HTTP false
	set_value ID_ADMIN_MFA required
	set_value ID_RATE_LIMIT 20
	set_value ID_LOG_LEVEL info
	set_value ID_PWNED_PASSWORDS_URL https://api.pwnedpasswords.com
	;;
esac

echo "created $file from $base"
[[ $profile == prod ]] && echo "fill in $file before make start-prod: the addresses (example.com), ID_DB_DSN, ID_SMTP_*, ID_REDIS_*"
exit 0
