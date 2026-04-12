# frontmatter-friend

A CLI tool (`ff`) that reads directories of frontmatter files and outputs the data as ASCII tables or JSON. Works with any static site generator — Hugo, Jekyll, Astro, 11ty — or any directory of Markdown/HTML files with YAML, TOML, or JSON frontmatter.

Inspired by the [terminal-table](https://github.com/tj/terminal-table) Ruby gem for its exact ASCII table formatting.

## Install

```bash
go install github.com/blairanderson/frontmatter-friend/cmd/frontmatter-friend@latest
mv "$(go env GOPATH)/bin/frontmatter-friend" "$(go env GOPATH)/bin/ff"
```

Or build locally:

```bash
git clone https://github.com/blairanderson/frontmatter-friend
cd frontmatter-friend
go build -o ff ./cmd/frontmatter-friend
```

## Quick start

```bash
ff content/posts/
```

```
+---------------------------+-------+------------+
| title                     | draft | date       |
+---------------------------+-------+------------+
| Hello World               | false | 2024-01-15 |
| Getting Started with Hugo | true  | 2024-02-20 |
| Terminal Tables           | false | 2024-03-10 |
+---------------------------+-------+------------+
```

## Usage

```
Convert frontmatter files into tables, JSON, and more

Usage:
  ff <directory> [flags]

Flags:
      --fields string   comma-separated list of frontmatter fields to display
  -f, --format string   output format: terminal-table, terminal-json, file-table, file-json (default "terminal-table")
  -h, --help            help for ff
  -o, --output string   output file path (required for file-* formats)
      --show-file       include filename column
```

## Output formats

| Format           | Target | Description                                      |
| ---------------- | ------ | ------------------------------------------------ |
| `terminal-table` | stdout | ASCII table with `+`/`-`/`\|` borders (default) |
| `terminal-json`  | stdout | Pretty-printed JSON                              |
| `file-table`     | file   | ASCII table written to `--output` path           |
| `file-json`      | file   | JSON written to `--output` path                  |

## Examples

Pick specific fields:

```bash
ff content/posts/ --fields=title,date,draft
```

Pretty-printed JSON:

```bash
ff content/posts/ --format=terminal-json --fields=title,date
```

```json
[
  {
    "date": "2024-01-15",
    "title": "Hello World"
  },
  {
    "date": "2024-02-20",
    "title": "Getting Started with Hugo"
  }
]
```

Include the filename column:

```bash
ff content/posts/ --show-file --fields=title,draft
```

Write a table to disk:

```bash
ff content/posts/ --format=file-table --output=posts.txt
```

Write JSON to disk:

```bash
ff content/posts/ --format=file-json --output=posts.json
```

## Supported files

Parser walks the directory and extracts frontmatter from:

- `.md`
- `.mdx`
- `.markdown`
- `.html`
- `.htm`

Frontmatter can be YAML (`---`), TOML (`+++`), or JSON (`{...}`).

## Contributing

See [CLAUDE.md](CLAUDE.md) for architecture notes and conventions, and [BUILD.md](BUILD.md) for distribution options.
