package content

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"regexp"
	"strings"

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

	// Only process mermaid blocks
	if language != "mermaid" {
		return ast.WalkContinue, nil
	}

	// Extract the mermaid code
	var buf bytes.Buffer
	lines := n.Lines()
	for i := 0; i < lines.Len(); i++ {
		line := lines.At(i)
		buf.Write(line.Value(source))
	}
	mermaidCode := buf.String()

	// Try to render as SVG
	svg, err := renderFlowchartToSVG(mermaidCode)
	if err != nil {
		// Fallback: render as code block with error message
		w.WriteString(`<div class="mermaid-error"><pre><code class="language-mermaid">`)
		w.WriteString(mermaidCode)
		w.WriteString(`</code></pre><p class="error-message">`)
		w.WriteString(err.Error())
		w.WriteString(`</p></div>`)
		return ast.WalkSkipChildren, nil
	}

	// Render the SVG
	w.WriteString(`<div class="mermaid-diagram">`)
	w.WriteString(svg)
	w.WriteString(`</div>`)

	return ast.WalkSkipChildren, nil
}

// renderFlowchartToSVG converts mermaid flowchart syntax to D2 and renders as SVG
func renderFlowchartToSVG(mermaidCode string) (string, error) {
	// Convert Mermaid syntax to D2
	d2Code, err := convertMermaidToD2(mermaidCode)
	if err != nil {
		return "", err
	}

	// Setup D2 rendering
	ruler, err := textmeasure.NewRuler()
	if err != nil {
		return "", fmt.Errorf("failed to create ruler: %w", err)
	}

	layoutResolver := func(engine string) (d2graph.LayoutGraph, error) {
		return d2dagrelayout.DefaultLayout, nil
	}

	renderOpts := &d2svg.RenderOpts{
		Pad:     go2.Pointer(int64(5)),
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
