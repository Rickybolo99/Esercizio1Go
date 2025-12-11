package parser

import (
	"os"
	"regexp"
	"strings"

	"mdslides/internal/domain"
)

// SplitRegex matches a horizontal rule allowing for optional spaces/tabs
// It matches newline, followed by 3 or more hyphens, followed by optional whitespace and newline
var splitRegex = regexp.MustCompile(`(?m)^\s*-{3,}\s*$`)

func ParseMarkdown(path string) (*domain.Presentation, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	content := string(data)

	// Normalize line endings to \n just in case
	content = strings.ReplaceAll(content, "\r\n", "\n")

	// Split content by strict horizontal rule
	// We use the regex split
	parts := splitRegex.Split(content, -1)

	var slides []domain.Slide
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue // Skip empty slides created by trailing/leading separators
		}
		slides = append(slides, domain.Slide{
			RawContent: trimmed,
		})
	}

	return &domain.Presentation{
		Slides: slides,
	}, nil
}
