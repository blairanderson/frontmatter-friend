package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/adrg/frontmatter"
)

// FileData holds the parsed frontmatter from a single file.
type FileData struct {
	Filename string
	Fields   map[string]interface{}
}

// Result holds all parsed files and the union of all frontmatter keys.
type Result struct {
	Files   []FileData
	Headers []string
}

var supportedExtensions = map[string]bool{
	".md":        true,
	".mdx":       true,
	".html":      true,
	".htm":       true,
	".markdown":  true,
}

// ParseDir walks a directory and extracts frontmatter from supported files.
func ParseDir(dir string) (*Result, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("cannot access %s: %w", dir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", dir)
	}

	var files []FileData
	headerSet := map[string]bool{}

	err = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if !supportedExtensions[ext] {
			return nil
		}

		fd, err := parseFile(path, dir)
		if err != nil {
			return nil // skip files that fail to parse
		}
		if len(fd.Fields) == 0 {
			return nil
		}

		for k := range fd.Fields {
			headerSet[k] = true
		}
		files = append(files, fd)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("error walking directory: %w", err)
	}

	headers := make([]string, 0, len(headerSet))
	for k := range headerSet {
		headers = append(headers, k)
	}
	sort.Strings(headers)

	return &Result{Files: files, Headers: headers}, nil
}

func parseFile(path, baseDir string) (FileData, error) {
	f, err := os.Open(path)
	if err != nil {
		return FileData{}, err
	}
	defer f.Close()

	var matter map[string]interface{}
	_, err = frontmatter.Parse(f, &matter)
	if err != nil {
		return FileData{}, err
	}

	rel, _ := filepath.Rel(baseDir, path)
	return FileData{
		Filename: rel,
		Fields:   matter,
	}, nil
}
