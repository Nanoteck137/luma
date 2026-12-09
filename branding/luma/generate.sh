#!/usr/bin/env sh
set -eu

run_luma() {
  if [ -n "${LUMA:-}" ]; then
    "$LUMA" "$@"
  else
    go run ./cmd/luma "$@"
  fi
}

run_luma icon branding/luma/source.svg \
  --name luma \
  --background '#0b1020' \
  --shape rounded \
  --radius 22 \
  --padding 20 \
  --modules all \
  --output dist/luma-icons \
  --clean

cp dist/luma-icons/ui/luma.svg branding/luma/icon.svg
cp dist/luma-icons/ui/luma-512.png branding/luma/icon-512.png
