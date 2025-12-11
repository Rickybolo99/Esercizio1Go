package main

import (
	"fmt"
	"os"

	"mdslides/internal/config"
	"mdslides/internal/parser"
	"mdslides/internal/renderer"

	"github.com/spf13/cobra"
)

func main() {
	var configPath string
	var outputPath string

	var rootCmd = &cobra.Command{
		Use:   "mdslides [input-file]",
		Short: "Generate PDF slides from Markdown",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			inputPath := args[0]

			// Load Config
			cfg, err := config.LoadConfig(configPath)
			if err != nil {
				fmt.Printf("Error loading config: %v\n", err)
				os.Exit(1)
			}

			// Parse Markdown
			presentation, err := parser.ParseMarkdown(inputPath)
			if err != nil {
				fmt.Printf("Error parsing markdown: %v\n", err)
				os.Exit(1)
			}

			// Render PDF
			r := renderer.NewRenderer(cfg)
			if err := r.Render(presentation, outputPath); err != nil {
				fmt.Printf("Error rendering PDF: %v\n", err)
				os.Exit(1)
			}

			fmt.Printf("Successfully generated %s\n", outputPath)
		},
	}

	rootCmd.Flags().StringVarP(&configPath, "config", "c", "", "Path to configuration file")
	rootCmd.Flags().StringVarP(&outputPath, "output", "o", "slides.pdf", "Output PDF path")

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
