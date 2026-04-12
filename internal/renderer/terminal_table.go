package renderer

import (
	"fmt"
	"io"
	"strings"

	"github.com/blairanderson/frontmatter-friend/internal/parser"
)

// TerminalTable renders data as an ASCII table matching terminal-table format.
type TerminalTable struct{}

func (t *TerminalTable) Render(w io.Writer, data *parser.Result, opts Options) error {
	headers, rows := prepareData(data, opts)
	if len(headers) == 0 {
		return nil
	}

	widths := calcWidths(headers, rows)
	border := buildBorder(widths)

	fmt.Fprintln(w, border)
	fmt.Fprintln(w, buildRow(headers, widths))
	fmt.Fprintln(w, border)
	for _, row := range rows {
		fmt.Fprintln(w, buildRow(row, widths))
	}
	fmt.Fprintln(w, border)

	return nil
}

func prepareData(data *parser.Result, opts Options) ([]string, [][]string) {
	headers := data.Headers
	if len(opts.Fields) > 0 {
		headers = opts.Fields
	}

	cols := make([]string, 0, len(headers)+1)
	if opts.ShowFile {
		cols = append(cols, "file")
	}
	cols = append(cols, headers...)

	rows := make([][]string, 0, len(data.Files))
	for _, f := range data.Files {
		row := make([]string, 0, len(cols))
		if opts.ShowFile {
			row = append(row, f.Filename)
		}
		for _, h := range headers {
			val := ""
			if v, ok := f.Fields[h]; ok {
				val = fmt.Sprintf("%v", v)
			}
			row = append(row, val)
		}
		rows = append(rows, row)
	}

	return cols, rows
}

func calcWidths(headers []string, rows [][]string) []int {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if i < len(widths) && len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}
	return widths
}

func buildBorder(widths []int) string {
	var b strings.Builder
	b.WriteByte('+')
	for _, w := range widths {
		b.WriteString(strings.Repeat("-", w+2))
		b.WriteByte('+')
	}
	return b.String()
}

func buildRow(cells []string, widths []int) string {
	var b strings.Builder
	b.WriteByte('|')
	for i, cell := range cells {
		w := widths[i]
		b.WriteByte(' ')
		b.WriteString(cell)
		b.WriteString(strings.Repeat(" ", w-len(cell)))
		b.WriteString(" |")
	}
	return b.String()
}
