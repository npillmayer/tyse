// Package typeset wires the concrete HTML, OpenType, pagination and PDF services.
// Reusable layout and rendering algorithms remain in the sibling modules.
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

// Options names exact local files, relative to the invocation directory.
// TemplateFile is required. Select PublicationDir, or HTMLFile with exactly
// one of FontFile or FontsFile (tytui's YAML mapping). PublicationDir excludes
// manual HTML/font/content-CSS inputs. Paths in a mapping are relative to it.
// Each optional CSS file follows its input's embedded styles. Linked
// resources are not fetched. Content currently requires hyphens:none.
type Options struct {
	PublicationDir                   string
	HTMLFile, TemplateFile, FontFile string
	FontsFile                        string
	CSSFile, TemplateCSSFile         string
}

// Summary describes a complete serialized document. Failed renders return zero.
type Summary struct {
	Pages, Glyphs int
}

// Render returns complete PDF bytes, or no bytes and a zero summary on failure.
// It closes preparation before painting, while retaining the selected fonts.
// Cancellation is observed at the underlying services' boundaries and between
// stages; synchronous layout calls are not made preemptible by this wrapper.
func Render(ctx context.Context, opts Options) ([]byte, Summary, error) {
	return renderDocument(ctx, opts, "")
}

// destination, when nonempty, is checked against the exact mapping and font
// paths read by this render. The mapping is parsed once for validation/loading.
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

// All project inputs, including the font programs, have been captured before
// this stage. Layout and painting never reopen the project files.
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

func readInput(stage, path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s %q: %w", stage, path, err)
	}
	return data, nil
}
