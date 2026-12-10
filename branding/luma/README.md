# luma icon

The official luma mark is **Sparkle on dark**.

- Foreground: gradient sparkle (`#22d3ee → #8b5cf6 → #f472b6`)
- Background: `#0b1020`
- Shape: circle
- Padding: 20%

## Files

| File | Purpose |
| --- | --- |
| `source.svg` | Foreground sparkle artwork |
| `icon.svg` | Composed 1024px SVG with background |
| `icon-512.png` | Raster version used in the README and branding |
| `generate.sh` | Regenerates the full icon bundle |

## Regenerate

From the repository root:

```sh
./branding/luma/generate.sh
```

The full platform bundle is written to `dist/luma-icons/` (gitignored).
The composed SVG and 512px PNG are copied back into this directory.

The saved alternate direction is **Sparkle on sunset**:
`branding/candidates/sparkle-sunset.svg`.

## Future

- Support generating multiple shape variants (square, rounded, circle) in one run.
