package typeset

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"

	pgpdf "github.com/npillmayer/docrender/adapter/pagelayout"
	"github.com/npillmayer/docrender/pdf"
	"github.com/npillmayer/khipu/contracts"
	"github.com/npillmayer/pagelayout"
	"github.com/npillmayer/pagelayout/content"
	paintty "github.com/npillmayer/pagelayout/paint/typography"
	prep "github.com/npillmayer/pagelayout/preparation/typography"
	"github.com/npillmayer/pagelayout/template"
	glyphot "github.com/npillmayer/typography/glyphing/adapter/opentype"
	"github.com/npillmayer/typography/render"
	renderot "github.com/npillmayer/typography/render/adapter/opentype"
)

// Options selects input files for one render. Relative option paths resolve
// against the working directory; paths inside a mapping resolve against that
// mapping's directory. The zero value is invalid: choose project or manual input
// and supply TemplateFile. An empty optional path means the input is omitted.
type Options struct {
	// PublicationDir contains tyse-project.json and its inventoried files.
	// It excludes HTMLFile, FontFile, FontsFile and CSSFile.
	PublicationDir string
	// HTMLFile is the content document in manual mode.
	HTMLFile string
	// TemplateFile is the required HTML page-template collection in either mode.
	TemplateFile string
	// FontFile selects one static TrueType face for all manual-mode text.
	// Manual mode requires exactly one of FontFile and FontsFile.
	FontFile string
	// FontsFile is a manual-mode YAML mapping of default, rule and fallback faces.
	FontsFile string
	// CSSFile supplies manual-mode content CSS after embedded head styles.
	CSSFile string
	// TemplateCSSFile supplies template CSS after embedded template styles.
	// It does not restyle the content document.
	TemplateCSSFile string
}

// Summary counts the output of a successful render. Failed renders return its
// zero value, even if some pages were painted before the failure.
type Summary struct {
	// Pages is the number of serialized PDF pages.
	Pages int
	// Glyphs counts painted glyph occurrences, not characters or unique glyph IDs.
	Glyphs int
}

// Render returns a complete PDF and its Summary. It requires a nonnil context
// and valid Options. On any failure it returns nil bytes, a zero Summary and an
// error with stage/source context where available. It writes no files and performs no output
// alias check; use [RenderFile] to publish directly to a protected destination.
//
// Input handles and preparation sessions are closed by the render. Selected
// font bytes remain live through painting; the returned bytes belong to the caller.
// Cancellation is observed at the underlying services' boundaries and between
// stages; synchronous layout calls are not made preemptible by this wrapper.
func Render(ctx context.Context, opts Options) ([]byte, Summary, error) {
	return renderDocument(ctx, opts, "")
}

// renderDocument validates options and captures inputs before running layout.
// A nonempty destination enables input-alias checks, including the full project
// inventory. The mapping is parsed once for both protection and font loading.
func renderDocument(ctx context.Context, opts Options, destination string) (data []byte, summary Summary, err error) {
	defer func() {
		if err != nil {
			data = nil
			summary = Summary{}
		}
	}()
	if ctx == nil {
		return nil, summary, fmt.Errorf("typeset: context required")
	}
	if err := ctx.Err(); err != nil {
		return nil, summary, err
	}
	in, err := loadInputs(ctx, opts, destination)
	if err != nil {
		return nil, summary, err
	}
	return renderLoaded(ctx, in)
}

// renderLoaded consumes captured HTML/templates and either verified project font
// resources or explicit manual font paths. Project paths are never reopened here.
func renderLoaded(ctx context.Context, in *documentInputs) (data []byte, summary Summary, err error) {
	defer func() {
		if err != nil {
			data = nil
			summary = Summary{}
		}
	}()
	if err := ctx.Err(); err != nil {
		return nil, summary, err
	}
	source, err := content.Load(bytes.NewReader(in.html), in.contentOptions)
	if err != nil {
		return nil, summary, fmt.Errorf("content %q: %w", in.contentOptions.SourceName, err)
	}
	catalog, err := template.Load(bytes.NewReader(in.pages), in.templateOptions)
	if err != nil {
		return nil, summary, fmt.Errorf("template %q: %w", in.templateOptions.SourceName, err)
	}
	plan, err := pagelayout.Plan(source)
	if err != nil {
		return nil, summary, fmt.Errorf("plan %q: %w", in.contentOptions.SourceName, err)
	}
	if err := ctx.Err(); err != nil {
		return nil, summary, err
	}
	mapper, err := in.mapping.loadResources(ctx, in.resources)
	if err != nil {
		if in.fontsName != "" {
			return nil, summary, fmt.Errorf("font mapping %q: %w", in.fontsName, err)
		}
		return nil, summary, fmt.Errorf("font selection: %w", err)
	}
	backend, err := prep.New(prep.Config{
		Resolver:  mapper,
		NewShaper: func() (contracts.StreamingShaper, error) { return glyphot.NewStream(64) },
	})
	if err != nil {
		return nil, summary, fmt.Errorf("preparation services: %w", err)
	}
	prepared, session, err := content.Prepare(source, backend)
	if err != nil {
		return nil, summary, fmt.Errorf("prepare %q: %w", in.contentOptions.SourceName, err)
	}
	closed := false
	defer func() {
		if !closed {
			if closeErr := session.Close(); closeErr != nil {
				err = errors.Join(err, fmt.Errorf("close preparation: %w", closeErr))
			}
		}
	}()
	if err := ctx.Err(); err != nil {
		return nil, summary, err
	}
	run, err := pagelayout.NewPagination(pagelayout.PaginationConfig{
		Plan: plan, Catalog: catalog, Prepared: prepared, Session: session,
		Fitter: prep.FittingAdapter(),
	})
	if err != nil {
		return nil, summary, fmt.Errorf("pagination setup: %w", err)
	}
	selected, err := run.Paginate(ctx, run.InitialState())
	if err != nil {
		return nil, summary, fmt.Errorf("paginate %q: %w", in.contentOptions.SourceName, err)
	}
	if !selected.Complete() {
		return nil, summary, fmt.Errorf("pagination incomplete at span %d: outcome %v",
			selected.State().Info().Span, selected.LastSearch().Outcome())
	}
	// Frozen selected pages retain the font resources needed after preparation closes.
	err = session.Close()
	closed = true
	if err != nil {
		return nil, summary, fmt.Errorf("close preparation: %w", err)
	}
	var document pdf.Document
	orderer := renderot.New()
	for _, span := range selected.Spans() {
		_, err := span.Selected().Shipout(ctx, func(selectedPage *pagelayout.Page) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			info := selectedPage.Info()
			// Page geometry uses CSS pixels; PDF pages use 72-per-inch big points.
			// The paint adapter handles its own coordinates, so convert only the sheet.
			page, err := document.AddPage(.75*float64(info.Width), .75*float64(info.Height))
			if err != nil {
				return fmt.Errorf("PDF page %d: %w", selectedPage.Number(), err)
			}
			err = paintty.WalkPage(ctx, selectedPage, orderer, pgpdf.PDFDecorations(page),
				func(fragment *render.FragmentResult, glyphs render.IndexRange, x, y float64) error {
					if err := page.PaintFragmentGlyphs(fragment, glyphs, x, y); err != nil {
						return err
					}
					summary.Glyphs += glyphs.End - glyphs.Start
					return nil
				})
			if err != nil {
				return fmt.Errorf("paint page %d: %w", selectedPage.Number(), err)
			}
			summary.Pages++
			return nil
		})
		if err != nil {
			return nil, summary, fmt.Errorf("deliver pages: %w", err)
		}
	}
	if summary.Pages == 0 {
		return nil, summary, fmt.Errorf("pagination produced no pages")
	}
	if err := ctx.Err(); err != nil {
		return nil, summary, err
	}
	var output bytes.Buffer
	if _, err := document.WriteTo(&output); err != nil {
		return nil, summary, fmt.Errorf("serialize PDF: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return nil, summary, err
	}
	return output.Bytes(), summary, nil
}

// readInput reads an explicit manual/template file and preserves its stage label
// and underlying filesystem error for callers using errors.Is.
func readInput(stage, path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s %q: %w", stage, path, err)
	}
	return data, nil
}
