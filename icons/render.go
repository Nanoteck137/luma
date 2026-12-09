package icons

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
)

// Renderer composes icon images from a config and foreground artwork.
type Renderer struct {
	Config Config
	Source *Source
	cache  map[[2]int]*image.RGBA
}

func NewRenderer(cfg Config, src *Source) *Renderer {
	return &Renderer{Config: cfg, Source: src, cache: make(map[[2]int]*image.RGBA)}
}

// Render returns a composed icon at the requested pixel size. Results are
// cached; callers must not mutate returned images.
func (r *Renderer) Render(w, h int) (*image.RGBA, error) {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	key := [2]int{w, h}
	if img, ok := r.cache[key]; ok {
		return img, nil
	}
	img, err := r.render(w, h)
	if err != nil {
		return nil, err
	}
	r.cache[key] = img
	return img, nil
}

func (r *Renderer) RenderSquare(size int) (*image.RGBA, error) {
	return r.Render(size, size)
}

func (r *Renderer) render(w, h int) (*image.RGBA, error) {
	v := r.Config.Values
	canvas := image.NewRGBA(image.Rect(0, 0, w, h))

	bg, visible, err := buildBackground(v, w, h)
	if err != nil {
		return nil, err
	}

	mask := shapeMask(w, h, v.BGShape, v.BGRadius)
	if visible {
		draw.DrawMask(canvas, canvas.Bounds(), bg, image.Point{}, mask, image.Point{}, draw.Src)
	}

	if r.Source == nil || strings.EqualFold(v.FGType, "none") {
		return canvas, nil
	}

	pad := v.FGPadding
	padL := float64(w) * pad.Left / 100
	padR := float64(w) * pad.Right / 100
	padT := float64(h) * pad.Top / 100
	padB := float64(h) * pad.Bottom / 100
	contentW := float64(w) - padL - padR
	contentH := float64(h) - padT - padB
	if contentW < 1 {
		contentW = 1
	}
	if contentH < 1 {
		contentH = 1
	}

	fg, err := r.Source.Render(int(math.Round(contentW)), int(math.Round(contentH)))
	if err != nil {
		return nil, err
	}

	if strings.EqualFold(v.FGType, "clipart") && v.FGColor != "" {
		c, err := ParseColor(v.FGColor)
		if err != nil {
			return nil, err
		}
		if c.A > 0 {
			fg = tintImage(fg, c)
		}
	}

	fgW, fgH := fg.Bounds().Dx(), fg.Bounds().Dy()
	x0 := int(math.Round(padL + (contentW-float64(fgW))/2))
	y0 := int(math.Round(padT + (contentH-float64(fgH))/2))
	fgRect := image.Rect(x0, y0, x0+fgW, y0+fgH)

	// Draw the foreground and its shadow onto a separate layer so the whole
	// layer can be clipped to the background silhouette in one step.
	layer := image.NewRGBA(canvas.Bounds())
	if strings.Contains(strings.ToLower(v.FGEffects), "shadow") {
		blurred := blurAlpha(alphaMask(fg), maxInt(1, int(math.Round(math.Min(float64(w), float64(h))*0.018))))
		offset := int(math.Round(float64(h) * 0.014))
		shadowRect := fgRect.Add(image.Pt(0, offset))
		shadow := image.NewUniform(color.NRGBA{R: 0, G: 0, B: 0, A: 115})
		draw.DrawMask(layer, shadowRect, shadow, image.Point{}, blurred, image.Point{}, draw.Over)
	}
	draw.Draw(layer, fgRect, fg, fg.Bounds().Min, draw.Over)

	if visible && !isSquareShape(v.BGShape) {
		clipped := image.NewRGBA(canvas.Bounds())
		draw.DrawMask(clipped, clipped.Bounds(), layer, image.Point{}, mask, image.Point{}, draw.Src)
		layer = clipped
	}

	draw.Draw(canvas, canvas.Bounds(), layer, image.Point{}, draw.Over)
	return canvas, nil
}

// OpaqueBackground returns a solid color suitable for flattening transparency.
func (r *Renderer) OpaqueBackground() Color {
	v := r.Config.Values
	switch strings.ToLower(strings.TrimSpace(v.BGType)) {
	case "gradient":
		if v.BGGradient != nil {
			if stops, err := v.BGGradient.sortedStops(); err == nil && len(stops) > 0 && stops[0].color.A == 255 {
				return stops[0].color
			}
		}
	case "mesh":
		if v.BGMesh != nil && len(v.BGMesh.Points) > 0 {
			if c, err := ParseColor(v.BGMesh.Points[0].Color); err == nil && c.A == 255 {
				return c
			}
		}
	}
	if c, err := ParseColor(v.BGColor); err == nil && c.A == 255 {
		return c
	}
	return Color{R: 255, G: 255, B: 255, A: 255}
}

func isSquareShape(shape string) bool {
	s := strings.ToLower(strings.TrimSpace(shape))
	return s == "" || s == "square" || s == "none"
}

func buildBackground(v Values, w, h int) (image.Image, bool, error) {
	switch strings.ToLower(strings.TrimSpace(v.BGType)) {
	case "", "solid":
		return solidBackground(v.BGColor)
	case "gradient":
		if v.BGGradient == nil {
			return solidBackground(v.BGColor)
		}
		img, err := linearGradient(w, h, v.BGGradient)
		if err != nil {
			return nil, false, err
		}
		return img, true, nil
	case "mesh":
		if v.BGMesh == nil || len(v.BGMesh.Points) == 0 {
			return solidBackground(v.BGColor)
		}
		img, err := meshGradient(w, h, v.BGMesh)
		if err != nil {
			return nil, false, err
		}
		return img, true, nil
	case "transparent", "none":
		return nil, false, nil
	default:
		return solidBackground(v.BGColor)
	}
}

func solidBackground(value string) (image.Image, bool, error) {
	c, err := ParseColor(value)
	if err != nil {
		return nil, false, err
	}
	if c.A == 0 {
		return nil, false, nil
	}
	return image.NewUniform(c), true, nil
}

func linearGradient(w, h int, g *Gradient) (*image.NRGBA, error) {
	stops, err := g.sortedStops()
	if err != nil {
		return nil, err
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	rad := g.Angle * math.Pi / 180
	dx := math.Sin(rad)
	dy := -math.Cos(rad)
	cx := float64(w) / 2
	cy := float64(h) / 2
	half := math.Abs(dx)*float64(w)/2 + math.Abs(dy)*float64(h)/2
	if half == 0 {
		half = 1
	}
	for y := 0; y < h; y++ {
		py := float64(y) + 0.5 - cy
		for x := 0; x < w; x++ {
			px := float64(x) + 0.5 - cx
			t := 0.5 + (px*dx+py*dy)/(2*half)
			img.SetNRGBA(x, y, sampleStops(stops, t))
		}
	}
	return img, nil
}

func meshGradient(w, h int, mesh *Mesh) (*image.NRGBA, error) {
	type point struct {
		x, y float64
		c    Color
	}
	points := make([]point, 0, len(mesh.Points))
	normalize := false
	for _, p := range mesh.Points {
		if p.X > 1 || p.Y > 1 {
			normalize = true
		}
	}
	for _, p := range mesh.Points {
		c, err := ParseColor(p.Color)
		if err != nil {
			return nil, err
		}
		x, y := p.X, p.Y
		if normalize {
			x /= 100
			y /= 100
		}
		points = append(points, point{x: x, y: y, c: c})
	}
	if len(points) == 0 {
		return nil, fmt.Errorf("mesh gradient has no points")
	}

	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		py := (float64(y) + 0.5) / float64(h)
		for x := 0; x < w; x++ {
			px := (float64(x) + 0.5) / float64(w)
			var r, g, b, a, total float64
			for _, p := range points {
				dx := px - p.x
				dy := py - p.y
				weight := 1 / (dx*dx + dy*dy + 0.002)
				r += float64(p.c.R) * weight
				g += float64(p.c.G) * weight
				b += float64(p.c.B) * weight
				a += float64(p.c.A) * weight
				total += weight
			}
			img.SetNRGBA(x, y, Color{
				R: clampByte(r / total),
				G: clampByte(g / total),
				B: clampByte(b / total),
				A: clampByte(a / total),
			})
		}
	}
	return img, nil
}

func shapeMask(w, h int, shape string, radiusPercent float64) *image.Alpha {
	mask := image.NewAlpha(image.Rect(0, 0, w, h))
	shape = strings.ToLower(strings.TrimSpace(shape))
	if shape == "" || shape == "square" || shape == "none" {
		for i := range mask.Pix {
			mask.Pix[i] = 255
		}
		return mask
	}

	if radiusPercent <= 0 {
		radiusPercent = 22
	}
	cx := float64(w) / 2
	cy := float64(h) / 2
	radius := 0.0
	switch shape {
	case "circle", "ellipse":
		radius = math.Min(float64(w), float64(h)) / 2
	case "rounded", "roundrect", "squircle":
		radius = math.Min(float64(w), float64(h)) * radiusPercent / 100
		if radius > math.Min(cx, cy) {
			radius = math.Min(cx, cy)
		}
	default:
		for i := range mask.Pix {
			mask.Pix[i] = 255
		}
		return mask
	}

	for y := 0; y < h; y++ {
		py := float64(y) + 0.5
		for x := 0; x < w; x++ {
			px := float64(x) + 0.5
			var dist float64
			if shape == "circle" || shape == "ellipse" {
				dist = math.Hypot(px-cx, py-cy) - radius
			} else {
				dx := math.Abs(px-cx) - (cx - radius)
				dy := math.Abs(py-cy) - (cy - radius)
				outside := math.Hypot(math.Max(dx, 0), math.Max(dy, 0))
				inside := math.Min(math.Max(dx, dy), 0)
				dist = outside + inside - radius
			}
			coverage := 0.5 - dist
			coverage = math.Max(0, math.Min(1, coverage))
			mask.SetAlpha(x, y, color.Alpha{A: clampByte(coverage * 255)})
		}
	}
	return mask
}

func alphaMask(img image.Image) *image.Alpha {
	b := img.Bounds()
	mask := image.NewAlpha(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			_, _, _, a := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			mask.SetAlpha(x, y, color.Alpha{A: uint8(a >> 8)})
		}
	}
	return mask
}

func blurAlpha(src *image.Alpha, radius int) *image.Alpha {
	if radius < 1 {
		return src
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	tmp := image.NewAlpha(image.Rect(0, 0, w, h))
	out := image.NewAlpha(image.Rect(0, 0, w, h))
	window := radius*2 + 1

	for y := 0; y < h; y++ {
		sum := 0
		for i := -radius; i <= radius; i++ {
			sum += int(src.AlphaAt(clampInt(i, 0, w-1), y).A)
		}
		for x := 0; x < w; x++ {
			tmp.SetAlpha(x, y, color.Alpha{A: uint8(sum / window)})
			sum -= int(src.AlphaAt(clampInt(x-radius, 0, w-1), y).A)
			sum += int(src.AlphaAt(clampInt(x+radius+1, 0, w-1), y).A)
		}
	}

	for x := 0; x < w; x++ {
		sum := 0
		for i := -radius; i <= radius; i++ {
			sum += int(tmp.AlphaAt(x, clampInt(i, 0, h-1)).A)
		}
		for y := 0; y < h; y++ {
			out.SetAlpha(x, y, color.Alpha{A: uint8(sum / window)})
			sum -= int(tmp.AlphaAt(x, clampInt(y-radius, 0, h-1)).A)
			sum += int(tmp.AlphaAt(x, clampInt(y+radius+1, 0, h-1)).A)
		}
	}
	return out
}

func flatten(src image.Image, bg Color) *image.RGBA {
	dst := image.NewRGBA(src.Bounds())
	draw.Draw(dst, dst.Bounds(), image.NewUniform(bg), image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), src, src.Bounds().Min, draw.Over)
	return dst
}

func clampByte(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v + 0.5)
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
