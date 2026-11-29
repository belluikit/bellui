#!/bin/sh
# Layers for the layered-source tests (#1544): two unrelated pink noises,
# 6 s, mono 44.1 kHz, one per encoding. Noise, so a cross-correlation has one
# sharp peak; unrelated, so each layer can be found in their sum. 44.1 kHz, so
# the decoders' swresample converts to the device's 48 kHz, as a song's would.
#   layer_mp3.mp3  noise 1, MP3 (LAME), 64 kbit/s
#   layer_aac.m4a  noise 2, AAC in MP4, 64 kbit/s
#   layer_mp3.m4a  noise 1 again, AAC: the same audio as layer_mp3.mp3 in the
#                  other encoding, for the lead-in (encoder delay) check
set -e
cd "$(dirname "$0")"
n1="anoisesrc=color=pink:seed=1:amplitude=0.4:duration=6:sample_rate=44100"
n2="anoisesrc=color=pink:seed=2:amplitude=0.4:duration=6:sample_rate=44100"
ffmpeg -v error -y -f lavfi -i "$n1" -ac 1 -c:a libmp3lame -b:a 64k -map_metadata -1 layer_mp3.mp3
ffmpeg -v error -y -f lavfi -i "$n2" -ac 1 -c:a aac -b:a 64k -map_metadata -1 layer_aac.m4a
ffmpeg -v error -y -f lavfi -i "$n1" -ac 1 -c:a aac -b:a 64k -map_metadata -1 layer_mp3.m4a
