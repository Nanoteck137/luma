package icons

import (
	"fmt"
	"image"
	"image/draw"
	"math"
)

// trimSource removes transparent margins around the foreground artwork.
func trimSource(src *Source) (*Source, error) {
	if src == nil {
		return nil, nil
	}

	if src.SVG != nil {
		vb := src.SVG.ViewBox
		if vb.W <= 0 || vb.H <= 0 {
			return src, nil
		}
		scale := math.Min(1024/vb.W, 1024/vb.H)
		rw := maxInt(1, int(math.Round(vb.W*scale)))
		rh := maxInt(1, int(math.Round(vb.H*scale)))
		rendered := renderSVG(src.SVG, rw, rh)

		rect, ok := alphaBounds(rendered)
		if !ok {
			return nil, fmt.Errorf("foreground has no visible pixels")
		}
		rect = rect.Inset(-1).Intersect(rendered.Bounds())

		bx := vb.X + float64(rect.Min.X)/float64(rw)*vb.W
		by := vb.Y + float64(rect.Min.Y)/float64(rh)*vb.H
		bw := float64(rect.Dx()) / float64(rw) * vb.W
		bh := float64(rect.Dy()) / float64(rh) * vb.H

		data, icon, err := normalizeSVGViewBox(src.SVGData, bx, by, bw, bh)
		if err != nil {
			return nil, fmt.Errorf("normalizing trimmed SVG: %w", err)
		}
		return &Source{
			Name:      src.Name,
			SVG:       icon,
			SVGData:   data,
			SVGInner:  extractSVGInner(data),
			IsClipart: src.IsClipart,
		}, nil
	}

	if src.Raster != nil {
		rect, ok := alphaBounds(src.Raster)
		if !ok {
			return nil, fmt.Errorf("foreground has no visible pixels")
		}
		rect = rect.Inset(-1).Intersect(src.Raster.Bounds())
		cropped := image.NewRGBA(image.Rect(0, 0, rect.Dx(), rect.Dy()))
		draw.Draw(cropped, cropped.Bounds(), src.Raster, rect.Min, draw.Src)
		return &Source{Name: src.Name, Raster: cropped}, nil
	}

	return src, nil
}

func alphaBounds(img image.Image) (image.Rectangle, bool) {
	b := img.Bounds()
	minX, minY := b.Max.X, b.Max.Y
	maxX, maxY := b.Min.X, b.Min.Y
	found := false

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, a := img.At(x, y).RGBA()
			if a == 0 {
				continue
			}
			found = true
			if x < minX {
				minX = x
			}
			if y < minY {
				minY = y
			}
			if x > maxX {
				maxX = x
			}
			if y > maxY {
				maxY = y
			}
		}
	}
	if !found {
		return image.Rectangle{}, false
	}
	return image.Rect(minX, minY, maxX+1, maxY+1), true
}
