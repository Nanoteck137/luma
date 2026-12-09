package icons

import (
	"fmt"
	"image"
)

type webManifestIcon struct {
	Src     string `json:"src"`
	Sizes   string `json:"sizes"`
	Type    string `json:"type"`
	Purpose string `json:"purpose,omitempty"`
}

type webManifest struct {
	Name            string            `json:"name"`
	ShortName       string            `json:"short_name"`
	Icons           []webManifestIcon `json:"icons"`
	ThemeColor      string            `json:"theme_color"`
	BackgroundColor string            `json:"background_color"`
	Display         string            `json:"display"`
	StartURL        string            `json:"start_url"`
}

func (g *Generator) generateWeb() error {
	// IconKitchen's favicon.ico contains 16px and 32px images.
	icoImages := make([]image.Image, 0, 2)
	for _, size := range []int{16, 32} {
		img, err := g.image(size)
		if err != nil {
			return err
		}
		icoImages = append(icoImages, img)
	}
	data, err := EncodeICO(icoImages)
	if err != nil {
		return err
	}
	if err := g.write("web/favicon.ico", data); err != nil {
		return err
	}

	apple, err := g.fullBleed(180)
	if err != nil {
		return err
	}
	if err := g.writePNG("web/apple-touch-icon.png", forceAlpha{apple}); err != nil {
		return err
	}

	for _, size := range []int{192, 512} {
		img, err := g.image(size)
		if err != nil {
			return err
		}
		if err := g.writePNG(fmt.Sprintf("web/icon-%d.png", size), img); err != nil {
			return err
		}

		maskable, err := g.fullBleed(size)
		if err != nil {
			return err
		}
		if err := g.writePNG(fmt.Sprintf("web/icon-%d-maskable.png", size), forceAlpha{maskable}); err != nil {
			return err
		}
	}

	theme := colorHex(g.renderer.OpaqueBackground())
	manifest := webManifest{
		Name:            g.name,
		ShortName:       g.name,
		ThemeColor:      theme,
		BackgroundColor: theme,
		Display:         "standalone",
		StartURL:        "/",
		Icons: []webManifestIcon{
			{Src: "favicon.ico", Sizes: "16x16 32x32", Type: "image/x-icon"},
			{Src: "icon-192.png", Sizes: "192x192", Type: "image/png"},
			{Src: "icon-512.png", Sizes: "512x512", Type: "image/png"},
			{Src: "icon-192-maskable.png", Sizes: "192x192", Type: "image/png", Purpose: "maskable"},
			{Src: "icon-512-maskable.png", Sizes: "512x512", Type: "image/png", Purpose: "maskable"},
		},
	}
	if err := g.writeJSON("web/site.webmanifest", manifest); err != nil {
		return err
	}

	readme := `Add this to your HTML <head>:

    <link rel="icon" href="/favicon.ico" sizes="any">
    <link rel="apple-touch-icon" href="/apple-touch-icon.png">

Add this to your app's manifest.json:

    ...
    {
      "icons": [
        { "src": "/favicon.ico", "type": "image/x-icon", "sizes": "16x16 32x32" },
        { "src": "/icon-192.png", "type": "image/png", "sizes": "192x192" },
        { "src": "/icon-512.png", "type": "image/png", "sizes": "512x512" },
        { "src": "/icon-192-maskable.png", "type": "image/png", "sizes": "192x192", "purpose": "maskable" },
        { "src": "/icon-512-maskable.png", "type": "image/png", "sizes": "512x512", "purpose": "maskable" }
      ]
    }
    ...

A ready-to-use site.webmanifest is included in this directory.
`
	return g.writeText("web/README.txt", readme)
}
