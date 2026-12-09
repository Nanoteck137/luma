package icons

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"golang.org/x/image/colornames"
)

// Color is an 8-bit non-premultiplied RGBA color.
type Color = color.NRGBA

// ParseColor accepts #rgb, #rgba, #rrggbb, #rrggbbaa, CSS color names, and
// "transparent".
func ParseColor(s string) (Color, error) {
	s = strings.TrimSpace(s)
	if s == "" || strings.EqualFold(s, "transparent") || strings.EqualFold(s, "none") {
		return Color{}, nil
	}

	if !strings.HasPrefix(s, "#") {
		if c, ok := colornames.Map[strings.ToLower(s)]; ok {
			return Color{R: c.R, G: c.G, B: c.B, A: c.A}, nil
		}
		return Color{}, fmt.Errorf("invalid color %q", s)
	}

	h := strings.TrimPrefix(s, "#")
	switch len(h) {
	case 3, 4:
		expanded := make([]byte, 0, len(h)*2)
		for i := range h {
			expanded = append(expanded, h[i], h[i])
		}
		h = string(expanded)
	case 6, 8:
		// Already in the right shape.
	default:
		return Color{}, fmt.Errorf("invalid color %q", s)
	}

	values := make([]uint8, 0, 4)
	for i := 0; i < len(h); i += 2 {
		v, err := strconv.ParseUint(h[i:i+2], 16, 8)
		if err != nil {
			return Color{}, fmt.Errorf("invalid color %q: %w", s, err)
		}
		values = append(values, uint8(v))
	}
	c := Color{R: values[0], G: values[1], B: values[2], A: 255}
	if len(values) == 4 {
		c.A = values[3]
	}
	return c, nil
}

func colorHex(c Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, c.A)
}

func lerpColor(a, b Color, t float64) Color {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	blend := func(x, y uint8) uint8 {
		return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5)
	}
	return Color{
		R: blend(a.R, b.R),
		G: blend(a.G, b.G),
		B: blend(a.B, b.B),
		A: blend(a.A, b.A),
	}
}

func sampleStops(stops []gradientStop, t float64) Color {
	if t <= stops[0].pos {
		return stops[0].color
	}
	last := stops[len(stops)-1]
	if t >= last.pos {
		return last.color
	}
	for i := 1; i < len(stops); i++ {
		if t <= stops[i].pos {
			prev := stops[i-1]
			span := stops[i].pos - prev.pos
			if span <= 0 {
				return stops[i].color
			}
			return lerpColor(prev.color, stops[i].color, (t-prev.pos)/span)
		}
	}
	return last.color
}
