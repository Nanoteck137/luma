package icons

import (
	"image/color"
	"testing"
)

func TestRenderCircleGradient(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Values.BGType = "gradient"
	cfg.Values.BGGradient, _ = ParseGradientStops("#22d3ee,#3b82f6,#8b5cf6")
	cfg.Values.BGShape = "circle"
	cfg.Values.FGType = "clipart"
	cfg.Values.FGClipart = &Clipart{Icon: "play_arrow"}
	cfg.Values.FGEffects = "shadow"

	src, err := LoadClipart("play_arrow")
	if err != nil {
		t.Fatal(err)
	}
	renderer := NewRenderer(cfg, src)
	img, err := renderer.RenderSquare(256)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 256 || img.Bounds().Dy() != 256 {
		t.Fatalf("bounds = %v", img.Bounds())
	}

	if a := img.RGBAAt(0, 0).A; a != 0 {
		t.Fatalf("circle corner alpha = %d, want 0", a)
	}
	center := img.RGBAAt(128, 128)
	if center.A == 0 {
		t.Fatal("center is transparent")
	}
	if center.R < 200 && center.G < 200 && center.B < 200 {
		t.Fatalf("center should contain the white play arrow, got %v", center)
	}
}

func TestRenderSquareIsOpaque(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Values.BGType = "solid"
	cfg.Values.BGColor = "#000000"
	cfg.Values.BGShape = "square"
	cfg.Values.FGType = "none"

	renderer := NewRenderer(cfg, nil)
	img, err := renderer.RenderSquare(64)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range [][2]int{{0, 0}, {63, 0}, {0, 63}, {63, 63}} {
		c := img.RGBAAt(p[0], p[1])
		if c.A != 255 {
			t.Fatalf("corner %v alpha = %d, want 255", p, c.A)
		}
	}
}

func TestRenderTransparentBackground(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Values.BGType = "transparent"
	cfg.Values.BGShape = "square"
	cfg.Values.FGType = "none"

	renderer := NewRenderer(cfg, nil)
	img, err := renderer.RenderSquare(32)
	if err != nil {
		t.Fatal(err)
	}
	if c := img.RGBAAt(0, 0); c.A != 0 {
		t.Fatalf("alpha = %d, want 0", c.A)
	}
}

func TestOpaqueBackground(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Values.BGType = "gradient"
	cfg.Values.BGGradient, _ = ParseGradientStops("#112233,#445566")
	renderer := NewRenderer(cfg, nil)
	want := color.NRGBA{R: 0x11, G: 0x22, B: 0x33, A: 255}
	if got := renderer.OpaqueBackground(); got != want {
		t.Fatalf("opaque background = %v, want %v", got, want)
	}
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"My App":      "my-app",
		"  Foo_Bar  ": "foo-bar",
		"!!!":         "app",
		"App 2.0":     "app-2-0",
	}
	for input, want := range cases {
		if got := Slugify(input); got != want {
			t.Fatalf("Slugify(%q) = %q, want %q", input, got, want)
		}
	}
}
