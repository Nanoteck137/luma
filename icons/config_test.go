package icons

import (
	"reflect"
	"slices"
	"testing"
)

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
