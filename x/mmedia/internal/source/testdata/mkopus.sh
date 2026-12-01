#!/bin/sh
# A minute of pink noise in Ogg Opus for the tests of a file FFmpeg finds no
# duration for (#1691). Noise, so where a seek landed can be told.
set -e
cd "$(dirname "$0")"
n="anoisesrc=color=pink:seed=3:amplitude=0.4:duration=60:sample_rate=48000"
ffmpeg -v error -y -f lavfi -i "$n" -ac 1 -c:a libopus -b:a 32k -map_metadata -1 noise.opus
