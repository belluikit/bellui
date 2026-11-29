#!/bin/sh
# av_noise.mp4: 6 s of a 64x48 test pattern at 25 fps (H.264, a keyframe every
# 2 s) with pink noise for sound (AAC, mono 44.1 kHz, 64 kbit/s), about 64 KB.
# The noise is mklayers.sh's first, so a cross-correlation finds where after a
# seek a video file's audio starts (#1560).
set -e
cd "$(dirname "$0")"
ffmpeg -v error -y -f lavfi -i "testsrc=size=64x48:rate=25:duration=6" \
  -f lavfi -i "anoisesrc=color=pink:seed=1:amplitude=0.4:duration=6:sample_rate=44100" \
  -c:v libx264 -g 50 -pix_fmt yuv420p -c:a aac -b:a 64k -ac 1 -shortest -map_metadata -1 av_noise.mp4
