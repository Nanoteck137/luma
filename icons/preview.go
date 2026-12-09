package icons

import (
	"bytes"
	"fmt"
	"html/template"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type previewAsset struct {
	Path       string
	Label      string
	Dimensions string
	Size       string
	Small      bool
	Vector     bool
	Width      int
	Height     int
	rank       int
}

type previewFile struct {
	Path string
	Name string
	Size string
}

type previewSection struct {
	ID          string
	Title       string
	Description string
	Primary     []previewAsset
	Extra       []previewAsset
	ExtraLabel  string
	Files       []previewFile
	Total       int
}

type previewData struct {
	Name          string
	ImageCount    int
	PlatformCount int
	FileCount     int
	Sections      []previewSection
}

var previewModuleOrder = []struct {
	id          string
	title       string
	description string
}{
	{"android", "Android", "Launcher icons, adaptive layers, and the Play Store icon."},
	{"ios", "iOS", "Appiconset for iPhone, iPad, CarPlay, and the App Store."},
	{"web", "Web", "PWA icons, maskable variants, and browser assets."},
	{"ui", "UI", "Composed SVG/PNG marks and transparent glyphs for inline UI."},
	{"androidtv", "Android TV", "Television banner."},
	{"macos", "macOS", "App icon sizes and the .icns bundle."},
	{"windows", "Windows", "Icon sizes and the .ico file."},
	{"linux", "Linux", "Hicolor theme icons and the desktop entry."},
}

var previewPrimaryPaths = map[string][]string{
	"android": {
		"android/play_store_512.png",
		"android/res/mipmap-xxxhdpi/ic_launcher.png",
		"android/res/mipmap-xxxhdpi/ic_launcher_foreground.png",
		"android/res/mipmap-xxxhdpi/ic_launcher_background.png",
		"android/res/mipmap-xxxhdpi/ic_launcher_monochrome.png",
	},
	"ios": {
		"ios/AppIcon~ios-marketing.png",
		"ios/AppIcon@3x.png",
		"ios/AppIcon@2x~ipad.png",
		"ios/AppIcon-60@3x~car.png",
	},
	"web": {
		"web/apple-touch-icon.png",
		"web/icon-192.png",
		"web/icon-192-maskable.png",
		"web/icon-512.png",
		"web/icon-512-maskable.png",
	},
}

var previewExtraLabels = map[string]string{
	"android": "Android assets",
	"ios":     "iOS sizes",
	"ui":      "frontend sizes",
}

func (g *Generator) writePreview() error {
	data, err := g.buildPreviewData()
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	if err := previewTemplate.Execute(&buf, data); err != nil {
		return fmt.Errorf("rendering preview: %w", err)
	}
	return g.writeText("preview.html", buf.String())
}

func (g *Generator) buildPreviewData() (previewData, error) {
	assets := make(map[string][]previewAsset)
	files := make(map[string][]previewFile)
	known := make(map[string]bool, len(previewModuleOrder))
	for _, spec := range previewModuleOrder {
		known[spec.id] = true
	}

	err := filepath.Walk(g.out, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(g.out, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "preview.html" || strings.HasSuffix(strings.ToLower(rel), ".zip") {
			return nil
		}
		module := strings.SplitN(rel, "/", 2)[0]
		if !known[module] {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(rel))
		if ext == ".png" || ext == ".svg" {
			asset := previewAsset{
				Path:  rel,
				Label: previewLabel(module, rel),
				Size:  humanBytes(info.Size()),
			}
			if ext == ".png" {
				f, err := os.Open(path)
				if err != nil {
					return err
				}
				cfg, decodeErr := png.DecodeConfig(f)
				f.Close()
				if decodeErr != nil {
					return decodeErr
				}
				asset.Dimensions = fmt.Sprintf("%d × %d", cfg.Width, cfg.Height)
				asset.Small = cfg.Width <= 32 && cfg.Height <= 32
				asset.Width = cfg.Width
				asset.Height = cfg.Height
			} else {
				asset.Dimensions = "vector"
				asset.Vector = true
			}
			asset.rank = previewAssetRank(module, rel, asset.Width)
			assets[module] = append(assets[module], asset)
			return nil
		}

		files[module] = append(files[module], previewFile{
			Path: rel,
			Name: filepath.Base(rel),
			Size: humanBytes(info.Size()),
		})
		return nil
	})
	if err != nil {
		return previewData{}, err
	}

	data := previewData{Name: g.name}
	for _, spec := range previewModuleOrder {
		moduleAssets := assets[spec.id]
		moduleFiles := files[spec.id]
		if len(moduleAssets) == 0 && len(moduleFiles) == 0 {
			continue
		}

		sort.SliceStable(moduleAssets, func(i, j int) bool {
			a, b := moduleAssets[i], moduleAssets[j]
			if a.rank != b.rank {
				return a.rank < b.rank
			}
			if a.Width != b.Width {
				return a.Width < b.Width
			}
			if a.Height != b.Height {
				return a.Height < b.Height
			}
			return a.Path < b.Path
		})
		sort.SliceStable(moduleFiles, func(i, j int) bool {
			ri, rj := previewFileRank(moduleFiles[i].Path), previewFileRank(moduleFiles[j].Path)
			if ri != rj {
				return ri < rj
			}
			return moduleFiles[i].Path < moduleFiles[j].Path
		})

		section := previewSection{
			ID:          spec.id,
			Title:       spec.title,
			Description: spec.description,
			Files:       moduleFiles,
			Total:       len(moduleAssets),
		}
		if spec.id == "ui" {
			section.Primary, section.Extra = splitPreviewUI(moduleAssets)
		} else if order, ok := previewPrimaryPaths[spec.id]; ok {
			section.Primary, section.Extra = splitPreviewAssets(moduleAssets, order)
		} else {
			section.Primary = moduleAssets
		}
		if len(section.Extra) > 0 {
			section.ExtraLabel = previewExtraLabels[spec.id]
			if section.ExtraLabel == "" {
				section.ExtraLabel = "sizes"
			}
		}

		data.ImageCount += len(moduleAssets)
		data.FileCount += len(moduleFiles)
		data.PlatformCount++
		data.Sections = append(data.Sections, section)
	}

	return data, nil
}

func splitPreviewAssets(assets []previewAsset, order []string) ([]previewAsset, []previewAsset) {
	byPath := make(map[string]previewAsset, len(assets))
	for _, asset := range assets {
		byPath[asset.Path] = asset
	}

	used := make(map[string]bool, len(order))
	primary := make([]previewAsset, 0, len(order))
	for _, path := range order {
		if asset, ok := byPath[path]; ok {
			primary = append(primary, asset)
			used[path] = true
		}
	}

	extra := make([]previewAsset, 0, len(assets)-len(primary))
	for _, asset := range assets {
		if !used[asset.Path] {
			extra = append(extra, asset)
		}
	}
	return primary, extra
}

func splitPreviewUI(assets []previewAsset) ([]previewAsset, []previewAsset) {
	var vectors, composed, glyphs []previewAsset
	for _, asset := range assets {
		switch {
		case asset.Vector:
			vectors = append(vectors, asset)
		case strings.Contains(filepath.Base(asset.Path), "-glyph-"):
			glyphs = append(glyphs, asset)
		default:
			composed = append(composed, asset)
		}
	}

	sort.SliceStable(composed, func(i, j int) bool { return composed[i].Width > composed[j].Width })
	sort.SliceStable(glyphs, func(i, j int) bool { return glyphs[i].Width > glyphs[j].Width })

	primary := append([]previewAsset{}, vectors...)
	if len(composed) > 0 {
		primary = append(primary, composed[0])
	}
	if len(glyphs) > 0 {
		primary = append(primary, glyphs[0])
	}
	if len(composed) > 1 {
		primary = append(primary, composed[1])
	}

	used := make(map[string]bool, len(primary))
	for _, asset := range primary {
		used[asset.Path] = true
	}
	var extra []previewAsset
	for _, asset := range assets {
		if !used[asset.Path] {
			extra = append(extra, asset)
		}
	}
	return primary, extra
}

func previewLabel(module, rel string) string {
	base := filepath.Base(rel)
	switch module {
	case "android":
		if i := strings.Index(rel, "mipmap-"); i >= 0 {
			rest := rel[i+len("mipmap-"):]
			density := strings.SplitN(rest, "/", 2)[0]
			return density + " · " + base
		}
	case "linux":
		parts := strings.Split(rel, "/")
		if len(parts) >= 4 && parts[1] == "hicolor" {
			return parts[2] + " · " + base
		}
	}
	return base
}

func previewAssetRank(module, rel string, width int) int {
	switch module {
	case "android":
		if strings.Contains(rel, "play_store_512") {
			return -1000
		}
		density := 0
		switch {
		case strings.Contains(rel, "mipmap-mdpi"):
			density = 0
		case strings.Contains(rel, "mipmap-hdpi"):
			density = 1
		case strings.Contains(rel, "mipmap-xhdpi"):
			density = 2
		case strings.Contains(rel, "mipmap-xxhdpi"):
			density = 3
		case strings.Contains(rel, "mipmap-xxxhdpi"):
			density = 4
		}
		layer := 0
		switch {
		case strings.HasSuffix(rel, "ic_launcher.png"):
			layer = 0
		case strings.HasSuffix(rel, "ic_launcher_foreground.png"):
			layer = 1
		case strings.HasSuffix(rel, "ic_launcher_background.png"):
			layer = 2
		case strings.HasSuffix(rel, "ic_launcher_monochrome.png"):
			layer = 3
		}
		return density*10 + layer
	case "ios":
		name := filepath.Base(rel)
		for i, entry := range iosEntries {
			if entry.filename == name {
				return i
			}
		}
		return 1000 + width
	case "web":
		order := map[string]int{
			"apple-touch-icon.png":  0,
			"icon-192.png":          1,
			"icon-192-maskable.png": 2,
			"icon-512.png":          3,
			"icon-512-maskable.png": 4,
		}
		if rank, ok := order[filepath.Base(rel)]; ok {
			return rank
		}
		return 1000 + width
	case "ui":
		base := filepath.Base(rel)
		if strings.HasSuffix(base, "-glyph.svg") {
			return 1
		}
		if strings.HasSuffix(base, ".svg") {
			return 0
		}
		if strings.Contains(base, "-glyph-") {
			return 2000 + width
		}
		return width
	default:
		return width
	}
}

func previewFileRank(path string) int {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".ico":
		return 0
	case ".icns":
		return 1
	case ".xml":
		return 2
	case ".json", ".webmanifest":
		return 3
	case ".desktop":
		return 4
	case ".txt", ".md":
		return 9
	default:
		return 5
	}
}

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for n/div >= unit && exp < 3 {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGT"[exp])
}

var previewTemplate = template.Must(template.New("preview").Parse(previewTemplateHTML))

const previewTemplateHTML = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Name}} icons</title>
<style>
:root {
  color-scheme: dark;
  --bg: #0a0c10;
  --panel: #121620;
  --panel-2: #171d2a;
  --border: #252d3d;
  --text: #e7ecf5;
  --muted: #8b95a8;
  --accent: #6ea8fe;
  --accent-2: #b18cff;
  --shadow: 0 22px 60px rgba(0, 0, 0, .38);
}
:root.light {
  color-scheme: light;
  --bg: #f4f7fc;
  --panel: #ffffff;
  --panel-2: #f8fafd;
  --border: #d9e0ec;
  --text: #111827;
  --muted: #5c6678;
  --accent: #2563eb;
  --accent-2: #7c3aed;
  --shadow: 0 22px 60px rgba(30, 41, 59, .14);
}
* { box-sizing: border-box; }
html { scroll-behavior: smooth; }
body {
  margin: 0;
  min-height: 100vh;
  font: 14px/1.5 ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
  color: var(--text);
  background:
    radial-gradient(1000px 600px at 15% -10%, rgba(110, 168, 254, .12), transparent 60%),
    radial-gradient(900px 500px at 95% 0%, rgba(177, 140, 255, .10), transparent 55%),
    var(--bg);
}
a { color: inherit; text-decoration: none; }
a:focus-visible, summary:focus-visible { outline: 2px solid var(--accent); outline-offset: 3px; border-radius: 6px; }
main { max-width: 1280px; margin: 0 auto; padding: 56px 28px 96px; }
header { max-width: 760px; }
.eyebrow { color: var(--accent); font-size: 11px; font-weight: 700; letter-spacing: .18em; text-transform: uppercase; }
:root.light body {
  background:
    radial-gradient(1000px 600px at 15% -10%, rgba(37, 99, 235, .10), transparent 60%),
    radial-gradient(900px 500px at 95% 0%, rgba(124, 58, 237, .08), transparent 55%),
    var(--bg);
}
:root.light h1 {
  background: linear-gradient(100deg, #111827 10%, var(--accent) 60%, var(--accent-2));
}
h1 {
  margin: 10px 0 8px;
  font-size: clamp(32px, 5vw, 56px);
  line-height: 1.05;
  letter-spacing: -.035em;
  background: linear-gradient(100deg, #fff 20%, var(--accent) 62%, var(--accent-2));
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}
.lede { margin: 0; color: var(--muted); font-size: 15px; }
.summary { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 22px; }
.pill {
  border: 1px solid var(--border);
  background: rgba(255, 255, 255, .03);
  color: var(--muted);
  padding: 6px 10px;
  border-radius: 999px;
  font-size: 12px;
}
.pill strong { color: var(--text); font-weight: 600; }
:root.light .pill, :root.light .file { background: rgba(0, 0, 0, .02); }
.toolbar { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 16px; }
.tool-btn {
  border: 1px solid var(--border);
  background: rgba(255, 255, 255, .03);
  color: var(--muted);
  border-radius: 999px;
  font: inherit;
  font-size: 12px;
  padding: 6px 12px;
  cursor: pointer;
  transition: color .15s ease, border-color .15s ease, background .15s ease;
}
.tool-btn:hover { color: var(--text); border-color: rgba(110, 168, 254, .55); }
.tool-btn.active { color: var(--text); border-color: var(--accent); background: var(--panel-2); }
:root.light .tool-btn { background: rgba(0, 0, 0, .02); }
.copy { cursor: pointer; color: var(--accent); margin-left: auto; }
.copy:hover { text-decoration: underline; }
body.svg-only .card.raster { display: none; }
.nav { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 14px; }
.nav a {
  border: 1px solid var(--border);
  border-radius: 999px;
  color: var(--muted);
  font-size: 12px;
  padding: 6px 10px;
  transition: color .15s ease, border-color .15s ease;
}
.nav a:hover { color: var(--text); border-color: rgba(110, 168, 254, .55); }
.section { margin-top: 52px; }
.section-head { display: flex; align-items: baseline; gap: 12px; flex-wrap: wrap; }
.section-head h2 { margin: 0; font-size: 22px; letter-spacing: -.02em; }
.count { color: var(--muted); font-size: 12px; }
.desc { margin: 6px 0 0; color: var(--muted); font-size: 13px; }
.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(142px, 1fr));
  gap: 14px;
  margin-top: 18px;
}
.grid.compact { grid-template-columns: repeat(auto-fill, minmax(118px, 1fr)); gap: 11px; }
.card {
  display: flex;
  flex-direction: column;
  gap: 9px;
  padding: 10px;
  border: 1px solid var(--border);
  border-radius: 16px;
  background: linear-gradient(180deg, var(--panel-2), var(--panel));
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, .03);
  transition: transform .15s ease, border-color .15s ease, box-shadow .15s ease;
}
.card:hover { transform: translateY(-2px); border-color: rgba(110, 168, 254, .55); box-shadow: var(--shadow); }
.thumb {
  display: grid;
  place-items: center;
  aspect-ratio: 1;
  padding: 10px;
  border-radius: 12px;
  overflow: hidden;
  background-color: #242b39;
  background-image:
    linear-gradient(45deg, #343d4e 25%, transparent 25%),
    linear-gradient(-45deg, #343d4e 25%, transparent 25%),
    linear-gradient(45deg, transparent 75%, #343d4e 75%),
    linear-gradient(-45deg, transparent 75%, #343d4e 75%);
  background-size: 18px 18px;
  background-position: 0 0, 0 9px, 9px -9px, -9px 0;
}
:root.light .thumb {
  background-color: #e7ecf4;
  background-image:
    linear-gradient(45deg, #d4dce8 25%, transparent 25%),
    linear-gradient(-45deg, #d4dce8 25%, transparent 25%),
    linear-gradient(45deg, transparent 75%, #d4dce8 75%),
    linear-gradient(-45deg, transparent 75%, #d4dce8 75%);
}
.thumb img { max-width: 100%; max-height: 100%; object-fit: contain; }
.thumb.pixel img { image-rendering: pixelated; }
.name { font-size: 12px; font-weight: 600; line-height: 1.25; word-break: break-word; }
.meta { display: flex; justify-content: space-between; gap: 8px; color: var(--muted); font-size: 11px; font-variant-numeric: tabular-nums; }
.files { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 16px; }
.file {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 7px 10px;
  border: 1px solid var(--border);
  border-radius: 999px;
  background: rgba(255, 255, 255, .02);
  color: var(--muted);
  font-size: 12px;
}
.file:hover { border-color: var(--accent); color: var(--text); }
.file-name { color: var(--text); font-size: 11px; }
details {
  margin-top: 18px;
  border: 1px solid var(--border);
  border-radius: 16px;
  background: rgba(255, 255, 255, .015);
}
summary {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 14px 16px;
  color: var(--muted);
  cursor: pointer;
  font-size: 13px;
  list-style: none;
}
summary::-webkit-details-marker { display: none; }
summary::before { content: "▸"; color: var(--accent); transition: transform .15s ease; }
details[open] summary::before { transform: rotate(90deg); }
summary:hover { color: var(--text); }
.details-body { padding: 0 16px 16px; }
footer { margin-top: 64px; padding-top: 20px; border-top: 1px solid var(--border); color: var(--muted); font-size: 12px; }
footer code { color: var(--text); }
@media (max-width: 520px) {
  main { padding: 36px 16px 72px; }
  .grid { grid-template-columns: repeat(auto-fill, minmax(118px, 1fr)); gap: 10px; }
}
@media (prefers-reduced-motion: reduce) {
  html { scroll-behavior: auto; }
  .card, summary::before { transition: none; }
}
</style>
</head>
<body>
<main>
<header>
  <div class="eyebrow">Icon preview</div>
  <h1>{{.Name}}</h1>
  <p class="lede">{{.ImageCount}} image{{if ne .ImageCount 1}}s{{end}} across {{.PlatformCount}} platform{{if ne .PlatformCount 1}}s{{end}}{{if .FileCount}} · {{.FileCount}} supporting file{{if ne .FileCount 1}}s{{end}}{{end}}</p>
  <div class="summary">
    <span class="pill"><strong>{{.ImageCount}}</strong> image{{if ne .ImageCount 1}}s{{end}}</span>
    <span class="pill"><strong>{{.PlatformCount}}</strong> platform{{if ne .PlatformCount 1}}s{{end}}</span>
    {{if .FileCount}}<span class="pill"><strong>{{.FileCount}}</strong> file{{if ne .FileCount 1}}s{{end}}</span>{{end}}
  </div>
  <nav class="nav">
    {{range .Sections}}<a href="#{{.ID}}">{{.Title}}</a>{{end}}
  </nav>
  <div class="toolbar">
    <button id="theme-toggle" class="tool-btn" type="button">Light</button>
    <button id="svg-only" class="tool-btn" type="button">SVG only</button>
  </div>
</header>
{{range .Sections}}
<section class="section" id="{{.ID}}">
  <div class="section-head">
    <h2>{{.Title}}</h2>
    <span class="count">{{len .Primary}} preview{{if ne (len .Primary) 1}}s{{end}}{{if .Extra}} · {{len .Extra}} more{{end}}</span>
  </div>
  {{if .Description}}<p class="desc">{{.Description}}</p>{{end}}
  <div class="grid">
    {{range .Primary}}{{template "card" .}}{{end}}
  </div>
  {{if .Files}}
  <div class="files">
    {{range .Files}}<a class="file" href="{{.Path}}" title="{{.Path}}" target="_blank" rel="noreferrer"><span class="file-name">{{.Name}}</span><span>{{.Size}}</span><span class="copy" data-path="{{.Path}}" title="Copy path">copy</span></a>{{end}}
  </div>
  {{end}}
  {{if .Extra}}
  <details>
    <summary>Show all {{len .Extra}} {{.ExtraLabel}}</summary>
    <div class="details-body">
      <div class="grid compact">
        {{range .Extra}}{{template "card" .}}{{end}}
      </div>
    </div>
  </details>
  {{end}}
</section>
{{end}}
<footer>Generated by <code>luma icon generate</code></footer>
</main>
<script>
(function () {
  const root = document.documentElement;
  const themeButton = document.getElementById('theme-toggle');
  const svgButton = document.getElementById('svg-only');

  if (localStorage.getItem('luma-preview-theme') === 'light') {
    root.classList.add('light');
  }
  function updateThemeButton() {
    themeButton.textContent = root.classList.contains('light') ? 'Dark' : 'Light';
  }
  updateThemeButton();
  themeButton.addEventListener('click', function () {
    root.classList.toggle('light');
    localStorage.setItem('luma-preview-theme', root.classList.contains('light') ? 'light' : 'dark');
    updateThemeButton();
  });

  svgButton.addEventListener('click', function () {
    const active = document.body.classList.toggle('svg-only');
    svgButton.classList.toggle('active', active);
    svgButton.textContent = active ? 'Show all' : 'SVG only';
  });

  document.querySelectorAll('.copy').forEach(function (button) {
    button.addEventListener('click', async function (event) {
      event.preventDefault();
      event.stopPropagation();
      const text = button.dataset.path;
      try {
        await navigator.clipboard.writeText(text);
      } catch (error) {
        const textarea = document.createElement('textarea');
        textarea.value = text;
        document.body.appendChild(textarea);
        textarea.select();
        document.execCommand('copy');
        textarea.remove();
      }
      const previous = button.textContent;
      button.textContent = 'copied';
      setTimeout(function () { button.textContent = previous; }, 1200);
    });
  });
})();
</script>
</body>
</html>
{{define "card"}}<a class="card {{if .Vector}}vector{{else}}raster{{end}}" href="{{.Path}}" title="{{.Path}}" target="_blank" rel="noreferrer"><div class="thumb{{if .Small}} pixel{{end}}"><img src="{{.Path}}" alt="{{.Label}}" loading="lazy"></div><div class="name">{{.Label}}</div><div class="meta"><span>{{.Dimensions}}</span><span>{{.Size}}</span><span class="copy" data-path="{{.Path}}" title="Copy path">copy</span></div></a>{{end}}
`
