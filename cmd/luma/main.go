package main

import (
	"fmt"
	"os"

	"github.com/nanoteck137/luma"
	"github.com/spf13/cobra"
)

var jsonFlag bool

var rootCmd = &cobra.Command{
	Use:   luma.AppName,
	Short: "Generate application icons for mobile, desktop, and web",
	Long: `luma generates platform-ready app icon bundles from SVG, PNG, JPEG, or GIF
artwork. It writes iOS, Android, web, macOS, Windows, and Linux assets, and can
import styles from icon.kitchen share links.`,
	Version: luma.Version,
	CompletionOptions: cobra.CompletionOptions{
		DisableDefaultCmd: true,
	},
}

func init() {
	rootCmd.SetVersionTemplate(luma.VersionTemplate(luma.AppName))
	rootCmd.PersistentFlags().BoolVar(&jsonFlag, "json", false, "Output in JSON format")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
