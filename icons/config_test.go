package icons

import (
	"bytes"
	"encoding/json"
	"reflect"
	"slices"
	"testing"
)

const sampleKitchenLink = "https://icon.kitchen/i/H4sIAAAAAAAAA0VSTW-DMAz9K5V3RVUHhbbctn6dJk1ab1U1BeJApJSgEPohxH-fE2DlENlPfvazHx3cmGqxgbQDUZyeNUIKuZI1MxYCyCaoMIxLrAbsOCVEaqyuPXsxX2xWVPkWhjxCpMLFPEk2DomydSgSj2yWS4esszgnpA-AVYWiAcuY4qz4KdmgQJqc4IA0bbXSxnGE_zy2FwJzS2OhKRnXdw9-M85lVTgtpAnS9zAAI4uSZLow09bq6xArFB6lmbbEK3JIBVMNUhXjBb5GhhjFS7_zFzala11rWbnJ5w4ekC7mYRzAcwryiRhHye6wp_3GqtVU5YL_quQj2u3X0F9IBx0fHyQKTn6Zgx7OK9hVKmLCp7S5bis7OxrJZzvdZv4-mVYv8dIyJfMx9T23o5POKHTdOQrWKmejzHVFQK3Y85cZQ0f0DjgVrSEPup7yq-atcn_HmYziRkvumLqh944ZvSNqb3Dp_wC6o-rrTAIAAA"

func TestDecodeShareLink(t *testing.T) {
	cfg, err := DecodeShareLink(sampleKitchenLink)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Values.FGType != "clipart" {
		t.Fatalf("fgType = %q", cfg.Values.FGType)
	}
	if cfg.Values.BGType != "gradient" {
		t.Fatalf("bgType = %q", cfg.Values.BGType)
	}
	if cfg.Values.BGShape != "circle" {
		t.Fatalf("bgShape = %q", cfg.Values.BGShape)
	}
	if cfg.Values.FGPadding.Top != 12 || cfg.Values.FGPadding.Left != 12 {
		t.Fatalf("padding = %+v", cfg.Values.FGPadding)
	}
	if cfg.Values.FGClipart == nil || cfg.Values.FGClipart.Icon != "play_arrow" {
		t.Fatalf("clipart = %+v", cfg.Values.FGClipart)
	}
	wantModules := []string{"android", "ios", "web", "androidtv"}
	if !reflect.DeepEqual(cfg.Modules, wantModules) {
		t.Fatalf("modules = %v, want %v", cfg.Modules, wantModules)
	}
}

func TestShareLinkRoundTrip(t *testing.T) {
	cfg, err := DecodeShareLink(sampleKitchenLink)
	if err != nil {
		t.Fatal(err)
	}
	link, err := EncodeShareLink(cfg)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeShareLink(link)
	if err != nil {
		t.Fatal(err)
	}
	left, _ := json.Marshal(cfg)
	right, _ := json.Marshal(decoded)
	if !bytes.Equal(left, right) {
		t.Fatalf("round trip mismatch:\n%s\n%s", left, right)
	}
}

func TestParseGradientStops(t *testing.T) {
	gradient, err := ParseGradientStops("#22d3ee,#3b82f6@0.5,#8b5cf6@100%")
	if err != nil {
		t.Fatal(err)
	}
	if gradient.Angle != 45 {
		t.Fatalf("angle = %v", gradient.Angle)
	}
	if len(gradient.Stops) != 3 {
		t.Fatalf("stops = %v", gradient.Stops)
	}
	if gradient.Stops["0.5"] != "#3b82f6" {
		t.Fatalf("stops = %v", gradient.Stops)
	}
	if gradient.Stops["1"] != "#8b5cf6" {
		t.Fatalf("stops = %v", gradient.Stops)
	}
}

func TestNormalizeModules(t *testing.T) {
	modules, err := NormalizeModules([]string{"android,ios", "mac", "win", "tv"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"android", "ios", "macos", "windows", "androidtv"}
	if !reflect.DeepEqual(modules, want) {
		t.Fatalf("modules = %v, want %v", modules, want)
	}

	uiModules, err := NormalizeModules([]string{"web-icons"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(uiModules, []string{"ui"}) {
		t.Fatalf("ui modules = %v, want [ui]", uiModules)
	}

	all, err := NormalizeModules([]string{"all"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(all, AllModules) {
		t.Fatalf("all modules = %v, want %v", all, AllModules)
	}
	if !slices.Contains(all, "ui") {
		t.Fatalf("all modules should include ui: %v", all)
	}

	allUI, err := NormalizeModules([]string{"all,ui"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(allUI, AllModules) {
		t.Fatalf("all,ui modules = %v, want %v", allUI, AllModules)
	}

	if _, err := NormalizeModules([]string{"nope"}); err == nil {
		t.Fatal("expected unknown module error")
	}
}
