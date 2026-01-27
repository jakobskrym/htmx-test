package content

import (
	"path/filepath"
	"regexp"
	"strconv"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// IconNode represents an icon in the AST
type IconNode struct {
	ast.BaseInline
	Name     string
	Rotation int     // Rotation angle in degrees
	Scale    float64 // Scale factor (1.0 = normal size)
}

// Dump implements Node.Dump
func (n *IconNode) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

// KindIcon is the NodeKind for IconNode
var KindIcon = ast.NewNodeKind("Icon")

// Kind implements Node.Kind
func (n *IconNode) Kind() ast.NodeKind {
	return KindIcon
}

// IconParser parses icon syntax :icon-name:, :country-se:, and :logo-domain.com:
type IconParser struct{}

var iconRegex = regexp.MustCompile(`^:([a-zA-Z0-9_.-]+):`)

// Trigger returns the trigger characters for this parser
func (s *IconParser) Trigger() []byte {
	return []byte{':'}
}

// Parse parses the icon syntax
func (s *IconParser) Parse(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	line, _ := block.PeekLine()

	match := iconRegex.FindSubmatch(line)
	if match == nil {
		return nil
	}

	iconName := string(match[1])
	block.Advance(len(match[0]))

	// Check for rotation suffix: icon-name-rotate-45 or icon-name-rotate--45
	rotation := 0
	rotateRegex := regexp.MustCompile(`^(.*)-rotate-(-?\d+)$`)
	if rotateMatch := rotateRegex.FindStringSubmatch(iconName); rotateMatch != nil {
		iconName = rotateMatch[1]
		if angle, err := strconv.Atoi(rotateMatch[2]); err == nil {
			rotation = angle
		}
	}

	// Check for scale suffix: icon-name-scale-1.5 or icon-name-scale-0.5
	scale := 1.0 // Default scale
	scaleRegex := regexp.MustCompile(`^(.*)-scale-([0-9]*\.?[0-9]+)$`)
	if scaleMatch := scaleRegex.FindStringSubmatch(iconName); scaleMatch != nil {
		iconName = scaleMatch[1]
		if s, err := strconv.ParseFloat(scaleMatch[2], 64); err == nil {
			scale = s
		}
	}

	return &IconNode{
		Name:     iconName,
		Rotation: rotation,
		Scale:    scale,
	}
}

// IconRenderer renders IconNode to HTML
type IconRenderer struct{}

// RegisterFuncs registers the renderer for IconNode
func (r *IconRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindIcon, r.renderIcon)
}

func (r *IconRenderer) renderIcon(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}

	n := node.(*IconNode)

	// Check if this is a company logo (format: logo-domain.com)
	if regexp.MustCompile(`^logo-[a-zA-Z0-9.-]+\.[a-z]{2,}$`).MatchString(n.Name) {
		logoRegex := regexp.MustCompile(`^logo-([a-zA-Z0-9.-]+\.[a-z]{2,})$`)
		matches := logoRegex.FindStringSubmatch(n.Name)
		if matches != nil {
			domain := matches[1]
			logoURL := "https://img.logo.dev/" + domain + "?token=pk_Yl5FRo2LS06gT3N0Z2HS_Q&format=png&size=48&retina=true"

			w.WriteString(`<img class="inline-icon company-logo" src="`)
			w.WriteString(logoURL)
			w.WriteString(`" alt="`)
			w.WriteString(domain)
			w.WriteString(` logo" loading="lazy"`)

			// Add transform style if rotation or scale specified
			if n.Rotation != 0 || n.Scale != 1.0 {
				w.WriteString(` style="transform:`)
				if n.Rotation != 0 {
					w.WriteString(` rotate(`)
					w.WriteString(strconv.Itoa(n.Rotation))
					w.WriteString(`deg)`)
				}
				if n.Scale != 1.0 {
					w.WriteString(` scale(`)
					w.WriteString(strconv.FormatFloat(n.Scale, 'f', -1, 64))
					w.WriteString(`)`)
				}
				w.WriteString(`;"`)
			}

			w.WriteString(`>`)
			return ast.WalkContinue, nil
		}
	}

	// Check if this is a country flag
	var iconPath string
	var found bool

	if regexp.MustCompile(`^country-([a-z]{2})(-1x1)?$`).MatchString(n.Name) {
		// Parse country code and format
		countryRegex := regexp.MustCompile(`^country-([a-z]{2})(-1x1)?$`)
		matches := countryRegex.FindStringSubmatch(n.Name)
		if matches != nil {
			countryCode := matches[1]
			format := "4x3"
			if matches[2] == "-1x1" {
				format = "1x1"
			}
			testPath := filepath.Join("assets", "flags", format, countryCode+".svg")
			if _, err := assetsFS.ReadFile(testPath); err == nil {
				iconPath = testPath
				found = true
			}
		}
	} else {
		// Try different file extensions for regular icons
		extensions := []string{".svg", ".png", ".jpg", ".jpeg", ".gif"}

		for _, ext := range extensions {
			testPath := filepath.Join("assets", "icons", n.Name+ext)
			if _, err := assetsFS.ReadFile(testPath); err == nil {
				iconPath = testPath
				found = true
				break
			}
		}
	}

	if !found {
		// If icon not found, just display the name
		w.WriteString(`:` + n.Name + `:`)
		return ast.WalkContinue, nil
	}

	// Read the icon file from embedded filesystem
	iconData, err := assetsFS.ReadFile(iconPath)
	if err != nil {
		w.WriteString(`:` + n.Name + `:`)
		return ast.WalkContinue, nil
	}

	ext := filepath.Ext(iconPath)

	if ext == ".svg" {
		// For SVG, embed directly as inline SVG
		w.WriteString(`<span class="inline-icon inline-icon-svg"`)

		// Add transform style if rotation or scale specified
		if n.Rotation != 0 || n.Scale != 1.0 {
			w.WriteString(` style="display: inline-block; transform:`)
			if n.Rotation != 0 {
				w.WriteString(` rotate(`)
				w.WriteString(strconv.Itoa(n.Rotation))
				w.WriteString(`deg)`)
			}
			if n.Scale != 1.0 {
				w.WriteString(` scale(`)
				w.WriteString(strconv.FormatFloat(n.Scale, 'f', -1, 64))
				w.WriteString(`)`)
			}
			w.WriteString(`;"`)
		}

		w.WriteString(`>`)
		w.Write(iconData)
		w.WriteString(`</span>`)
	} else {
		// For images, use base64 data URI
		w.WriteString(`<img class="inline-icon" src="data:image/`)
		w.WriteString(ext[1:]) // remove the dot
		w.WriteString(`;base64,`)
		w.WriteString(encodeBase64(iconData))
		w.WriteString(`" alt="`)
		w.WriteString(n.Name)
		w.WriteString(`"`)

		// Add transform style if rotation or scale specified
		if n.Rotation != 0 || n.Scale != 1.0 {
			w.WriteString(` style="transform:`)
			if n.Rotation != 0 {
				w.WriteString(` rotate(`)
				w.WriteString(strconv.Itoa(n.Rotation))
				w.WriteString(`deg)`)
			}
			if n.Scale != 1.0 {
				w.WriteString(` scale(`)
				w.WriteString(strconv.FormatFloat(n.Scale, 'f', -1, 64))
				w.WriteString(`)`)
			}
			w.WriteString(`;"`)
		}

		w.WriteString(`>`)
	}

	return ast.WalkContinue, nil
}

// Simple base64 encoding
func encodeBase64(data []byte) string {
	const base64Table = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

	result := make([]byte, ((len(data)+2)/3)*4)
	j := 0

	for i := 0; i < len(data); i += 3 {
		b := (uint32(data[i]) << 16) | (uint32(data[i+1]) << 8) | uint32(data[i+2])

		if i+1 >= len(data) {
			b = uint32(data[i]) << 16
			result[j] = base64Table[(b>>18)&0x3F]
			result[j+1] = base64Table[(b>>12)&0x3F]
			result[j+2] = '='
			result[j+3] = '='
			j += 4
			break
		}
		if i+2 >= len(data) {
			b = (uint32(data[i]) << 16) | (uint32(data[i+1]) << 8)
			result[j] = base64Table[(b>>18)&0x3F]
			result[j+1] = base64Table[(b>>12)&0x3F]
			result[j+2] = base64Table[(b>>6)&0x3F]
			result[j+3] = '='
			j += 4
			break
		}

		result[j] = base64Table[(b>>18)&0x3F]
		result[j+1] = base64Table[(b>>12)&0x3F]
		result[j+2] = base64Table[(b>>6)&0x3F]
		result[j+3] = base64Table[b&0x3F]
		j += 4
	}

	return string(result)
}

// IconExtension is a goldmark extension for inline icons
type IconExtension struct{}

// Extend extends the goldmark parser with icon support
func (e *IconExtension) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(
		parser.WithInlineParsers(
			util.Prioritized(&IconParser{}, 999),
		),
	)
	m.Renderer().AddOptions(
		renderer.WithNodeRenderers(
			util.Prioritized(&IconRenderer{}, 999),
		),
	)
}

// NewIconExtension creates a new IconExtension
func NewIconExtension() goldmark.Extender {
	return &IconExtension{}
}
