// Package render converts markdown to HTML.
package render

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	meta "github.com/yuin/goldmark-meta"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
)

const (
	lightStyle = "github"
	darkStyle  = "github-dark"
)

var md = goldmark.New(
	goldmark.WithExtensions(
		extension.GFM,
		meta.Meta, // YAML front matter: parsed and stripped from the output
		highlighting.NewHighlighting(
			highlighting.WithFormatOptions(
				chromahtml.WithClasses(true),
				chromahtml.ClassPrefix("hl-"),
			),
		),
	),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	goldmark.WithRendererOptions(html.WithUnsafe()),
)

// Heading is a document heading with its anchor id.
type Heading struct {
	Level int
	ID    string
	Text  string
}

// Result is a rendered markdown document.
type Result struct {
	HTML     []byte
	Title    string         // front matter "title", else the first H1, else ""
	Meta     map[string]any // parsed YAML front matter, nil if none
	Headings []Heading      // all headings in document order
}

// Option adjusts how Markdown renders.
type Option func(*options)

type options struct {
	image func(dest string) string
}

// WithImages rewrites image sources: fn gets each image destination and
// returns its replacement, or "" to keep it.
func WithImages(fn func(dest string) string) Option {
	return func(o *options) { o.image = fn }
}

// Markdown renders GitHub Flavored Markdown to HTML.
func Markdown(src []byte, opts ...Option) (Result, error) {
	var o options
	for _, opt := range opts {
		opt(&o)
	}
	ctx := parser.NewContext()
	doc := md.Parser().Parse(text.NewReader(src), parser.WithContext(ctx))
	if o.image != nil {
		rewriteImages(doc, o.image)
	}
	var buf bytes.Buffer
	if err := md.Renderer().Render(&buf, src, doc); err != nil {
		return Result{}, err
	}
	res := Result{HTML: buf.Bytes(), Meta: meta.Get(ctx), Headings: headings(doc, src)}
	if t, ok := res.Meta["title"]; ok && t != nil {
		res.Title = strings.TrimSpace(fmt.Sprint(t))
	}
	if res.Title == "" {
		res.Title = firstH1(doc, src)
	}
	return res, nil
}

func rewriteImages(doc ast.Node, fn func(string) string) {
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if img, ok := n.(*ast.Image); ok && entering {
			if dest := fn(string(img.Destination)); dest != "" {
				img.Destination = []byte(dest)
			}
		}
		return ast.WalkContinue, nil
	})
}

func headings(doc ast.Node, src []byte) []Heading {
	var out []Heading
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if h, ok := n.(*ast.Heading); ok {
			id, _ := h.AttributeString("id")
			idb, _ := id.([]byte)
			out = append(out, Heading{Level: h.Level, ID: string(idb), Text: strings.TrimSpace(nodeText(h, src))})
			return ast.WalkSkipChildren, nil
		}
		return ast.WalkContinue, nil
	})
	return out
}

func firstH1(doc ast.Node, src []byte) string {
	var title string
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if h, ok := n.(*ast.Heading); ok && h.Level == 1 {
			title = nodeText(h, src)
			return ast.WalkStop, nil
		}
		return ast.WalkContinue, nil
	})
	return strings.TrimSpace(title)
}

func nodeText(n ast.Node, src []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch t := c.(type) {
		case *ast.Text:
			b.Write(t.Segment.Value(src))
		case *ast.String:
			b.Write(t.Value)
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

var (
	cssOnce sync.Once
	cssText string
)

// HighlightCSS returns the stylesheet for highlighted code blocks. The light
// palette is the default; the dark one applies when the system prefers dark
// (unless the page forces light via data-theme="light") or when the page
// forces dark via data-theme="dark".
func HighlightCSS() string {
	cssOnce.Do(func() {
		f := chromahtml.New(chromahtml.WithClasses(true), chromahtml.ClassPrefix("hl-"))
		var lb, db strings.Builder
		_ = f.WriteCSS(&lb, styles.Get(lightStyle))
		_ = f.WriteCSS(&db, styles.Get(darkStyle))
		// The page sets code block backgrounds itself (via --code-bg), so drop
		// chroma's own background rule.
		light, dark := dropBackground(lb.String()), dropBackground(db.String())

		// Tokens the dark style leaves to the default text color would keep
		// the light style's dark colors, so reset them first; the reset is
		// less specific than the dark style's own rules.
		reset := "/* Reset */ .hl-chroma span { color: inherit }\n"
		dark = reset + dark

		var b strings.Builder
		b.WriteString(light)
		b.WriteString("@media (prefers-color-scheme: dark) {\n")
		b.WriteString(prefixSelectors(dark, ":root:not([data-theme=\"light\"]) "))
		b.WriteString("}\n")
		b.WriteString(prefixSelectors(dark, ":root[data-theme=\"dark\"] "))
		cssText = b.String()
	})
	return cssText
}

var backgroundRe = regexp.MustCompile(`(?m)^(/\* \w+ \*/ \.hl-chroma \{[^}]*?)\s*background-color: [^;]+;`)

func dropBackground(css string) string {
	return backgroundRe.ReplaceAllString(css, "$1")
}

var selectorRe = regexp.MustCompile(`(?m)^((?:/\*[^*]*\*/ )?)(\.hl-[\w-]+)`)

// prefixSelectors prepends prefix to every chroma rule selector in css.
func prefixSelectors(css, prefix string) string {
	return selectorRe.ReplaceAllString(css, "${1}"+prefix+"${2}")
}

// IsMarkdown reports whether the file name has a markdown extension.
func IsMarkdown(name string) bool {
	switch strings.ToLower(ext(name)) {
	case "md", "markdown", "mdown", "mkd", "mkdn":
		return true
	}
	return false
}

func ext(name string) string {
	i := strings.LastIndex(name, ".")
	if i < 0 || i == len(name)-1 {
		return ""
	}
	return name[i+1:]
}

// codeFormatter renders source files with linkable line numbers ("#L12").
var codeFormatter = chromahtml.New(
	chromahtml.WithClasses(true),
	chromahtml.ClassPrefix("hl-"),
	chromahtml.WithLineNumbers(true),
	chromahtml.WithLinkableLineNumbers(true, "L"),
	chromahtml.TabWidth(4),
)

// maxHighlight is the largest source highlighted by language; bigger files
// are shown as plain text, which is much cheaper to render.
const maxHighlight = 1 << 20

// Code renders a source file as a highlighted block with line numbers. The
// language comes from the file name; lang is its display name ("" when the
// file is shown as plain text).
func Code(name string, src []byte) (out []byte, lang string, err error) {
	lexer := CodeLexer(name)
	if lexer == nil || len(src) > maxHighlight {
		lexer = lexers.Fallback
	} else {
		lang = lexer.Config().Name
	}
	it, err := chroma.Coalesce(lexer).Tokenise(nil, string(src))
	if err != nil {
		return nil, "", err
	}
	var buf bytes.Buffer
	if err := codeFormatter.Format(&buf, styles.Get(lightStyle), it); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), lang, nil
}

// CodeLexer returns the lexer for a file name, or nil when none matches.
func CodeLexer(name string) chroma.Lexer {
	l := lexers.Match(name)
	if l == nil {
		// Common names chroma's patterns miss.
		switch strings.ToLower(name) {
		case ".env", ".envrc", ".bashrc", ".zshrc", ".profile", ".bash_profile":
			l = lexers.Get("bash")
		case ".gitignore", ".dockerignore", ".gitattributes", ".editorconfig":
			l = lexers.Get("ini")
		}
	}
	switch name {
	case "go.mod", "go.sum", "go.work", "go.work.sum":
		return nil // "*.mod" would make these AMPL
	}
	if l == nil {
		return nil
	}
	switch l.Config().Name {
	case lexers.Fallback.Config().Name, "plaintext":
		return nil
	}
	return l
}
