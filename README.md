<p align="center">
  <img src="branding/luma/icon-512.png" alt="luma icon" width="96" height="96">
</p>

# luma

A CLI for generating app icon bundles from SVG, PNG, JPEG, or GIF artwork.

luma is inspired by [icon.kitchen](https://icon.kitchen): pick a background,
shape, padding, and effects, then export platform-ready assets in one command.
Everything is configured through CLI flags.

## Features

- **Platform exports**
  - iOS appiconset with `Contents.json`
  - Android legacy, adaptive, monochrome, and Play Store icons
  - Android TV banner
  - Web favicons, PWA icons, maskable icons, and `site.webmanifest`
  - Frontend SVG and PNG icons, plus transparent glyphs, via the `ui` module
  - macOS `.iconset` and `.icns`
  - Windows `.ico`
  - Linux hicolor tree and `.desktop` file
- **Artwork input**: SVG, PNG, JPEG, and GIF
- **Styling**: solid or gradient backgrounds; square, rounded, or circle shapes; padding; drop shadows
- **Preview and packaging**: grouped `preview.html` and an optional zip archive

## Installation

```sh
go install github.com/nanoteck137/luma/cmd/luma@latest
```

Or build with Nix:

```sh
nix build .
./result/bin/luma --help
```

## Quick start

```sh
luma icon logo.svg --name my-app
```

By default the bundle is written to `dist/icons`.

## Usage

```sh
# Solid background
luma icon logo.svg --name my-app --background '#3b82f6'

# Gradient, circle background, padding, and shadow
luma icon logo.svg \
  --name my-app \
  --background '#22d3ee,#3b82f6,#8b5cf6' \
  --gradient-angle 45 \
  --shape circle \
  --padding 12 \
  --shadow

# Only selected platforms
luma icon logo.svg --modules android,ios,web

# Frontend SVG + PNG icons and a transparent glyph
luma icon logo.svg --modules ui --name watchbook

# Custom UI sizes, trimmed glyphs, and glyph padding
luma icon material.svg \
  --modules ui \
  --trim \
  --sizes 24,32,48,64 \
  --glyph-sizes 24,48 \
  --glyph-padding 10

# Fully explicit config: clipart, gradient circle, padding, and shadow
luma icon \
  --clipart play_arrow \
  --name watchbook \
  --gradient '#22d3ee@0.097,#3b82f6@0.669,#8b5cf6@0.944' \
  --gradient-angle 45 \
  --shape circle \
  --padding 12 \
  --fg-color '#ffffff' \
  --shadow \
  --modules all \
  --clean
```

### Flags

| Flag | Description |
| --- | --- |
| `-o, --output` | Output directory (default `dist/icons`) |
| `-n, --name` | App name, used for filenames and metadata |
| `--background` | Solid color, or comma-separated gradient stops |
| `--gradient` | Gradient stops, e.g. `#22d3ee,#3b82f6,#8b5cf6` or `#22d3ee@0.097,#3b82f6@0.669` |
| `--clipart` | Built-in foreground clipart (`play_arrow`, `star`, `heart`, `bolt`, `check`, `plus`, `circle`, `square`) |
| `--gradient-angle` | Gradient angle in degrees (default `45`) |
| `--shape` | `square`, `rounded`, or `circle` |
| `--radius` | Rounded-corner radius as a percentage |
| `--padding` | Padding around the foreground as a percentage |
| `--padding-top/right/bottom/left` | Per-side padding |
| `--effects` | Foreground effects, e.g. `shadow` |
| `--shadow` | Add a drop shadow |
| `--fg-color` | Foreground tint color |
| `--keep-colors` | Keep source colors instead of applying `--fg-color` |
| `--trim` | Trim transparent margins around the foreground |
| `--glyph-padding` | Padding around UI glyphs as a percentage |
| `--sizes` | Comma-separated UI composed PNG sizes |
| `--glyph-sizes` | Comma-separated UI glyph PNG sizes |
| `--modules` | Outputs to generate, e.g. `android,ios,web` or `ui` (default: all modules) |
| `--zip` | Write a zip archive (default `true`) |
| `--preview` | Write `preview.html` (default `true`) |
| `--clean` | Remove existing generated platform directories first |
| `--json` | Output command results as JSON |

### Output layout

```text
dist/icons/
  android/
    res/mipmap-*/...
    play_store_512.png
  androidtv/
    res/drawable-xhdpi/tv_banner.png
  ios/
    Contents.json
    AppIcon*.png
  web/
    favicon.ico
    apple-touch-icon.png
    icon-192.png
    icon-512.png
    icon-192-maskable.png
    icon-512-maskable.png
    site.webmanifest
    README.txt
  ui/
    <name>.svg
    <name>-*.png
    <name>-glyph.svg
    <name>-glyph-*.png
    <name>-glyph-light-*.png
    <name>-glyph-dark-*.png
    manifest.json
    README.txt
  macos/
    AppIcon.icns
    AppIcon.iconset/
  windows/
    icon.ico
    icon-*.png
  linux/
    hicolor/*/apps/*.png
    *.desktop
  preview.html
  <name>-icons.zip
```

The `ios/` directory is already an appiconset: rename it to
`AppIcon.appiconset` when adding it to an Xcode asset catalog. Copy
`android/res` into your Android project's `src/main/res` directory.

For Android, iOS, web, and Android TV, file names and layout match
IconKitchen's output. Store assets such as the iOS icons, Play Store icon,
Apple touch icon, maskable web icons, and Android legacy launcher icon are
rendered full-bleed so the platform can apply its own mask.

The `ui` module is included in the default `all` set and is meant for frontend
use. `<name>.svg` is the composed branded icon, while `<name>-glyph.svg` is a
transparent foreground for inline buttons, navigation, and empty states.
Built-in clipart glyphs use `currentColor`, so they follow the page's
light/dark theme. PNG versions are included for both forms, along with
`manifest.json`, light/dark glyph variants, `--sizes`/`--glyph-sizes`,
`--trim`, and `--glyph-padding`.

### Material icons

Material icons commonly use `viewBox="0 -960 960 960"`; luma handles that.
Use the link's `fgColor` or `--fg-color '#ffffff'` to tint monochrome artwork,
and `--keep-colors` to preserve original source colors. `--trim` removes the
different built-in margins between the 20px and 24px variants. `--padding`
controls the glyph size inside composed icons, while `--glyph-padding`
controls padding in the glyph SVG/PNGs.

## Branding

The official luma mark is the **Sparkle on dark** icon (circle) in `branding/luma/`.
The full platform bundle can be regenerated with `./branding/luma/generate.sh`.

## Development

```sh
go test ./...
go vet ./...
go build ./...
```

Or with Nix:

```sh
just test-build
```

## License

MIT
