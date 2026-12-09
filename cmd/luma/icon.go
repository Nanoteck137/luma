package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/nanoteck137/luma/icons"
	"github.com/spf13/cobra"
)

var (
	iconOutputFlag        string
	iconNameFlag          string
	iconBackgroundFlag    string
	iconGradientFlag      string
	iconGradientAngleFlag float64
	iconShapeFlag         string
	iconRadiusFlag        float64
	iconPaddingFlag       float64
	iconPaddingTopFlag    float64
	iconPaddingRightFlag  float64
	iconPaddingBottomFlag float64
	iconPaddingLeftFlag   float64
	iconEffectsFlag       string
	iconFGColorFlag       string
	iconShadowFlag        bool
	iconModulesFlag       []string
	iconFromFlag          string
	iconClipartFlag       string
	iconZipFlag           bool
	iconPreviewFlag       bool
	iconPrintLinkFlag     bool
	iconCleanFlag         bool
	iconTrimFlag          bool
	iconGlyphPaddingFlag  float64
	iconUISizesFlag       []int
	iconUIGlyphSizesFlag  []int
	iconKeepColorsFlag    bool
)

var iconCmd = &cobra.Command{
	Use:   "icon",
	Short: "Generate application icons for mobile, desktop, and web",
}

var iconGenerateCmd = &cobra.Command{
	Use:   "generate [source]",
	Short: "Generate an app icon bundle",
	Long: `Generate a complete app icon bundle from an SVG, PNG, JPEG, or GIF.

The command writes platform-ready assets for iOS, Android (including adaptive
and TV icons), the web, macOS (.icns), Windows (.ico), and Linux.

It can also import an icon.kitchen share link so the same background, shape,
padding, and foreground options can be reproduced from the CLI.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runIconGenerate,
}

var iconLinkCmd = &cobra.Command{
	Use:   "link <url-or-config.json>",
	Short: "Decode an icon.kitchen share link or encode a config file",
	Args:  cobra.ExactArgs(1),
	RunE:  runIconLink,
}

func init() {
	iconGenerateCmd.Flags().StringVarP(&iconOutputFlag, "output", "o", "dist/icons", "Output directory")
	iconGenerateCmd.Flags().StringVarP(&iconNameFlag, "name", "n", "", "App name (defaults to the artwork filename)")
	iconGenerateCmd.Flags().StringVar(&iconBackgroundFlag, "background", "", "Background color, or comma-separated gradient stops")
	iconGenerateCmd.Flags().StringVar(&iconGradientFlag, "gradient", "", "Gradient stops (e.g. '#22d3ee,#3b82f6,#8b5cf6')")
	iconGenerateCmd.Flags().Float64Var(&iconGradientAngleFlag, "gradient-angle", 45, "Gradient angle in degrees")
	iconGenerateCmd.Flags().StringVar(&iconShapeFlag, "shape", "square", "Background shape: square, rounded, or circle")
	iconGenerateCmd.Flags().Float64Var(&iconRadiusFlag, "radius", 22, "Rounded-corner radius as a percentage of the icon size")
	iconGenerateCmd.Flags().Float64Var(&iconPaddingFlag, "padding", 12, "Padding around the foreground as a percentage")
	iconGenerateCmd.Flags().Float64Var(&iconPaddingTopFlag, "padding-top", 12, "Top padding percentage")
	iconGenerateCmd.Flags().Float64Var(&iconPaddingRightFlag, "padding-right", 12, "Right padding percentage")
	iconGenerateCmd.Flags().Float64Var(&iconPaddingBottomFlag, "padding-bottom", 12, "Bottom padding percentage")
	iconGenerateCmd.Flags().Float64Var(&iconPaddingLeftFlag, "padding-left", 12, "Left padding percentage")
	iconGenerateCmd.Flags().StringVar(&iconEffectsFlag, "effects", "", "Foreground effects (for example 'shadow' or 'none')")
	iconGenerateCmd.Flags().StringVar(&iconFGColorFlag, "fg-color", "", "Foreground tint color")
	iconGenerateCmd.Flags().BoolVar(&iconShadowFlag, "shadow", false, "Add a drop shadow to the foreground")
	iconGenerateCmd.Flags().StringSliceVar(&iconModulesFlag, "modules", nil, "Platforms to generate (default: all)")
	iconGenerateCmd.Flags().StringVar(&iconFromFlag, "from", "", "Import an icon.kitchen share link or JSON config")
	iconGenerateCmd.Flags().StringVar(&iconClipartFlag, "clipart", "", "Built-in clipart foreground (play_arrow, star, heart, bolt, check, plus, circle, square)")
	iconGenerateCmd.Flags().BoolVar(&iconZipFlag, "zip", true, "Write a zip archive next to the generated files")
	iconGenerateCmd.Flags().BoolVar(&iconPreviewFlag, "preview", true, "Write preview.html")
	iconGenerateCmd.Flags().BoolVar(&iconCleanFlag, "clean", false, "Remove existing generated platform directories first")
	iconGenerateCmd.Flags().BoolVar(&iconPrintLinkFlag, "print-link", false, "Print an icon.kitchen share link for this config")
	iconGenerateCmd.Flags().BoolVar(&iconTrimFlag, "trim", false, "Trim transparent margins around the foreground")
	iconGenerateCmd.Flags().Float64Var(&iconGlyphPaddingFlag, "glyph-padding", 0, "Padding around UI glyphs as a percentage")
	iconGenerateCmd.Flags().IntSliceVar(&iconUISizesFlag, "sizes", nil, "UI composed PNG sizes (default: 16,24,32,48,64,96,128,192,256,512)")
	iconGenerateCmd.Flags().IntSliceVar(&iconUIGlyphSizesFlag, "glyph-sizes", nil, "UI glyph PNG sizes (default: 24,48,96,192)")
	iconGenerateCmd.Flags().BoolVar(&iconKeepColorsFlag, "keep-colors", false, "Keep source colors instead of applying --fg-color")

	iconCmd.AddCommand(iconGenerateCmd)
	iconCmd.AddCommand(iconLinkCmd)
	rootCmd.AddCommand(iconCmd)
}

func runIconGenerate(cmd *cobra.Command, args []string) error {
	cfg := icons.DefaultConfig()
	if iconFromFlag != "" {
		imported, err := icons.LoadConfig(iconFromFlag)
		if err != nil {
			return err
		}
		cfg = imported
	}
	normalizeImportedConfig(&cfg)

	if cmd.Flags().Changed("background") {
		if err := applyBackgroundFlag(&cfg, iconBackgroundFlag); err != nil {
			return err
		}
	}
	if cmd.Flags().Changed("gradient") {
		gradient, err := icons.ParseGradientStops(iconGradientFlag)
		if err != nil {
			return err
		}
		gradient.Angle = iconGradientAngleFlag
		cfg.Values.BGType = "gradient"
		cfg.Values.BGGradient = gradient
		cfg.Values.BGColor = ""
	} else if cmd.Flags().Changed("gradient-angle") && cfg.Values.BGGradient != nil {
		cfg.Values.BGGradient.Angle = iconGradientAngleFlag
	}
	if cmd.Flags().Changed("shape") {
		shape := strings.ToLower(strings.TrimSpace(iconShapeFlag))
		switch shape {
		case "square", "rounded", "circle":
			cfg.Values.BGShape = shape
		default:
			return fmt.Errorf("invalid shape %q (use square, rounded, or circle)", iconShapeFlag)
		}
	}
	if cmd.Flags().Changed("radius") {
		cfg.Values.BGRadius = iconRadiusFlag
	}
	if cmd.Flags().Changed("padding") {
		cfg.Values.FGPadding = icons.Padding{Top: iconPaddingFlag, Right: iconPaddingFlag, Bottom: iconPaddingFlag, Left: iconPaddingFlag}
	}
	if cmd.Flags().Changed("padding-top") {
		cfg.Values.FGPadding.Top = iconPaddingTopFlag
	}
	if cmd.Flags().Changed("padding-right") {
		cfg.Values.FGPadding.Right = iconPaddingRightFlag
	}
	if cmd.Flags().Changed("padding-bottom") {
		cfg.Values.FGPadding.Bottom = iconPaddingBottomFlag
	}
	if cmd.Flags().Changed("padding-left") {
		cfg.Values.FGPadding.Left = iconPaddingLeftFlag
	}
	if cmd.Flags().Changed("effects") {
		cfg.Values.FGEffects = iconEffectsFlag
	}
	if cmd.Flags().Changed("fg-color") {
		cfg.Values.FGColor = iconFGColorFlag
	}
	if iconKeepColorsFlag {
		if cmd.Flags().Changed("fg-color") {
			return fmt.Errorf("--keep-colors cannot be used with --fg-color")
		}
		cfg.Values.FGColor = ""
	}
	if cmd.Flags().Changed("shadow") {
		if iconShadowFlag {
			cfg.Values.FGEffects = "shadow"
		} else {
			cfg.Values.FGEffects = "none"
		}
	}
	if cmd.Flags().Changed("modules") {
		cfg.Modules = iconModulesFlag
	}
	if len(cfg.Modules) == 0 {
		cfg.Modules = append([]string(nil), icons.AllModules...)
	}

	var src *icons.Source
	var err error
	name := iconNameFlag

	if iconClipartFlag != "" {
		if len(args) == 1 {
			return fmt.Errorf("provide either a source artwork or --clipart, not both")
		}
		src, err = icons.LoadClipart(iconClipartFlag)
		if err != nil {
			return err
		}
		cfg.Values.FGType = "clipart"
		cfg.Values.FGClipart = &icons.Clipart{Set: "default", Icon: iconClipartFlag}
		if name == "" {
			name = iconClipartFlag
		}
	} else if len(args) == 1 {
		src, err = icons.LoadSource(args[0])
		if err != nil {
			return err
		}
		if name == "" {
			name = src.Name
		}
	} else if strings.EqualFold(cfg.Values.FGType, "clipart") && cfg.Values.FGClipart != nil && cfg.Values.FGClipart.Icon != "" {
		src, err = icons.LoadClipart(cfg.Values.FGClipart.Icon)
		if err != nil {
			return err
		}
		if name == "" {
			name = cfg.Values.FGClipart.Icon
		}
	} else if !strings.EqualFold(cfg.Values.FGType, "none") {
		return fmt.Errorf("source artwork is required (provide a file, --clipart, or a clipart config with --from)")
	}
	if name == "" {
		name = "app"
	}

	result, err := icons.Generate(icons.Options{
		Config:       cfg,
		Source:       src,
		OutputDir:    iconOutputFlag,
		Name:         name,
		Zip:          iconZipFlag,
		Preview:      iconPreviewFlag,
		Clean:        iconCleanFlag,
		Trim:         iconTrimFlag,
		GlyphPadding: iconGlyphPaddingFlag,
		UISizes:      iconUISizesFlag,
		UIGlyphSizes: iconUIGlyphSizesFlag,
	})
	if err != nil {
		return err
	}

	link := ""
	if iconPrintLinkFlag || jsonFlag {
		link, err = icons.EncodeShareLink(cfg)
		if err != nil {
			return err
		}
		result.ShareLink = link
	}

	if jsonFlag {
		fmt.Println(toJSON(result))
		return nil
	}

	fmt.Printf("✓ Generated %d files in %s\n", len(result.Files), result.OutputDir)
	fmt.Printf("  modules: %s\n", strings.Join(result.Modules, ", "))
	if result.ZipPath != "" {
		fmt.Printf("  zip:     %s\n", result.ZipPath)
	}
	if iconPreviewFlag {
		fmt.Printf("  preview: %s\n", result.OutputDir+"/preview.html")
	}
	if result.ShareLink != "" {
		fmt.Printf("  link:    %s\n", result.ShareLink)
	}
	return nil
}

func runIconLink(cmd *cobra.Command, args []string) error {
	source := args[0]
	if info, err := os.Stat(source); err == nil && !info.IsDir() {
		cfg, err := icons.LoadConfig(source)
		if err != nil {
			return err
		}
		link, err := icons.EncodeShareLink(cfg)
		if err != nil {
			return err
		}
		fmt.Println(link)
		return nil
	}

	cfg, err := icons.DecodeShareLink(source)
	if err != nil {
		return err
	}
	fmt.Println(toJSON(cfg))
	return nil
}

func normalizeImportedConfig(cfg *icons.Config) {
	if cfg.Values.FGType == "" {
		cfg.Values.FGType = "image"
	}
	if cfg.Values.BGShape == "" {
		cfg.Values.BGShape = "square"
	}
	if cfg.Values.BGRadius == 0 {
		cfg.Values.BGRadius = 22
	}
	if cfg.Values.FGEffects == "" {
		cfg.Values.FGEffects = "none"
	}
	if cfg.Values.BGType == "" && cfg.Values.BGColor == "" &&
		cfg.Values.BGGradient == nil && cfg.Values.BGMesh == nil {
		cfg.Values.BGType = "solid"
		cfg.Values.BGColor = "#3b82f6"
	}
	if len(cfg.Modules) == 0 {
		cfg.Modules = append([]string(nil), icons.AllModules...)
	}
}

func applyBackgroundFlag(cfg *icons.Config, value string) error {
	value = strings.TrimSpace(value)
	if value == "" || strings.EqualFold(value, "transparent") || strings.EqualFold(value, "none") {
		cfg.Values.BGType = "transparent"
		cfg.Values.BGColor = ""
		cfg.Values.BGGradient = nil
		cfg.Values.BGMesh = nil
		return nil
	}
	if strings.Contains(value, ",") {
		gradient, err := icons.ParseGradientStops(value)
		if err != nil {
			return err
		}
		gradient.Angle = iconGradientAngleFlag
		cfg.Values.BGType = "gradient"
		cfg.Values.BGGradient = gradient
		cfg.Values.BGColor = ""
		return nil
	}
	cfg.Values.BGType = "solid"
	cfg.Values.BGColor = value
	cfg.Values.BGGradient = nil
	cfg.Values.BGMesh = nil
	return nil
}
