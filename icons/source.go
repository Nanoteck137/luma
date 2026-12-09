package icons

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"html"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	xdraw "golang.org/x/image/draw"
)

// Source is the foreground artwork used to build an icon.
type Source struct {
	Name      string
	Raster    image.Image
	SVG       *oksvg.SvgIcon
	SVGData   []byte
	SVGInner  string
	IsClipart bool
}

// LoadSource loads a PNG/JPEG/GIF/SVG file.
func LoadSource(path string) (*Source, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading artwork: %w", err)
	}
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))

	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".svg" || bytes.Contains(bytes.ToLower(data), []byte("<svg")) {
		icon, err := oksvg.ReadIconStream(bytes.NewReader(data), oksvg.WarnErrorMode)
		if err != nil {
			return nil, fmt.Errorf("parsing SVG %s: %w", path, err)
		}
		if icon.ViewBox.W <= 0 || icon.ViewBox.H <= 0 {
			icon.ViewBox.W = 1024
			icon.ViewBox.H = 1024
		}
		normalized, normalizedIcon, err := normalizeSVGViewBox(data, icon.ViewBox.X, icon.ViewBox.Y, icon.ViewBox.W, icon.ViewBox.H)
		if err != nil {
			return nil, fmt.Errorf("normalizing SVG %s: %w", path, err)
		}
		data = normalized
		icon = normalizedIcon
		return &Source{Name: name, SVG: icon, SVGData: data, SVGInner: extractSVGInner(data)}, nil
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decoding image %s: %w", path, err)
	}
	return &Source{Name: name, Raster: img}, nil
}

// LoadClipart loads one of the small built-in clipart icons. It exists mainly
// for compatibility with icon.kitchen links that use fgType "clipart".
func LoadClipart(name string) (*Source, error) {
	svg, ok := clipart[name]
	if !ok {
		keys := make([]string, 0, len(clipart))
		for k := range clipart {
			keys = append(keys, k)
		}
		return nil, fmt.Errorf("unknown clipart %q (available: %s)", name, strings.Join(keys, ", "))
	}
	icon, err := oksvg.ReadIconStream(strings.NewReader(svg), oksvg.WarnErrorMode)
	if err != nil {
		return nil, fmt.Errorf("parsing built-in clipart %q: %w", name, err)
	}
	icon.ViewBox.W = 24
	icon.ViewBox.H = 24
	return &Source{Name: name, SVG: icon, SVGData: []byte(svg), SVGInner: extractSVGInner([]byte(svg)), IsClipart: true}, nil
}

func extractSVGInner(data []byte) string {
	var doc struct {
		XMLName  xml.Name
		InnerXML string `xml:",innerxml"`
	}
	if err := xml.Unmarshal(data, &doc); err != nil {
		return ""
	}
	return doc.InnerXML
}

// normalizeSVGViewBox rewrites a non-zero viewBox origin into a 0-based one.
// oksvg's SetTarget does not handle negative origins correctly, and Material
// icons commonly use viewBox="0 -960 960 960".
func normalizeSVGViewBox(data []byte, x, y, w, h float64) ([]byte, *oksvg.SvgIcon, error) {
	inner := extractSVGInner(data)
	if inner == "" {
		return nil, nil, fmt.Errorf("could not read SVG content")
	}

	dec := xml.NewDecoder(bytes.NewReader(data))
	var root xml.StartElement
	for {
		tok, err := dec.Token()
		if err != nil {
			return nil, nil, err
		}
		if start, ok := tok.(xml.StartElement); ok {
			root = start
			break
		}
	}

	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="`)
	b.WriteString(svgViewBox(0, 0, w, h))
	b.WriteString(`"`)
	for _, attr := range root.Attr {
		name := attr.Name.Local
		if name == "xmlns" || name == "width" || name == "height" || name == "viewBox" || name == "x" || name == "y" {
			continue
		}
		b.WriteString(fmt.Sprintf(` %s="%s"`, name, html.EscapeString(attr.Value)))
	}
	b.WriteString(">")
	if x != 0 || y != 0 {
		b.WriteString(fmt.Sprintf(`<g transform="translate(%s %s)">`, num(-x), num(-y)))
	}
	b.WriteString(inner)
	if x != 0 || y != 0 {
		b.WriteString("</g>")
	}
	b.WriteString("</svg>")

	normalized := []byte(b.String())
	icon, err := oksvg.ReadIconStream(bytes.NewReader(normalized), oksvg.WarnErrorMode)
	if err != nil {
		return nil, nil, err
	}
	return normalized, icon, nil
}

// Render draws the source into a transparent canvas of exactly w x h while
// preserving its aspect ratio.
func (s *Source) Render(w, h int) (*image.RGBA, error) {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if s == nil {
		return image.NewRGBA(image.Rect(0, 0, w, h)), nil
	}
	if s.SVG != nil {
		return renderSVG(s.SVG, w, h), nil
	}
	if s.Raster == nil {
		return image.NewRGBA(image.Rect(0, 0, w, h)), nil
	}
	return scaleFitCanvas(s.Raster, w, h), nil
}

func renderSVG(icon *oksvg.SvgIcon, w, h int) *image.RGBA {
	canvas := image.NewRGBA(image.Rect(0, 0, w, h))
	vb := icon.ViewBox
	if vb.W <= 0 || vb.H <= 0 {
		return canvas
	}

	scale := math.Min(float64(w)/vb.W, float64(h)/vb.H)
	dw := vb.W * scale
	dh := vb.H * scale
	x := (float64(w) - dw) / 2
	y := (float64(h) - dh) / 2

	icon.SetTarget(x, y, dw, dh)
	scanner := rasterx.NewScannerGV(w, h, canvas, canvas.Bounds())
	dasher := rasterx.NewDasher(w, h, scanner)
	icon.Draw(dasher, 1)
	return canvas
}

func scaleFitCanvas(src image.Image, w, h int) *image.RGBA {
	canvas := image.NewRGBA(image.Rect(0, 0, w, h))
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	if sw <= 0 || sh <= 0 {
		return canvas
	}

	scale := math.Min(float64(w)/float64(sw), float64(h)/float64(sh))
	dw := int(math.Round(float64(sw) * scale))
	dh := int(math.Round(float64(sh) * scale))
	if dw < 1 {
		dw = 1
	}
	if dh < 1 {
		dh = 1
	}

	scaled := image.NewRGBA(image.Rect(0, 0, dw, dh))
	xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), src, b, xdraw.Over, nil)

	x := (w - dw) / 2
	y := (h - dh) / 2
	xdraw.Draw(canvas, image.Rect(x, y, x+dw, y+dh), scaled, image.Point{}, xdraw.Over)
	return canvas
}

func tintImage(src image.Image, c Color) *image.RGBA {
	if c.A == 0 {
		return image.NewRGBA(src.Bounds())
	}
	dst := image.NewRGBA(src.Bounds())
	for y := src.Bounds().Min.Y; y < src.Bounds().Max.Y; y++ {
		for x := src.Bounds().Min.X; x < src.Bounds().Max.X; x++ {
			_, _, _, a := src.At(x, y).RGBA()
			if a == 0 {
				continue
			}
			alpha := uint8(a >> 8)
			outA := uint8(uint32(alpha) * uint32(c.A) / 255)
			dst.SetRGBA(x, y, color.RGBA{
				R: uint8(uint32(c.R) * uint32(outA) / 255),
				G: uint8(uint32(c.G) * uint32(outA) / 255),
				B: uint8(uint32(c.B) * uint32(outA) / 255),
				A: outA,
			})
		}
	}
	return dst
}

var clipart = map[string]string{
	"play_arrow": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#ffffff" d="M8 5v14l11-7z"/></svg>`,
	"star":       `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#ffffff" d="m12 17.27 6.18 3.73-1.64-7.03L22 9.24l-7.19-.61L12 2 9.19 8.63 2 9.24l5.46 4.73L5.82 21z"/></svg>`,
	"heart":      `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#ffffff" d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54z"/></svg>`,
	"bolt":       `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#ffffff" d="M11 21h-1l1-7H7.5c-.58 0-.57-.32-.38-.66.19-.34.05-.08.07-.12C8.48 10.94 10.42 7.54 13 3h1l-1 7h3.5c.49 0 .56.33.47.51l-.07.15C12.96 17.55 11 21 11 21z"/></svg>`,
	"check":      `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#ffffff" d="M9 16.17 4.83 12l-1.42 1.41L9 19 21 7l-1.41-1.41z"/></svg>`,
	"plus":       `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#ffffff" d="M19 13h-6v6h-2v-6H5v-2h6V5h2v6h6z"/></svg>`,
	"circle":     `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><circle cx="12" cy="12" r="8" fill="#ffffff"/></svg>`,
	"square":     `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><rect x="4" y="4" width="16" height="16" rx="2" fill="#ffffff"/></svg>`,
}
