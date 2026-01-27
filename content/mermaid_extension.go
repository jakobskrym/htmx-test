package content

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"encore.dev"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
	"oss.terrastruct.com/d2/d2graph"
	"oss.terrastruct.com/d2/d2layouts/d2dagrelayout"
	"oss.terrastruct.com/d2/d2lib"
	"oss.terrastruct.com/d2/d2renderers/d2svg"
	"oss.terrastruct.com/d2/d2themes/d2themescatalog"
	"oss.terrastruct.com/d2/lib/textmeasure"
	"oss.terrastruct.com/util-go/go2"
)

// diagramCache stores rendered SVGs in memory for fast repeated access
var (
	diagramCache      = make(map[string]string)
	diagramCacheMutex sync.RWMutex
)

// MermaidRenderer renders mermaid code blocks as SVG
type MermaidRenderer struct{}

// Node represents a flowchart node
type Node struct {
	ID    string
	Label string
	Shape string // rectangle, rounded, diamond, circle
	X, Y  int
}

// Edge represents a connection between nodes
type Edge struct {
	From      string
	To        string
	Label     string
	ArrowType string // normal, yes, no
}

// RegisterFuncs registers the renderer for mermaid code blocks
func (r *MermaidRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindFencedCodeBlock, r.renderFencedCodeBlock)
}

func (r *MermaidRenderer) renderFencedCodeBlock(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}

	n := node.(*ast.FencedCodeBlock)
	language := string(n.Language(source))

	// Process both mermaid and d2 blocks
	if language != "mermaid" && language != "d2" {
		return ast.WalkContinue, nil
	}

	// Extract the code
	var buf bytes.Buffer
	lines := n.Lines()
	for i := 0; i < lines.Len(); i++ {
		line := lines.At(i)
		buf.Write(line.Value(source))
	}
	code := buf.String()

	// Create cache key from content and language
	cacheKey := generateCacheKey(language, code)

	// Check cache first
	diagramCacheMutex.RLock()
	svg, cached := diagramCache[cacheKey]
	diagramCacheMutex.RUnlock()

	if !cached {
		var err error
		// Render based on language
		if language == "mermaid" {
			svg, err = renderFlowchartToSVG(code)
		} else {
			// Direct D2 rendering
			svg, err = renderD2ToSVG(code)
		}

		if err != nil {
			// Fallback: render as code block with error message
			w.WriteString(fmt.Sprintf(`<div class="mermaid-error"><pre><code class="language-%s">`, language))
			w.WriteString(code)
			w.WriteString(`</code></pre><p class="error-message">`)
			w.WriteString(err.Error())
			w.WriteString(`</p></div>`)
			return ast.WalkSkipChildren, nil
		}

		// Store in cache
		diagramCacheMutex.Lock()
		diagramCache[cacheKey] = svg
		diagramCacheMutex.Unlock()
	}

	// Render the SVG
	w.WriteString(`<div class="mermaid-diagram">`)
	w.WriteString(svg)
	w.WriteString(`</div>`)

	return ast.WalkSkipChildren, nil
}

// generateCacheKey creates a unique cache key for a diagram
func generateCacheKey(language, code string) string {
	hash := sha256.Sum256([]byte(language + ":" + code))
	return hex.EncodeToString(hash[:])
}

// ClearDiagramCache clears the in-memory diagram cache (useful for testing)
func ClearDiagramCache() {
	diagramCacheMutex.Lock()
	defer diagramCacheMutex.Unlock()
	diagramCache = make(map[string]string)
}

// preprocessD2Icons converts our icon syntax to D2's native icon property
func preprocessD2Icons(code string) string {
	// Get base URL for assets
	baseURL := "http://localhost:4000" // Default for local development
	if meta := encore.Meta(); meta.Environment.Type != encore.EnvDevelopment {
		baseURL = meta.APIBaseURL.String()
	}

	// Helper to get icon URL
	getIconURL := func(iconName string) string {
		if strings.HasPrefix(iconName, "country-") {
			// Flag icon - handle both country-se and country-se-1x1
			format := "4x3"
			countryCode := strings.TrimPrefix(iconName, "country-")
			if strings.HasSuffix(countryCode, "-1x1") {
				format = "1x1"
				countryCode = strings.TrimSuffix(countryCode, "-1x1")
			}
			return fmt.Sprintf("%s/assets/flags/%s/%s.svg", baseURL, format, countryCode)
		} else if strings.HasPrefix(iconName, "logo-") {
			// Company logo - use logo.dev API
			domain := strings.TrimPrefix(iconName, "logo-")
			return fmt.Sprintf("https://img.logo.dev/%s?token=pk_Yl5FRo2LS06gT3N0Z2HS_Q&format=png&size=48&retina=true", domain)
		} else {
			// Custom icon
			return fmt.Sprintf("%s/assets/icons/%s.svg", baseURL, iconName)
		}
	}

	// Pattern to match D2 node/edge definitions with icons in labels
	// Matches: "id: :icon: Label" or "id: Label :icon:" or "id: :icon: Label {"
	lines := strings.Split(code, "\n")
	for i, line := range lines {
		// Skip if line doesn't contain an icon
		if !strings.Contains(line, ":") {
			continue
		}

		// Pattern to match node definition with label
		// Matches: id: label or id: label {
		nodePattern := regexp.MustCompile(`^(\s*)(\w+):\s*(.+?)(\s*\{)?$`)
		match := nodePattern.FindStringSubmatch(line)

		if match == nil {
			continue
		}

		indent := match[1]
		id := match[2]
		labelPart := match[3]
		hasBrace := match[4] != ""

		// Find icon in label
		iconPattern := regexp.MustCompile(`:([a-z0-9_.-]+):`)
		iconMatch := iconPattern.FindStringSubmatch(labelPart)

		if iconMatch == nil {
			continue
		}

		iconName := iconMatch[1]
		// Remove icon from label
		cleanLabel := iconPattern.ReplaceAllString(labelPart, "")
		cleanLabel = strings.TrimSpace(cleanLabel)

		iconURL := getIconURL(iconName)

		// Rebuild the line with icon property
		if hasBrace {
			// Node with properties block
			lines[i] = fmt.Sprintf("%s%s: %s {", indent, id, cleanLabel)
			lines = append(lines[:i+1], append([]string{fmt.Sprintf("%s  icon: %s", indent, iconURL)}, lines[i+1:]...)...)
		} else {
			// Simple node, add icon property on next line
			lines[i] = fmt.Sprintf("%s%s: %s {", indent, id, cleanLabel)
			lines = append(lines[:i+1], append([]string{
				fmt.Sprintf("%s  icon: %s", indent, iconURL),
				fmt.Sprintf("%s}", indent),
			}, lines[i+1:]...)...)
		}
	}

	return strings.Join(lines, "\n")
}

// renderFlowchartToSVG converts mermaid flowchart syntax to D2 and renders as SVG
func renderFlowchartToSVG(mermaidCode string) (string, error) {
	// Convert Mermaid syntax to D2
	d2Code, err := convertMermaidToD2(mermaidCode)
	if err != nil {
		return "", err
	}

	return renderD2ToSVG(d2Code)
}

// renderD2ToSVG renders D2 code directly to SVG
func renderD2ToSVG(d2Code string) (string, error) {
	// Preprocess to convert icon syntax to D2's native icon property
	d2Code = preprocessD2Icons(d2Code)

	// Setup D2 rendering
	ruler, err := textmeasure.NewRuler()
	if err != nil {
		return "", fmt.Errorf("failed to create ruler: %w", err)
	}

	layoutResolver := func(engine string) (d2graph.LayoutGraph, error) {
		return d2dagrelayout.DefaultLayout, nil
	}

	// Use neutral theme with more padding for cleaner look
	renderOpts := &d2svg.RenderOpts{
		Pad:     go2.Pointer(int64(20)),
		ThemeID: &d2themescatalog.NeutralDefault.ID,
	}

	compileOpts := &d2lib.CompileOptions{
		LayoutResolver: layoutResolver,
		Ruler:          ruler,
	}

	// Create a context with a discarding logger to suppress D2's debug logs
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	ctx := context.Background()
	ctx = context.WithValue(ctx, "logger", logger)

	diagram, _, err := d2lib.Compile(ctx, d2Code, compileOpts, renderOpts)
	if err != nil {
		return "", fmt.Errorf("D2 compile error: %w", err)
	}

	svg, err := d2svg.Render(diagram, renderOpts)
	if err != nil {
		return "", fmt.Errorf("D2 render error: %w", err)
	}

	// Return the SVG directly (D2 handles icons natively)
	return string(svg), nil
}

// convertMermaidToD2 converts Mermaid flowchart syntax to D2 syntax
func convertMermaidToD2(mermaidCode string) (string, error) {
	lines := strings.Split(strings.TrimSpace(mermaidCode), "\n")
	if len(lines) == 0 {
		return "", fmt.Errorf("empty diagram")
	}

	var d2Lines []string
	nodes := make(map[string]string) // id -> label

	// Skip the first line if it's graph declaration
	startIdx := 0
	firstLine := strings.TrimSpace(lines[0])
	if strings.HasPrefix(firstLine, "graph ") || strings.HasPrefix(firstLine, "flowchart ") {
		// D2 doesn't need explicit direction, it auto-layouts
		startIdx = 1
	}

	// Parse mermaid syntax
	for i := startIdx; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}

		// Parse edges with labels: A -->|label| B
		if strings.Contains(line, "-->") {
			parts := strings.Split(line, "-->")
			if len(parts) >= 2 {
				fromID, fromLabel, fromShape := parseMermaidNode(parts[0])
				toID, toLabel, toShape := parseMermaidNode(parts[1])

				// Store node definitions
				if fromLabel != "" && nodes[fromID] == "" {
					nodes[fromID] = formatD2Node(fromLabel, fromShape)
				}
				if toLabel != "" && nodes[toID] == "" {
					nodes[toID] = formatD2Node(toLabel, toShape)
				}

				// Extract edge label if present
				edgeLabel := ""
				if strings.Contains(line, "|") && strings.Count(line, "|") >= 2 {
					re := regexp.MustCompile(`\|([^|]+)\|`)
					matches := re.FindStringSubmatch(line)
					if len(matches) > 1 {
						edgeLabel = matches[1]
					}
				}

				// Create D2 edge
				if edgeLabel != "" {
					d2Lines = append(d2Lines, fmt.Sprintf("%s -> %s: %s", fromID, toID, edgeLabel))
				} else {
					d2Lines = append(d2Lines, fmt.Sprintf("%s -> %s", fromID, toID))
				}
			}
		}
	}

	// Add node definitions at the beginning
	var result []string
	for id, nodeDef := range nodes {
		result = append(result, fmt.Sprintf("%s: %s", id, nodeDef))
	}
	result = append(result, d2Lines...)

	return strings.Join(result, "\n"), nil
}

func parseMermaidNode(nodeDef string) (id, label, shape string) {
	nodeDef = strings.TrimSpace(nodeDef)

	// Diamond shape: {Label}
	if strings.Contains(nodeDef, "{") && strings.Contains(nodeDef, "}") {
		re := regexp.MustCompile(`([A-Za-z0-9_]+)\s*\{([^}]+)\}`)
		matches := re.FindStringSubmatch(nodeDef)
		if len(matches) >= 3 {
			return matches[1], matches[2], "diamond"
		}
	}

	// Rounded rectangle: (Label)
	if strings.Contains(nodeDef, "(") && strings.Contains(nodeDef, ")") {
		re := regexp.MustCompile(`([A-Za-z0-9_]+)\s*\(([^)]+)\)`)
		matches := re.FindStringSubmatch(nodeDef)
		if len(matches) >= 3 {
			return matches[1], matches[2], "rounded"
		}
	}

	// Rectangle with ID: A[Label]
	if strings.Contains(nodeDef, "[") && strings.Contains(nodeDef, "]") {
		re := regexp.MustCompile(`([A-Za-z0-9_]+)\s*\[([^\]]+)\]`)
		matches := re.FindStringSubmatch(nodeDef)
		if len(matches) >= 3 {
			return matches[1], matches[2], "rectangle"
		}
	}

	// Just ID (might be part of an edge)
	id = strings.TrimSpace(nodeDef)
	// Remove edge label syntax if present
	id = regexp.MustCompile(`\|[^|]*\|`).ReplaceAllString(id, "")
	id = strings.TrimSpace(id)
	return id, "", "rectangle"
}

func formatD2Node(label, shape string) string {
	switch shape {
	case "diamond":
		return fmt.Sprintf("{\n  label: %s\n  shape: diamond\n}", label)
	case "rounded":
		return label // D2 uses rounded rectangles by default
	default:
		return label
	}
}

// MermaidExtension is a goldmark extension for mermaid diagrams
type MermaidExtension struct{}

// Extend extends the goldmark parser with mermaid support
func (e *MermaidExtension) Extend(m goldmark.Markdown) {
	m.Renderer().AddOptions(
		renderer.WithNodeRenderers(
			util.Prioritized(&MermaidRenderer{}, 100),
		),
	)
}

// NewMermaidExtension creates a new MermaidExtension
func NewMermaidExtension() goldmark.Extender {
	return &MermaidExtension{}
}

// injectIconsIntoSVG processes SVG and replaces text elements containing icon syntax with foreignObject
func injectIconsIntoSVG(svgContent string) string {
	// Find all text elements that contain icon syntax
	textRegex := regexp.MustCompile(`(<text[^>]*>)(.*?)(<\/text>)`)

	return textRegex.ReplaceAllStringFunc(svgContent, func(match string) string {
		// Extract text content
		contentRegex := regexp.MustCompile(`<text[^>]*>(.*?)</text>`)
		contentMatches := contentRegex.FindStringSubmatch(match)
		if len(contentMatches) < 2 {
			return match
		}

		textContent := contentMatches[1]

		// Check if text contains icon syntax
		iconRegex := regexp.MustCompile(`:([a-zA-Z0-9_.-]+):`)
		if !iconRegex.MatchString(textContent) {
			return match
		}

		// Extract text attributes (x, y, etc.)
		attrRegex := regexp.MustCompile(`<text([^>]*)>`)
		attrMatches := attrRegex.FindStringSubmatch(match)
		if len(attrMatches) < 2 {
			return match
		}

		attrs := attrMatches[1]

		// Extract x and y coordinates
		xRegex := regexp.MustCompile(`x="([^"]*)"`)
		yRegex := regexp.MustCompile(`y="([^"]*)"`)
		textAnchorRegex := regexp.MustCompile(`text-anchor="([^"]*)"`)

		xMatch := xRegex.FindStringSubmatch(attrs)
		yMatch := yRegex.FindStringSubmatch(attrs)

		if len(xMatch) < 2 || len(yMatch) < 2 {
			return match
		}

		x := xMatch[1]
		y := yMatch[1]

		// Get text-anchor (default is start)
		textAnchor := "start"
		if textAnchorMatch := textAnchorRegex.FindStringSubmatch(attrs); len(textAnchorMatch) >= 2 {
			textAnchor = textAnchorMatch[1]
		}

		// Process the text to include icons
		processedHTML := processTextWithIcons(textContent)

		// If no icons were successfully processed, return original text element
		if processedHTML == "" {
			return match
		}

		// Adjust alignment based on text-anchor
		alignItems := "center"
		transformX := "0"
		switch textAnchor {
		case "middle":
			transformX = "-50%"
		case "end":
			transformX = "-100%"
		}

		// Replace text element with foreignObject containing HTML with icons
		// Use a large width with white-space: nowrap to prevent wrapping
		return fmt.Sprintf(`<foreignObject x="%s" y="%s" width="1000" height="50" style="overflow: visible; pointer-events: none;">
			<div xmlns="http://www.w3.org/1999/xhtml" style="font-size: 16px; font-family: 'Source Sans Pro', sans-serif; display: inline-flex; align-items: %s; gap: 3px; white-space: nowrap; transform: translate(%s, -50%%);">
				%s
			</div>
		</foreignObject>`, x, y, alignItems, transformX, processedHTML)
	})
}

// processTextWithIcons converts text with icon syntax to HTML with embedded icons
func processTextWithIcons(text string) string {
	iconRegex := regexp.MustCompile(`:([a-zA-Z0-9_.-]+):`)

	// Keep track of whether we successfully replaced any icons
	hasIcons := false
	result := iconRegex.ReplaceAllStringFunc(text, func(match string) string {
		iconName := strings.Trim(match, ":")
		iconHTML := getIconHTML(iconName)
		if iconHTML != "" {
			hasIcons = true
			return iconHTML
		}
		return match
	})

	// If no icons were found or replaced, return empty to skip this text element
	if !hasIcons {
		return ""
	}

	return result
}

// getIconHTML retrieves icon as HTML suitable for embedding in foreignObject
func getIconHTML(iconName string) string {
	// Check if this is a country flag
	if regexp.MustCompile(`^country-([a-z]{2})(-1x1)?$`).MatchString(iconName) {
		countryRegex := regexp.MustCompile(`^country-([a-z]{2})(-1x1)?$`)
		matches := countryRegex.FindStringSubmatch(iconName)
		if matches != nil {
			countryCode := matches[1]
			format := "4x3"
			if matches[2] == "-1x1" {
				format = "1x1"
			}
			iconPath := filepath.Join("content", "assets", "flags", format, countryCode+".svg")
			if data, err := os.ReadFile(iconPath); err == nil {
				// Return inline SVG with proper sizing for flags
				svgContent := string(data)
				// Make flags smaller and ensure they're inline
				svgContent = regexp.MustCompile(`<svg[^>]*>`).ReplaceAllString(svgContent, `<svg width="18" height="13" style="display: inline-block; margin-right: 2px; flex-shrink: 0;"`)
				return svgContent
			}
		}
	}

	// Check if this is a company logo
	if regexp.MustCompile(`^logo-[a-zA-Z0-9.-]+\.[a-z]{2,}$`).MatchString(iconName) {
		logoRegex := regexp.MustCompile(`^logo-([a-zA-Z0-9.-]+\.[a-z]{2,})$`)
		if matches := logoRegex.FindStringSubmatch(iconName); matches != nil {
			domain := matches[1]
			logoURL := "https://img.logo.dev/" + domain + "?token=pk_Yl5FRo2LS06gT3N0Z2HS_Q&format=png&size=48&retina=true"
			return fmt.Sprintf(`<img src="%s" width="18" height="18" style="display: inline-block; margin-right: 2px; flex-shrink: 0;" alt="%s" />`, logoURL, domain)
		}
	}

	// Try regular icons
	extensions := []string{".svg", ".png", ".jpg", ".jpeg", ".gif"}
	for _, ext := range extensions {
		testPath := filepath.Join("content", "assets", "icons", iconName+ext)
		if data, err := os.ReadFile(testPath); err == nil {
			if ext == ".svg" {
				svgContent := string(data)
				svgContent = regexp.MustCompile(`<svg[^>]*>`).ReplaceAllString(svgContent, `<svg width="18" height="18" style="display: inline-block; margin-right: 2px; flex-shrink: 0;"`)
				return svgContent
			}
			// For other formats, create data URL
			dataURL := fmt.Sprintf("data:image/%s;base64,%s", ext[1:], base64.StdEncoding.EncodeToString(data))
			return fmt.Sprintf(`<img src="%s" width="18" height="18" style="display: inline-block; margin-right: 2px; flex-shrink: 0;" alt="%s" />`, dataURL, iconName)
		}
	}

	return ""
}
