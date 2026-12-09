package icons

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateFullBundle(t *testing.T) {
	src, err := LoadClipart("play_arrow")
	if err != nil {
		t.Fatal(err)
	}

	cfg := DefaultConfig()
	cfg.Modules = append([]string(nil), AllModules...)
	cfg.Values.BGType = "gradient"
	cfg.Values.BGGradient, _ = ParseGradientStops("#22d3ee,#3b82f6,#8b5cf6")
	cfg.Values.BGShape = "rounded"
	cfg.Values.FGEffects = "shadow"

	out := t.TempDir()
	result, err := Generate(Options{
		Config:    cfg,
		Source:    src,
		OutputDir: out,
		Name:      "Test App",
		Zip:       true,
		Preview:   true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Files) == 0 {
		t.Fatal("no files generated")
	}

	expected := []string{
		"ios/Contents.json",
		"ios/AppIcon~ios-marketing.png",
		"ios/AppIcon-60@2x~car.png",
		"android/res/mipmap-xxxhdpi/ic_launcher.png",
		"android/res/mipmap-anydpi-v26/ic_launcher.xml",
		"android/res/mipmap-xxxhdpi/ic_launcher_monochrome.png",
		"android/play_store_512.png",
		"androidtv/res/drawable-xhdpi/tv_banner.png",
		"web/favicon.ico",
		"web/icon-192.png",
		"web/icon-512.png",
		"web/icon-192-maskable.png",
		"web/icon-512-maskable.png",
		"web/README.txt",
		"web/site.webmanifest",
		"macos/AppIcon.icns",
		"macos/AppIcon.iconset/icon_512x512@2x.png",
		"windows/icon.ico",
		"linux/hicolor/512x512/apps/test-app.png",
		"linux/test-app.desktop",
		"preview.html",
	}
	for _, rel := range expected {
		if _, err := os.Stat(filepath.Join(out, rel)); err != nil {
			t.Errorf("missing %s: %v", rel, err)
		}
	}
	if result.ZipPath == "" {
		t.Fatal("zip was not written")
	}
	if _, err := os.Stat(result.ZipPath); err != nil {
		t.Fatalf("zip missing: %v", err)
	}

	checkPNGSize(t, filepath.Join(out, "androidtv/res/drawable-xhdpi/tv_banner.png"), 320, 180)
	checkPNGSize(t, filepath.Join(out, "macos/AppIcon.iconset/icon_512x512@2x.png"), 1024, 1024)
	checkPNGSize(t, filepath.Join(out, "web/icon-512-maskable.png"), 512, 512)

	// Store icons must be full-bleed squares with the gradient reaching the
	// corners, not a circle flattened onto a single fallback color.
	checkFullBleedGradient(t, filepath.Join(out, "android/play_store_512.png"))
	checkFullBleedGradient(t, filepath.Join(out, "android/res/mipmap-xxxhdpi/ic_launcher.png"))
	checkFullBleedGradient(t, filepath.Join(out, "ios/AppIcon~ios-marketing.png"))
	checkFullBleedGradient(t, filepath.Join(out, "web/icon-512-maskable.png"))

	// Google Play expects a 32-bit PNG, so the Play Store icon keeps its
	// alpha channel even though every pixel is opaque.
	playStore, err := os.ReadFile(filepath.Join(out, "android/play_store_512.png"))
	if err != nil {
		t.Fatal(err)
	}
	if colorType := pngColorType(playStore); colorType != 6 {
		t.Fatalf("Play Store icon color type = %d, want 6 (RGBA)", colorType)
	}

	// The App Store requires the 1024px marketing icon to have no alpha.
	marketing, err := os.ReadFile(filepath.Join(out, "ios/AppIcon~ios-marketing.png"))
	if err != nil {
		t.Fatal(err)
	}
	if colorType := pngColorType(marketing); colorType == 6 {
		t.Fatal("iOS marketing icon is RGBA; expected RGB without alpha")
	}

	icns, err := os.ReadFile(filepath.Join(out, "macos/AppIcon.icns"))
	if err != nil {
		t.Fatal(err)
	}
	if string(icns[:4]) != "icns" {
		t.Fatalf("ICNS magic = %q", icns[:4])
	}
	if total := binary.BigEndian.Uint32(icns[4:8]); int(total) != len(icns) {
		t.Fatalf("ICNS length = %d, file length = %d", total, len(icns))
	}

	ico, err := os.ReadFile(filepath.Join(out, "windows/icon.ico"))
	if err != nil {
		t.Fatal(err)
	}
	if binary.LittleEndian.Uint16(ico[2:4]) != 1 {
		t.Fatalf("ICO type = %d", binary.LittleEndian.Uint16(ico[2:4]))
	}
	if count := binary.LittleEndian.Uint16(ico[4:6]); count != uint16(len(windowsSizes)) {
		t.Fatalf("ICO count = %d, want %d", count, len(windowsSizes))
	}

	data, err := os.ReadFile(filepath.Join(out, "ios/Contents.json"))
	if err != nil {
		t.Fatal(err)
	}
	var contents iosContents
	if err := json.Unmarshal(data, &contents); err != nil {
		t.Fatal(err)
	}
	if len(contents.Images) != len(iosEntries) {
		t.Fatalf("Contents.json has %d images, want %d", len(contents.Images), len(iosEntries))
	}

	zr, err := zip.OpenReader(result.ZipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	found := false
	for _, f := range zr.File {
		if f.Name == "preview.html" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("zip does not contain preview.html")
	}
}

func TestEncodeICNSHeader(t *testing.T) {
	data, err := EncodeICNS([]ICNSImage{{Type: "icp5", Image: newTestImage(32)}})
	if err != nil {
		t.Fatal(err)
	}
	if string(data[:4]) != "icns" {
		t.Fatalf("magic = %q", data[:4])
	}
	if len(data) < 16 {
		t.Fatalf("short ICNS: %d", len(data))
	}
	if string(data[8:12]) != "icp5" {
		t.Fatalf("chunk = %q", data[8:12])
	}
}

func TestEncodeICOHeader(t *testing.T) {
	data, err := EncodeICO([]image.Image{newTestImage(16)})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data[:6], []byte{0, 0, 1, 0, 1, 0}) {
		t.Fatalf("ICO header = %v", data[:6])
	}
}

func checkPNGSize(t *testing.T, path string, wantW, wantH int) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cfg, err := png.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != wantW || cfg.Height != wantH {
		t.Fatalf("%s = %dx%d, want %dx%d", path, cfg.Width, cfg.Height, wantW, wantH)
	}
}

func checkFullBleedGradient(t *testing.T, path string) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(f)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	topLeft := color.NRGBAModel.Convert(img.At(b.Min.X, b.Min.Y)).(color.NRGBA)
	bottomLeft := color.NRGBAModel.Convert(img.At(b.Min.X, b.Max.Y-1)).(color.NRGBA)
	if topLeft.A != 255 || bottomLeft.A != 255 {
		t.Fatalf("%s has transparency at the corners", path)
	}
	if topLeft == bottomLeft {
		t.Fatalf("%s corners are a flat color (%v); expected a full-bleed gradient", path, topLeft)
	}
}

func pngColorType(data []byte) byte {
	if len(data) < 26 {
		return 0
	}
	return data[25]
}

func newTestImage(size int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 128, A: 255})
		}
	}
	return img
}
