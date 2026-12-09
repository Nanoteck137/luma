package icons

type iosIcon struct {
	Filename string `json:"filename"`
	Idiom    string `json:"idiom"`
	Scale    string `json:"scale"`
	Size     string `json:"size"`
}

type iosContents struct {
	Images []iosIcon `json:"images"`
	Info   struct {
		Author  string `json:"author"`
		Version int    `json:"version"`
	} `json:"info"`
}

type iosEntry struct {
	filename string
	size     string
	idiom    string
	scale    string
	pixels   int
}

// iosEntries mirrors the filenames and order used by IconKitchen's appiconset.
var iosEntries = []iosEntry{
	{"AppIcon@2x.png", "60x60", "iphone", "2x", 120},
	{"AppIcon@3x.png", "60x60", "iphone", "3x", 180},
	{"AppIcon~ipad.png", "76x76", "ipad", "1x", 76},
	{"AppIcon@2x~ipad.png", "76x76", "ipad", "2x", 152},
	{"AppIcon-83.5@2x~ipad.png", "83.5x83.5", "ipad", "2x", 167},
	{"AppIcon-40@2x.png", "40x40", "iphone", "2x", 80},
	{"AppIcon-40@3x.png", "40x40", "iphone", "3x", 120},
	{"AppIcon-40~ipad.png", "40x40", "ipad", "1x", 40},
	{"AppIcon-40@2x~ipad.png", "40x40", "ipad", "2x", 80},
	{"AppIcon-20@2x.png", "20x20", "iphone", "2x", 40},
	{"AppIcon-20@3x.png", "20x20", "iphone", "3x", 60},
	{"AppIcon-20~ipad.png", "20x20", "ipad", "1x", 20},
	{"AppIcon-20@2x~ipad.png", "20x20", "ipad", "2x", 40},
	{"AppIcon-29.png", "29x29", "iphone", "1x", 29},
	{"AppIcon-29@2x.png", "29x29", "iphone", "2x", 58},
	{"AppIcon-29@3x.png", "29x29", "iphone", "3x", 87},
	{"AppIcon-29~ipad.png", "29x29", "ipad", "1x", 29},
	{"AppIcon-29@2x~ipad.png", "29x29", "ipad", "2x", 58},
	{"AppIcon-60@2x~car.png", "60x60", "car", "2x", 120},
	{"AppIcon-60@3x~car.png", "60x60", "car", "3x", 180},
	{"AppIcon~ios-marketing.png", "1024x1024", "ios-marketing", "1x", 1024},
}

func (g *Generator) generateIOS() error {
	contents := iosContents{}
	contents.Info.Author = "luma"
	contents.Info.Version = 1

	for _, entry := range iosEntries {
		img, err := g.fullBleed(entry.pixels)
		if err != nil {
			return err
		}
		if err := g.writePNG("ios/"+entry.filename, img); err != nil {
			return err
		}
		contents.Images = append(contents.Images, iosIcon{
			Size:     entry.size,
			Idiom:    entry.idiom,
			Filename: entry.filename,
			Scale:    entry.scale,
		})
	}

	return g.writeJSON("ios/Contents.json", contents)
}
