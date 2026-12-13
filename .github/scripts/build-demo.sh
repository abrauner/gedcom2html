#!/usr/bin/env bash
# Renders the demo site and the view screenshots from examples/showcase.ged.
#
#   build-demo.sh BINARY OUTDIR
#
# Writes OUTDIR/site/{index,masked}.html (the GitHub Pages site) and, when the
# environment variable CHROME names a Chrome/Chromium executable,
# OUTDIR/shots/showcase-{top-down,left-right,fan}.png. Run it from the
# repository root. The release workflow calls it with the released binary.
set -euo pipefail

bin=${1:?usage: build-demo.sh BINARY OUTDIR}
out=${2:?usage: build-demo.sh BINARY OUTDIR}
src=examples/showcase.ged
root=I79 # Gideon Ashford: the common ancestor of every line, so the whole tree is one view
show="-ancestors 0 -descendants all"
title="Ashford Family"

rm -rf "$out"
mkdir -p "$out/site" "$out/shots"
out=$(cd "$out" && pwd)

"$bin" -title "$title" -root "$root" $show -o "$out/site/index.html" "$src"
"$bin" -title "$title (living people masked)" -root "$root" $show -view fan \
  -deceased-only -living mask -mask-reach all -o "$out/site/masked.html" "$src"

if [ -z "${CHROME:-}" ]; then
  echo "CHROME is not set: skipping screenshots" >&2
  exit 0
fi
for view in top-down left-right fan; do
  "$bin" -title "$title" -root "$root" $show -view "$view" -o "$out/shots/$view.html" "$src"
  "$CHROME" --headless=new --no-sandbox --disable-gpu --hide-scrollbars \
    --window-size=2800,1700 --virtual-time-budget=5000 \
    --screenshot="$out/shots/showcase-$view.png" "file://$out/shots/$view.html"
  rm "$out/shots/$view.html"
done
