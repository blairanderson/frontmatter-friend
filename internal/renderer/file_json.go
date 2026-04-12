package renderer

import (
	"fmt"
	"io"
	"os"

	"github.com/blairanderson/frontmatter-friend/internal/parser"
)

// FileJSON writes JSON to a file.
type FileJSON struct{}

func (fj *FileJSON) Render(w io.Writer, data *parser.Result, opts Options) error {
	if opts.OutputPath == "" {
		return fmt.Errorf("file-json format requires --output flag")
	}

	f, err := os.Create(opts.OutputPath)
	if err != nil {
		return fmt.Errorf("cannot create output file: %w", err)
	}
	defer f.Close()

	tj := &TerminalJSON{}
	if err := tj.Render(f, data, opts); err != nil {
		return err
	}

	fmt.Fprintf(w, "Written to %s\n", opts.OutputPath)
	return nil
}
