#!/bin/bash
# Builds slowlinkprobe for Linux and runs it in a container that may shape its
# own loopback. Needs Docker.
#
#	./run.sh <media-dir> -file /media/song.mp3 -link "limit 400 delay 25ms rate 8mbit" -outage 20s
#
# To compare with a checkout from before #1679, copy main.go and
# open_before1679.go into its x/mmedia/hack/slowlinkprobe, and run it there with
# TAGS=before1679.
set -eu
cd "$(dirname "$0")"
media=$(cd "$1" && pwd)
shift
repo=$(git rev-parse --show-toplevel)
modcache=$(go env GOMODCACHE)
image=golang:$(go env GOVERSION | cut -c3-)
tag=slowlinkprobe:local
printf 'FROM %s\nRUN apt-get update -qq && apt-get install -y -qq iproute2 ethtool\n' "$image" | docker build -q -t "$tag" - >/dev/null
docker run --rm --cap-add NET_ADMIN -v "$repo":"$repo":ro -v "$modcache":/modcache -v "$media":/media:ro \
	-e GOMODCACHE=/modcache -e GOPROXY=off -e GOFLAGS=-buildvcs=false -w "$PWD" "$tag" \
	bash -c 'go build -tags "$0" -o /tmp/probe . && exec /tmp/probe "$@"' "${TAGS:-}" "$@"
