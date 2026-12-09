package icons

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSourceRaster(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "logo.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	srcImage := image.NewRGBA(image.Rect(0, 0, 20, 10))
	for y := 0; y < 10; y++ {
		for x := 0; x < 20; x++ {
			srcImage.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
		}
	}
	if err := png.Encode(f, srcImage); err != nil {
		t.Fatal(err)
	}
	f.Close()

	src, err := LoadSource(path)
	if err != nil {
		t.Fatal(err)
	}
	rendered, err := src.Render(64, 64)
	if err != nil {
		t.Fatal(err)
	}
	if p := rendered.RGBAAt(32, 32); p.R != 255 || p.A != 255 {
		t.Fatalf("center = %v", p)
	}
	if p := rendered.RGBAAt(32, 0); p.A != 0 {
		t.Fatalf("top alpha = %d, want 0", p.A)
	}
}

func TestLoadSourceSVG(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "logo.svg")
	data := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><rect width="10" height="10" fill="#00ff00"/></svg>`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}

	src, err := LoadSource(path)
	if err != nil {
		t.Fatal(err)
	}
	rendered, err := src.Render(32, 32)
	if err != nil {
		t.Fatal(err)
	}
	if p := rendered.RGBAAt(16, 16); p.G != 255 || p.A != 255 {
		t.Fatalf("center = %v", p)
	}
}

func TestLoadSourceNegativeViewBox(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "material.svg")
	data := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 -960 960 960"><rect x="0" y="-960" width="960" height="960" fill="#ff0000"/></svg>`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}

	src, err := LoadSource(path)
	if err != nil {
		t.Fatal(err)
	}
	rendered, err := src.Render(64, 64)
	if err != nil {
		t.Fatal(err)
	}
	c := rendered.RGBAAt(32, 32)
	if c.A != 255 || c.R != 255 {
		t.Fatalf("negative viewBox rendered empty or wrong color: %v", c)
	}
}

func TestLoadClipartUnknown(t *testing.T) {
	if _, err := LoadClipart("does_not_exist"); err == nil {
		t.Fatal("expected an error")
	}
}
