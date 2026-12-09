package icons

import (
	"fmt"
	"image"
)

var windowsSizes = []int{16, 24, 32, 48, 64, 128, 256}

func (g *Generator) generateWindows() error {
	images := make([]image.Image, 0, len(windowsSizes))
	for _, size := range windowsSizes {
		img, err := g.image(size)
		if err != nil {
			return err
		}
		images = append(images, img)
		if err := g.writePNG(fmt.Sprintf("windows/icon-%dx%d.png", size, size), img); err != nil {
			return err
		}
	}

	data, err := EncodeICO(images)
	if err != nil {
		return err
	}
	if err := g.write("windows/icon.ico", data); err != nil {
		return err
	}

	readme := `# Windows icons

icon.ico contains 16, 24, 32, 48, 64, 128, and 256 pixel images. Use it for
your executable, installer, and window icon. The individual PNGs are included
for store listings and other tooling.
`
	return g.writeText("windows/README.md", readme)
}
