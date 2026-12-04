// Package cli supplies the urfave/cli v3 entry point without process-global exits.
package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/npillmayer/tyse/internal/typeset"
	u "github.com/urfave/cli/v3"
)

// Run accepts argv including the executable name. Help/version use stdout;
// results and errors use stderr. Exit codes: 0 success, 2 usage, 1 processing,
// 130 cancellation. Each invocation owns a fresh command and service graph.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	var help bytes.Buffer
	processing := false
	cmd := &u.Command{
		Name: "tyse", Version: "0.1.0",
		Usage: "Typeset one HTML document into a PDF",
		Description: "Single-document milestone: explicit local files and one static TrueType font. " +
			"Content must use hyphens:none. Hugo publication manifests are not yet supported.",
		Writer: &help, ErrWriter: &help,
		ExitErrHandler: func(context.Context, *u.Command, error) {},
		Flags: []u.Flag{
			&u.StringFlag{Name: "html", Required: true, Usage: "HTML content file"},
			&u.StringFlag{Name: "template", Required: true, Usage: "HTML page-template collection"},
			&u.StringFlag{Name: "font", Required: true, Usage: "Explicit local static TrueType font"},
			&u.StringFlag{Name: "output", Aliases: []string{"o"}, Required: true, Usage: "Output PDF path (parent directory must exist)"},
			&u.StringFlag{Name: "css", Usage: "Additional content CSS file"},
			&u.StringFlag{Name: "template-css", Usage: "Additional template CSS file"},
		},
		Action: func(ctx context.Context, cmd *u.Command) error {
			if cmd.Args().Len() != 0 {
				return fmt.Errorf("unexpected positional arguments; use --html for one content document")
			}
			for _, name := range []string{"html", "template", "font", "output"} {
				if cmd.String(name) == "" {
					return fmt.Errorf("--%s must not be empty", name)
				}
			}
			output := cmd.String("output")
			if output == "-" {
				return fmt.Errorf("--output requires a file path; PDF output to stdout is not supported")
			}
			opts := typeset.Options{
				HTMLFile: cmd.String("html"), TemplateFile: cmd.String("template"),
				FontFile: cmd.String("font"), CSSFile: cmd.String("css"),
				TemplateCSSFile: cmd.String("template-css"),
			}
			if err := checkDestination(output, opts); err != nil {
				return err
			}
			processing = true
			data, summary, err := typeset.Render(ctx, opts)
			if err != nil {
				return err
			}
			if err := typeset.WriteFile(ctx, output, data); err != nil {
				return err
			}
			_, err = fmt.Fprintf(stderr, "Wrote %s: %d pages, %d glyphs\n", output, summary.Pages, summary.Glyphs)
			return err
		},
	}
	if ctx == nil {
		fmt.Fprintln(stderr, "tyse: context required")
		return 1
	}
	err := cmd.Run(ctx, args)
	if err == nil {
		if _, err := io.Copy(stdout, &help); err != nil {
			fmt.Fprintf(stderr, "tyse: help output: %v\n", err)
			return 1
		}
		return 0
	}
	fmt.Fprintf(stderr, "tyse: %v\n", err)
	if errors.Is(err, context.Canceled) {
		return 130
	}
	if !processing {
		return 2
	}
	return 1
}

// Reject accidental replacement of an input, including hard-link aliases.
func checkDestination(destination string, opts typeset.Options) error {
	out, err := filepath.Abs(destination)
	if err != nil {
		return err
	}
	outInfo, _ := os.Stat(out)
	for _, input := range []string{opts.HTMLFile, opts.TemplateFile, opts.FontFile, opts.CSSFile, opts.TemplateCSSFile} {
		if input == "" {
			continue
		}
		path, err := filepath.Abs(input)
		if err != nil {
			return err
		}
		info, _ := os.Stat(path)
		if path == out || (outInfo != nil && info != nil && os.SameFile(outInfo, info)) {
			return fmt.Errorf("output %q aliases input %q", destination, input)
		}
	}
	return nil
}
