package templates

import (
	"html"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// plain removes markdown related formatting from a provided string and returns plain text
// based on PlainMarkdown in hashicorp/terraform-plugin-docs
func plain(markdown string) string {
	source := []byte(markdown)
	parser := goldmark.New(goldmark.WithExtensions(extension.Linkify)).Parser()
	document := parser.Parse(text.NewReader(source))

	var out strings.Builder
	writeText := func(value []byte) {
		out.WriteString(html.UnescapeString(string(util.UnescapePunctuations(value))))
	}

	_ = ast.Walk(document, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if node.Type() == ast.TypeBlock {
			if _, cell := node.(*extast.TableCell); cell {
				out.WriteByte(' ')
			} else {
				out.WriteByte('\n')
			}
		}

		if !entering {
			if link, ok := node.(*ast.Link); ok {
				destination := string(link.Destination)
				if destination != "" && !strings.HasPrefix(destination, "#") && (!strings.HasPrefix(destination, "/") || strings.HasPrefix(destination, "//")) {
					out.WriteByte(' ')
					writeText(link.Destination)
				}
			}

			return ast.WalkContinue, nil
		}

		switch node := node.(type) {
		case *ast.Image, *ast.HTMLBlock:
			return ast.WalkSkipChildren, nil
		case *ast.CodeBlock, *ast.FencedCodeBlock:
			for i := range node.Lines().Len() {
				line := node.Lines().At(i)
				out.Write(line.Value(source))
			}

			return ast.WalkSkipChildren, nil
		case *ast.CodeSpan:
			for child := node.FirstChild(); child != nil; child = child.NextSibling() {
				t, ok := child.(*ast.Text)
				if !ok {
					continue
				}

				value := strings.ReplaceAll(string(t.Segment.Value(source)), "\r\n", "\n")
				value = strings.ReplaceAll(value, "\n", " ")
				out.WriteString(strings.ReplaceAll(value, "\r", " "))
			}

			return ast.WalkSkipChildren, nil
		case *ast.AutoLink:
			writeText(node.URL(source))

			return ast.WalkSkipChildren, nil
		case *ast.Text:
			writeText(node.Segment.Value(source))
			if node.SoftLineBreak() || node.HardLineBreak() {
				out.WriteByte('\n')
			}
		case *ast.String:
			writeText(node.Value)
		}

		return ast.WalkContinue, nil
	})

	clean := strings.ReplaceAll(out.String(), "\r\n", "\n")
	clean = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' {
			return '\n'
		}

		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return ' '
		}

		return r
	}, clean)

	var nonempty []string
	for line := range strings.SplitSeq(clean, "\n") {
		if line = strings.Join(strings.Fields(line), " "); line != "" {
			nonempty = append(nonempty, line)
		}
	}

	return strings.Join(nonempty, "\n")
}
