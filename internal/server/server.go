// Package server implements the HTTP handler that serves markdown files and
// directory listings.
package server

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/EmreErdogan/mds/internal/render"
	"github.com/EmreErdogan/mds/internal/watch"
)

// eventsPath is the reserved URL for the live-reload event stream.
const eventsPath = "/_mds/events"

// maxEventPaths caps how many paths one event stream may watch.
const maxEventPaths = 16

//go:embed templates/*
var templateFS embed.FS

var tmpl = template.Must(template.ParseFS(templateFS, "templates/*.html"))

// Options configures a Server.
type Options struct {
	// Root is the directory to serve.
	Root string
	// Index, if set, is the absolute path of a single markdown file that is
	// rendered at "/". Directory listings are disabled in this mode.
	Index string
	// Content, if set, is in-memory markdown (e.g. from stdin) rendered at
	// "/". Nothing else is served and live reload is unavailable.
	Content []byte
	// ContentName is the display name for Content.
	ContentName string
	// Types restricts served files to these extensions (lowercase, no dot).
	// Empty means all files are served.
	Types []string
	// Exclude holds glob patterns (path.Match syntax) matched against file
	// and directory names. Matches are hidden from listings and never served.
	Exclude []string
	// Hidden serves dot-prefixed files and directories, which are skipped by
	// default.
	Hidden bool
	// Reload enables live reload: pages subscribe to changes of the file or
	// directory they show and reload themselves.
	Reload bool
	// DirIndex selects what a directory shows: IndexList (the default),
	// IndexReadme or IndexHTML.
	DirIndex string
	// TOC shows a table of contents on rendered markdown pages.
	TOC bool
	// Theme is "auto", "light" or "dark".
	Theme string
	// Accent names the color for links and folder icons; "" means coral.
	Accent string
}

// Directory index modes. A "?list" query on a directory always shows its
// listing.
const (
	// IndexList shows only the listing.
	IndexList = "list"
	// IndexReadme shows the listing with README.md / index.md rendered below
	// it; a directory without one serves its index.html instead.
	IndexReadme = "readme"
	// IndexHTML serves index.html when present, otherwise as IndexReadme.
	IndexHTML = "html"
)

// Server is an http.Handler serving a directory or a single markdown file.
type Server struct {
	root     string
	index    string
	types    map[string]bool
	exclude  []string
	hidden   bool
	hub      *watch.Hub // nil when live reload is off
	dirIndex string
	toc      bool
	theme    string
	accent   string
	content  []byte
	cname    string
}

// New creates a Server from opts.
func New(opts Options) (*Server, error) {
	root, err := filepath.Abs(opts.Root)
	if err != nil {
		return nil, err
	}
	s := &Server{root: root, index: opts.Index, dirIndex: opts.DirIndex, hidden: opts.Hidden, toc: opts.TOC, theme: opts.Theme, accent: opts.Accent}
	if opts.Content != nil {
		s.content, s.cname = opts.Content, opts.ContentName
		if s.cname == "" {
			s.cname = "stdin"
		}
		opts.Reload = false
	}
	for _, pat := range opts.Exclude {
		if _, err := path.Match(pat, ""); err != nil {
			return nil, fmt.Errorf("invalid exclude pattern %q: %w", pat, err)
		}
		s.exclude = append(s.exclude, pat)
	}
	if opts.Reload {
		hub, err := watch.New()
		if err != nil {
			return nil, err
		}
		s.hub = hub
	}
	if len(opts.Types) > 0 {
		s.types = make(map[string]bool, len(opts.Types))
		for _, e := range opts.Types {
			s.types[strings.ToLower(e)] = true
		}
	}
	return s, nil
}

type crumb struct {
	Name string
	URL  string
}

type entry struct {
	Name  string
	URL   string
	IsDir bool
	Size  string
	// Modified is the relative modification time ("3 days ago"); ModTitle
	// the full timestamp shown on hover; ModISO the machine-readable form.
	Modified string
	ModTitle string
	ModISO   string
	// Download saves the file instead of opening it; "" for directories.
	Download string
}

type page struct {
	Title        string
	Crumbs       []crumb
	Content      template.HTML
	RawURL       string
	Download     string // URL that takes a "?download=" query; "" hides the menu
	Reload       bool
	Mermaid      bool // page has mermaid code blocks; load the renderer
	TOC          []tocEntry
	Theme        string // "" for auto, else "light" or "dark"
	Accent       string // "" for the default (coral)
	Search       bool   // show the search box (directory mode)
	Query        string // current search query, shown in the box
	noReload     bool   // nothing on disk backs this page
	FileDownload string // URL that saves the shown file; "" hides the link
	Wide         bool   // wider content column, for source files
	HighlightCSS template.CSS
}

type tocEntry struct {
	Level int // 2..4, used for indentation
	ID    string
	Text  string
}

// tocMinEntries is the smallest table of contents worth showing.
const tocMinEntries = 3

// buildTOC keeps h2–h4 headings that have anchors. Returns nil if too short.
func buildTOC(hs []render.Heading) []tocEntry {
	var out []tocEntry
	for _, h := range hs {
		if h.Level < 2 || h.Level > 4 || h.ID == "" || h.Text == "" {
			continue
		}
		out = append(out, tocEntry{Level: h.Level, ID: h.ID, Text: h.Text})
	}
	if len(out) < tocMinEntries {
		return nil
	}
	return out
}

// Close releases resources held by the Server.
func (s *Server) Close() error {
	if s.hub != nil {
		return s.hub.Close()
	}
	return nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	urlPath := path.Clean("/" + r.URL.Path)
	switch r.Method {
	case http.MethodGet, http.MethodHead:
	case http.MethodPost:
		// Pages post their rendered diagrams along with a download.
		if !r.URL.Query().Has("download") || r.URL.Query().Has("raw") || !s.markdownURL(urlPath) {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.content != nil {
		if urlPath != "/" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Has("raw") {
			w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
			_, _ = w.Write(s.content)
			return
		}
		s.renderMarkdown(w, r, s.content, s.cname, "/"+s.cname, "/", false)
		return
	}
	if urlPath == eventsPath {
		s.serveEvents(w, r)
		return
	}
	if urlPath == searchPath && s.index == "" {
		s.serveSearch(w, r)
		return
	}
	if s.blockedPath(urlPath) {
		http.NotFound(w, r)
		return
	}

	if s.index != "" && urlPath == "/" {
		if !render.IsMarkdown(s.index) {
			s.serveOther(w, r, s.index, "/"+filepath.Base(s.index), "/")
			return
		}
		if r.URL.Query().Has("raw") {
			http.ServeFile(w, r, s.index)
			return
		}
		s.serveMarkdown(w, r, s.index, "/"+filepath.Base(s.index), "/")
		return
	}

	fsPath := filepath.Join(s.root, filepath.FromSlash(urlPath))
	info, err := os.Stat(fsPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if info.IsDir() {
		if s.index != "" {
			http.NotFound(w, r)
			return
		}
		if !strings.HasSuffix(r.URL.Path, "/") {
			target := urlPath + "/"
			if r.URL.RawQuery != "" {
				target += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, target, http.StatusMovedPermanently)
			return
		}
		if !r.URL.Query().Has("list") {
			if name := s.htmlIndex(fsPath); name != "" {
				s.serveFile(w, r, filepath.Join(fsPath, name))
				return
			}
		}
		s.serveListing(w, r, fsPath, urlPath)
		return
	}

	if !s.allowedType(info.Name()) {
		http.NotFound(w, r)
		return
	}
	if render.IsMarkdown(info.Name()) && !r.URL.Query().Has("raw") {
		s.serveMarkdown(w, r, fsPath, urlPath, urlPath)
		return
	}
	s.serveOther(w, r, fsPath, urlPath, urlPath)
}

// serveOther serves a file that is not rendered as markdown: "?download"
// saves it, text files get a highlighted page, anything else goes as-is.
func (s *Server) serveOther(w http.ResponseWriter, r *http.Request, fsPath, urlPath, selfURL string) {
	q := r.URL.Query()
	if q.Has("download") && !q.Has("raw") {
		s.serveAttachment(w, r, fsPath)
		return
	}
	if textCandidate(fsPath) || previewImage(fsPath) {
		// Browsers get a page, everything else the file itself. The two share
		// a URL, so neither may be reused for the other from a cache.
		w.Header().Add("Vary", "Sec-Fetch-Dest, Accept")
		w.Header().Set("Cache-Control", "no-cache")
	}
	if previewImage(fsPath) && !q.Has("raw") && navigation(r) && s.serveImage(w, r, fsPath, urlPath, selfURL) {
		return
	}
	if s.serveText(w, r, fsPath, urlPath, selfURL) {
		return
	}
	s.serveFile(w, r, fsPath)
}

// markdownURL reports whether urlPath names a markdown page: the in-memory
// content, the single file, or a markdown file in directory mode.
func (s *Server) markdownURL(urlPath string) bool {
	switch {
	case s.content != nil:
		return urlPath == "/"
	case s.index != "" && urlPath == "/":
		return render.IsMarkdown(s.index)
	}
	return render.IsMarkdown(urlPath)
}

// serveFile sends a file as-is, except that HTML pages get the live-reload
// script when reload is on ("?raw" skips that). Unlike http.ServeFile it does
// not redirect ".../index.html" to its directory, which may show something
// else.
func (s *Server) serveFile(w http.ResponseWriter, r *http.Request, fsPath string) {
	if s.hub != nil && isHTML(fsPath) && !r.URL.Query().Has("raw") {
		s.serveHTML(w, r, fsPath)
		return
	}
	f, err := os.Open(fsPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}
	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
}

func isHTML(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".html", ".htm":
		return true
	}
	return false
}

// serveHTML sends an HTML file with the live-reload script added before
// </body>, or at the end when there is none.
func (s *Server) serveHTML(w http.ResponseWriter, r *http.Request, fsPath string) {
	src, err := os.ReadFile(fsPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var script bytes.Buffer
	if err := tmpl.ExecuteTemplate(&script, "reload", true); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	at := lastIndexFold(src, "</body>")
	if at < 0 {
		at = len(src)
	}
	out := make([]byte, 0, len(src)+script.Len())
	out = append(append(append(out, src[:at]...), script.Bytes()...), src[at:]...)
	// The page must be refetched on every reload, so no validators.
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, filepath.Base(fsPath), time.Time{}, bytes.NewReader(out))
}

// lastIndexFold returns the last index of tag in src, ignoring ASCII case.
// Lowercasing src first would not do: it changes the byte length of some
// non-ASCII letters, so the offsets would no longer fit src.
func lastIndexFold(src []byte, tag string) int {
	for i := len(src) - len(tag); i >= 0; i-- {
		if bytes.EqualFold(src[i:i+len(tag)], []byte(tag)) {
			return i
		}
	}
	return -1
}

// allowedType reports whether a file passes the types filter.
func (s *Server) allowedType(name string) bool {
	if s.types == nil {
		return true
	}
	e := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	return s.types[e]
}

// blockedName reports whether a file or directory name is hidden from
// listings and refused, because it is dot-prefixed (unless Hidden) or matches
// an exclude pattern.
func (s *Server) blockedName(name string) bool {
	if !s.hidden && strings.HasPrefix(name, ".") {
		return true
	}
	for _, pat := range s.exclude {
		if ok, _ := path.Match(pat, name); ok {
			return true
		}
	}
	return false
}

// blockedPath applies blockedName to every segment of a cleaned URL path.
func (s *Server) blockedPath(urlPath string) bool {
	for _, seg := range strings.Split(strings.Trim(urlPath, "/"), "/") {
		if seg != "" && s.blockedName(seg) {
			return true
		}
	}
	return false
}

func (s *Server) serveMarkdown(w http.ResponseWriter, r *http.Request, fsPath, urlPath, selfURL string) {
	src, err := os.ReadFile(fsPath)
	if err != nil {
		http.Error(w, "cannot read file", http.StatusInternalServerError)
		return
	}
	s.renderMarkdown(w, r, src, filepath.Base(fsPath), urlPath, selfURL, s.index == "")
}

// renderMarkdown renders src as a page, or sends it as a file for a
// "?download=" query. name is the title fallback; urlPath is where relative
// links resolve from and selfURL is the URL the page is served at; withRoot
// controls whether breadcrumbs link back to the served root.
func (s *Server) renderMarkdown(w http.ResponseWriter, r *http.Request, src []byte, name, urlPath, selfURL string, withRoot bool) {
	if format := r.URL.Query().Get("download"); format != "" {
		s.download(w, r, src, name, urlPath, format)
		return
	}
	res, err := render.Markdown(src)
	if err != nil {
		http.Error(w, "render error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	var toc []tocEntry
	if s.toc {
		toc = buildTOC(res.Headings)
	}
	s.render(w, page{
		Title:    pageTitle(res, name),
		Crumbs:   crumbs(urlPath, withRoot),
		Content:  template.HTML(res.HTML),
		RawURL:   selfURL + "?raw",
		Download: selfURL,
		Mermaid:  bytes.Contains(res.HTML, []byte(`class="language-mermaid"`)),
		TOC:      toc,
	})
}

// pageTitle is the document's own title, else name.
func pageTitle(res render.Result, name string) string {
	if res.Title != "" {
		return res.Title
	}
	return name
}

func (s *Server) serveListing(w http.ResponseWriter, r *http.Request, fsPath, urlPath string) {
	dirents, err := os.ReadDir(fsPath)
	if err != nil {
		http.Error(w, "cannot read directory", http.StatusInternalServerError)
		return
	}
	now := time.Now()
	deadline := now.Add(listingModTimeout)
	var entries []entry
	for _, d := range dirents {
		name := d.Name()
		if s.blockedName(name) {
			continue
		}
		if !d.IsDir() && !s.allowedType(name) {
			continue
		}
		e := entry{Name: name, IsDir: d.IsDir()}
		info, infoErr := d.Info()
		if d.IsDir() {
			e.URL = path.Join(urlPath, name) + "/"
			e.Name += "/"
		} else {
			e.URL = path.Join(urlPath, name)
			e.Download = e.URL + "?download"
			if render.IsMarkdown(name) {
				e.Download += "=md"
			}
			if infoErr == nil {
				e.Size = humanSize(info.Size())
			}
		}
		if infoErr == nil {
			mt := info.ModTime()
			if d.IsDir() {
				mt = s.latestMod(filepath.Join(fsPath, name), mt, deadline)
			}
			e.Modified = relativeTime(mt, now)
			e.ModTitle = fullTime(mt)
			e.ModISO = mt.Format(time.RFC3339)
		}
		entries = append(entries, e)
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})

	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "listing.html", map[string]any{
		"Entries": entries,
		"Parent":  parentURL(urlPath),
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var toc []tocEntry
	if s.dirIndex == IndexReadme || s.dirIndex == IndexHTML {
		if name := s.indexFile(fsPath); name != "" {
			if src, err := os.ReadFile(filepath.Join(fsPath, name)); err == nil {
				if res, err := render.Markdown(src); err == nil {
					if s.toc {
						toc = buildTOC(res.Headings)
					}
					fmt.Fprintf(&buf, `<section class="dir-index"><header><a href="%s">%s</a></header>%s</section>`,
						template.HTMLEscapeString(path.Join(urlPath, name)), template.HTMLEscapeString(name), res.HTML)
				}
			}
		}
	}
	title := path.Base(urlPath)
	if urlPath == "/" {
		title = filepath.Base(s.root)
	}
	s.render(w, page{
		Title:   title + "/",
		Crumbs:  crumbs(urlPath, true),
		Content: template.HTML(buf.String()),
		TOC:     toc,
	})
}

// serveEvents streams a server-sent "reload" event whenever a file or
// directory behind one of the "path" query parameters changes.
func (s *Server) serveEvents(w http.ResponseWriter, r *http.Request) {
	if s.hub == nil {
		http.NotFound(w, r)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	ch := make(chan struct{}, 1)
	done := make(chan struct{})
	defer close(done)
	watched := 0
	for _, p := range r.URL.Query()["path"] {
		target := s.resolve(p)
		if target == "" {
			continue
		}
		sub, cancel := s.hub.Subscribe(target)
		defer cancel()
		go func() {
			select {
			case <-sub:
				select {
				case ch <- struct{}{}:
				default:
				}
			case <-done:
			}
		}()
		if watched++; watched == maxEventPaths {
			break
		}
	}
	if watched == 0 {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()

	keepalive := time.NewTicker(30 * time.Second)
	defer keepalive.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ch:
			// Give editors a moment to finish writing before the reload.
			time.Sleep(50 * time.Millisecond)
			fmt.Fprint(w, "event: reload\ndata: 1\n\n")
			flusher.Flush()
			return
		case <-keepalive.C:
			fmt.Fprint(w, ": keepalive\n\n")
			flusher.Flush()
		}
	}
}

// resolve maps a URL path to the filesystem path it is served from, or ""
// if the URL is not something this server would serve.
func (s *Server) resolve(urlPath string) string {
	urlPath = path.Clean("/" + urlPath)
	if s.blockedPath(urlPath) {
		return ""
	}
	if s.index != "" {
		if urlPath == "/" {
			return s.index
		}
	}
	fsPath := filepath.Join(s.root, filepath.FromSlash(urlPath))
	if _, err := os.Stat(fsPath); err != nil {
		return ""
	}
	return fsPath
}

func (s *Server) render(w http.ResponseWriter, p page) {
	p.Reload = s.hub != nil && !p.noReload
	p.Search = s.index == "" && s.content == nil
	p.HighlightCSS = template.CSS(render.HighlightCSS())
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "page.html", s.themed(p)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(buf.Bytes())
}

// themed applies the server's theme setting to p.
func (s *Server) themed(p page) page {
	if s.theme == "light" || s.theme == "dark" {
		p.Theme = s.theme
	}
	p.Accent = s.accent
	return p
}

// indexFile returns the name of the first README.md / index.md style file in
// dir that would be served, or "".
func (s *Server) indexFile(dir string) string {
	for _, name := range []string{"README.md", "readme.md", "Readme.md", "index.md", "INDEX.md"} {
		if !s.allowedType(name) || s.blockedName(name) {
			continue
		}
		if info, err := os.Stat(filepath.Join(dir, name)); err == nil && !info.IsDir() {
			return name
		}
	}
	return ""
}

// htmlIndex returns "index.html" if dir has one that should be served in
// place of the listing, or "".
func (s *Server) htmlIndex(dir string) string {
	const name = "index.html"
	switch s.dirIndex {
	case IndexHTML:
	case IndexReadme:
		if s.indexFile(dir) != "" {
			return ""
		}
	default:
		return ""
	}
	if !s.allowedType(name) || s.blockedName(name) {
		return ""
	}
	if info, err := os.Stat(filepath.Join(dir, name)); err != nil || info.IsDir() {
		return ""
	}
	return name
}

// crumbs builds breadcrumb links for urlPath. When withRoot is false only the
// final element is returned (single-file mode has no navigable root).
func crumbs(urlPath string, withRoot bool) []crumb {
	if !withRoot {
		return []crumb{{Name: path.Base(urlPath)}}
	}
	out := []crumb{{Name: "~", URL: "/"}}
	trimmed := strings.Trim(urlPath, "/")
	if trimmed == "" {
		return out
	}
	acc := ""
	parts := strings.Split(trimmed, "/")
	for i, part := range parts {
		acc += "/" + part
		c := crumb{Name: part, URL: acc + "/"}
		if i == len(parts)-1 {
			c.URL = "" // current location, not a link
		}
		out = append(out, c)
	}
	return out
}

func parentURL(urlPath string) string {
	if urlPath == "/" {
		return ""
	}
	p := path.Dir(strings.TrimSuffix(urlPath, "/"))
	if p == "/" {
		return "/"
	}
	return p + "/"
}

func humanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

// listingModTimeout bounds how long one listing spends walking folders to
// find their latest change; folders not reached in time show their own
// modification time.
const listingModTimeout = 2 * time.Second

// latestMod returns the most recent modification time of anything visible
// under dir, the way GitHub dates a folder by its latest commit. Folders count
// too, so deletions and renames show up. It starts from dir's own time and
// stops early once deadline passes.
func (s *Server) latestMod(dir string, latest, deadline time.Time) time.Time {
	stop := errors.New("stop")
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == dir {
			return nil
		}
		if time.Now().After(deadline) {
			return stop
		}
		if s.blockedName(d.Name()) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.IsDir() && !s.allowedType(d.Name()) {
			return nil
		}
		if info, err := d.Info(); err == nil && info.ModTime().After(latest) {
			latest = info.ModTime()
		}
		return nil
	})
	return latest
}

// relativeTime describes t relative to now the way GitHub does in its file
// listings: "now", "5 minutes ago", "yesterday", "last month", ...
func relativeTime(t, now time.Time) string {
	d := now.Sub(t)
	if d < 0 {
		d = 0
	}
	plural := func(n int, unit string) string {
		if n == 1 {
			return "1 " + unit + " ago"
		}
		return fmt.Sprintf("%d %ss ago", n, unit)
	}
	switch days := int(d.Hours() / 24); {
	case d < 45*time.Second:
		return "now"
	case d < 45*time.Minute:
		return plural(max(1, int(d.Round(time.Minute).Minutes())), "minute")
	case d < 22*time.Hour:
		return plural(max(1, int(d.Round(time.Hour).Hours())), "hour")
	case days < 2:
		return "yesterday"
	case days < 7:
		return plural(days, "day")
	case days < 14:
		return "last week"
	case days < 30:
		return plural(days/7, "week")
	case days < 60:
		return "last month"
	case days < 365:
		return plural(days/30, "month")
	case days < 730:
		return "last year"
	default:
		return plural(days/365, "year")
	}
}

// fullTime formats t in the server's time zone with its GMT offset, e.g.
// "Oct 20, 2026, 14:03:05 GMT+3".
func fullTime(t time.Time) string {
	_, off := t.Zone()
	sign := "+"
	if off < 0 {
		sign, off = "-", -off
	}
	zone := "GMT"
	if off != 0 {
		zone += sign + fmt.Sprint(off/3600)
		if m := off % 3600 / 60; m != 0 {
			zone += fmt.Sprintf(":%02d", m)
		}
	}
	return t.Format("Jan 2, 2006, 15:04:05") + " " + zone
}
