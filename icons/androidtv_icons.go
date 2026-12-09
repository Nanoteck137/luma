package icons

func (g *Generator) generateAndroidTV() error {
	cfg := g.cfg
	cfg.Values.BGShape = "square"
	renderer := NewRenderer(cfg, g.src)

	banner, err := renderer.Render(320, 180)
	if err != nil {
		return err
	}
	return g.writePNG("androidtv/res/drawable-xhdpi/tv_banner.png", forceAlpha{banner})
}
