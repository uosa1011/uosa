#!/bin/bash
# Encode 134s @ 60fps video from 2x PNG frames (3840x2160 → 1920x1080)
# Uses the full ffmpeg from imageio_ffmpeg (has libx264 + AAC)
cd /home/rooter/drafts/uosa/video

FFMPEG="/home/rooter/.hermes/tools/python-3.14.7+202****0901-linux-arm64/lib/python3.14/site-packages/imageio_ffmpeg/binaries/ffmpeg-linux-aarch64-v7.0.2"

echo "=== Checking frame count ==="
FRAMES=$(ls frames/f*.png 2>/dev/null | wc -l)
echo "Frames: $FRAMES (expected 8040)"
if [ "$FRAMES" -lt 8000 ]; then
    echo "ERROR: not enough frames, render not complete"
    exit 1
fi

echo "=== Encoding video (1920x1080, 60fps, H.264) ==="
$FFMPEG -y -framerate 60 -i frames/f%05d.png \
  -vf scale=1920:1080 \
  -c:v libx264 -preset fast -b:v 8M \
  -pix_fmt yuv420p \
  uosa_hero_video.mp4 2>&1 | tail -5

echo "=== Video encoded ==="
ls -la uosa_hero_video.mp4

echo "=== Muxing video + audio (extracted from old video) ==="
$FFMPEG -y -i /home/rooter/drafts/uosa/uosa_hero.mp4 -vn -acodec copy /tmp/old_audio.mp4 2>&1 | tail -3

$FFMPEG -y -i uosa_hero_video.mp4 -i /tmp/old_audio.mp4 \
  -c:v copy -c:a aac -b:a 128k -shortest \
  /home/rooter/drafts/uosa/uosa_hero.mp4 2>&1 | tail -5

echo "=== Final video ==="
ls -la /home/rooter/drafts/uosa/uosa_hero.mp4
