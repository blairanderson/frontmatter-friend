package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/blairanderson/frontmatter-friend/internal/parser"
	"github.com/blairanderson/frontmatter-friend/internal/renderer"
	"github.com/spf13/cobra"
)

var (
	format     string
	outputPath string
	fields     string
	showFile   bool
)

var rootCmd = &cobra.Command{
	Use:   "ff <directory>",
	Short: "Convert frontmatter files into tables, JSON, and more",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := args[0]

		r, ok := renderer.Get(format)
		if !ok {
			return fmt.Errorf("unknown format %q, available: %s", format, strings.Join(renderer.Formats(), ", "))
		}

		data, err := parser.ParseDir(dir)
		if err != nil {
			return err
		}

		if len(data.Files) == 0 {
			fmt.Fprintln(os.Stderr, "No frontmatter files found")
			return nil
		}

		opts := renderer.Options{
			ShowFile:   showFile,
			OutputPath: outputPath,
		}
		if fields != "" {
			opts.Fields = strings.Split(fields, ",")
		}

		return r.Render(os.Stdout, data, opts)
	},
}

func init() {
	rootCmd.Flags().StringVarP(&format, "format", "f", "terminal-table", "output format: terminal-table, terminal-json, file-table, file-json")
	rootCmd.Flags().StringVarP(&outputPath, "output", "o", "", "output file path (required for file-* formats)")
	rootCmd.Flags().StringVar(&fields, "fields", "", "comma-separated list of frontmatter fields to display")
	rootCmd.Flags().BoolVar(&showFile, "show-file", false, "include filename column")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
