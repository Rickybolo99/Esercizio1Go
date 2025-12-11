package config

import (
	"os"

	"mdslides/internal/domain"

	"gopkg.in/yaml.v3"
)

func LoadConfig(path string) (*domain.Config, error) {
	// Default config
	cfg := &domain.Config{
		Theme: domain.ThemeConfig{
			BackgroundColor: "#FFFFFF",
			PrimaryColor:    "#000000",
			SecondaryColor:  "#2E86C1",
			FontFamily:      "Arial",
			FontSize:        16,
		},
		Layout: domain.LayoutConfig{
			MarginLeft:   20,
			MarginTop:    20,
			MarginRight:  20,
			MarginBottom: 20,
		},
	}

	if path == "" {
		return cfg, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
