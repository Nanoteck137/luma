#!/usr/bin/env sh
set -eu

# Full icon configuration for Watchbook.
#
# Use --modules android,ios,web,androidtv for the app-platform set only.
# Gradient stop positions are preserved with @position.

LUMA="${LUMA:-luma}"

"$LUMA" icon generate \
  --clipart play_arrow \
  --name watchbook \
  --gradient '#22d3ee@0.097,#3b82f6@0.669,#8b5cf6@0.944' \
  --gradient-angle 45 \
  --shape circle \
  --padding 12 \
  --fg-color '#ffffff' \
  --shadow \
  --modules all \
  --output dist/icons \
  --clean
