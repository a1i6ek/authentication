#!/usr/bin/env bash
#
# docker compose for a profile: docker-compose.yml with the profile's own file
# over it, and the profile's settings, for the build's addresses and the API.
#
#   scripts/compose.sh dev  up      the images on this machine, development mode
#   scripts/compose.sh prod up      the server, production mode
#   scripts/compose.sh prod logs -f api    any other compose command
#
# `up` builds the images and waits until every service is healthy.

set -euo pipefail
. "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

profile="${1:-}"
[[ $profile == dev || $profile == prod ]] || die "usage: scripts/compose.sh dev|prod <compose command>"
shift
(($#)) || die "usage: scripts/compose.sh $profile <compose command>"

file=".env.$profile"
[[ -f $file ]] || die "$file is missing — make it with: scripts/env.sh $profile"
need docker "https://docs.docker.com/get-docker"

export ID_ENV_FILE="$file"
export VERSION="${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo dev)}"
compose=(docker compose -f docker-compose.yml -f "docker-compose.$profile.yml" --env-file "$file")

if [[ $1 == up ]]; then
	# Read as the API will, so what is refused here is what it would refuse.
	load_env
	if [[ $profile == prod ]]; then
		[[ ${ID_ENV:-production} != development ]] || die "$file says ID_ENV=development; production runs in production mode"
		for name in ID_ISSUER ID_ADMIN_URL; do
			[[ ${!name:-} == https://* && ${!name} != *example.com* ]] ||
				die "$file: $name is ${!name:-unset} — set the server's https address"
		done
	fi
	shift
	"${compose[@]}" build --pull
	"${compose[@]}" up -d --wait "$@"
	"${compose[@]}" ps
	echo "==> $profile — sign-in ${ID_ISSUER:-?}, admin ${ID_ADMIN_URL:-?}"
	exit 0
fi

exec "${compose[@]}" "$@"
