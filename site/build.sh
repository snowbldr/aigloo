#!/bin/sh
# Builds the GitHub Pages site into _site (or the folder given): the page
# itself plus the evolve example's result pictures, which live with the skill.
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
out=${1:-"$root/_site"}
rm -rf "$out"
mkdir -p "$out/img"
cp "$root"/site/index.html "$root"/site/style.css "$root"/site/*.mjs "$root"/site/favicon.svg "$root"/site/apple-touch-icon.png "$root"/site/og.png "$out"/
cp "$root"/skills/evolve/example/snowflake/results/fern.png "$out/img/snowflake-fern.png"
echo "built $out"
