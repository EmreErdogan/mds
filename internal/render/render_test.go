package render

import (
	"strings"
	"testing"
)

func TestFrontMatter(t *testing.T) {
	src := []byte("---\ntitle: From Meta\ntags: [a, b]\n---\n\n# Heading\n\ntext\n")
	res, err := Markdown(src)
	if err != nil {
		t.Fatal(err)
	}
	if res.Title != "From Meta" {
		t.Errorf("title = %q", res.Title)
	}
	html := string(res.HTML)
	if strings.Contains(html, "title:") || strings.Contains(html, "<hr") {
		t.Errorf("front matter leaked into output: %s", html)
	}
	if !strings.Contains(html, "<h1 id=\"heading\">Heading</h1>") {
		t.Errorf("body missing: %s", html)
	}
	if res.Meta["tags"] == nil {
		t.Error("meta not parsed")
	}
}

func TestTitleFallsBackToH1(t *testing.T) {
	res, err := Markdown([]byte("---\ndraft: true\n---\n# Real Title\n"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Title != "Real Title" {
		t.Errorf("title = %q", res.Title)
	}
	res, _ = Markdown([]byte("no headings"))
	if res.Title != "" || res.Meta != nil {
		t.Errorf("plain doc: title %q meta %v", res.Title, res.Meta)
	}
}

func TestInvalidFrontMatterDoesNotBreakRendering(t *testing.T) {
	res, err := Markdown([]byte("---\n: bad: [yaml\n---\n# Still Here\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(res.HTML), "Still Here") {
		t.Errorf("body lost: %s", res.HTML)
	}
}

func TestHighlightCSSThemes(t *testing.T) {
	css := HighlightCSS()
	for _, want := range []string{
		"/* PreWrapper */ .hl-chroma {",
		"@media (prefers-color-scheme: dark)",
		`:root:not([data-theme="light"]) .hl-chroma {`,
		`:root[data-theme="dark"] .hl-chroma {`,
	} {
		if !strings.Contains(css, want) {
			t.Errorf("css missing %q", want)
		}
	}
	for _, line := range strings.Split(css, "\n") {
		if strings.Contains(line, ".hl-chroma {") && strings.Contains(line, "background-color") {
			t.Errorf("chroma background rule should be dropped: %s", line)
		}
	}
}

func TestCode(t *testing.T) {
	out, lang, err := Code("main.go", []byte("package main\n\nfunc main() {}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if lang != "Go" {
		t.Errorf("lang = %q", lang)
	}
	for _, want := range []string{`id="L3"`, `href="#L3"`, `class="hl-kd"`} {
		if !strings.Contains(string(out), want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
	if _, lang, _ := Code("notes.txt", []byte("<b>x</b>")); lang != "" {
		t.Errorf("plain text lang = %q", lang)
	}
	if out, _, _ := Code("notes.txt", []byte("<b>x</b>")); !strings.Contains(string(out), "&lt;b&gt;") {
		t.Errorf("not escaped: %s", out)
	}
	for name, want := range map[string]bool{"a.ts": true, "a.yaml": true, "a.rs": true, "Dockerfile": true, "go.mod": false, "a.png": false, "a.txt": false} {
		if got := CodeLexer(name) != nil; got != want {
			t.Errorf("CodeLexer(%q) = %v", name, got)
		}
	}
}
