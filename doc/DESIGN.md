# TySE design

Status: milestone 1 implemented and verified on 2026-12-04. The current CLI
renders one HTML document through OpenType, pagelayout and docrender. It uses
`--html`, `--template`, `--font` and `--output`; optional CSS files are supported.
See the [README](../README.md) for executable usage and supported limits.

The requirements below describe the publication application being built.
The Hugo assembly handoff and configurable article starts remain future
milestones, documented in [handoff notes](HANDOFFS.md). Proposed flag names
for those milestones are not available in the current command.

## Purpose and settled requirements

TySE consumes `hugo-adapter`'s assembled publication: normalized HTML, its ordered
member manifest and captured styles/resources. Together with a separate HTML
page-template collection, it produces one PDF through one pagination job.
Publication assembly belongs to `hugo-adapter`; TySE loads the resulting single
document rather than joining independently rendered website pages.

Each article starts on a new page by default. A publication-wide setting allows
continuous flow instead, while preserving explicit authored page breaks. The
default does not imply recto-only starts or insert a blank page before content
that already starts at a page boundary. See the
[article-boundary contract](MULTI-SOURCE-CONTENT.md).

Printed page numbers and a numbered table of contents are deferred beyond the
initial CLI. Preserve source metadata and stable anchors for later integration;
the initial pipeline does not require target-to-page resolution or TOC relayout.

The CLI framework is [urfave/cli v3](https://cli.urfave.org/v3/getting-started/),
imported as `github.com/urfave/cli/v3`. Use its context-aware `cli.Command` API;
do not copy the CLI framework used by `tycli`.

This module commits to concrete implementations. OpenType loading and shaping
come from the sibling `opentype` module through the existing `typography`
adapters. PDF generation comes from `docrender`. TySE owns the CLI, configuration,
service construction, orchestration, diagnostics and destination I/O.

Core HTML/CSS, typography, layout and rendering functionality stays in sibling
modules. Missing capabilities or changes to their contracts are recorded here
for their owners to implement separately. TySE should not acquire private copies
of those algorithms to work around an integration gap.

## Module responsibilities

| Component | Responsibility and integration point |
| --- | --- |
| `hugo-adapter` | Select and order publication members; assemble normalized HTML, a manifest and captured resources. |
| TySE | Consume the assembly, choose concrete services and article-start policy, run one pagination job, report errors and publish the complete PDF. |
| `pagelayout/content` | Load and style original HTML, route named flows, normalize material, preserve source identities, prepare through the supplied backend. |
| `pagelayout/template` | Load HTML page definitions and their CSS/constraints into an immutable catalog. |
| `pagelayout` | Plan owning links and page spans; fit content, select pages and deliver selected sequences. |
| `pagelayout/preparation/typography` | Adapt explicit typography services to content preparation, intrinsic measurement and finite-height fitting. |
| `typography/glyphing` | Map source styles to selected fonts and itemize text; its paragraph layer connects to `khipu`. |
| `typography/glyphing/adapter/opentype` | Concrete font loading, coverage and shaping using sibling `opentype`. |
| `khipu` | Prepare paragraph material, break lines, continue at checkpoints and freeze selected output. |
| `w3c-dom`, `css-box-layout`, `cords`, `uax` | Underlying styling, box layout, styled text and Unicode services, reached through the owning libraries. |
| `pagelayout/paint/typography` | Traverse selected page decoration and retained glyph ranges, including atomic interiors. |
| `typography/render/adapter/opentype` | Supply the glyph orderer used by retained rendering. |
| `docrender/adapter/pagelayout`, `docrender/pdf` | Convert resolved decorations and paint retained glyphs into a PDF document. |

TySE can use the interfaces those modules already expose without introducing
its own interchangeable font or output-backend framework. Font discovery beyond
explicit configuration is an application policy to consider later; it does not
require changing the selected OpenType implementation.

## Existing blueprints

[tytui/tycli](../../tytui/tycli/README.md) demonstrates local HTML/CSS input,
explicit font mappings, stage diagnostics, cancellation boundaries and safe
output replacement. Its SVG and bounded-frame experiments are distinct from
whole-document pagination. Its CLI parser also has documented syntax-error exit
behavior that TySE should not inherit.

[tytui/demo/pdf.go](../../tytui/demo/pdf.go) is the closer complete integration:
it loads content and templates, constructs a style mapper and OpenType stream
factory, prepares content, paginates it, closes preparation, delivers selected
pages and serializes PDF. Its command publishes through a neighboring temporary
file. Demo-specific embedded inputs, fixed page-count assertions and paint
rewrites are not requirements for TySE.

Use these as blueprints, without making the application depend on the `tytui`
module. Its font-mapping configuration is useful application code to adapt;
font matching and coverage remain in `typography`.

The existing [hugo-adapter](../../hugo-adapter/README.md) supplies the chosen
publication input. Its normalized HTML uses pagelayout's single-document path;
no multi-source composition API is required for the initial CLI. The adapter's
assembly validation does not yet certify typesetter compatibility. The artifact
handoff and supported HTML/CSS/resources still need qualification; see the
[publication input contract](MULTI-SOURCE-CONTENT.md).

## Execution pipeline

```mermaid
flowchart TD
    Inputs[Hugo adapter assembly: HTML, manifest and resources] --> Content[Load and style one publication]
    Policy[Article starts: page by default, continuous optional] --> Content
    Templates[HTML page-template collection] --> Catalog[Compile template catalog]
    Fonts[Explicit font configuration] --> Services[OpenType font and shaping services]
    Content --> Plan[Plan flows and page spans]
    Content --> Prepare[Prepare typography]
    Services --> Prepare
    Plan --> Paginate[Paginate one logical document]
    Prepare --> Paginate
    Catalog --> Paginate
    Paginate --> Selected[Complete frozen selected pages]
    Selected --> Paint[Walk pages and paint through docrender]
    Paint --> PDF[Serialize and publish one PDF]
```

The assembly handoff supplies one normalized document plus explicit resource and
style inputs. Resolve article-start policy before content loading and preparation,
using the supported assembly/style contract. The captured assembly remains
immutable. The single-document library path is concrete:

1. Read the validated assembly and templates, retaining filenames in
   `LoadOptions.SourceName` and member source metadata. Supply captured content
   CSS explicitly through `Stylesheets`; linked CSS is not fetched by the loader.
   Keep template CSS separate and validate required resource support.
2. Load explicit faces with `glyphot.Services`, construct
   `glyphing.NewStyleMapper`, and create the preparation backend with `prep.New`.
   Every `NewShaper` call supplies a fresh `glyphot.NewStream`.
3. Call `pagelayout.Plan(source)` and `content.Prepare(source, backend)`.
4. Bind the plan, catalog, preparation, session and `prep.FittingAdapter()` in
   `pagelayout.NewPagination`; paginate from its initial state.
5. Require `Complete()` before delivery. Close the preparation session and check
   its error; retain the fonts/resources required by selected output.
6. Deliver each selected span with `Shipout`. Create each PDF page from its
   selected size and use `paintty.WalkPage` with the explicit glyph orderer.
7. Serialize the completed document, then publish the output file. On any failure,
   discard the unpublished result and report the original cause with stage context.

For the first implementation, use the direct PDF path:
`pgpdf.PDFDecorations(pdfPage)` plus `pdfPage.PaintFragmentGlyphs`.
The [docrender adapter guide](../../docrender/adapter/pagelayout/README.md)
documents this binding. The demo's neutral capture/rewrite/replay path is useful
if TySE later needs print transformations; ordinary PDF output does not require it.

## Ownership and geometry

Each job owns its input readers, preparation/session lifetime, selected output,
PDF document and temporary destination. Serialize access to shared services and
the PDF document. Close preparation on success and all failure paths, preserving
close errors. Keep immutable borrowed font resources live through painting.

Painting consumes retained positions and glyph choices. It must not reopen fonts,
reshape text, recompute lines or traverse CSS independently. The existing page
walker owns frame placement and atomic-interior transforms.

Template geometry uses CSS pixels; PDF uses big points. Convert page dimensions
with `1 CSS px = 0.75 bp`. Decoration adapters and glyph callbacks already own
their respective coordinate conversions; do not apply another conversion or
frame translation to their output.

Publish only after all pages succeed. `pdf.Document.WriteTo` can leave partial
bytes in its writer, so write to a temporary file beside the destination, check
serialization and close errors, then rename it. A later-page failure must leave
any previous destination untouched. Clean up unsuccessful temporary files.

## Proposed first CLI surface

This is the proposed publication CLI surface. It extends the implemented
single-document milestone; `--publication`, `--fonts` and `--article-start`
are not available yet:

```sh
tyse --publication /path/to/assembly --template pages.html \
  --fonts fonts.yaml --output book.pdf

tyse --publication /path/to/assembly --template pages.html \
  --fonts fonts.yaml --article-start continuous --output collected-posts.pdf
```

- Require one assembled publication, one template collection, explicit font
  configuration and an output path. The manifest supplies article order.
  `--publication` is a proposed name; the precise assembly locator format remains
  part of the renderer-facing artifact contract.
- Expose a publication-wide article-start setting, proposed as
  `--article-start page|continuous`, defaulting to `page`. Continuous flow removes
  only assembly-generated article breaks; authored breaks still apply. Reject
  invalid setting values before layout.
- Adapt the `tycli` YAML mapping: required `default`, ordered `fallbacks` and
  ordered family/weight/slant `rules`; CSS supplies type sizes. Resolve font
  paths against the mapping file's directory. Resolve CLI paths against the
  current working directory.
- Open exactly the specified template path. `template.LoadFile` has a documented
  configuration-directory search policy; use an explicitly opened reader with
  `template.Load` when exact CLI path semantics are intended.
- If exposed, keep content CSS and template CSS as separate options. Template
  styles do not restyle flowing content. Do not fetch linked resources implicitly.
- Send progress and errors to stderr. Return nonzero on invalid arguments,
  unsupported input, incomplete pagination or output failure. Help exits normally.
  Keep the headless orchestration callable independently of the CLI parser.

These are initial application proposals, not commitments to every `tycli` flag.
The paragraph CLI's Knuth–Plass option does not imply the paginated path supports
it: the inspected preparation adapter currently admits first-fit.

## Current limits and open decisions

| Topic | Observed contract or remaining decision |
| --- | --- |
| Hugo publication input | Chosen: consume the normalized assembly through the single-document path. Agree the artifact locator/validation boundary and qualify captured CSS/resources against the typesetter. |
| Article page boundaries | Settled: new page by default, configurable continuous flow. The adapter currently hardcodes breaks between members; its policy hook and distinction from authored breaks need an owning-module contract. |
| Publication styles and references | Use the assembly's shared print styling and normalized IDs/links. Independent HTML-document composition is outside the initial CLI. |
| Folios and numbered contents | Deferred. Later work needs target-to-page resolution, generated page furniture and TOC layout contracts; these do not block the initial CLI. An unnumbered contents list may remain ordinary input content. |
| Font mapping | `tytui/fontselection` supplies useful configuration/loading orchestration; adapt the necessary application portion using existing typography services. |
| Hyphenation | The preparation adapter supports uniform `none` or bounded `manual`; `manual` needs an explicit-marker provider even without soft hyphens. The PDF demo supplies none and its fixtures use `hyphens:none`. Identify a reusable owner for the marker provider before claiming ordinary default/manual input support. |
| Page-template choice | The catalog can contain several templates; the paginator exposes eligibility and search policy. Establish TySE's initial selection policy using that API. |
| HTML/CSS | The supported profiles are those of the libraries, not general browser rendering. Dynamic content-height templates have stricter limits than fixed templates. |
| PDF fonts and paint | Current docrender accepts static single-face monochrome TrueType outlines and a bounded solid-decoration profile. Parsing a font in OpenType alone does not establish PDF support. |
| Text semantics | PDF tagging, extraction guarantees and accessibility are not established by the current rendering path. |

Do not silently rewrite source styles, replace unsupported fonts, ignore unfitted
content or approximate missing upstream behavior. Report a precise integration
gap and keep the affected capability pending with its owner.

## Source references

- [Pagelayout workflow](../../pagelayout/README.md),
  [content loader](../../pagelayout/content/load.go),
  [source planning](../../pagelayout/plan.go), and
  [pagination ownership](../../pagelayout/state.go).
- [Typography preparation](../../pagelayout/preparation/typography/README.md) and
  [OpenType services](../../typography/glyphing/adapter/opentype/README.md).
- [PDF capabilities](../../docrender/README.md) and
  [direct PDF page binding](../../docrender/adapter/pagelayout/README.md).
- [Font mapping blueprint](../../tytui/fontselection/mapping.go) and
  [PDF command/output publication](../../tytui/demo/cmd/two-page-pdf/main.go).
