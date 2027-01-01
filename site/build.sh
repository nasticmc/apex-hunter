#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
out=dist/site
mkdir -p "$out/screens"
cp site/index.html site/style.css docs/icon.svg docs/apex-hunter-dark.svg "$out/"
for screen in Dash Live Panels Engineer Replay Strategy; do
  cp "docs/screens/$screen.png" "$out/screens/"
done
touch "$out/.nojekyll"
