package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/npillmayer/tyse/internal/typeset"
	u "github.com/urfave/cli/v3"
)

// Run executes one CLI invocation and returns its exit code without calling
// os.Exit. args must include the executable name as its first element. ctx must
// be nonnil, and stdout and stderr must be usable writers; Run does not close them.
//
// Help and version text use stdout. Completion messages and errors use stderr.
// The codes are 0 for success, 2 for usage or output-alias errors, 1 for processing
// or output errors, and 130 for context cancellation. A nil context returns 1.
// Each invocation creates a fresh command; callers own signal handling and any
// synchronization needed by shared writers.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	var help bytes.Buffer
	// Parsing/action validation errors are usage errors until rendering starts.
	processing := false
	cmd := &u.Command{
		Name: "tyse", Version: "0.1.0",
		Usage: "Typeset a prepared project or an HTML document into a PDF",
		Description: "Render a prepared project with tyse-project.json, or explicit local files. " +
			"Static TrueType fonts and hyphens:none content are currently required.",
		Writer: &help, ErrWriter: &help,
		// Return all errors through Run rather than the framework's exit handler.
		ExitErrHandler: func(context.Context, *u.Command, error) {},
		Flags: []u.Flag{
			&u.StringFlag{Name: "publication", Usage: "Prepared project directory containing tyse-project.json"},
			&u.StringFlag{Name: "html", Usage: "HTML content file (manual mode)"},
			&u.StringFlag{Name: "template", Required: true, Usage: "HTML page-template collection"},
			&u.StringFlag{Name: "output", Aliases: []string{"o"}, Required: true, Usage: "Output PDF path (parent directory must exist)"},
			&u.StringFlag{Name: "css", Usage: "Additional content CSS file"},
			&u.StringFlag{Name: "template-css", Usage: "Additional template CSS file"},
		},
		MutuallyExclusiveFlags: []u.MutuallyExclusiveFlags{{
			Flags: [][]u.Flag{
				{&u.StringFlag{Name: "font", Usage: "Explicit local static TrueType font (alternative to --fonts)"}},
				{&u.StringFlag{Name: "fonts", Usage: "YAML font mapping in tytui's format (alternative to --font)"}},
			},
		}},
		Action: func(ctx context.Context, cmd *u.Command) error {
			if cmd.Args().Len() != 0 {
				return fmt.Errorf("unexpected positional arguments; use --publication or --html")
			}
			for _, name := range []string{"template", "output"} {
				if cmd.String(name) == "" {
					return fmt.Errorf("--%s must not be empty", name)
				}
			}
			for _, name := range []string{"publication", "html", "font", "fonts"} {
				if cmd.IsSet(name) && cmd.String(name) == "" {
					return fmt.Errorf("--%s must not be empty", name)
				}
			}
			if cmd.IsSet("publication") {
				for _, name := range []string{"html", "font", "fonts", "css"} {
					if cmd.IsSet(name) {
						return fmt.Errorf("--publication cannot be combined with --%s", name)
					}
				}
			} else {
				if !cmd.IsSet("html") {
					return fmt.Errorf("select --publication or --html")
				}
				if cmd.IsSet("font") == cmd.IsSet("fonts") {
					return fmt.Errorf("manual --html mode requires exactly one of --font or --fonts")
				}
			}
			output := cmd.String("output")
			if output == "-" {
				return fmt.Errorf("--output requires a file path; PDF output to stdout is not supported")
			}
			opts := typeset.Options{
				PublicationDir: cmd.String("publication"),
				HTMLFile:       cmd.String("html"), TemplateFile: cmd.String("template"),
				FontFile: cmd.String("font"), FontsFile: cmd.String("fonts"),
				CSSFile:         cmd.String("css"),
				TemplateCSSFile: cmd.String("template-css"),
			}
			processing = true
			summary, err := typeset.RenderFile(ctx, opts, output)
			if err != nil {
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
	if !processing || errors.Is(err, typeset.ErrOutputAliasesInput) {
		return 2
	}
	return 1
}
