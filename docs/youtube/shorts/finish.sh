#!/bin/sh
# finish.sh <clip.mp4> <out.mp4>: a Short filmed at 540x880 becomes
# 1080x1920, the film on top and a band at the bottom with the si logo and
# https://simple-ideas.org (drawn by headless Chrome, so no font setup).
set -eu
in=$1 out=$2
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
logo=$(base64 < "$here/../../brand/mark.svg" | tr -d '\n')
cat > "$tmp/band.html" <<HTML
<!doctype html><meta charset="utf-8"><style>
html,body{margin:0;width:1080px;height:160px;background:#f4f3f2;overflow:hidden}
div{height:160px;display:flex;align-items:center;justify-content:center;gap:24px;
font:600 46px/1 -apple-system,"Segoe UI",system-ui,sans-serif;color:#2f55d4}
img{width:84px;height:84px}
</style><div><img src="data:image/svg+xml;base64,$logo">https://simple-ideas.org</div>
HTML
chrome=${CHROME:-"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"}
"$chrome" --headless=new --user-data-dir="$tmp/chrome" --no-first-run --hide-scrollbars --force-device-scale-factor=1 \
  --window-size=1080,160 --screenshot="$tmp/band.png" "file://$tmp/band.html" 2>/dev/null
ffmpeg -nostdin -v error -y -i "$in" -i "$tmp/band.png" -filter_complex \
  "[0:v]scale=1080:1760:flags=lanczos,pad=1080:1920:0:0:color=0xf4f3f2[v];[v][1:v]overlay=0:1760,format=yuv420p" \
  -c:v libx264 -crf 18 -preset slow -c:a copy -movflags +faststart "$out"
