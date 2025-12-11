package domain

type Config struct {
	Theme  ThemeConfig `yaml:"theme"`
	Layout LayoutConfig `yaml:"layout"`
}

type ThemeConfig struct {
	BackgroundColor string `yaml:"background_color"` // e.g. "#FFFFFF"
	PrimaryColor    string `yaml:"primary_color"`    // e.g. "#000000" (Text)
	SecondaryColor  string `yaml:"secondary_color"`  // e.g. "#0000FF" (Headers/Highlights)
	FontFamily      string `yaml:"font_family"`      // e.g. "Arial"
	FontSize        float64 `yaml:"font_size"`       // Base font size in pt
}

type LayoutConfig struct {
	MarginLeft   float64 `yaml:"margin_left"`
	MarginTop    float64 `yaml:"margin_top"`
	MarginRight  float64 `yaml:"margin_right"`
	MarginBottom float64 `yaml:"margin_bottom"`
}

type Slide struct {
	RawContent string
	// Pre-parsed elements could go here if we do a 2-pass parsing
	// but purely splitting string is easier for step 1
}

type Presentation struct {
	Slides []Slide
}
