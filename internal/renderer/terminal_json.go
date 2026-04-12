package renderer

import (
	"encoding/json"
	"io"

	"github.com/blairanderson/frontmatter-friend/internal/parser"
)

// TerminalJSON renders data as pretty-printed JSON to stdout.
type TerminalJSON struct{}

func (t *TerminalJSON) Render(w io.Writer, data *parser.Result, opts Options) error {
	output := make([]map[string]interface{}, 0, len(data.Files))

	headers := data.Headers
	if len(opts.Fields) > 0 {
		headers = opts.Fields
	}

	for _, f := range data.Files {
		entry := make(map[string]interface{})
		if opts.ShowFile {
			entry["file"] = f.Filename
		}
		for _, h := range headers {
			if v, ok := f.Fields[h]; ok {
				entry[h] = v
			}
		}
		output = append(output, entry)
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(output)
}
