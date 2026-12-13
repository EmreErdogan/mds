# Changelog

All notable changes to this project are documented here.
Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

## [0.24.0] - 2026-12-13

### Added
- `mds list` (or `mds ls`) shows the mds servers running on this machine:
  port, process id, uptime, the file or directory served and its URL.
- `mds stop <port>...` stops instances by port (or process id), `mds stop
  --all` stops all of them, and `mds stop` alone shows a numbered list to
  pick from. To serve a directory named `list`, `ls` or `stop`, use
  `mds serve <dir>` or `mds ./<dir>`.

### Changed
- When no port is set and 8080 is taken, mds uses the next free port and
  lists every port it skipped, e.g. `ports 8080 and 8081 are in use, using
  8082`. A port set with `--port`, `MDS_PORT` or a config file is never changed:
  if it is taken, mds stops with an error naming where the port was set.

## [0.23.0] - 2026-11-11

### Added
- Source code, config and other text files (`.go`, `.py`, `.ts`, `.rs`,
  `.yaml`, `.json`, `Makefile`, `LICENSE`, ...) open in the browser as a page
  with syntax highlighting and linkable line numbers (`#L12`), instead of
  downloading. Pages loading them as stylesheets or scripts, and command-line
  clients, still get the file unchanged.
- Images (PNG, JPEG, GIF, WebP, AVIF, BMP, ICO, SVG) open in a preview page
  showing the picture on a checkered background with its format, pixel size
  and file size. SVG files also get a "Code" tab for their highlighted
  source.
- A download button next to every file in directory listings, and a
  "download" link on source file pages. `?download` saves any file.

### Fixed
- In dark mode, names and punctuation in highlighted code kept the light
  palette's dark colors and were hard to read.

## [0.22.0] - 2026-10-21

### Added
- A directory whose README is rendered below its listing now gets the
  README's table of contents too.

### Changed
- The Contents menu stays open after you pick a heading, so you can jump
  between sections without reopening it. Click outside it or press Escape to
  close it.

## [0.21.0] - 2026-10-20

### Added
- Directory listings show when each file and folder was last modified, as
  relative time ("3 days ago", "last month"). Hovering shows the
  full date and time with its GMT offset. A folder shows the latest change
  anywhere inside it, counting only files the listing would show.
- Folder and file icons next to names in directory listings.
- Accent colors for links and folder icons: coral (the new default), orange,
  amber, teal, green, purple and blue (the previous look). Pick the default
  with `--accent`, `MDS_ACCENT` or `accent` in the config file. The theme
  button in the top bar now opens a menu for both the mode (auto, light,
  dark) and the accent; readers' choices are remembered per browser.

### Changed
- Names in directory listings use the normal text color and turn the accent
  color only on hover. Listings use a 14px font.

## [0.20.0] - 2026-10-17

### Added
- Download menu on markdown pages: PDF (via the print dialog), Markdown,
  standalone HTML with styles and local images inlined, and Word `.docx`,
  generated without external tools. Also reachable as `?download=md|html|docx`.
  Mermaid diagrams are included as pictures when downloading from the page
  (SVG in HTML; SVG with a PNG fallback in `.docx`).

## [0.19.1] - 2026-10-11

### Fixed
- Live reload no longer corrupts HTML pages containing letters such as `İ`:
  the reload script was inserted a few bytes before `</body>`, splitting
  whatever tag preceded it.

## [0.19.0] - 2026-10-06

### Added
- Search in directory mode: a search box in the top bar (shortcut `s`) finds
  files by name and text files by content, case-insensitively, and lists the
  matching lines with links that jump to the match. It honors `types`,
  `exclude` and `hidden`.

## [0.18.0] - 2026-10-06

### Added
- Live reload for HTML files: a served `.html` / `.htm` page reloads when a
  file next to it, or next to one of its local stylesheets, scripts or
  images, changes. The script is added while serving; `?raw` or `--no-reload`
  returns the file untouched.

### Fixed
- `mds page.html` serves the HTML file as-is instead of rendering it as
  markdown.
- Live reload works for files whose names contain spaces or non-ASCII
  characters.

## [0.17.0] - 2026-10-06

### Added
- Directories that hold an `index.html` and no README now serve it instead of
  the listing, so a static site folder (build output, coverage report) opens
  as a site. `--html-index`, `index = "html"` or `MDS_INDEX=html` makes
  `index.html` win even when a README is present.
- `?list` on a directory URL always shows its listing.

### Changed
- The `index` setting is now a mode: `"readme"` (default), `"html"` or
  `"list"`. `README.md` / `index.md` is rendered below directory listings by
  default; it used to be opt-in. `--no-index`, `index = "list"` or
  `MDS_INDEX=list` shows only the listing. Boolean values still work:
  `true` is `"readme"`, `false` is `"list"`.

### Fixed
- `index.html` files can be opened; requests for them used to redirect back
  to the directory listing.

## [0.16.0] - 2026-09-19

### Added
- `mds -` renders markdown from standard input, e.g.
  `git show HEAD~1:README.md | mds -`. Live reload is off in this mode.

## [0.15.0] - 2026-09-19

### Added
- Print stylesheet: printing or saving as PDF hides the top bar, table of
  contents and buttons, uses a light palette, shows external link URLs and
  keeps code blocks and headings from splitting across pages.

## [0.14.0] - 2026-09-16

### Added
- Theme switcher in the top bar, cycling auto → light → dark. The choice is
  stored in the browser and overrides the server's `theme` setting for that
  reader. Mermaid diagrams re-render on change.

## [0.13.0] - 2026-09-16

### Added
- `theme` setting, `--theme` flag and `MDS_THEME`: `auto` follows the system
  (default), `light` and `dark` force a palette. Applies to the page, code
  highlighting and Mermaid diagrams.

### Fixed
- Code blocks in dark mode now use the page's code background instead of
  blending into the page.

## [0.12.0] - 2026-09-16

### Added
- `mds config init` writes a commented config file with every setting at its
  default to `~/.config/mds/config.toml`. `--local` writes `./.mds.toml`,
  `--force` overwrites an existing file.

## [0.11.0] - 2026-09-16

### Added
- Table of contents: a sticky "Contents" button in the top bar opens the
  heading list on narrow screens; the sidebar stays on wide screens.
- Heading filter in the table of contents. Enter jumps to the first match;
  `t` or `/` focuses the filter, Escape clears or closes it.
- Back-to-top button after scrolling more than one screen.
- Heading anchor links (`#` on hover), smooth scrolling, and headings no
  longer hide behind the sticky top bar when following an anchor.
- The active section stays visible in a long sidebar.

### Changed
- The top bar is now sticky.

## [0.10.0] - 2026-09-16

### Added
- Table of contents built from h2–h4 headings, shown as a sticky sidebar on
  wide screens and a collapsible block at the top on narrow ones. Appears on
  documents with at least three headings; the current section is highlighted.
  Disable with `--no-toc`, `toc = false` or `MDS_TOC=false`.

## [0.9.0] - 2026-09-16

### Added
- Mermaid diagrams: fenced ```mermaid blocks are rendered in the browser,
  following the light/dark theme. The renderer is loaded from jsDelivr only on
  pages that contain a diagram; offline, the block stays as code.

## [0.8.0] - 2026-09-16

### Added
- YAML front matter is parsed and hidden from the rendered page. A `title`
  field becomes the page title, taking precedence over the first heading.

## [0.7.0] - 2026-09-16

### Changed
- `--ext` / `-e` is now `--types` / `-t`; the config key `ext` is `types` and
  `MDS_EXT` is `MDS_TYPES`. A config file still using `ext` gets a rename hint.

### Added
- `--exclude` / `-x`, config `exclude`, `MDS_EXCLUDE`: glob patterns for file
  and directory names to hide and refuse to serve. Default `.git`.
- `--hidden`, config `hidden`, `MDS_HIDDEN`: serve dot-prefixed files.
- `--open`, config `open`, `MDS_OPEN`: open the local URL in a browser after
  starting. Without a display it prints a note and continues.

## [0.6.0] - 2026-09-15

### Added
- `mds serve <path>` as the explicit form of `mds <path>`, for paths that
  share a name with a subcommand.
- A note is printed when a subcommand name also exists as a file or directory.
- Startup output lists the active configuration sources (config files,
  environment variables, flags) when any non-default source is in effect.

## [0.5.0] - 2026-09-15

### Added
- Configuration files: global `~/.config/mds/config.toml` and per-directory
  `.mds.toml`. Precedence: defaults < global < local < environment < flags.
- `mds config [dir]` shows effective settings and where each one comes from.
- `index` setting / `--index` flag: render `README.md` or `index.md` below
  directory listings.
- `MDS_EXT`, `MDS_RELOAD` and `MDS_INDEX` environment variables.

## [0.4.0] - 2026-09-15

### Added
- Syntax highlighting for fenced code blocks (chroma), with light and dark
  palettes following the system theme.

## [0.3.0] - 2026-09-15

### Added
- Live reload: pages reload automatically when the markdown file or the
  listed directory changes. Only watched paths are subscribed, so serving a
  large tree stays cheap. Disable with `--no-reload`.

## [0.2.0] - 2026-09-15

### Changed
- Default bind address is now `0.0.0.0` so other devices on the network can
  reach the server. Use `--host 127.0.0.1` for local-only.
- Startup output lists every reachable URL with its interface name.

### Added
- `MDS_HOST` and `MDS_PORT` environment variables; flags take precedence.

## [0.1.0] - 2026-09-15

### Added
- Render a single markdown file as HTML: `mds README.md`.
- Serve a directory with listings and rendered markdown: `mds ./docs`.
- `--ext` / `-e` to restrict served file types in directory mode.
- `--port` / `-p` and `--host` flags.
- GitHub Flavored Markdown (tables, task lists, strikethrough, autolinks).
- `?raw` query to view the markdown source.
- `mds update` (alias `upgrade`) to self-update from GitHub releases.
- `mds version`.
- `install.sh` installer that adds the binary to PATH.
