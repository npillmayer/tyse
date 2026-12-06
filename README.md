# TySE

TySE is an opinionated typesetting CLI. It renders a prepared project or one local
HTML document and an HTML page-template collection into one PDF, using explicit
OpenType fonts and `urfave/cli` v3.

TySE assembles the sibling typesetting modules, choosing their concrete services
and application policies. Fonts and shaping use `opentype` through the
`typography` adapters; pagination uses `pagelayout`; PDF output uses `docrender`.
Reusable functionality and changes to those libraries belong in their owning
modules and are handled separately.

## Run the single-document milestone

Use Go 1.27.4 or newer, with the sibling checkouts referenced in [go.mod](go.mod).
From this directory:

```sh
go build -o bin/tyse ./cmd/tyse
mkdir -p output/pdf
bin/tyse --html examples/content.html --template examples/pages.html \
  --font ../opentype/testdata/fonts/GentiumPlus-R.ttf \
  --output output/pdf/milestone-1.pdf
bin/tyse --help
```

The example produces two 480 × 660 bp pages. It exercises actual OpenType
shaping, selected pages, a continued container, an inline panel and colored text.
The fixtures are adapted from `tytui/demo`; the font remains in the sibling
OpenType checkout, with its [SIL Open Font License](../opentype/testdata/fonts/OFL.txt).
No system font discovery or network resource loading occurs.

| Option | Meaning |
| --- | --- |
| `--publication DIR` | Prepared project containing `tyse-project.json`; excludes manual content/font flags. |
| `--html FILE` | Single HTML document in manual mode, instead of `--publication`. |
| `--template FILE` | Required page-template collection, opened at exactly this path. |
| `--font FILE` | Single explicit font; mutually exclusive with `--fonts`. |
| `--fonts FILE` | YAML mapping of default, style rules and fallback fonts, in tytui's format; mutually exclusive with `--font`. |
| `--output FILE`, `-o FILE` | Required PDF destination; the parent directory must exist. |
| `--css FILE` | Optional additional content stylesheet, after embedded styles. |
| `--template-css FILE` | Optional additional template stylesheet, after embedded styles. |

Manual mode requires exactly one of `--font` and `--fonts`. All selected fonts must be
compatible with the OpenType loader and docrender's static TrueType profile.
CLI paths are relative to the invocation directory; paths inside a font mapping
are relative to that YAML file's directory. Linked stylesheet elements are
rejected: use typesetter-ready HTML and supply CSS explicitly. Content must use `hyphens:none`;
unsupported policies and other library profile violations fail with stage/source
diagnostics. Authored `break-before:page` is honored. The paginator determines
the actual page count; the application does not impose a two-page limit.

Help/version use stdout. Completion and errors use stderr. Exit codes are 0 for
success, 2 for invalid arguments, 1 for processing/output failure, and 130 for
cancellation. Ctrl+C is observed at the pipeline's supported cancellation
boundaries; synchronous layout is not forcibly interrupted.

Output is serialized completely before a neighboring temporary file is renamed
over the destination. Input paths cannot also be the output, including the font
mapping, every referenced font and hard-link aliases. Failed rendering, writing
or publication preserves an existing PDF.
New output files use private permissions (0600). Output to stdout is not supported.

The headless integration is [internal/typeset](internal/typeset/render.go):
`Render` returns complete PDF bytes and a summary; `RenderFile` also checks input
aliases and publishes through `WriteFile`.
It closes preparation before painting selected pages through docrender's direct
PDF binding. TySE has no dependency on the TUI module.

## Font mappings

Use the supplied [mapping](examples/fonts.yaml) in place of `--font`:

```sh
bin/tyse --html examples/content.html --template examples/pages.html \
  --fonts examples/fonts.yaml --output output/pdf/mapped.pdf
```

For your own fonts, a mapping can look like this (supply these font files beside
the YAML file in a `fonts/` directory):

```yaml
default: fonts/regular.ttf
fallbacks:
  - fonts/hebrew.ttf
rules:
  - family: serif
    weight: 700
    slant: normal
    path: fonts/bold.ttf
  - slant: italic
    path: fonts/italic.ttf
```

`default` is required. `rules` and `fallbacks` are optional and retain their
listed order. The first matching rule selects a face; otherwise the default
applies. Omitted family/slant and omitted or zero weight match any value.
Nonzero weights match exactly (1–1000); slant accepts `normal`, `italic` or
`oblique`. Each rule requires a `path`. Typography owns CSS family matching and
tries the ordered fallback faces when the selected face lacks coverage.

CSS continues to supply font sizes. Rules select actual font files; TySE does
not synthesize bold or italic faces. `--font` selects one face for all styles
without extra fallback fonts. All named fonts are loaded and validated, including
unused rules and fallbacks. Unknown fields, duplicate keys, multiple YAML
documents and invalid rules are errors; diagnostics identify the mapping file.

## Prepared projects

```sh
bin/tyse --publication /path/to/prepared-project \
  --template examples/pages.html --output output/pdf/publication.pdf
```

The [version-1 project contract](doc/PREPARED-PROJECT.md) defines `tyse-project.json`,
the declared HTML, ordered CSS, member manifest, resolved font mapping and file
inventory. TySE verifies sizes/hashes and project-contained paths, then renders
retained bytes. It does not discover or fetch fonts. `--template-css` is supported;
`--html`, `--css`, `--font` and `--fonts` cannot override a project.

`fontfind collect` supplies the resolved mapping and fonts. Hugo preparation still
needs to emit the complete descriptor/package and qualify its HTML/CSS. Current
adapter output contains linked stylesheet elements rejected by the content loader;
this remains an explicit [handoff](doc/HANDOFFS.md#hugo-prepared-project-handoff).
The member manifest is retained as metadata. Publication CSS controls article
starts through `break-before`; TySE adds no separate article-start setting. Capture
CSS customizations during preparation. Folios and a numbered TOC remain later work.

## Verification

```sh
go test ./...
go test -race ./...
go build ./...
go vet ./...
```

Tests inspect PDF page sizes, exact embedded fonts, glyph positions and
decoration; verify style rules and coverage fallback through actual PDF glyph
IDs; exercise automatic flow and explicit CSS; and check strict mapping syntax,
exclusive flags, cancellation, input aliases, output cleanup and later-page failures.
Project tests additionally cover ordered CSS, relocation, byte-identical manual
output, rendering after source deletion, inventory tampering, confined paths and
protection of every inventoried input.
The sample PDF also passes `qpdf --check` and has been visually checked after
rendering both pages with Poppler. PDF text extraction is outside the current
backend's guarantees and is not used as a correctness oracle.

## Next milestones

The chosen input is a [prepared project](doc/DESIGN.md#prepared-projects-and-font-collection)
containing `hugo-adapter`'s normalized publication, captured resources, a resolved
`fonts.yaml` and project fonts. Hugo preparation will invoke `fontfind collect`
using a font-requirements file and publish the complete project after validation.
TySE now consumes the version-1 project format and retains font bytes for rendering.

`fontfind collect` and FONTFIND-01/02/03 are implemented upstream. Its generated
mapping works in manual and project modes. Hugo orchestration, descriptor generation,
typesetter-profile qualification and preparation acceptance policy remain pending.
Discovery inside TySE and `tyse fonts resolve` are deferred;
manual `--html` with exactly one of `--font`/`--fonts` remains supported.

Publication CSS is authoritative for article starts. The producer's default print
CSS should start each article on a new page; user CSS can select continuous flow
or individual breaks. Default/user stylesheet integration and qualification remain
producer work. Printed page numbers and a numbered TOC remain later work.

Required sibling work is recorded in [handoff notes](doc/HANDOFFS.md); no sibling
implementation was changed for this milestone.

- [Design and module responsibilities](doc/DESIGN.md)
- [Implementation plan](doc/IMPLEMENTATION-PLAN.md)
- [Publication input and article boundaries](doc/MULTI-SOURCE-CONTENT.md)

The integration blueprints are [tytui/tycli](../tytui/tycli/README.md) and the
closer end-to-end [tytui PDF demo](../tytui/demo/README.md).
