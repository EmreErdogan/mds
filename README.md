# mds

mds serves a folder or a single file in your browser. Markdown files are
rendered as clean, readable pages. Source code, config and other text files
open as highlighted pages. HTML pages and all other files are served as they
are. You can also search, see your changes as soon as you save, and
download pages as PDF, HTML or Word.

![mds serving a folder of notes: listings, rendered pages, live reload, diagrams, search and themes](docs/demo.gif)

## Features

- **Folder listings** with icons, file sizes and last-changed times. A
  folder's README is shown below its listing.
- **Readable pages** with code highlighting, tables, task lists, Mermaid
  diagrams and a table of contents.
- **Source files** (Go, Python, TypeScript, Rust, YAML, JSON and hundreds
  more) open in the browser with syntax highlighting and line numbers instead
  of downloading.
- **Image previews** for PNG, JPEG, GIF, WebP, AVIF, BMP, ICO and SVG, with
  their pixel size; SVG code is a click away.
- **HTML sites.** A folder with an `index.html` can open as a website, with
  its images, styles and scripts.
- **Live reload.** Save a file and the page updates. This works for HTML pages
  too.
- **Search** file names and file contents. Press `s` to start.
- **Download** a page as PDF, Markdown, HTML or Word (`.docx`).
- **Open it from other devices** on your network, such as your phone.
- **Light and dark mode**, and seven accent colors.
- **Run several at once.** A busy default port is skipped automatically;
  `mds list` shows what is running and `mds stop` ends it.
- **One binary.** Nothing else to install. Update it with `mds update`.

## Quick start

```sh
mds ./docs                 # serve a directory with listings
mds README.md              # render one file
mds --open ./docs          # ...and open it in the browser
mds -t md,png ./docs       # serve only .md and .png files
mds -x node_modules ./app  # skip node_modules
mds -p 3000 ./docs         # custom port
mds list                   # running instances: port, pid, uptime, path
mds stop 8080              # stop one (no argument: pick from a list)
git show HEAD~1:README.md | mds -   # render from stdin
```

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/EmreErdogan/mds/main/install.sh | sh
```

The installer puts `mds` in `~/.local/bin` (override with `MDS_INSTALL_DIR`)
and adds that directory to your PATH. Pin a version with `MDS_VERSION=v0.1.0`.

From source:

```sh
go install github.com/EmreErdogan/mds@latest
```

## Update

```sh
mds update
```

## Usage

```
mds [flags] <file.md | directory>
mds [flags] -              Render markdown from standard input
mds serve [flags] <path>   Same thing; use when the path is named like a
                           command, e.g. a directory called "config"
mds list                   Show running mds instances (alias: ls)
mds stop [port|pid...]     Stop instances; --all stops every one, no
                           argument shows a numbered list to pick from

  -p, --port <n>       Port to listen on (default 8080; when the default is
                       taken the next free port is used, a port you set
                       fails if it is taken)
      --host <addr>    Address to bind (default 0.0.0.0)
      --open           Open the page in a browser after starting
      --no-reload      Disable live reload
      --no-toc         Hide the table of contents
      --theme <name>   auto (default), light or dark
      --accent <name>  coral (default), orange, amber, teal, green, purple
                       or blue
  -t, --types <list>   Only serve these file types, e.g. "md,txt,png"
  -x, --exclude <list> Glob patterns for names to skip (default ".git")
      --hidden         Also serve dot-prefixed files and directories
      --index          Directories show the listing with README.md / index.md
                       below it; without a README, index.html (default)
      --html-index     Directories show index.html when they have one
      --no-index       Directories always show just the listing
  -h, --help           Show help

mds config [dir]       Show effective settings and where each comes from
mds config init        Write a commented global config (--local, --force)
mds update [--force]   Update to the latest release
mds version            Print the version
```

## Configuration

Settings are resolved in this order, later wins:

1. built-in defaults
2. global config: `~/.config/mds/config.toml` (or `$XDG_CONFIG_HOME/mds/config.toml`)
3. local config: `.mds.toml` in the served directory
4. environment: `MDS_HOST`, `MDS_PORT`, `MDS_TYPES`, `MDS_EXCLUDE`,
   `MDS_HIDDEN`, `MDS_RELOAD`, `MDS_INDEX`, `MDS_OPEN`, `MDS_TOC`, `MDS_THEME`,
   `MDS_ACCENT`
5. command-line flags

`mds config init` creates the global file with every key commented out. All
keys are optional:

```toml
host = "127.0.0.1"                 # bind address
port = 3000
types = ["md", "png"]              # only serve these file types
exclude = [".git", "node_modules"] # glob patterns for names to skip
hidden = false                     # serve dot-prefixed files too
reload = true                      # live reload
index = "readme"                   # what a directory shows: readme, html or list
open = false                       # open a browser after starting
toc = true                         # table of contents on rendered pages
theme = "auto"                     # auto, light or dark (readers can override
                                   # it from the theme menu in the top bar)
accent = "coral"                   # links and folder icons: coral, orange, amber,
                                   # teal, green, purple or blue
```

`mds config [dir]` prints the effective values and the source of each. When
serving, the startup output also lists which sources are active, e.g.
`config: ~/.config/mds/config.toml, .mds.toml, MDS_HOST, --port`.

Subcommands take precedence over paths: `mds config` runs the command even if
a `config` directory exists. mds prints a note in that case; use `mds ./config`
or `mds serve config` to serve it.

- By default mds binds to all interfaces so other devices on your network
  (a phone, a Tailscale peer) can open it. Every reachable URL is printed at
  startup. On untrusted networks bind locally with `--host 127.0.0.1`.
- To stay local-only by default, put `host = "127.0.0.1"` in the global config
  or `export MDS_HOST=127.0.0.1` in your shell rc.
- What a directory shows is set by `index` (`MDS_INDEX`, or the flags below):
  - `"readme"` (default, `--index`): the listing with `README.md` or `index.md`
    rendered below it. A directory without one serves its `index.html` if it
    has one, so a folder holding a static site just works.
  - `"html"` (`--html-index`): `index.html` wins when present; otherwise as
    `"readme"`.
  - `"list"` (`--no-index`): always just the listing.

  Add `?list` to a directory URL to see its listing regardless, and open
  `index.html` by name to view it where a README takes precedence.
- In directory mode, markdown files are rendered, text files get a
  highlighted page and everything else is served as-is. Dot-prefixed files are skipped unless `--hidden` is given; names
  matching an `exclude` pattern are never listed or served. Patterns use shell
  glob syntax and match a single file or directory name.
- `--open` opens `http://127.0.0.1:<port>/` in the local browser. Over SSH or
  without a display it prints a note and keeps serving.

## Details

- Documents with three or more headings get a table of contents: a sidebar on
  wide screens, a "Contents" button in the top bar on narrow ones. Type to
  filter headings, Enter jumps to the first match; `t` or `/` focuses the
  filter. A back-to-top button appears after scrolling down.
- Printing (or "Save as PDF") gives a clean, light-palette page without the
  navigation, with external link URLs shown inline.
- YAML front matter (`---` block at the top) is hidden; its `title` field, if
  present, becomes the page title.
- ```mermaid blocks are rendered as diagrams (needs internet access in the
  browser: mermaid.js is loaded from a CDN on pages that contain a diagram).
- Fenced code blocks are syntax-highlighted.
- Light and dark palettes, and seven accent colors for links and folder
  icons. `theme` and `accent` pick the server defaults (`auto` follows the
  system); readers can override both from the theme menu in the top bar, and
  their choice is remembered per browser.
- Hover a heading to reveal its `#` anchor link; following an anchor scrolls
  smoothly and keeps the heading clear of the sticky top bar.
- In directory mode the top bar has a search box (press `s` to focus it). It
  finds files and directories by name and text files by content, ignoring
  case, and shows the matching lines; a query containing `/` is matched
  against the path. Search honors `types`, `exclude` and `hidden`, skips
  binary files and files over 1 MB, and shows at most 100 files.
- Pages reload automatically when the file you are viewing (or the directory
  listing) changes on disk. `--no-reload` turns this off.
- HTML files reload too: mds adds a small script to them as they are served,
  and the page reloads when a file next to it or next to one of its local
  stylesheets, scripts or images changes. The file on disk is not touched;
  `?raw` or `--no-reload` serves it byte for byte.
- Source code, config and other text files open as a highlighted page with
  line numbers; the language comes from the file name, and line numbers link
  to `#L<n>`. Files over 1 MB are shown without highlighting, files over 5 MB
  and binary files are served as they are. Only the browser gets the page:
  stylesheets, scripts and fetches loaded by an HTML page, and clients like
  `curl`, get the file unchanged. `?raw` shows the text as is, and
  `?download` saves the file.
- Images (PNG, JPEG, GIF, WebP, AVIF, BMP, ICO, SVG) open in a page that
  shows the picture on a checkered background with its format, pixel size
  and file size. SVG files also get a "Code" tab for their highlighted
  source (`?source`); scripts inside an SVG do not run in the preview.
  `?raw` serves the image itself, and pages embedding it get it unchanged.
  Formats browsers cannot show, like TIFF, are downloaded.
- Each file in a listing has a download button next to it.
- `mds page.html` serves a single HTML file as-is, with the files around it
  available for its assets.
- Append `?raw` to any markdown URL to see the source.
- The "download" menu on a markdown page saves it as PDF (through the
  browser's print dialog), Markdown, standalone HTML (styles and local images
  inlined) or Word `.docx` (built in, no external tools). The same files are
  available at `?download=md`, `?download=html` and `?download=docx`. Local
  images go into the HTML and `.docx` files only if mds would serve them.
  Mermaid diagrams are drawn by the page and sent along, so they arrive as
  pictures (SVG, plus a PNG for readers without SVG support in `.docx`); a
  plain `?download=` request without the page keeps them as code.
- Ports: without `--port`, `MDS_PORT` or a `port` in a config file, mds
  starts at 8080 and moves up to the next free port, naming the ports it
  skipped. A port you set is never changed; if it is taken mds exits with an
  error that says where the port was set.
- `mds list` shows each running server's port, process id, uptime, the file
  or directory it serves and its URL. `mds stop 8080 8081` stops servers by
  port (a process id works too), `mds stop --all` stops all of them, and
  `mds stop` alone shows a numbered list to pick from. Servers keep a small
  record in the user cache directory (`~/.cache/mds/instances` on Linux)
  while they run.
- In single-file mode the file is served at `/`; images and other assets next
  to it resolve normally.

## Development

```sh
make build   # bin/mds
make test
make dist    # cross-compiled binaries + checksums in dist/
```

Releases are created by pushing a `v*` tag; the workflow builds binaries and
publishes a GitHub release with notes taken from `CHANGELOG.md`.
