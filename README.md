# TySE

TySE is an opinionated typesetting CLI. The first milestone renders one local
HTML document and an HTML page-template collection into one PDF, using an
explicit OpenType font and `urfave/cli` v3.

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
| `--html FILE` | Required single HTML document. |
| `--template FILE` | Required page-template collection, opened at exactly this path. |
| `--font FILE` | Required single font, compatible with the OpenType loader and docrender's static TrueType profile. |
| `--output FILE`, `-o FILE` | Required PDF destination; the parent directory must exist. |
| `--css FILE` | Optional additional content stylesheet, after embedded styles. |
| `--template-css FILE` | Optional additional template stylesheet, after embedded styles. |

All paths are relative to the invocation directory. Linked stylesheets are not
fetched: supply CSS explicitly. Content must use `hyphens:none` for this milestone;
unsupported policies and other library profile violations fail with stage/source
diagnostics. Authored `break-before:page` is honored. The paginator determines
the actual page count; the application does not impose a two-page limit.

Help/version use stdout. Completion and errors use stderr. Exit codes are 0 for
success, 2 for invalid arguments, 1 for processing/output failure, and 130 for
cancellation. Ctrl+C is observed at the pipeline's supported cancellation
boundaries; synchronous layout is not forcibly interrupted.

Output is serialized completely before a neighboring temporary file is renamed
over the destination. Input paths cannot also be the output, including hard-link
aliases. Failed rendering, writing or publication preserves an existing PDF.
New output files use private permissions (0600). Output to stdout is not supported.

The headless integration is [internal/typeset](internal/typeset/render.go):
`Render` returns complete PDF bytes and a summary; `WriteFile` owns publication.
It closes preparation before painting selected pages through docrender's direct
PDF binding. TySE has no dependency on the TUI module.

## Verification

```sh
go test ./...
go test -race ./...
go build ./...
go vet ./...
```

Tests inspect PDF page sizes, the exact embedded font, glyph positions and
decoration; exercise automatic flow and explicit CSS; and check cancellation,
incomplete pagination, input aliases, output cleanup and later-page failures.
The sample PDF also passes `qpdf --check` and has been visually checked after
rendering both pages with Poppler. PDF text extraction is outside the current
backend's guarantees and is not used as a correctness oracle.

## Next milestones

The chosen publication input is `hugo-adapter`'s normalized assembly. Its manifest
and resource handoff, the font-mapping configuration and configurable article
starts are not implemented yet. Once integrated, article starts default to a
new page with continuous flow available as an option. Printed page numbers and
a numbered TOC remain later work.

Required sibling work is recorded in [handoff notes](doc/HANDOFFS.md); no sibling
implementation was changed for this milestone.

- [Design and module responsibilities](doc/DESIGN.md)
- [Implementation plan](doc/IMPLEMENTATION-PLAN.md)
- [Publication input and article boundaries](doc/MULTI-SOURCE-CONTENT.md)

The integration blueprints are [tytui/tycli](../tytui/tycli/README.md) and the
closer end-to-end [tytui PDF demo](../tytui/demo/README.md).
