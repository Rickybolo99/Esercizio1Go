# Markdown to PDF Slide Generator (mdslides)

`mdslides` is a command-line tool written in Go that converts Markdown documents into professional PDF slide decks. It supports custom theming, code syntax highlighting, and image embedding.

## Features

- **Markdown Support**: Standard Markdown parsing including headings, lists, paragraphs.
- **Auto-Paging**: Slides are separated by horizontal rules (`---`).
- **Theming**: Fully configurable fonts, colors, and margins via a YAML config file.
- **Code Highlighting**: Renders code blocks with a "Courier" font and light gray background.
- **Image Support**: 
  - Supports local and remote (HTTP/HTTPS) images.
  - Automatic resizing to fit slide layout (max 40% width).
  - Right-aligned images for better slide layouts.
- **Robust Layout**: Persistent background styling across all pages.

## Installation

Ensure you have [Go](https://go.dev/dl/) installed.

1. Clone the repository or navigate to the project folder.
2. Build the binary:
   ```powershell
   go build -o mdslides.exe ./cmd/mdslides
   ```

## Usage

Run the tool by providing the input Markdown file and the configuration file:

```powershell
.\mdslides.exe [input_file.md] --config [config_file.yaml]
```

### Example

```powershell
.\mdslides.exe slides.md --config config.yaml
```

This will generate a `slides.pdf` file in the current directory.

## Configuration

Control the appearance of your slides using a YAML configuration file.

**Example `config.yaml`:**

```yaml
theme:
  background_color: "#FFFACD"  # LemonChiffon background
  primary_color: "#212121"     # Dark text
  secondary_color: "#00ADD8"   # Blue for titles
  font_family: "Arial"
  font_size: 16                # Base font size (scaled for titles)

layout:
  margin_left: 20
  margin_top: 20
  margin_right: 20
  margin_bottom: 20
```

## Slide Format

Create your slides in Markdown. Use `---` to separate slides.

**Example `slides.md`:**

```markdown
# Title Slide
Subtitle text here.

---
# Second Slide
- Bullet point 1
- Bullet point 2

---
# Code Slide

    func main() {
        fmt.Println("Hello, World!")
    }

---
# Image Slide
![Alt Text](https://example.com/image.png)
```
