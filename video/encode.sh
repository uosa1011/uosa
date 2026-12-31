#!/bin/bash
# Encode 2x 60fps video with high quality (CRF 15)
cd /home/rooter/drafts/uosa/video

echo "=== Encoding video (CRF 15, 2x, 60fps) ==="
ffmpeg -y -framerate 60 -i frames/f%05d.png \
  -c:v libx264 -preset slow -crf 15 -pix_fmt yuv420p \
  -movflags +faststart \
  uosa_hero_video_only.mp4

echo "=== Video encoded ==="
ls -la uosa_hero_video_only.mp4 | awk '{print $5, $9}'

echo "=== Synthesizing audio ==="
# Ambient drone + subtle noise (same as before)
ffmpeg -y -f lavfi -i "sine=frequency=55:duration=134" \
  -f lavfi -i "sine=frequency=110:duration=134" \
  -f lavfi -i "anoisesrc=color=pink:duration=134:amplitude=0.02" \
  -filter_complex "[0:a]volume=0.3[a0];[1:a]volume=0.2[a1];[2:a]volume=0.15[a2];[a0][a1][a2]amix=inputs=3:duration=longest[aout]" \
  -c:a aac -b:a 128k uosa_hero_audio.m4a

echo "=== Audio synthesized ==="
ls -la uosa_hero_audio.m4a | awk '{print $5, $9}'

echo "=== Muxing video + audio ==="
ffmpeg -y -i uosa_hero_video_only.mp4 -i uosa_hero_audio.m4a \
  -c:v copy -c:a copy -shortest uosa_hero.mp4

echo "=== Final video ==="
ls -la uosa_hero.mp4 | awk '{print $5, $9}'
ffprobe -v error -show_entries format=duration,size -show_entries stream=width,height,codec_name,bit_rate -of default=noprint_wrappers=1 uosa_hero.mp4
