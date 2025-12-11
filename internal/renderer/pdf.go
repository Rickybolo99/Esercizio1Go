package renderer

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"mdslides/internal/domain"

	"github.com/jung-kurt/gofpdf"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

type PDFRenderer struct {
	Config *domain.Config
	Pdf    *gofpdf.Fpdf
}

func NewRenderer(cfg *domain.Config) *PDFRenderer {
	pdf := gofpdf.New("L", "mm", "A4", "")
	pdf.SetMargins(cfg.Layout.MarginLeft, cfg.Layout.MarginTop, cfg.Layout.MarginRight)
	pdf.SetAutoPageBreak(true, cfg.Layout.MarginBottom)

	// Add support for Unicode? gofpdf standard fonts are limited.
	// For now we stick to standard fonts.
	pdf.SetFont(cfg.Theme.FontFamily, "", cfg.Theme.FontSize)

	return &PDFRenderer{Config: cfg, Pdf: pdf}
}

func (r *PDFRenderer) Render(presentation *domain.Presentation, outputPath string) error {
	for _, slide := range presentation.Slides {
		r.Pdf.AddPage()

		// Set/Reset Background Color for each slide
		r.Pdf.SetFillColor(255, 255, 255) // Default white
		if r.Config.Theme.BackgroundColor != "" {
			c := hexToRGB(r.Config.Theme.BackgroundColor)
			r.Pdf.SetFillColor(c.R, c.G, c.B)
		}

		// Fill background
		w, h := r.Pdf.GetPageSize()
		r.Pdf.Rect(0, 0, w, h, "F")

		r.renderSlide(slide)
	}

	return r.Pdf.OutputFileAndClose(outputPath)
}

func (r *PDFRenderer) renderSlide(slide domain.Slide) {
	md := goldmark.New()
	source := []byte(slide.RawContent)
	doc := md.Parser().Parse(text.NewReader(source))

	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			fmt.Printf("Visiting Node: %v\n", n.Kind())
		}
		if !entering {
			if n.Kind() == ast.KindListItem {
				r.Pdf.Ln(8) // Add space after list item
			}
			return ast.WalkContinue, nil
		}

		switch n.Kind() {
		case ast.KindHeading:
			heading := n.(*ast.Heading)
			r.renderHeading(heading, source)
			return ast.WalkSkipChildren, nil

			// Paragraph handled by visiting children (Text, Image)

		case ast.KindList:
			// Handled by children
			return ast.WalkContinue, nil

		case ast.KindListItem:
			// Check page break manually
			_, h := r.Pdf.GetPageSize()
			_, _, _, mBottom := r.Pdf.GetMargins()
			if r.Pdf.GetY()+10 > h-mBottom {
				r.Pdf.AddPage()
			}
			r.Pdf.SetX(r.Config.Layout.MarginLeft + 10) // Indent
			r.Pdf.Write(10, "- ")                       // Bullet
			// Continue to render children (text)
			return ast.WalkContinue, nil

		case ast.KindText:
			textNode := n.(*ast.Text)
			r.Pdf.SetFont(r.Config.Theme.FontFamily, "", r.Config.Theme.FontSize)
			textColor := hexToRGB(r.Config.Theme.PrimaryColor)
			r.Pdf.SetTextColor(textColor.R, textColor.G, textColor.B)
			r.Pdf.Write(10, string(textNode.Segment.Value(source)))
			return ast.WalkContinue, nil

		case ast.KindCodeBlock, ast.KindFencedCodeBlock:
			r.renderCodeBlock(n, source)
			return ast.WalkSkipChildren, nil

		case ast.KindImage:
			image := n.(*ast.Image)
			r.renderImage(image, source)
			return ast.WalkSkipChildren, nil
		}

		return ast.WalkContinue, nil
	})
}

func (r *PDFRenderer) renderCodeBlock(n ast.Node, source []byte) {
	var sb strings.Builder
	lines := n.Lines()
	for i := 0; i < lines.Len(); i++ {
		line := lines.At(i)
		sb.Write(line.Value(source))
	}
	code := sb.String()

	// Simple styling for code block
	r.Pdf.SetFont("Courier", "", r.Config.Theme.FontSize-2)
	r.Pdf.SetTextColor(0, 0, 0)       // Black text
	r.Pdf.SetFillColor(240, 240, 240) // Light gray background

	// Calculate height based on lines
	// For simplicity using MultiCell
	r.Pdf.MultiCell(0, 6, code, "1", "L", true)
	r.Pdf.Ln(5)
}

func (r *PDFRenderer) renderHeading(n *ast.Heading, source []byte) {
	// Extract text content
	var sb strings.Builder
	for child := n.FirstChild(); child != nil; child = child.NextSibling() {
		if t, ok := child.(*ast.Text); ok {
			sb.Write(t.Segment.Value(source))
		}
	}
	text := sb.String()

	// Title style
	titleSize := r.Config.Theme.FontSize * 2.0 // Simple scaling
	if n.Level == 2 {
		titleSize = r.Config.Theme.FontSize * 1.5
	}

	r.Pdf.SetFont(r.Config.Theme.FontFamily, "B", titleSize)

	// Color
	// If TitleColor is not set, use PrimaryColor or SecondaryColor
	color := hexToRGB(r.Config.Theme.SecondaryColor)
	r.Pdf.SetTextColor(color.R, color.G, color.B)

	r.Pdf.Ln(5)
	r.Pdf.CellFormat(0, 15, text, "", 1, "L", false, 0, "")
	r.Pdf.Ln(5)

	// Reset font
	r.Pdf.SetFont(r.Config.Theme.FontFamily, "", r.Config.Theme.FontSize)
}

func (r *PDFRenderer) renderParagraph(n *ast.Paragraph, source []byte) {
	// Flatten text children
	var sb strings.Builder
	for child := n.FirstChild(); child != nil; child = child.NextSibling() {
		if t, ok := child.(*ast.Text); ok {
			sb.Write(t.Segment.Value(source))
		}
		// TODO: Handle Handle nested formatting like bold/italic here (simplified for now)
	}
	text := sb.String()

	r.Pdf.SetFont(r.Config.Theme.FontFamily, "", r.Config.Theme.FontSize)
	c := hexToRGB(r.Config.Theme.PrimaryColor)
	r.Pdf.SetTextColor(c.R, c.G, c.B)

	r.Pdf.MultiCell(0, 8, text, "", "L", false)
	r.Pdf.Ln(5)
}

func (r *PDFRenderer) renderImage(n *ast.Image, source []byte) {
	imagePath := string(n.Destination)

	// Handle remote URLs
	if strings.HasPrefix(imagePath, "http://") || strings.HasPrefix(imagePath, "https://") {
		localPath, err := downloadImage(imagePath)
		if err != nil {
			fmt.Printf("Failed to download image %s: %v\n", imagePath, err)
			return
		}
		// Clean up downloaded file after rendering (defer or at end)
		// gofpdf usually loads image data into memory on Image() call but we safely defer remove
		defer os.Remove(localPath)
		imagePath = localPath
	}

	// Max width (40% of available width)
	pageWidth, _ := r.Pdf.GetPageSize()
	availableWidth := pageWidth - r.Config.Layout.MarginLeft - r.Config.Layout.MarginRight
	imageWidth := availableWidth * 0.40

	// Right align: x = margin_left + available_width - image_width
	x := r.Config.Layout.MarginLeft + availableWidth - imageWidth

	r.Pdf.Image(imagePath, x, r.Pdf.GetY(), imageWidth, 0, false, "", 0, "")
	r.Pdf.Ln(100) // Placeholder spacing
}

func downloadImage(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("bad status: %s", resp.Status)
	}

	// Create temp file
	ext := filepath.Ext(url)
	if ext == "" {
		ext = ".png" // Default fallback
	}

	tmpFile, err := os.CreateTemp("", "mdslides-*"+ext)
	if err != nil {
		return "", err
	}
	defer tmpFile.Close()

	_, err = io.Copy(tmpFile, resp.Body)
	if err != nil {
		return "", err
	}

	return tmpFile.Name(), nil
}

type RGB struct {
	R, G, B int
}

func hexToRGB(hex string) RGB {
	hex = strings.TrimPrefix(hex, "#")
	var r, g, b int
	if len(hex) == 6 {
		fmt.Sscanf(hex, "%02x%02x%02x", &r, &g, &b)
	}
	return RGB{R: r, G: g, B: b}
}
