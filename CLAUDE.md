# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**frontmatter-friend** is a CLI tool that reads directories of frontmatter files (Markdown, HTML, etc.) and outputs the frontmatter data in multiple formats. Works with content from any static site generator (Hugo, Jekyll, Astro, 11ty, etc.) or any directory of files with YAML/TOML/JSON frontmatter. Inspired by [terminal-table](https://github.com/tj/terminal-table) for ASCII table rendering.

## Architecture

Go CLI built with Cobra. Three core packages:

- **`internal/parser`** — walks a directory, extracts frontmatter from files using `adrg/frontmatter`, returns `Result` with `[]FileData` and unified `Headers`
- **`internal/renderer`** — `Renderer` interface with format registry. Each format implements `Render(w io.Writer, data *Result, opts Options)`
- **`internal/cmd`** — Cobra root command, wires parser to renderer

### Output Formats

| Format | Target | Description |
|--------|--------|-------------|
| `terminal-table` | stdout | ASCII table with `+`/`-`/`|` borders (default) |
| `terminal-json` | stdout | Pretty-printed JSON |
| `file-table` | file | ASCII table written to `--output` path |
| `file-json` | file | JSON written to `--output` path |

### terminal-table format spec

Must match terminal-table gem's exact output:
```
+-------+--------+
| Word  | Number |
+-------+--------+
| One   |      1 |
| Two   |      2 |
+-------+--------+
```
- Cells padded with 1 space on each side
- Column widths auto-calculated from content
- `+` at intersections, `-` for horizontal borders, `|` for vertical borders

## Development Commands

```bash
# Build (binary is named `ff`)
go build -o ff ./cmd/frontmatter-friend

# Run against test fixtures
./ff testdata/
./ff testdata/ --format=terminal-json
./ff testdata/ --show-file --fields=title,draft

# Run tests
go test ./...

# Tidy dependencies
go mod tidy
```

## Conventions

- New output formats: add a struct implementing `Renderer` interface, register in `renderer.go` registry map
- Parser supports `.md`, `.mdx`, `.html`, `.htm`, `.markdown` extensions
- The `testdata/` directory contains sample frontmatter files for manual testing
- ASCII output must match terminal-table's exact character formatting
