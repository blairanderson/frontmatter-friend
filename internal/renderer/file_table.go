package renderer

import (
	"fmt"
	"io"
	"os"

	"github.com/blairanderson/frontmatter-friend/internal/parser"
)

// FileTable writes an ASCII table to a file.
type FileTable struct{}

func (ft *FileTable) Render(w io.Writer, data *parser.Result, opts Options) error {
	if opts.OutputPath == "" {
		return fmt.Errorf("file-table format requires --output flag")
	}

	f, err := os.Create(opts.OutputPath)
	if err != nil {
		return fmt.Errorf("cannot create output file: %w", err)
	}
	defer f.Close()

	tt := &TerminalTable{}
	if err := tt.Render(f, data, opts); err != nil {
		return err
	}

	fmt.Fprintf(w, "Written to %s\n", opts.OutputPath)
	return nil
}
