# TySE implementation plan

Status: prepared-project workflow adopted on 2026-12-06. Milestone 1 and the
path-based font mapping in 3.1 are complete. Fontfind's `collect` operation and
FONTFIND-01/02/03 are implemented upstream. Hugo preparation orchestration, the
generation of the consumer descriptor and typesetter-profile qualification remain
pending. TySE's version-1 project loader (2.2) is implemented.

The publication target consumes a prepared project containing Hugo's normalized assembly,
resolved `fonts.yaml` and project fonts, and produces one PDF in one pagination
job. Publication CSS is authoritative for article starts. Default print CSS should
start each article on a new page; user CSS can select continuous flow or individual
breaks. The existing renderer honors the CSS cascade; no article-start CLI option
or job setting is planned.
Printed page numbers and a numbered TOC remain later work.

Discovery, downloading and font preparation move to the Hugo preparation phase.
The earlier TySE `find` mapping extension and `tyse fonts resolve` command are
deferred. Keep manual `--html` with exactly one of `--font`/`--fonts` working;
project rendering uses its declared path-based mapping and retained font bytes.

## 1. Establish the module and a single-file integration — complete

- Add the Go module and CLI entry point, proposed as `cmd/tyse`, using
  `github.com/urfave/cli/v3` and its context-aware command actions.
- Keep orchestration in a small internal package callable with a context and
  explicit job options. Add separate packages only when the implementation
  demonstrates a useful boundary; do not design a generic backend framework.
- Wire the sibling modules using local replacements for development. Check the
  transitive replacement set: dependency modules' own replacements are not
  inherited by the main module. The inspected stack declares Go 1.27.4.
- Adapt the essential explicit-font setup and load/prepare/paginate/deliver
  sequence from the PDF demo. Start with one explicitly supplied TrueType font
  and a `hyphens:none` fixture if the mapping/provider work is not yet ready.
- Use the direct docrender bindings and publish through a temporary destination.

Acceptance: a local HTML file and page-template collection produce an actual
multi-page PDF with the selected fonts, page sizes, box decoration and retained
glyph positions. Preparation closes before painting. Failure on a later page
preserves an existing output file.

Implemented in [cmd/tyse](../cmd/tyse/main.go), [internal/cli](../internal/cli/cli.go)
and [internal/typeset](../internal/typeset/render.go). The command accepts explicit
`--html`, `--template` and `--output` paths, exactly one of `--font` or `--fonts`,
plus optional `--css` and `--template-css`. It uses direct PDF decoration/glyph bindings, checks complete
pagination, closes preparation before painting and publishes through a neighboring
temporary file. The single-font fixture explicitly selects `hyphens:none`.

Verification passed: `go test ./...`, `go test -race ./...`, `go build ./...`
and `go vet ./...`. Tests inspect serialized PDF geometry, font bytes and glyph
positions, exercise automatic flow, and preserve output on a second-page paint
failure. The two-page [example](../examples/content.html) passes `qpdf --check`;
both pages were rendered with Poppler and visually inspected.

## 2. Integrate Hugo preparation and prepared-project rendering

Follow the [prepared-project design](DESIGN.md#prepared-projects-and-font-collection)
and [publication/article-boundary contract](MULTI-SOURCE-CONTENT.md). The font
collector is available now; adapter changes below belong to its owner.

### 2.1 Hugo preparation and complete project publication — pending handoff

- Emit the implemented [version-1 descriptor/inventory](PREPARED-PROJECT.md):
  normalized HTML, ordered CSS and captured resources, member manifest, resolved
  font mapping, project fonts, sizes/hashes and generation identity. Keep templates explicit.
  Do not import the adapter's internal Go packages or mutate retained assemblies.
- Configure a source requirements file or consume the exact file emitted by Hugo.
  Use fontfind's existing YAML requirements schema; preserve/rebase source asset
  paths deliberately because they resolve beside that file.
- Have the preparation runner stage the captured assembly and invoke
  `fontfind collect --requirements FILE --output STAGING --json` with explicit
  catalog, timeout, cache, download and preparation options. Catalog refresh is
  separate. A FontTools interpreter is an explicit capability, not a requirement
  granted by a font name. Save the command report and preparation identities.
- Decide the project's confidence-acceptance policy and qualify obtained fonts
  against TySE's supported profile before promotion. Collection may accept
  MODERATE/LOW and may produce CFF fonts; exit zero alone does not establish exact
  selection or PDF support. Use owning-module validation, recording any API gap.
- Explicitly capture `fonts.yaml` and every referenced font into the project
  inventory, including unused rules/fallbacks. Current HTML/CSS resource closure
  does not discover arbitrary font mappings. Preserve report/provenance separately
  from the renderer's strict mapping schema.
- Publish one complete immutable generation only after content, collection,
  policy, compatibility and inventory checks succeed. Inspect exit status and
  the JSON report when produced: late errors can follow a usable font mapping.
  Any failure keeps the previous current project selected. Avoid pruning while
  readers may still depend on older mappings; keep collector and whole-project
  publication boundaries distinct.

Acceptance: a staged Hugo assembly and collected font package become one portable
project; a missing font, unacceptable match, incompatible font, interrupted run
or capture failure does not replace the previous generation. Catalogs and original
source paths are preparation evidence, not runtime font dependencies.

### 2.2 TySE prepared-project input — complete

Implemented `--publication DIR` with `tyse-project.json`, schema version 1. The
[contract](PREPARED-PROJECT.md) defines exact fields, ordered styles, inventory,
limits and path rules. Manual mode remains supported; project mode rejects
conflicting HTML/CSS/font flags and keeps templates explicit.

The loader uses directory-confined reads, verifies sizes/SHA-256 and retains every
inventoried file. It parses the existing font mapping against that inventory and
loads OpenType resources from the same verified bytes. The descriptor, all project
inputs and aliases are protected from output replacement. No new fontfind import,
network lookup, stylesheet fetching or font acquisition was added.

The manifest is retained as opaque JSON metadata. The existing renderer preserves
HTML order and normalized anchors; it does not revalidate the producer's selection,
reorder members, add article breaks or qualify arbitrary Hugo resources.

Verification: synthetic prepared fixtures with real fonts produce the same PDF
as equivalent manual inputs, retain ordered CSS, relocate unchanged, and render
from captured bytes after source deletion. Invalid descriptors, missing/tampered
files, escaping references, unused-font failures, aliases, cancellation and later
page failure are covered. An unadapted linked stylesheet is rejected with a
source diagnostic; the required producer/loader change remains a handoff.

Checks passed: `go test ./... -count=1`, `go test -race ./... -count=1`,
`go build ./...` and `go vet ./...`.

### 2.3 Publication CSS for article starts — producer integration pending

The existing content loader and paginator support CSS-driven starts. No new TySE
CLI flag, job setting, manifest field or generated-break discriminator is required.

- Have the adapter owner replace the current `main > section + section` default
  with `main > section { break-before: page; }`, covering the first article after
  prefatory content as well as later articles. Keep the default overridable.
- Capture user publication stylesheets after the default stylesheet in the
  prepared descriptor's `styles` array, with inventory hashes for all CSS. A user
  stylesheet can set the same selector to `break-before: auto`; specificity,
  inline declarations and importance continue to follow the normal cascade.
- Qualify prepared fixtures for default new-page starts, continuous flow via CSS,
  and per-article overrides. Preserve member order, normalized identities and the
  captured project. CSS changes belong to preparation of a new generation.

Acceptance: default CSS starts every article on a new page, including after
prefatory content, without extra blank pages at an existing boundary. A later
CSS override lets two short articles share a page; targeted declarations retain
individual breaks according to the cascade. Later-article failures preserve the
previous PDF and project. The remaining work is producer CSS integration and
qualification, not a new layout policy in TySE. See the
[handoff](HANDOFFS.md#publication-css-for-article-starts).

## 3. Complete the application input policy

### 3.1 Path-based font mapping — complete

Strict `tytui` font-mapping parsing and path rules are available via `--fonts`.
Exactly one of `--font` and `--fonts` is required. Selected faces use typography's
existing mapping and coverage services, without depending on the TUI module or
duplicating font matching. Output aliases are checked against the mapping and
every referenced font as well as other inputs.

Font-mapping coverage compares actual embedded font programs and glyph IDs for
default, first-match style rules and Hebrew fallback. A `tytui`-format mapping
produces the same PDF as its equivalent single-font configuration. Tests also
cover relative paths, strict YAML, missing faces, exclusive/empty flags,
cancellation, later-page failures and mapped-input output aliases. See the
[mapping example](../examples/fonts.yaml) and [usage](../README.md#font-mappings).

### 3.2 Project font qualification and integration coverage — partly complete

- Keep fontfind's requirements, catalog matching and collection implementation in
  its owning module. No TySE parser for discovery preferences is needed.
- Agree the preparation acceptance policy and a reusable consumer-profile check
  with the adapter and typography/docrender owners. Static CFF and fonts beyond
  typography's resource limits can pass collection yet fail TySE; do not duplicate
  font parsing or imply that collection certifies coverage/layout.
- Add focused integration fixtures for the real collector's generated mapping:
  defaults, selectors and ordered fallbacks, duplicate-byte reuse, relocation,
  and prepared static TrueType output where supported. Verify embedded programs
  and glyph IDs rather than relying on PDF text extraction.
- Implemented in 2.2: inventory hashes are checked against retained font bytes;
  prepared-file identities protect output. Original discovery locations and
  fontfind's local-path accessor are not needed at render time. Collector ownership
  metadata remains cleanup-only. Consumer-profile and real-preparation qualification
  remain pending.

Existing evidence from the 2026-12-06 evaluation: a controlled catalog/default
plus explicit rule/fallback sources collected two fonts; a repeat run reported
`unchanged` and reused both. TySE consumed the generated YAML and produced a
byte-identical two-page PDF after the project directory was moved. Font filename
hashes and qpdf checks passed. This was an isolated compatibility probe, not the
pending permanent Hugo-to-TySE integration suite or live network/backend testing.

### 3.3 Remaining application input policy

- Integrate an agreed explicit-marker provider from its owning module for
  default/manual hyphenation. Unsupported automatic or mixed policies remain
  visible as library errors.
- Settle template eligibility and expose only useful, supported configuration.
- Retain separate content/template stylesheet options and the loaders' cascade
  and diagnostic behavior.
- Preserve filename/stage/page diagnostics, normal help behavior, nonzero failure
  exits and cancellation at supported pipeline boundaries.

Acceptance: source styles, selected fonts and explicit coverage fallbacks affect
actual output; unsupported content and PDF capabilities fail without substitution
or damage to existing output.

## 4. Validate and document the complete CLI

Keep regression coverage focused on TySE's contracts:

- Real-font assembly fixtures containing one and several articles, default print
  CSS and continuous-flow overrides, per-article declarations, continued boxes and
  supported atomic interiors. Include prefatory content and already-at-page-start
  cases; verify the ordinary cascade rather than a separate job policy.
- Parsed PDF checks for page count/sizes, embedded fonts and retained glyph
  placement; visually inspect representative rendered pages. PDF text extraction
  is not a suitable oracle for the current backend.
- Prepared-project fixtures from the collector: requirements/report separation,
  rejected preparation policy, failed package capture/promotion, relocation,
  inventory tampering, byte retention and equivalent output without source fonts.
- Negative cases for missing inputs, invalid mappings/templates, incomplete
  pagination, later-page render failures, serialization errors and cancellation.
- Verify output preservation and temporary-file cleanup, including failures
  after earlier pages have succeeded.
- Run relevant Go tests, build and vet. Test races where new code actually shares
  mutable services. Reusable shaping/layout regressions belong upstream.

Document a working preparation/collection/render invocation, the public project
handoff, requirements versus generated mapping, template selection, publication
CSS for article starts and the supported profile. Include source/font provenance
for fixtures; do not rely on workstation-installed fonts.

## Later: printed page numbers and a numbered TOC

Defer printed folios, page-label schemes, target-to-page resolution and numbered
TOC generation until the initial CLI works. Retain the assembly's existing
metadata and anchors; do not add a speculative TOC pass or placeholder numbers
to the initial pipeline. An existing unnumbered contents list is ordinary
publication content within the supported profile.

Later design work should establish numbering policy, reserved page furniture,
target placement and TOC stabilization with the owning layout/rendering modules.
Physical page indexes used in diagnostics remain available in the initial CLI.

## Dependency handoffs

| Item | Owner / next action | Effect on TySE |
| --- | --- | --- |
| Prepared-project orchestration and artifact | `hugo-adapter` stages Hugo assembly plus `fontfind collect`, captures the font mapping/closure, evaluates policy and publishes one project. See [handoff](HANDOFFS.md#hugo-prepared-project-handoff). | Producer work pending; TySE implements `--publication` and the version-1 consumer contract. |
| Publication CSS for article starts | Adapter owner supplies an overridable default covering the first article and captures user CSS in order; see [handoff](HANDOFFS.md#publication-css-for-article-starts). | Existing CSS rendering applies. Producer qualification remains pending; no new TySE flag or job policy. |
| FONTFIND-01: verified installed-font matches | Completed upstream; [status](HANDOFFS.md#fontfind-01-verified-installed-font-matches). | No longer a pending sibling blocker. Collection's preference matcher has its own confidence semantics; preparation chooses acceptance. |
| FONTFIND-02: resource origin and local path access | Completed upstream; [status](HANDOFFS.md#fontfind-02-resource-origin-and-local-path-access). | Available during collection. TySE consumes materialized project files rather than original resource locations. |
| FONTFIND-03: honor IO for selected-font filesystems | Completed upstream; [status](HANDOFFS.md#fontfind-03-honor-io-for-selected-font-filesystems). | Supports injected preparation sources; no TySE workaround needed. |
| Font collection and generated mapping | `fontfind collect` is implemented; [contract](../../fontfind/collection/README.md). | The mapping works with TySE today. TySE validates the complete descriptor inventory; Hugo orchestration and producer qualification remain pending. |
| Font match policy and consumer compatibility | Preparation owner records accepted confidence/profile; typography/docrender own reusable validation. See [handoff](HANDOFFS.md#font-acceptance-and-typesetter-compatibility). | Pending integration decisions; collection success is broader than PDF compatibility. |
| Folios and numbered TOC | TySE chooses future publication policy; layout/rendering owners supply the required capabilities. | Deferred beyond the initial CLI; not an integration prerequisite. |
| Explicit soft-hyphen provider | Agree a reusable owner among `khipu`/`typography`/`hyphenate`; `tytui/pipeline/hyphens.go` demonstrates the small existing policy. | Needed before claiming support for default/manual source policy. |
| Any exposed library defect or unsupported required behavior | Record input, observed result, required result and owning module; another contributor changes that module. | Keep the affected capability pending rather than adding a private algorithm. |

These are repository handoff notes. They do not create external issues or assign
work to another person automatically. See [HANDOFFS.md](HANDOFFS.md) for the
concrete follow-up contracts and current milestone evidence.
