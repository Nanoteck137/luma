package icons

import "fmt"

type macEntry struct {
	name   string
	pixels int
	icns   string
}

var macIcons = []macEntry{
	{"icon_16x16.png", 16, "icp4"},
	{"icon_16x16@2x.png", 32, "ic11"},
	{"icon_32x32.png", 32, "icp5"},
	{"icon_32x32@2x.png", 64, "ic12"},
	{"icon_128x128.png", 128, "ic07"},
	{"icon_128x128@2x.png", 256, "ic13"},
	{"icon_256x256.png", 256, "ic08"},
	{"icon_256x256@2x.png", 512, "ic14"},
	{"icon_512x512.png", 512, "ic09"},
	{"icon_512x512@2x.png", 1024, "ic10"},
}

func (g *Generator) generateMacOS() error {
	var icns []ICNSImage
	for _, entry := range macIcons {
		img, err := g.image(entry.pixels)
		if err != nil {
			return err
		}
		if err := g.writePNG("macos/AppIcon.iconset/"+entry.name, img); err != nil {
			return err
		}
		icns = append(icns, ICNSImage{Type: entry.icns, Image: img})
	}

	data, err := EncodeICNS(icns)
	if err != nil {
		return err
	}
	if err := g.write("macos/AppIcon.icns", data); err != nil {
		return err
	}

	readme := fmt.Sprintf(`# macOS icons

AppIcon.icns is ready to use directly. AppIcon.iconset/ is also included so
you can regenerate it on macOS with:

    iconutil -c icns AppIcon.iconset

Place AppIcon.icns in your app bundle's Contents/Resources/ directory.
`)
	return g.writeText("macos/README.md", readme)
}
