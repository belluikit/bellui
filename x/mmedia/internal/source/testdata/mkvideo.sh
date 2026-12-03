#!/bin/sh
# long_av.*: half a minute of a test pattern at 25 fps (H.264, a keyframe every
# 2 s) with pink noise (AAC, mono 48 kHz), in two containers, for the seeks on
# a server that ignores Range (#1691). Larger than FFmpeg's read buffers.
set -e
cd "$(dirname "$0")"
ffmpeg -v error -y -f lavfi -i "testsrc2=size=96x64:rate=25:duration=30" \
  -f lavfi -i "anoisesrc=color=pink:seed=4:amplitude=0.4:duration=30:sample_rate=48000" \
  -c:v libx264 -b:v 60k -g 50 -pix_fmt yuv420p -c:a aac -b:a 48k -ac 1 -shortest \
  -map_metadata -1 -bitexact -movflags +faststart long_av.mp4
ffmpeg -v error -y -i long_av.mp4 -c copy -bitexact long_av.mkv
