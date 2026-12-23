#!/bin/sh
# Lets a real Stash server hash a folder, then compares every hash it stored with
# this library, inside the same container and so with the same ffmpeg.
#
#   testdata/stash-server.sh CLIPS [IMAGE]
#
# CLIPS is a folder made by gen-clips.sh, or any other. It is only read. Needs
# docker, curl and jq. The container and its data are removed at the end.
set -eu
[ $# -ge 1 ] || { echo "usage: $0 CLIPS [IMAGE]" >&2; exit 2; }
clips=$(cd "$1" && pwd)
image=${2:-stashapp/stash:v0.32.1}
name=mediahash-parity-$$
cd "$(dirname "$0")/.."

work=$(mktemp -d)
trap 'docker rm -f "$name" >/dev/null 2>&1 || true; rm -rf "$work"' EXIT
arch=$(docker image inspect "$image" --format '{{.Architecture}}' 2>/dev/null) ||
	{ docker pull -q "$image" >/dev/null; arch=$(docker image inspect "$image" --format '{{.Architecture}}'); }
CGO_ENABLED=0 GOOS=linux GOARCH=$arch go test -c -o "$work/parity.test" .
chmod 755 "$work"

docker run -d --name "$name" -p 127.0.0.1::9999 --tmpfs /data -e STASH_CONFIG_FILE=/data/config.yml \
	-v "$clips:/media:ro" -v "$work:/work:ro" "$image" >/dev/null
url=http://$(docker port "$name" 9999/tcp | head -1)/graphql

gql() { # gql QUERY [VARIABLES]
	jq -nc --arg q "$1" --argjson v "${2:-null}" '{query: $q, variables: $v}' |
		curl -sSf -m 60 -H 'Content-Type: application/json' -d @- "$url"
}
until_true() { # until_true WHAT SECONDS COMMAND...
	what=$1 left=$2
	shift 2
	until "$@" 2>/dev/null; do
		left=$((left - 1))
		[ "$left" -gt 0 ] || { echo "$what: timed out" >&2; docker logs "$name" 2>&1 | tail -20 >&2; exit 1; }
		sleep 1
	done
}
up() { gql '{systemStatus{status}}' >/dev/null; }
idle() { [ "$(gql '{jobQueue{id}}' | jq '.data.jobQueue | length')" = 0 ]; }

until_true "start" 60 up
gql 'mutation($i: SetupInput!) { setup(input: $i) }' '{"i": {
	"configLocation": "/data/config.yml", "databaseFile": "/data/stash.sqlite",
	"stashes": [{"path": "/media", "excludeVideo": false, "excludeImage": false}],
	"generatedLocation": "/data/generated", "cacheLocation": "/data/cache",
	"blobsLocation": "/data/blobs", "storeBlobsInDatabase": false}}' >/dev/null
gql 'mutation { configureGeneral(input: {calculateMD5: true}) { calculateMD5 } }' >/dev/null
gql 'mutation { metadataScan(input: {scanGeneratePhashes: true, scanGenerateImagePhashes: true}) }' |
	jq -e .data.metadataScan >/dev/null || { echo "Stash refused the scan" >&2; exit 1; }
sleep 1
until_true "scan" 900 idle

docker exec -e MEDIAHASH_STASH_URL=http://127.0.0.1:9999/graphql "$name" \
	/work/parity.test -test.v -test.run TestParityWithServer
