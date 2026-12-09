# luma

A CLI for generating app icon bundles from SVG, PNG, JPEG, or GIF artwork.

luma reproduces the workflow of [icon.kitchen](https://icon.kitchen) from the
terminal: pick a background, shape, padding, and effects, then export
platform-ready assets in one command.

## Features

- **Platform exports**
  - iOS appiconset with `Contents.json`
  - Android legacy, adaptive, monochrome, and Play Store icons
  - Android TV banner
  - Web favicons, PWA icons, maskable icons, and `site.webmanifest`
  - macOS `.iconset` and `.icns`
  - Windows `.ico`
  - Linux hicolor tree and `.desktop` file
- **Artwork input**: SVG, PNG, JPEG, and GIF
- **Styling**: solid, gradient, or mesh backgrounds; square, rounded, or circle shapes; padding; drop shadows
- **icon.kitchen compatibility**: import a share link or export the current config as one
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
luma icon generate logo.svg --name my-app
```

By default the bundle is written to `dist/icons`.

## Usage

```sh
# Solid background
luma icon generate logo.svg --name my-app --background '#3b82f6'

# Gradient, circle background, padding, and shadow
luma icon generate logo.svg \
  --name my-app \
  --background '#22d3ee,#3b82f6,#8b5cf6' \
  --gradient-angle 45 \
  --shape circle \
  --padding 12 \
  --shadow

# Only selected platforms
luma icon generate logo.svg --modules android,ios,web

# Import styling from an icon.kitchen share link
luma icon generate --from 'https://icon.kitchen/i/...' --name my-app

# Decode a link to JSON, or encode a JSON config back into a link
luma icon link 'https://icon.kitchen/i/...'
luma icon link icon.json
```

### Flags

| Flag | Description |
| --- | --- |
| `-o, --output` | Output directory (default `dist/icons`) |
| `-n, --name` | App name, used for filenames and metadata |
| `--background` | Solid color, or comma-separated gradient stops |
| `--gradient` | Gradient stops, e.g. `#22d3ee,#3b82f6,#8b5cf6` |
| `--gradient-angle` | Gradient angle in degrees (default `45`) |
| `--shape` | `square`, `rounded`, or `circle` |
| `--radius` | Rounded-corner radius as a percentage |
| `--padding` | Padding around the foreground as a percentage |
| `--padding-top/right/bottom/left` | Per-side padding |
| `--effects` | Foreground effects, e.g. `shadow` |
| `--fg-color` | Foreground color for clipart |
| `--shadow` | Add a drop shadow |
| `--modules` | Platforms to generate (default: all) |
| `--from` | Import an icon.kitchen link or JSON config |
| `--zip` | Write a zip archive (default `true`) |
| `--preview` | Write `preview.html` (default `true`) |
| `--clean` | Remove existing generated platform directories first |
| `--print-link` | Print an icon.kitchen share link for the config |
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
