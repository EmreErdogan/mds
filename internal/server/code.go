package server

import (
	"bytes"
	"fmt"
	"html/template"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/EmreErdogan/mds/internal/render"
)

// maxCodeView is the largest text file shown as a page; bigger ones are sent
// as plain text.
const maxCodeView = 5 << 20

// textCandidate reports whether a file might be text worth showing in the
// browser: source code, config and data files, plain text. HTML and SVG are
// left to the browser, which renders them itself.
func textCandidate(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".html", ".htm", ".xhtml", ".svg":
		return false
	}
	if render.CodeLexer(name) != nil {
		return true
	}
	t := mime.TypeByExtension(filepath.Ext(name))
	return t == "" || strings.HasPrefix(t, "text/")
}

// isText reports whether data looks like text: valid UTF-8 without NUL bytes.
func isText(data []byte) bool {
	return bytes.IndexByte(data, 0) < 0 && utf8.Valid(data)
}

// serveText shows a text file as a highlighted page, or with "?raw" sends it
// as plain text so the browser displays rather than downloads it. It returns
// false, having written nothing, when the file is not text.
func (s *Server) serveText(w http.ResponseWriter, r *http.Request, fsPath, urlPath, selfURL string) bool {
	name := filepath.Base(fsPath)
	raw := r.URL.Query().Has("raw")
	if !textCandidate(name) || !raw && !navigation(r) {
		return false
	}
	f, err := os.Open(fsPath)
	if err != nil {
		return false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	head := make([]byte, 8000)
	n, _ := f.Read(head)
	head = head[:n]
	// A multibyte character may be cut at the end of the sample.
	if bytes.IndexByte(head, 0) >= 0 || !utf8.Valid(head[:max(0, len(head)-utf8.UTFMax)]) {
		return false
	}
	if raw || info.Size() > maxCodeView {
		if _, err := f.Seek(0, 0); err != nil {
			return false
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		http.ServeContent(w, r, name, info.ModTime(), f)
		return true
	}
	src, err := os.ReadFile(fsPath)
	if err != nil || !isText(src) {
		return false
	}
	return s.serveCode(w, fileView{Name: name, Size: info.Size()}, src, urlPath, selfURL)
}

// fileView is a source file or a picture shown in a page.
type fileView struct {
	Name string
	Size int64
	// Tabs switches between the picture and the code of an SVG file;
	// Preview and Source are their URLs.
	Tabs            bool
	Preview, Source string
	Image           string // picture URL; "" shows Code
	Meta            string
	Code            template.HTML
}

// serveCode renders src highlighted in a file page and reports whether it
// could.
func (s *Server) serveCode(w http.ResponseWriter, v fileView, src []byte, urlPath, selfURL string) bool {
	out, lang, err := render.Code(v.Name, src)
	if err != nil {
		return false
	}
	lines := bytes.Count(src, []byte("\n"))
	if len(src) > 0 && src[len(src)-1] != '\n' {
		lines++
	}
	v.Meta = plural(lines, "line") + " · " + humanSize(v.Size)
	if lang != "" {
		v.Meta = lang + " · " + v.Meta
	}
	v.Code = template.HTML(out)
	s.renderFile(w, v, urlPath, selfURL)
	return true
}

func (s *Server) renderFile(w http.ResponseWriter, v fileView, urlPath, selfURL string) {
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "file.html", v); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	self := escapedPath(selfURL)
	s.render(w, page{
		Title:        v.Name,
		Crumbs:       crumbs(urlPath, s.index == ""),
		Content:      template.HTML(buf.String()),
		RawURL:       self + "?raw",
		FileDownload: self + "?download",
		Wide:         true,
	})
}

// serveImage shows a picture in a page; an SVG file also gets a "Code" tab
// ("?source") with its highlighted source. It returns false, having written
// nothing, when it cannot.
func (s *Server) serveImage(w http.ResponseWriter, r *http.Request, fsPath, urlPath, selfURL string) bool {
	info, err := os.Stat(fsPath)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	self := escapedPath(selfURL)
	name := filepath.Base(fsPath)
	v := fileView{Name: name, Size: info.Size()}
	if isSVG(name) {
		v.Tabs, v.Preview, v.Source = true, self, self+"?source"
		if r.URL.Query().Has("source") && info.Size() <= maxCodeView {
			src, err := os.ReadFile(fsPath)
			if err != nil || !isText(src) {
				return false
			}
			return s.serveCode(w, v, src, urlPath, selfURL)
		}
	}
	// The picture loads as an image, so scripts in an SVG do not run. The
	// page adds its pixel size once it has loaded.
	v.Image = self + "?raw"
	v.Meta = strings.ToUpper(strings.TrimPrefix(filepath.Ext(name), ".")) + " · " + humanSize(info.Size())
	s.renderFile(w, v, urlPath, selfURL)
	return true
}

func isSVG(name string) bool {
	return strings.EqualFold(filepath.Ext(name), ".svg")
}

// previewImage reports whether a file is a picture browsers can show, which
// gets a preview page. Formats they cannot show, like TIFF, are downloaded.
func previewImage(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".svg", ".png", ".jpg", ".jpeg", ".gif", ".webp", ".avif", ".bmp", ".ico":
		return true
	}
	return false
}

// escapedPath percent-encodes a URL path, so names with "?", "#" or "%" stay
// part of it.
func escapedPath(p string) string {
	return (&url.URL{Path: p}).EscapedPath()
}

// navigation reports whether r is a browser opening a page, as opposed to a
// page loading a stylesheet or script, a fetch, or a command-line client;
// those get files unchanged.
func navigation(r *http.Request) bool {
	if dest := r.Header.Get("Sec-Fetch-Dest"); dest != "" {
		return dest == "document"
	}
	return strings.Contains(r.Header.Get("Accept"), "text/html")
}

// serveAttachment sends a file for saving rather than viewing.
func (s *Server) serveAttachment(w http.ResponseWriter, r *http.Request, fsPath string) {
	f, err := os.Open(fsPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	disp := mime.FormatMediaType("attachment", map[string]string{"filename": info.Name()})
	if disp == "" {
		disp = "attachment"
	}
	w.Header().Set("Content-Disposition", disp)
	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
}

func plural(n int, unit string) string {
	if n == 1 {
		return "1 " + unit
	}
	return fmt.Sprintf("%d %ss", n, unit)
}
