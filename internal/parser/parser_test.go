package parser

import (
	"testing"
)

// Each SSG fixture was generated with the tool's default scaffold:
//   Hugo:   hugo new site + hugo new content/posts/*.md
//   Jekyll: jekyll new
//   Astro:  npm create astro@latest -- --template blog

func TestParseDir_Hugo(t *testing.T) {
	res, err := ParseDir("../../testdata/ssg/hugo/content/posts")
	if err != nil {
		t.Fatalf("ParseDir failed: %v", err)
	}
	if got, want := len(res.Files), 3; got != want {
		t.Fatalf("file count: got %d, want %d", got, want)
	}
	wantHeaders := []string{"date", "draft", "title"}
	assertHeaders(t, res.Headers, wantHeaders)

	titles := collect(res, "title")
	wantTitles := map[string]bool{
		"Hello World":       true,
		"Getting Started":   true,
		"About Frontmatter": true,
	}
	for want := range wantTitles {
		if !titles[want] {
			t.Errorf("expected title %q not found; got titles: %v", want, titles)
		}
	}

	for _, f := range res.Files {
		if v, ok := f.Fields["draft"].(bool); !ok || v != true {
			t.Errorf("%s: expected draft=true, got %v (%T)", f.Filename, f.Fields["draft"], f.Fields["draft"])
		}
	}
}

func TestParseDir_Jekyll(t *testing.T) {
	res, err := ParseDir("../../testdata/ssg/jekyll")
	if err != nil {
		t.Fatalf("ParseDir failed: %v", err)
	}
	if got, want := len(res.Files), 4; got != want {
		t.Fatalf("file count: got %d, want %d (files: %v)", got, want, fileNames(res))
	}
	assertHeaderContains(t, res.Headers, "layout", "title", "date", "categories", "permalink")

	titles := collect(res, "title")
	if !titles["Welcome to Jekyll!"] {
		t.Errorf("expected welcome post title not found; got: %v", titles)
	}
	if !titles["About"] {
		t.Errorf("expected About page not found; got: %v", titles)
	}
}

func TestParseDir_JekyllPostsOnly(t *testing.T) {
	res, err := ParseDir("../../testdata/ssg/jekyll/_posts")
	if err != nil {
		t.Fatalf("ParseDir failed: %v", err)
	}
	if got, want := len(res.Files), 1; got != want {
		t.Fatalf("file count: got %d, want %d", got, want)
	}
	post := res.Files[0]
	if got, ok := post.Fields["layout"].(string); !ok || got != "post" {
		t.Errorf("layout: got %v, want \"post\"", post.Fields["layout"])
	}
	if got, ok := post.Fields["categories"].(string); !ok || got != "jekyll update" {
		t.Errorf("categories: got %v, want \"jekyll update\"", post.Fields["categories"])
	}
}

func TestParseDir_Astro(t *testing.T) {
	res, err := ParseDir("../../testdata/ssg/astro/src/content/blog")
	if err != nil {
		t.Fatalf("ParseDir failed: %v", err)
	}
	if got, want := len(res.Files), 5; got != want {
		t.Fatalf("file count: got %d, want %d (files: %v)", got, want, fileNames(res))
	}
	assertHeaders(t, res.Headers, []string{"description", "heroImage", "pubDate", "title"})

	titles := collect(res, "title")
	for _, want := range []string{"First post", "Second post", "Third post", "Markdown Style Guide", "Using MDX"} {
		if !titles[want] {
			t.Errorf("expected title %q not found; got titles: %v", want, titles)
		}
	}

	var mdxFound bool
	for _, f := range res.Files {
		if f.Filename == "using-mdx.mdx" {
			mdxFound = true
			if v, ok := f.Fields["title"].(string); !ok || v != "Using MDX" {
				t.Errorf("using-mdx.mdx title: got %v, want \"Using MDX\"", f.Fields["title"])
			}
		}
	}
	if !mdxFound {
		t.Errorf(".mdx file not parsed; got files: %v", fileNames(res))
	}
}

func collect(res *Result, field string) map[string]bool {
	out := map[string]bool{}
	for _, f := range res.Files {
		if v, ok := f.Fields[field].(string); ok {
			out[v] = true
		}
	}
	return out
}

func fileNames(res *Result) []string {
	out := make([]string, 0, len(res.Files))
	for _, f := range res.Files {
		out = append(out, f.Filename)
	}
	return out
}

func assertHeaders(t *testing.T, got, want []string) {
	t.Helper()
	set := map[string]bool{}
	for _, h := range got {
		set[h] = true
	}
	for _, w := range want {
		if !set[w] {
			t.Errorf("expected header %q in %v", w, got)
		}
	}
	if len(got) != len(want) {
		t.Errorf("header count mismatch: got %v, want %v", got, want)
	}
}

func assertHeaderContains(t *testing.T, got []string, want ...string) {
	t.Helper()
	set := map[string]bool{}
	for _, h := range got {
		set[h] = true
	}
	for _, w := range want {
		if !set[w] {
			t.Errorf("expected header %q in %v", w, got)
		}
	}
}
