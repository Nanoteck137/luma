package icons

import "fmt"

var linuxSizes = []int{16, 24, 32, 48, 64, 128, 256, 512}

func (g *Generator) generateLinux() error {
	for _, size := range linuxSizes {
		img, err := g.image(size)
		if err != nil {
			return err
		}
		rel := fmt.Sprintf("linux/hicolor/%dx%d/apps/%s.png", size, size, g.slug)
		if err := g.writePNG(rel, img); err != nil {
			return err
		}
	}

	desktop := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=%s
Comment=%s
Exec=%s
Icon=%s
Terminal=false
Categories=Utility;
`, g.name, g.name, g.slug, g.slug)
	if err := g.writeText(fmt.Sprintf("linux/%s.desktop", g.slug), desktop); err != nil {
		return err
	}

	readme := fmt.Sprintf(`# Linux icons

Install the hicolor tree into one of your icon theme directories, for example:

    cp -r hicolor/* ~/.local/share/icons/hicolor/

Then install %s.desktop into ~/.local/share/applications/.
`, g.slug)
	return g.writeText("linux/README.md", readme)
}
