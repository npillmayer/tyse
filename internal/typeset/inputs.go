package typeset

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/npillmayer/pagelayout/content"
	"github.com/npillmayer/pagelayout/template"
	"github.com/npillmayer/typography/fontresource"
	"github.com/npillmayer/tyse/internal/publication"
)

// documentInputs owns the data consumed by one layout run. Project font resources
// contain verified bytes; a nil resources map selects manual path loading.
// Retaining project also keeps the untouched manifest and inventory evidence.
type documentInputs struct {
	html, pages     []byte
	contentOptions  content.LoadOptions
	templateOptions template.LoadOptions
	mapping         fontMapping
	fontsName       string
	resources       map[string]*fontresource.Resource
	project         *publication.Snapshot
}

// loadInputs enforces the two input modes, checks an optional output destination,
// and captures content/template inputs. ctx has already been checked by Render.
func loadInputs(ctx context.Context, opts Options, destination string) (*documentInputs, error) {
	if opts.TemplateFile == "" {
		return nil, fmt.Errorf("typeset: template file required")
	}
	in := &documentInputs{templateOptions: template.LoadOptions{SourceName: opts.TemplateFile}}
	if opts.PublicationDir != "" {
		if opts.HTMLFile != "" || opts.FontFile != "" || opts.FontsFile != "" || opts.CSSFile != "" {
			return nil, fmt.Errorf("typeset: PublicationDir excludes HTMLFile, FontFile, FontsFile and CSSFile")
		}
		project, err := publication.Load(ctx, opts.PublicationDir)
		if err != nil {
			return nil, err
		}
		in.project = project
		if destination != "" {
			inputs := append(project.Inputs(), opts.TemplateFile, opts.TemplateCSSFile)
			if err := checkDestination(destination, inputs); err != nil {
				return nil, err
			}
			info, _ := os.Stat(destination)
			if project.Aliases(info) {
				return nil, fmt.Errorf("%w: output %q aliases retained project input", ErrOutputAliasesInput, destination)
			}
		}
		if err := in.loadProject(ctx); err != nil {
			return nil, fmt.Errorf("publication %q generation %q: %w", opts.PublicationDir, project.Descriptor.Generation, err)
		}
	} else {
		if opts.HTMLFile == "" {
			return nil, fmt.Errorf("typeset: HTML file or publication directory required")
		}
		if (opts.FontFile == "") == (opts.FontsFile == "") {
			return nil, fmt.Errorf("typeset: select exactly one of FontFile or FontsFile")
		}
		in.mapping = fontMapping{Default: opts.FontFile}
		in.fontsName = opts.FontsFile
		var err error
		if opts.FontsFile != "" {
			in.mapping, err = readFontMapping(opts.FontsFile)
			if err != nil {
				return nil, err
			}
		}
		if destination != "" {
			inputs := []string{opts.HTMLFile, opts.TemplateFile, opts.FontsFile, opts.CSSFile, opts.TemplateCSSFile}
			if err := checkDestination(destination, append(inputs, in.mapping.paths()...)); err != nil {
				return nil, err
			}
		}
		in.html, err = readInput("content", opts.HTMLFile)
		if err != nil {
			return nil, err
		}
		in.contentOptions = content.LoadOptions{SourceName: opts.HTMLFile}
		if opts.CSSFile != "" {
			css, err := readInput("content CSS", opts.CSSFile)
			if err != nil {
				return nil, err
			}
			in.contentOptions.Stylesheets = []content.Stylesheet{{SourceName: opts.CSSFile, CSS: string(css)}}
		}
	}
	var err error
	in.pages, err = readInput("template", opts.TemplateFile)
	if err != nil {
		return nil, err
	}
	if opts.TemplateCSSFile != "" {
		css, err := readInput("template CSS", opts.TemplateCSSFile)
		if err != nil {
			return nil, err
		}
		in.templateOptions.Stylesheets = []template.Stylesheet{{SourceName: opts.TemplateCSSFile, CSS: string(css)}}
	}
	return in, ctx.Err()
}

// loadProject converts verified snapshots to loader inputs without reopening the
// filesystem. The mapping resolver requires every font, including unused entries,
// to be present in the inventory. CSS retains the descriptor's supplied order.
func (in *documentInputs) loadProject(ctx context.Context) error {
	p := in.project
	d := p.Descriptor
	read := func(name string) ([]byte, error) {
		r, err := p.Open(name)
		if err != nil {
			return nil, err
		}
		return io.ReadAll(r)
	}
	var err error
	in.html, err = read(d.HTML)
	if err != nil {
		return err
	}
	in.contentOptions = content.LoadOptions{SourceName: p.SourceName(d.HTML)}
	for _, name := range d.Styles {
		data, err := read(name)
		if err != nil {
			return err
		}
		in.contentOptions.Stylesheets = append(in.contentOptions.Stylesheets,
			content.Stylesheet{SourceName: p.SourceName(name), CSS: string(data)})
	}
	data, err := read(d.Fonts)
	if err != nil {
		return err
	}
	in.fontsName = p.SourceName(d.Fonts)
	in.mapping, err = parseFontMapping(data, in.fontsName, func(ref string) (string, error) {
		return p.FontPath(d.Fonts, ref)
	})
	if err != nil {
		return err
	}
	in.resources = make(map[string]*fontresource.Resource)
	for _, name := range in.mapping.paths() {
		if err := ctx.Err(); err != nil {
			return err
		}
		if in.resources[name] != nil {
			continue
		}
		r, err := p.Open(name)
		if err != nil {
			return err
		}
		// Identity uses the portable path and verified bytes, not installation
		// paths or generation IDs. Relocation does not change font identity.
		resource, err := fontresource.Read(r, fontresource.Origin{Provider: "project", Location: name})
		if err != nil {
			return fmt.Errorf("font %q: %w", name, err)
		}
		in.resources[name] = resource
	}
	return nil
}
