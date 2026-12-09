package icons

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Options controls a full icon export.
type Options struct {
	Config       Config
	Source       *Source
	OutputDir    string
	Name         string
	Zip          bool
	Preview      bool
	Clean        bool
	Trim         bool
	GlyphPadding float64
	UISizes      []int
	UIGlyphSizes []int
}

// Result describes what was written.
type Result struct {
	OutputDir string   `json:"output_dir"`
	Name      string   `json:"name"`
	Modules   []string `json:"modules"`
	Files     []string `json:"files"`
	ZipPath   string   `json:"zip_path,omitempty"`
	ShareLink string   `json:"share_link,omitempty"`
}

// Generate writes an app icon bundle for every configured platform.
func Generate(opts Options) (*Result, error) {
	modules, err := NormalizeModules(opts.Config.Modules)
	if err != nil {
		return nil, err
	}
	opts.Config.Modules = modules

	out := opts.OutputDir
	if out == "" {
		out = filepath.Join("dist", "icons")
	}
	if opts.Name == "" {
		opts.Name = "app"
	}

	if opts.Clean {
		for _, module := range modules {
			_ = os.RemoveAll(filepath.Join(out, module))
		}
	}

	if err := os.MkdirAll(out, 0o755); err != nil {
		return nil, fmt.Errorf("creating output directory: %w", err)
	}

	uiSizes, err := normalizeUISizes(opts.UISizes, uiComposedSizes)
	if err != nil {
		return nil, err
	}
	glyphSizes, err := normalizeUISizes(opts.UIGlyphSizes, uiGlyphSizes)
	if err != nil {
		return nil, err
	}
	if opts.GlyphPadding < 0 || opts.GlyphPadding >= 50 {
		return nil, fmt.Errorf("glyph padding must be between 0 and 50")
	}

	src := opts.Source
	if opts.Trim && src != nil {
		src, err = trimSource(src)
		if err != nil {
			return nil, fmt.Errorf("trimming foreground: %w", err)
		}
	}

	g := &Generator{
		cfg:          opts.Config,
		src:          src,
		out:          out,
		name:         opts.Name,
		slug:         Slugify(opts.Name),
		renderer:     NewRenderer(opts.Config, src),
		uiSizes:      uiSizes,
		uiGlyphSizes: glyphSizes,
		glyphPadding: opts.GlyphPadding,
	}

	for _, module := range modules {
		switch module {
		case "ios":
			err = g.generateIOS()
		case "android":
			err = g.generateAndroid()
		case "androidtv":
			err = g.generateAndroidTV()
		case "web":
			err = g.generateWeb()
		case "ui":
			err = g.generateUI()
		case "macos":
			err = g.generateMacOS()
		case "windows":
			err = g.generateWindows()
		case "linux":
			err = g.generateLinux()
		}
		if err != nil {
			return nil, fmt.Errorf("%s icons: %w", module, err)
		}
	}

	if opts.Preview {
		if err := g.writePreview(); err != nil {
			return nil, fmt.Errorf("writing preview: %w", err)
		}
	}

	result := &Result{
		OutputDir: out,
		Name:      opts.Name,
		Modules:   append([]string(nil), modules...),
		Files:     append([]string(nil), g.files...),
	}
	sort.Strings(result.Files)

	if opts.Zip {
		zipPath := filepath.Join(out, g.slug+"-icons.zip")
		if err := zipDir(out, zipPath); err != nil {
			return nil, fmt.Errorf("writing zip: %w", err)
		}
		result.ZipPath = zipPath
	}

	return result, nil
}

type Generator struct {
	cfg            Config
	src            *Source
	out            string
	name           string
	slug           string
	renderer       *Renderer
	squareRenderer *Renderer
	uiSizes        []int
	uiGlyphSizes   []int
	glyphPadding   float64
	files          []string
}

func (g *Generator) abs(rel string) string {
	return filepath.Join(g.out, filepath.FromSlash(rel))
}

func (g *Generator) write(rel string, data []byte) error {
	path := g.abs(rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return err
	}
	g.files = append(g.files, filepath.ToSlash(filepath.Join(g.out, rel)))
	return nil
}

func (g *Generator) writePNG(rel string, img image.Image) error {
	path := g.abs(rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := encodePNG(f, img); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	g.files = append(g.files, filepath.ToSlash(filepath.Join(g.out, rel)))
	return nil
}

func (g *Generator) writeJSON(rel string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return g.write(rel, data)
}

func (g *Generator) writeText(rel, value string) error {
	return g.write(rel, []byte(value))
}

func (g *Generator) image(size int) (*image.RGBA, error) {
	return g.renderer.RenderSquare(size)
}

// fullBleed renders a square, opaque icon for platforms and stores that apply
// their own mask (iOS, Play Store, Apple touch icons, maskable web icons).
// Using the configured shape here would bake a circle/rounded silhouette into
// a square fallback color, which looks wrong once the store rounds it again.
func (g *Generator) fullBleed(size int) (*image.RGBA, error) {
	if g.squareRenderer == nil {
		cfg := g.cfg
		cfg.Values.BGShape = "square"
		g.squareRenderer = NewRenderer(cfg, g.src)
	}
	img, err := g.squareRenderer.RenderSquare(size)
	if err != nil {
		return nil, err
	}
	return flatten(img, g.squareRenderer.OpaqueBackground()), nil
}

func zipDir(dir, zipPath string) error {
	f, err := os.Create(zipPath)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(f)

	var walkErr error
	err = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		cleanZip := filepath.Clean(zipPath)
		if filepath.Clean(path) == cleanZip {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		w, err := zw.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	})
	if err != nil {
		walkErr = err
	}
	if err := zw.Close(); err != nil && walkErr == nil {
		walkErr = err
	}
	if err := f.Close(); err != nil && walkErr == nil {
		walkErr = err
	}
	return walkErr
}

func encodePNG(w io.Writer, img image.Image) error {
	return png.Encode(w, img)
}

// forceAlpha makes the PNG encoder keep an alpha channel even when every
// pixel is opaque. Some stores (notably Google Play) expect a 32-bit PNG.
type forceAlpha struct{ image.Image }

func (forceAlpha) Opaque() bool { return false }

// Slugify makes a safe filename fragment from an app name.
func Slugify(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	lastDash := false
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		case r == ' ' || r == '-' || r == '_' || r == '.' || r == '/':
			if b.Len() > 0 && !lastDash {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "app"
	}
	return out
}
