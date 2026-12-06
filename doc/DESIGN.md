# TySE design

Status: prepared-project workflow adopted on 2026-12-06. The single-document
renderer and path-based font mapping are implemented. The current CLI renders
one HTML document through OpenType, pagelayout and docrender. It uses
`--html`, `--template`, `--output` and exactly one of `--font` or `--fonts`;
optional CSS files are supported.
See the [README](../README.md) for executable usage and supported limits.

The requirements below describe the publication application being built.
`fontfind collect` and FONTFIND-01/02/03 are implemented upstream. Hugo preparation
orchestration and publication stylesheet qualification remain pending. TySE implements
`--publication DIR` with the [version-1 project contract](PREPARED-PROJECT.md).
Publication CSS is authoritative for article starts; no separate CLI control is
planned. Discovery inside TySE and a `tyse fonts resolve` command are
deferred; the earlier proposed TySE `find` schema is superseded by fontfind's
requirements format. See the [handoff notes](HANDOFFS.md).

## Purpose and settled requirements

TySE consumes a prepared project produced by Hugo preparation: normalized HTML,
its ordered member manifest, captured styles/resources, and a resolved font
mapping with all referenced project fonts. Together with a separate HTML
page-template collection, it produces one PDF through one pagination job.
Publication assembly and project preparation belong to `hugo-adapter`; TySE
loads the resulting single document rather than joining independently rendered
website pages.

Publication CSS controls article starts through the normal cascade. The default
print stylesheet should give article wrappers `break-before: page`, including the
first article after prefatory content. Users can select continuous flow with
`break-before: auto` or set individual article breaks in their publication CSS.
TySE passes the captured stylesheets in order and honors their computed values.
The default does not imply recto-only starts or add a blank page when already at
a page boundary. See the [article-boundary contract](MULTI-SOURCE-CONTENT.md).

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

The Hugo preparation runner invokes `fontfind collect` with a font-requirements
file. Fontfind selects, obtains and, when explicitly enabled, downloads or
prepares fonts into the project's `fonts/` directory and generates `fonts.yaml`.
TySE reads that resolved mapping and retains the project font bytes through
OpenType/typography. Rendering needs neither installed-font lookup nor network,
catalog, cache or FontTools access. Existing explicit-file invocation remains
supported; the primary rendering path needs no new fontfind library dependency.

Core HTML/CSS, typography, layout and rendering functionality stays in sibling
modules. Missing capabilities or changes to their contracts are recorded here
for their owners to implement separately. TySE should not acquire private copies
of those algorithms to work around an integration gap.

## Module responsibilities

| Component | Responsibility and integration point |
| --- | --- |
| `hugo-adapter` / preparation runner | Assemble HTML/resources, supply default print CSS and capture user publication CSS in order, invoke `fontfind collect` from font requirements, apply preparation policy, and publish one complete validated project generation. |
| TySE | Validate and consume the prepared project, supply its ordered publication CSS, retain font bytes, run one pagination job, report errors and publish the complete PDF. |
| `fontfind` CLI and `collection` library | Match saved catalogs, obtain/cache/download or prepare fonts under explicit capabilities, collect concrete project fonts, and generate the resolved mapping and collection report. |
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

TySE uses these modules without introducing its own interchangeable font or
output-backend framework. Font acquisition happens during project preparation;
document-style matching and glyph-coverage fallback remain in `typography`
during rendering. The prepared files form the boundary between those phases.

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
module. TySE adapts its strict font-mapping configuration and relative-path
rules in [internal/typeset/fonts.go](../internal/typeset/fonts.go); font matching
and coverage remain in `typography`.

The existing [hugo-adapter](../../hugo-adapter/README.md) supplies the chosen
publication input. Its normalized HTML uses pagelayout's single-document path;
no multi-source composition API is required for the initial CLI. The adapter's
assembly validation does not yet certify typesetter compatibility. The artifact
handoff and supported HTML/CSS/resources still need qualification; see the
[publication input contract](MULTI-SOURCE-CONTENT.md).

## Execution pipeline

```mermaid
flowchart TD
    Inputs[Hugo assembly: HTML, manifest, publication CSS and resources] --> Stage[Stage prepared project]
    Requirements[Font requirements and explicit preparation policy] --> Collect[fontfind collect]
    Collect --> Stage
    Stage --> Validate[Validate and publish complete project generation]
    Validate --> Content[Load and style one publication]
    Templates[HTML page-template collection] --> Catalog[Compile template catalog]
    Validate --> Fonts[Resolved fonts.yaml and project fonts]
    Fonts --> Retain[Load and retain project font bytes]
    Retain --> Services[OpenType font and shaping services]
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

The prepared-project handoff supplies one normalized document, explicit resource
and style inputs, and the complete font package. Article starts are resolved by
the content loader's CSS cascade, using the captured publication stylesheets in
their declared order. The captured project remains immutable. The rendering path
uses the existing single-document library pipeline:

1. Validate the project descriptor/inventory and read its assembly and the
   selected template collection, retaining filenames in
   `LoadOptions.SourceName` and member source metadata. Supply captured content
   CSS explicitly through `Stylesheets`. Linked stylesheet elements are rejected
   by the current loader, even if their text is supplied; this is a producer/loader
   handoff, not permission to rewrite retained HTML in TySE.
   Keep template CSS separate and validate required resource support.
2. Read the declared `fonts.yaml`, resolve its relative project paths and retain
   every selected font's bytes, including unused rules and fallbacks. Verify
   inventory hashes against the same bytes supplied to `glyphot.Services`; do
   not check one read and render a later unverified read. Protect project inputs
   from output aliases. Construct `glyphing.NewStyleMapper` and the preparation
   backend with `prep.New`; each `NewShaper` call supplies a fresh
   `glyphot.NewStream`. No font discovery occurs in this rendering path.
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

## CLI surface

The publication and manual input modes are implemented. Article starts are
configured in publication CSS; there is no separate CLI option:

```sh
tyse --publication /path/to/prepared-project --template pages.html \
  --output book.pdf
```

- Project mode uses one prepared project, a template collection and an output
  path. Its descriptor locates the assembly and resolved font mapping; the member
  manifest retains article metadata; the renderer preserves the declared HTML order.
  The implemented descriptor is `tyse-project.json`, schema version 1; see the
  [format and validation contract](PREPARED-PROJECT.md). The loader retains the
  manifest as an opaque JSON object; preparation owns manifest/DOM agreement.
- Implemented: the `tytui` YAML mapping has required `default`, ordered `fallbacks` and
  ordered family/weight/slant `rules`; CSS supplies type sizes. Resolve font
  paths against the mapping file's directory. Resolve CLI paths against the
  current working directory. Manual `--html` mode requires exactly one of
  `--fonts` or the retained single-font `--font` option. Reject unknown fields,
  duplicate keys, multiple YAML documents and invalid rules. Load all named
  faces before preparation,
  deduplicate their resource identities and use typography's style mapper.
  Protect the mapping and every referenced font from output replacement.
- Project mode consumes its declared mapping and rejects `--html`, `--css`,
  `--font` and `--fonts`. Templates and template CSS remain explicit inputs.
  Direct discovery and a TySE resolution/export command are deferred; use the
  existing fontfind CLI in preparation.
- Open exactly the specified template path. `template.LoadFile` has a documented
  configuration-directory search policy; use an explicitly opened reader with
  `template.Load` when exact CLI path semantics are intended.
- Keep content CSS and template CSS as separate options. Template
  styles do not restyle flowing content. Do not fetch linked resources implicitly.
- Send progress and errors to stderr. Return nonzero on invalid arguments,
  unsupported input, incomplete pagination or output failure. Help exits normally.
  Keep the headless orchestration callable independently of the CLI parser.

These are application policies, not commitments to every `tycli` flag.
The paragraph CLI's Knuth–Plass option does not imply the paginated path supports
it: the inspected preparation adapter currently admits first-fit.

## Prepared projects and font collection

### Requirements and resolved mapping

Keep authored requests separate from generated render inputs:

| File | Owner and meaning |
| --- | --- |
| `font-requirements.yaml` | User/Hugo preparation input in fontfind's existing requirements format: explicit sources, ordered preferences, document-style selectors and coverage fallbacks. |
| `fonts.yaml` | Generated by `fontfind collect`: TySE's current path-only mapping, referring to concrete files under `fonts/`. |
| `font-report.json` | Collection's `--json` report, captured by the preparation runner: actual selections, confidence, preparation details, provenance and publication state. The CLI writes it to stdout, not automatically into the project. |

Use the existing fontfind schema; do not implement a competing TySE discovery
format. For example, with the named fonts available in a supplied catalog:

```yaml
default:
  find:
    name: ["Gentium Plus"]
    weight: [400]
    slant: [upright]
fallbacks:
  - path: assets/NotoSansHebrew-Regular.ttf
rules:
  - family: serif
    weight: 700
    slant: normal
    find:
      name: ["Gentium Plus"]
      weight: [700]
      slant: [upright]
```

Each source in requirements is an object containing exactly one `path` or `find`;
path strings alone are not valid requirements entries. `find` criteria are lists,
including single choices. Outer rule selectors match document CSS and use
`normal`; search slant uses `upright`. Selectors do not supply implicit search
preferences. The collector preserves rule/fallback order and obtains every
source, including entries not exercised by the current document. Coverage
fallback is distinct from a failed font acquisition.

Relative source paths resolve beside the requirements file. Keep that file in
source control or record the exact Hugo-generated bytes. If preparation relocates
it, preserve its asset base or explicitly rebase/capture path sources. Passing
the original file to collection avoids accidental changes in path meaning.

The existing command can populate a staging project:

```sh
fontfind collect --requirements font-requirements.yaml \
  --catalog macos:catalogs/macos.json --output prepared-project --json
```

Select the appropriate saved catalog format and path; all-path requirements need
no catalog. Refresh catalogs separately and record their identities. Downloads
require `--download`; extraction/instancing requires `--prepare`, and variable
instancing additionally requires an explicitly configured FontTools interpreter.
The requirements file itself grants none of those capabilities. The preparation
runner owns executable selection, arguments, timeout, cache and network policy.

### Project contents and publication boundary

A conceptual prepared directory retains the existing assembly paths and adds:

```text
prepared-project/
  tyse-project.json
  _tyse/document.html
  _tyse/manifest.json
  tyse/print.css
  fonts.yaml
  fonts/
    fontfind-<sha256>.ttf
    .fontfind-owned.json
  font-report.json
```

TySE implements [tyse-project.json version 1](PREPARED-PROJECT.md), identifying
the normalized HTML, ordered styles, member manifest, resolved font mapping,
inventory sizes/hashes and generation identity. Hugo preparation still needs to
emit this consumer descriptor alongside the complete captured package. The page-template
collection remains an explicit render input initially; including templates in a
project later requires capturing their identities too. Font portability alone
does not certify the entire publication or its layout.

Collected filenames contain the SHA-256 of obtained bytes; identical bytes share
one file. `fonts.yaml` uses project-relative paths and keeps document selectors.
The `fonts/` directory and mapping move together. `.fontfind-owned.json` is the
collector's cleanup inventory, not TySE's project descriptor or a replacement for
project integrity verification. The collector also accepts static CFF output,
which may use `.otf`; the example above is the initial TySE TrueType profile.

The Hugo preparation runner stages the captured assembly and font package, checks
its collection report and consumer compatibility, then publishes one complete
project generation. It may derive this project from an immutable retained Hugo
assembly; it must not append fonts to an already published assembly in place.
The adapter currently captures HTML/CSS resource closure, so merely writing
`fonts.yaml` into raw Hugo output is insufficient. Explicitly include the mapping
and every referenced font in the prepared project's inventory, even when no CSS
URL mentions them. Retain the report, requirements identity, catalog identities,
preparation policy and relevant tool/backend versions with that generation.

Fontfind publishes its mapping last after collecting all fonts. Repeated runs
verify/reuse identical fonts and can report `unchanged`; ordinary runs retain old
files. Collection success is not whole-project success. A late cleanup error may
accompany `published` or `unchanged`; inspect the exit status and reported state.
The initial runner must not promote a new project on any command/report/policy
failure, even if a usable mapping remains in staging. Preserve the previous
current project. Avoid `--prune` while any reader may need an older mapping;
cleanup of retained generations belongs to the preparation owner.

### Matching policy and PDF qualification

Collection uses fontfind's ordered-preference matcher, not its separate strict
lookup API. It can succeed with `HIGH`, `MODERATE` or `LOW` confidence. `HIGH`
satisfies first choices, including equivalence buckets; `MODERATE` can mean a
later preference or family substring; `LOW` means requested metadata is unknown.
`NONE` is no match. The preparation project must declare an acceptance policy
and evaluate the report before promotion. Its default/override rules remain to
be agreed; do not silently treat exit zero as an exact-match certificate or
change fontfind's matcher inside TySE. Explicit paths have no fabricated match
confidence. Requirements and capability settings alone are not an acceptance
report.

Obtaining/preparation does not certify TySE compatibility. Fontfind can produce
static TrueType or CFF fonts; docrender currently accepts only static, single-face
monochrome TrueType outlines. Typography also imposes its parser and resource
limits, including a 64 MiB retained snapshot limit. Use owning-module validation
for the bytes to be consumed and record the qualification profile; request a
public validator if the needed consumer checks are not exposed. Keep glyph
coverage, shaping and document layout acceptance with the rendering modules.

### TySE consumption and reproducibility

Project mode locates the declared `fonts.yaml`, validates its references against
the project boundary/inventory, and loads those concrete files. It does not
search installed fonts, reinterpret names, refresh catalogs, download resources
or run FontTools. Manual `--font`/`--fonts` paths remain supported separately.
This replaces the earlier plan for discovery inside TySE and a `tyse fonts
resolve` command; those features are deferred rather than prerequisites.

Font loading still produces immutable retained bytes. The OpenType file loader
already snapshots its input. Project loading now verifies and retains each file,
then loads the same checked font bytes with `glyphot.Services.Load(ctx, "", resource)`. Retain
it through painting and protect the mapping, project fonts and other input files
from output replacement. Source-machine paths and fontfind's optional
`LocalPath()` are not needed to render the materialized project files.

The project must remain renderable after relocation with the source fonts,
catalogs and shared caches unavailable. Inventory verification must detect
missing or changed project bytes before publication of a PDF. Hash-bearing
filenames are useful evidence; project mode checks inventory digests independently
of naming. Manual mode continues to load explicit paths without an inventory. A retained prepared project pins the font bytes;
rebuilding from requirements can select different versions as catalogs change.
Record preparation inputs and results without promising identical reacquisition
from names alone.

The existing mapping handoff was exercised on 2026-12-06: collection from a
controlled catalog plus explicit paths produced two project fonts, a repeat run
reused both with an unchanged mapping, and moving the project preserved a
byte-identical two-page TySE PDF. Font filename hashes and qpdf validation passed.
This verifies local collection-to-render compatibility, not the pending Hugo
orchestrator, live downloads, real FontTools execution or general PDF coverage.

## Current limits and open decisions

| Topic | Observed contract or remaining decision |
| --- | --- |
| Hugo publication input | Chosen: consume one prepared project containing the normalized assembly and collected font package. TySE consumes the version-1 descriptor/inventory. Hugo descriptor generation, orchestration and profile qualification are pending. |
| Article page boundaries | Publication CSS is authoritative. Default print CSS should start every article on a new page; user CSS can select continuous flow or per-article breaks. Producer work remains for the first-article default and ordered stylesheet capture/qualification; no TySE option or generated-break hook is needed. |
| Publication styles and references | Use the assembly's shared print styling and normalized IDs/links. Independent HTML-document composition is outside the initial CLI. |
| Folios and numbered contents | Deferred. Later work needs target-to-page resolution, generated page furniture and TOC layout contracts; these do not block the initial CLI. An unnumbered contents list may remain ordinary input content. |
| Font mapping | Implemented: `--fonts` follows `tytui/fontselection`'s YAML format using existing typography matching and coverage services; `--font` remains the mutually exclusive single-face option. |
| Font acquisition | `fontfind collect` is implemented upstream. Invoke it in Hugo preparation; discovery inside TySE is deferred. |
| Fontfind handoffs | FONTFIND-01/02/03 are completed upstream. Hugo orchestration remains pending; TySE's version-1 project loader is implemented. |
| Preparation acceptance | Decide and record match-confidence policy and the TySE-compatible font profile before promoting the complete project. |
| Project integrity | Verify the declared mapping and font inventory, retain checked bytes and protect project inputs. Original source locations are not needed by rendering. |
| Hyphenation | The preparation adapter supports uniform `none` or bounded `manual`; `manual` needs an explicit-marker provider even without soft hyphens. The PDF demo supplies none and its fixtures use `hyphens:none`. Identify a reusable owner for the marker provider before claiming ordinary default/manual input support. |
| Page-template choice | The catalog can contain several templates; the paginator exposes eligibility and search policy. Establish TySE's initial selection policy using that API. |
| HTML/CSS | The supported profiles are those of the libraries, not general browser rendering. Dynamic content-height templates have stricter limits than fixed templates. |
| PDF fonts and paint | Current docrender accepts static single-face monochrome TrueType outlines and a bounded solid-decoration profile. Parsing a font in OpenType alone does not establish PDF support. |
| Text semantics | PDF tagging, extraction guarantees and accessibility are not established by the current rendering path. |

Do not silently rewrite source styles, replace unsupported fonts, ignore unfitted
content or approximate missing upstream behavior. Report a precise integration
gap and keep the affected capability pending with its owner.

## Source references

- [Prepared-project contract and current producer limits](PREPARED-PROJECT.md).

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
- [Font collection](../../fontfind/collection/README.md),
  [CLI contract](../../fontfind/cmd/fontfind/README.md),
  [matching preferences](../../fontfind/matching/README.md),
  [completed fontfind work](../../fontfind/doc/FINDINGS.md),
  [retained font resources](../../typography/fontresource/resource.go), and
  [loading paths or resources](../../typography/glyphing/adapter/opentype/loading.go).
