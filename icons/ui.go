package icons

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"html"
	"image"
	"image/draw"
	"image/png"
	"math"
	"sort"
	"strconv"
	"strings"
)

var uiComposedSizes = []int{16, 24, 32, 48, 64, 96, 128, 192, 256, 512}
var uiGlyphSizes = []int{24, 48, 96, 192}

type uiManifestPNG struct {
	Size  int    `json:"size"`
	File  string `json:"file"`
	Light string `json:"light,omitempty"`
	Dark  string `json:"dark,omitempty"`
}

type uiManifestVariant struct {
	SVG          string          `json:"svg"`
	CurrentColor bool            `json:"currentColor,omitempty"`
	PNG          []uiManifestPNG `json:"png"`
}

type uiManifest struct {
	Name     string             `json:"name"`
	Slug     string             `json:"slug"`
	Composed uiManifestVariant  `json:"composed"`
	Glyph    *uiManifestVariant `json:"glyph,omitempty"`
}

// generateUI writes frontend-friendly SVG and PNG assets: a composed icon and
// a transparent foreground glyph.
func (g *Generator) generateUI() error {
	composedSVG, err := buildComposedSVG(g.cfg, g.src, g.name, 1024)
	if err != nil {
		return err
	}
	if err := g.writeText("ui/"+g.slug+".svg", composedSVG); err != nil {
		return err
	}

	manifest := uiManifest{
		Name: g.name,
		Slug: g.slug,
		Composed: uiManifestVariant{
			SVG: g.slug + ".svg",
		},
	}

	if g.src != nil {
		glyphSVG, err := buildGlyphSVG(g.src, g.name, g.glyphPadding)
		if err != nil {
			return err
		}
		if glyphSVG != "" {
			if err := g.writeText("ui/"+g.slug+"-glyph.svg", glyphSVG); err != nil {
				return err
			}
			manifest.Glyph = &uiManifestVariant{
				SVG:          g.slug + "-glyph.svg",
				CurrentColor: glyphUsesCurrentColor(g.src),
			}
		}
	}

	for _, size := range g.uiSizes {
		img, err := g.image(size)
		if err != nil {
			return err
		}
		file := fmt.Sprintf("%s-%d.png", g.slug, size)
		if err := g.writePNG("ui/"+file, img); err != nil {
			return err
		}
		manifest.Composed.PNG = append(manifest.Composed.PNG, uiManifestPNG{Size: size, File: file})
	}

	if g.src != nil && manifest.Glyph != nil {
		for _, size := range g.uiGlyphSizes {
			img, err := g.glyphImage(size)
			if err != nil {
				return err
			}
			file := fmt.Sprintf("%s-glyph-%d.png", g.slug, size)
			if err := g.writePNG("ui/"+file, img); err != nil {
				return err
			}

			lightFile := fmt.Sprintf("%s-glyph-light-%d.png", g.slug, size)
			if err := g.writePNG("ui/"+lightFile, tintImage(img, Color{R: 255, G: 255, B: 255, A: 255})); err != nil {
				return err
			}

			darkFile := fmt.Sprintf("%s-glyph-dark-%d.png", g.slug, size)
			if err := g.writePNG("ui/"+darkFile, tintImage(img, Color{R: 0, G: 0, B: 0, A: 255})); err != nil {
				return err
			}

			manifest.Glyph.PNG = append(manifest.Glyph.PNG, uiManifestPNG{
				Size:  size,
				File:  file,
				Light: lightFile,
				Dark:  darkFile,
			})
		}
	}

	if err := g.writeJSON("ui/manifest.json", manifest); err != nil {
		return err
	}

	readme := fmt.Sprintf(`Frontend icons
==============

%s.svg is the composed icon with its background, shape, and effects.
%s-*.png are PNG versions of the composed icon.

%s-glyph.svg is the transparent foreground, suitable for inline UI.
%s-glyph-*.png are the source-colored foreground.
%s-glyph-light-*.png and %s-glyph-dark-*.png are white/black variants.

manifest.json lists every generated file and size.

Use the SVG where possible; it scales cleanly and can be styled with CSS.
Clipart glyphs use currentColor in the SVG.
`, g.slug, g.slug, g.slug, g.slug, g.slug, g.slug)
	return g.writeText("ui/README.txt", readme)
}

func (g *Generator) glyphImage(size int) (*image.RGBA, error) {
	if g.src == nil {
		return image.NewRGBA(image.Rect(0, 0, size, size)), nil
	}
	if g.glyphPadding <= 0 {
		return g.src.Render(size, size)
	}

	content := int(math.Round(float64(size) * (1 - 2*g.glyphPadding/100)))
	if content < 1 {
		content = 1
	}
	img, err := g.src.Render(content, content)
	if err != nil {
		return nil, err
	}

	canvas := image.NewRGBA(image.Rect(0, 0, size, size))
	x := (size - content) / 2
	y := (size - content) / 2
	draw.Draw(canvas, image.Rect(x, y, x+content, y+content), img, img.Bounds().Min, draw.Over)
	return canvas, nil
}

func glyphUsesCurrentColor(src *Source) bool {
	if src == nil {
		return false
	}
	if src.IsClipart {
		return true
	}
	if len(src.SVGData) > 0 {
		s := string(src.SVGData)
		return !strings.Contains(s, "fill=") && !strings.Contains(s, "stroke=")
	}
	return false
}

func buildComposedSVG(cfg Config, src *Source, name string, size int) (string, error) {
	v := cfg.Values
	var defs strings.Builder

	bg, visible, clipID, err := svgBackground(v, size, &defs)
	if err != nil {
		return "", err
	}

	filterID := ""
	if strings.Contains(strings.ToLower(v.FGEffects), "shadow") {
		filterID = "shadow"
		defs.WriteString(`<filter id="shadow" x="-25%" y="-25%" width="150%" height="150%"><feDropShadow dx="0" dy="14" stdDeviation="9" flood-color="#000000" flood-opacity="0.45"/></filter>`)
	}

	fg := ""
	if src != nil && !strings.EqualFold(v.FGType, "none") {
		pad := v.FGPadding
		padL := float64(size) * pad.Left / 100
		padR := float64(size) * pad.Right / 100
		padT := float64(size) * pad.Top / 100
		padB := float64(size) * pad.Bottom / 100
		contentW := float64(size) - padL - padR
		contentH := float64(size) - padT - padB
		if contentW < 1 {
			contentW = 1
		}
		if contentH < 1 {
			contentH = 1
		}

		fgColor := "#ffffff"
		fgFill := ""
		if v.FGColor != "" {
			if c, err := ParseColor(v.FGColor); err == nil && c.A > 0 {
				fgColor = svgHex(c)
				fgFill = fmt.Sprintf(` fill="%s"`, fgColor)
			}
		}

		switch {
		case src.SVG != nil && src.SVGInner != "":
			vb := src.SVG.ViewBox
			if vb.W <= 0 || vb.H <= 0 {
				vb.W = float64(size)
				vb.H = float64(size)
			}
			fg = fmt.Sprintf(
				`<svg x="%s" y="%s" width="%s" height="%s" viewBox="%s" preserveAspectRatio="xMidYMid meet" color="%s"%s>%s</svg>`,
				num(padL), num(padT), num(contentW), num(contentH),
				svgViewBox(vb.X, vb.Y, vb.W, vb.H), fgColor, fgFill, src.SVGInner)
		case src.Raster != nil:
			data, err := encodePNGBase64(src.Raster)
			if err != nil {
				return "", err
			}
			fg = fmt.Sprintf(
				`<image x="%s" y="%s" width="%s" height="%s" preserveAspectRatio="xMidYMid meet" href="data:image/png;base64,%s"/>`,
				num(padL), num(padT), num(contentW), num(contentH), data)
		}

		if fg != "" {
			attrs := ""
			if filterID != "" {
				attrs += fmt.Sprintf(` filter="url(#%s)"`, filterID)
			}
			if visible && clipID != "" {
				attrs += fmt.Sprintf(` clip-path="url(#%s)"`, clipID)
			}
			fg = "<g" + attrs + ">" + fg + "</g>"
		}
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" role="img" aria-label="%s">`, size, size, size, size, html.EscapeString(name)))
	b.WriteString("\n<title>" + html.EscapeString(name) + "</title>\n")
	if defs.Len() > 0 {
		b.WriteString("<defs>" + defs.String() + "</defs>\n")
	}
	if bg != "" {
		b.WriteString(bg + "\n")
	}
	if fg != "" {
		b.WriteString(fg + "\n")
	}
	b.WriteString("</svg>\n")
	return b.String(), nil
}

func svgBackground(v Values, size int, defs *strings.Builder) (string, bool, string, error) {
	shape := strings.ToLower(strings.TrimSpace(v.BGShape))
	clipID := ""
	switch shape {
	case "circle":
		defs.WriteString(fmt.Sprintf(`<clipPath id="shape"><circle cx="%d" cy="%d" r="%d"/></clipPath>`, size/2, size/2, size/2))
		clipID = "shape"
	case "rounded", "roundrect", "squircle":
		radius := float64(size) * v.BGRadius / 100
		if radius <= 0 {
			radius = float64(size) * 0.22
		}
		if radius > float64(size)/2 {
			radius = float64(size) / 2
		}
		defs.WriteString(fmt.Sprintf(`<clipPath id="shape"><rect width="%d" height="%d" rx="%s" ry="%s"/></clipPath>`, size, size, num(radius), num(radius)))
		clipID = "shape"
	}

	clipAttr := ""
	if clipID != "" {
		clipAttr = fmt.Sprintf(` clip-path="url(#%s)"`, clipID)
	}

	switch strings.ToLower(strings.TrimSpace(v.BGType)) {
	case "", "solid":
		return svgSolidBackground(v, size, clipAttr, clipID)
	case "gradient":
		if v.BGGradient == nil {
			return svgSolidBackground(v, size, clipAttr, clipID)
		}
		stops, err := v.BGGradient.sortedStops()
		if err != nil {
			return "", false, clipID, err
		}
		writeSVGLinearGradient(defs, "bg", v.BGGradient.Angle, stops)
		element := fmt.Sprintf(`<rect width="%d" height="%d" fill="url(#bg)"%s/>`, size, size, clipAttr)
		return element, true, clipID, nil
	case "mesh":
		if v.BGMesh != nil && len(v.BGMesh.Points) >= 2 {
			first, err := ParseColor(v.BGMesh.Points[0].Color)
			if err != nil {
				return "", false, clipID, err
			}
			last, err := ParseColor(v.BGMesh.Points[len(v.BGMesh.Points)-1].Color)
			if err != nil {
				return "", false, clipID, err
			}
			writeSVGLinearGradient(defs, "bg", 45, []gradientStop{{pos: 0, color: first}, {pos: 1, color: last}})
			element := fmt.Sprintf(`<rect width="%d" height="%d" fill="url(#bg)"%s/>`, size, size, clipAttr)
			return element, true, clipID, nil
		}
		return svgSolidBackground(v, size, clipAttr, clipID)
	case "transparent", "none":
		return "", false, clipID, nil
	default:
		return svgSolidBackground(v, size, clipAttr, clipID)
	}
}

func svgSolidBackground(v Values, size int, clipAttr, clipID string) (string, bool, string, error) {
	c, err := ParseColor(v.BGColor)
	if err != nil {
		return "", false, clipID, err
	}
	if c.A == 0 {
		return "", false, clipID, nil
	}
	element := fmt.Sprintf(`<rect width="%d" height="%d" fill="%s"%s%s/>`, size, size, svgHex(c), svgFillOpacity(c), clipAttr)
	return element, true, clipID, nil
}

func writeSVGLinearGradient(defs *strings.Builder, id string, angle float64, stops []gradientStop) {
	rad := angle * math.Pi / 180
	dx := math.Sin(rad)
	dy := -math.Cos(rad)
	half := math.Abs(dx)/2 + math.Abs(dy)/2
	x1 := 0.5 - dx*half
	y1 := 0.5 - dy*half
	x2 := 0.5 + dx*half
	y2 := 0.5 + dy*half

	defs.WriteString(fmt.Sprintf(`<linearGradient id="%s" x1="%s" y1="%s" x2="%s" y2="%s">`, id, num(x1), num(y1), num(x2), num(y2)))
	for _, stop := range stops {
		pos := math.Max(0, math.Min(1, stop.pos))
		defs.WriteString(fmt.Sprintf(`<stop offset="%s" stop-color="%s"%s/>`, num(pos), svgHex(stop.color), svgStopOpacity(stop.color)))
	}
	defs.WriteString(`</linearGradient>`)
}

func buildGlyphSVG(src *Source, name string, padding float64) (string, error) {
	if src == nil {
		return "", nil
	}

	if len(src.SVGData) > 0 && src.SVGInner != "" {
		data := string(src.SVGData)
		if padding > 0 {
			vb := src.SVG.ViewBox
			oldViewBox := `viewBox="` + svgViewBox(vb.X, vb.Y, vb.W, vb.H) + `"`
			padX := vb.W * padding / 100
			padY := vb.H * padding / 100
			newViewBox := `viewBox="` + svgViewBox(vb.X-padX, vb.Y-padY, vb.W+2*padX, vb.H+2*padY) + `"`
			data = strings.Replace(data, oldViewBox, newViewBox, 1)
		}
		if src.IsClipart {
			data = strings.ReplaceAll(data, `fill="#ffffff"`, `fill="currentColor"`)
			data = strings.ReplaceAll(data, `fill="#fff"`, `fill="currentColor"`)
			data = strings.ReplaceAll(data, `stroke="#ffffff"`, `stroke="currentColor"`)
			data = strings.ReplaceAll(data, `stroke="#fff"`, `stroke="currentColor"`)
		}
		if !strings.Contains(data, "xmlns=") {
			data = strings.Replace(data, "<svg", `<svg xmlns="http://www.w3.org/2000/svg"`, 1)
		}
		if !src.IsClipart && !strings.Contains(data, "fill=") && !strings.Contains(data, "stroke=") {
			data = strings.Replace(data, "<svg", `<svg fill="currentColor"`, 1)
		}
		return data, nil
	}

	if src.Raster != nil {
		data, err := encodePNGBase64(src.Raster)
		if err != nil {
			return "", err
		}
		b := src.Raster.Bounds()
		w, h := b.Dx(), b.Dy()
		if padding > 0 {
			padX := float64(w) * padding / 100
			padY := float64(h) * padding / 100
			return fmt.Sprintf(
				`<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="%s %s %s %s" role="img" aria-label="%s"><title>%s</title><image width="%d" height="%d" href="data:image/png;base64,%s"/></svg>`,
				num(float64(w)+2*padX), num(float64(h)+2*padY),
				num(-padX), num(-padY), num(float64(w)+2*padX), num(float64(h)+2*padY),
				html.EscapeString(name), html.EscapeString(name), w, h, data), nil
		}
		return fmt.Sprintf(
			`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="%s"><title>%s</title><image width="%d" height="%d" href="data:image/png;base64,%s"/></svg>`,
			w, h, w, h, html.EscapeString(name), html.EscapeString(name), w, h, data), nil
	}

	return "", nil
}

func encodePNGBase64(img image.Image) (string, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

func svgHex(c Color) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

func svgFillOpacity(c Color) string {
	if c.A == 255 {
		return ""
	}
	return fmt.Sprintf(` fill-opacity="%s"`, num(float64(c.A)/255))
}

func svgStopOpacity(c Color) string {
	if c.A == 255 {
		return ""
	}
	return fmt.Sprintf(` stop-opacity="%s"`, num(float64(c.A)/255))
}

func svgViewBox(x, y, w, h float64) string {
	return num(x) + " " + num(y) + " " + num(w) + " " + num(h)
}

func num(v float64) string {
	s := strconv.FormatFloat(v, 'f', 4, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "" || s == "-0" {
		return "0"
	}
	return s
}

func normalizeUISizes(in, defaults []int) ([]int, error) {
	if len(in) == 0 {
		return append([]int(nil), defaults...), nil
	}
	seen := make(map[int]bool, len(in))
	out := make([]int, 0, len(in))
	for _, size := range in {
		if size < 1 || size > 4096 {
			return nil, fmt.Errorf("invalid icon size %d (must be between 1 and 4096)", size)
		}
		if !seen[size] {
			seen[size] = true
			out = append(out, size)
		}
	}
	sort.Ints(out)
	return out, nil
}
