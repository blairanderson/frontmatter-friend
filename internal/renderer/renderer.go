package renderer

import (
	"io"

	"github.com/blairanderson/frontmatter-friend/internal/parser"
)

// Options configures rendering behavior.
type Options struct {
	Fields     []string // specific fields to display (empty = all)
	ShowFile   bool     // include filename column
	OutputPath string   // for file-based renderers
}

// Renderer outputs parsed frontmatter data.
type Renderer interface {
	Render(w io.Writer, data *parser.Result, opts Options) error
}

// Get returns a renderer by format name.
func Get(format string) (Renderer, bool) {
	r, ok := registry[format]
	return r, ok
}

// Formats returns all registered format names.
func Formats() []string {
	names := make([]string, 0, len(registry))
	for k := range registry {
		names = append(names, k)
	}
	return names
}

var registry = map[string]Renderer{
	"terminal-table": &TerminalTable{},
	"terminal-json":  &TerminalJSON{},
	"file-table":     &FileTable{},
	"file-json":      &FileJSON{},
}
