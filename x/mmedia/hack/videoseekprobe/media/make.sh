#!/bin/sh
# The probe's files: 40 s of 720p video, a keyframe every 3 s, with noise.
set -e
cd "$(dirname "$0")"
ffmpeg -v error -y -f lavfi -i "testsrc2=s=1280x720:r=30:d=40,noise=alls=6:allf=t" \
  -f lavfi -i "anoisesrc=color=pink:seed=5:a=0.4:d=40:r=48000" \
  -c:v libx264 -preset veryfast -b:v 1500k -g 90 -pix_fmt yuv420p -c:a aac -ac 2 -b:a 128k \
  -movflags +faststart v.mp4
ffmpeg -v error -y -i v.mp4 -c copy v.mkv
ffmpeg -v error -y -i v.mp4 -c copy -movflags +frag_keyframe+empty_moov frag.mp4
ffmpeg -v error -y -i v.mp4 -c:v libvpx-vp9 -deadline realtime -cpu-used 8 -b:v 1M -g 90 -c:a libopus -b:a 96k v.webm
