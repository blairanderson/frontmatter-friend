package renderer

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/blairanderson/frontmatter-friend/internal/parser"
)

type rendererCase struct {
	name    string
	dir     string
	expect  []string // substrings that must appear in terminal-table output
	count   int      // expected row count in terminal-json output
}

var ssgCases = []rendererCase{
	{
		name:   "hugo",
		dir:    "../../testdata/ssg/hugo/content/posts",
		expect: []string{"title", "draft", "Hello World", "Getting Started", "About Frontmatter"},
		count:  3,
	},
	{
		name:   "jekyll",
		dir:    "../../testdata/ssg/jekyll",
		expect: []string{"layout", "title", "Welcome to Jekyll!", "About"},
		count:  4,
	},
	{
		name:   "astro",
		dir:    "../../testdata/ssg/astro/src/content/blog",
		expect: []string{"title", "pubDate", "First post", "Using MDX", "Markdown Style Guide"},
		count:  5,
	},
}

func TestTerminalTable_SSGs(t *testing.T) {
	tt := &TerminalTable{}
	for _, tc := range ssgCases {
		t.Run(tc.name, func(t *testing.T) {
			data := parseOrFatal(t, tc.dir)
			var buf bytes.Buffer
			if err := tt.Render(&buf, data, Options{}); err != nil {
				t.Fatalf("Render failed: %v", err)
			}
			out := buf.String()
			for _, want := range tc.expect {
				if !strings.Contains(out, want) {
					t.Errorf("table output missing %q\n---output---\n%s", want, out)
				}
			}
			assertTableShape(t, out)
		})
	}
}

func TestTerminalJSON_SSGs(t *testing.T) {
	tj := &TerminalJSON{}
	for _, tc := range ssgCases {
		t.Run(tc.name, func(t *testing.T) {
			data := parseOrFatal(t, tc.dir)
			var buf bytes.Buffer
			if err := tj.Render(&buf, data, Options{}); err != nil {
				t.Fatalf("Render failed: %v", err)
			}
			var parsed []map[string]interface{}
			if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
				t.Fatalf("invalid JSON: %v\n---output---\n%s", err, buf.String())
			}
			if len(parsed) != tc.count {
				t.Errorf("json row count: got %d, want %d", len(parsed), tc.count)
			}
		})
	}
}

func TestTerminalJSON_HugoFields(t *testing.T) {
	data := parseOrFatal(t, "../../testdata/ssg/hugo/content/posts")
	var buf bytes.Buffer
	if err := (&TerminalJSON{}).Render(&buf, data, Options{Fields: []string{"title", "draft"}}); err != nil {
		t.Fatal(err)
	}
	var parsed []map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatal(err)
	}
	for _, row := range parsed {
		if _, ok := row["title"]; !ok {
			t.Errorf("row missing title: %v", row)
		}
		if _, ok := row["date"]; ok {
			t.Errorf("row should not contain date when --fields excludes it: %v", row)
		}
	}
}

func TestTerminalTable_ShowFile_Astro(t *testing.T) {
	data := parseOrFatal(t, "../../testdata/ssg/astro/src/content/blog")
	var buf bytes.Buffer
	if err := (&TerminalTable{}).Render(&buf, data, Options{ShowFile: true, Fields: []string{"title"}}); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"| file", "using-mdx.mdx", "first-post.md"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in output:\n%s", want, out)
		}
	}
}

func parseOrFatal(t *testing.T, dir string) *parser.Result {
	t.Helper()
	res, err := parser.ParseDir(dir)
	if err != nil {
		t.Fatalf("ParseDir(%s): %v", dir, err)
	}
	return res
}

// Terminal-table format: first and last lines must be borders of `+` and `-`.
func assertTableShape(t *testing.T, out string) {
	t.Helper()
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) < 3 {
		t.Fatalf("table too short (%d lines):\n%s", len(lines), out)
	}
	for _, idx := range []int{0, len(lines) - 1} {
		line := lines[idx]
		if !strings.HasPrefix(line, "+") || !strings.HasSuffix(line, "+") {
			t.Errorf("border line malformed: %q", line)
		}
		for _, c := range line {
			if c != '+' && c != '-' {
				t.Errorf("border contains unexpected char %q: %s", c, line)
				break
			}
		}
	}
}
