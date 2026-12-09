package icons

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
)

type androidDensity struct {
	name     string
	legacy   int
	adaptive int
}

var androidDensities = []androidDensity{
	{"mdpi", 48, 108},
	{"hdpi", 72, 162},
	{"xhdpi", 96, 216},
	{"xxhdpi", 144, 324},
	{"xxxhdpi", 192, 432},
}

func (g *Generator) generateAndroid() error {
	for _, density := range androidDensities {
		legacy, err := g.legacyAndroidIcon(density.legacy)
		if err != nil {
			return err
		}
		if err := g.writePNG(fmt.Sprintf("android/res/mipmap-%s/ic_launcher.png", density.name), forceAlpha{legacy}); err != nil {
			return err
		}

		fg, err := g.adaptiveForeground(density.adaptive, false)
		if err != nil {
			return err
		}
		if err := g.writePNG(fmt.Sprintf("android/res/mipmap-%s/ic_launcher_foreground.png", density.name), fg); err != nil {
			return err
		}

		bg, err := g.adaptiveBackground(density.adaptive)
		if err != nil {
			return err
		}
		if err := g.writePNG(fmt.Sprintf("android/res/mipmap-%s/ic_launcher_background.png", density.name), forceAlpha{bg}); err != nil {
			return err
		}

		mono, err := g.adaptiveForeground(density.adaptive, true)
		if err != nil {
			return err
		}
		if err := g.writePNG(fmt.Sprintf("android/res/mipmap-%s/ic_launcher_monochrome.png", density.name), mono); err != nil {
			return err
		}
	}

	adaptiveXML := `<?xml version="1.0" encoding="utf-8"?>
<adaptive-icon xmlns:android="http://schemas.android.com/apk/res/android">
  <background android:drawable="@mipmap/ic_launcher_background"/>
  <foreground android:drawable="@mipmap/ic_launcher_foreground"/>
  <monochrome android:drawable="@mipmap/ic_launcher_monochrome"/>
</adaptive-icon>`
	if err := g.writeText("android/res/mipmap-anydpi-v26/ic_launcher.xml", adaptiveXML); err != nil {
		return err
	}

	playStore, err := g.fullBleed(512)
	if err != nil {
		return err
	}
	// Google Play asks for a 32-bit PNG; force the alpha channel even though
	// every pixel is opaque.
	if err := g.writePNG("android/play_store_512.png", forceAlpha{playStore}); err != nil {
		return err
	}

	return nil
}

// legacyAndroidIcon matches IconKitchen's legacy launcher icon: a full-bleed
// square background with the foreground scaled to the adaptive icon safe zone.
func (g *Generator) legacyAndroidIcon(size int) (*image.RGBA, error) {
	cfg := g.cfg
	cfg.Values.BGShape = "square"
	pad := 16.0
	cfg.Values.FGPadding = Padding{Top: pad, Right: pad, Bottom: pad, Left: pad}
	renderer := NewRenderer(cfg, g.src)
	img, err := renderer.RenderSquare(size)
	if err != nil {
		return nil, err
	}
	return flatten(img, renderer.OpaqueBackground()), nil
}

func (g *Generator) adaptiveForeground(size int, monochrome bool) (*image.RGBA, error) {
	canvas := image.NewRGBA(image.Rect(0, 0, size, size))
	if g.src == nil {
		return canvas, nil
	}

	// The foreground layer is 108dp while the safe zone is 72dp. IconKitchen
	// applies the configured padding inside that safe zone.
	safe := float64(size) * 2.0 / 3.0
	pad := g.cfg.Values.FGPadding
	contentW := int(math.Round(safe * (1 - (pad.Left+pad.Right)/100)))
	contentH := int(math.Round(safe * (1 - (pad.Top+pad.Bottom)/100)))
	if contentW < 1 {
		contentW = 1
	}
	if contentH < 1 {
		contentH = 1
	}

	fg, err := g.src.Render(contentW, contentH)
	if err != nil {
		return nil, err
	}

	if monochrome {
		fg = tintImage(fg, Color{R: 0, G: 0, B: 0, A: 255})
	} else if strings.EqualFold(g.cfg.Values.FGType, "clipart") && g.cfg.Values.FGColor != "" {
		c, err := ParseColor(g.cfg.Values.FGColor)
		if err != nil {
			return nil, err
		}
		if c.A > 0 {
			fg = tintImage(fg, c)
		}
	}

	x := (size - contentW) / 2
	y := (size - contentH) / 2
	fgRect := image.Rect(x, y, x+contentW, y+contentH)

	layer := image.NewRGBA(canvas.Bounds())
	if !monochrome && strings.Contains(strings.ToLower(g.cfg.Values.FGEffects), "shadow") {
		blurred := blurAlpha(alphaMask(fg), maxInt(1, int(math.Round(float64(size)*0.018))))
		offset := int(math.Round(float64(size) * 0.014))
		shadowRect := fgRect.Add(image.Pt(0, offset))
		shadow := image.NewUniform(color.NRGBA{R: 0, G: 0, B: 0, A: 115})
		draw.DrawMask(layer, shadowRect, shadow, image.Point{}, blurred, image.Point{}, draw.Over)
	}
	draw.Draw(layer, fgRect, fg, fg.Bounds().Min, draw.Over)
	draw.Draw(canvas, canvas.Bounds(), layer, image.Point{}, draw.Over)
	return canvas, nil
}

func (g *Generator) adaptiveBackground(size int) (*image.RGBA, error) {
	cfg := g.cfg
	cfg.Values.BGShape = "square"
	cfg.Values.FGType = "none"
	renderer := NewRenderer(cfg, nil)
	img, err := renderer.RenderSquare(size)
	if err != nil {
		return nil, err
	}

	// Adaptive backgrounds cannot be transparent in practice.
	if strings.EqualFold(g.cfg.Values.BGType, "transparent") ||
		strings.EqualFold(g.cfg.Values.BGType, "none") ||
		(g.cfg.Values.BGType == "" && g.cfg.Values.BGColor == "") {
		out := image.NewRGBA(img.Bounds())
		draw.Draw(out, out.Bounds(), image.NewUniform(g.renderer.OpaqueBackground()), image.Point{}, draw.Src)
		return out, nil
	}
	return img, nil
}
