# TySE implementation plan

Status: milestone 1 completed on 2026-12-04; milestones 2–4 remain planned.
The Go module, urfave/cli v3 entry point and single-document rendering pipeline
are implemented. No sibling-module changes were required for this milestone.

The initial CLI consumes `hugo-adapter`'s assembled publication and produces one
PDF in one pagination job. Articles start on a new page by default, with
continuous flow as an explicit configuration option. A single-file proof is an
intermediate milestone toward the full assembly handoff. Printed page numbers
and a numbered TOC are later work, not initial acceptance requirements.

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
`--html`, `--template`, `--font` and `--output` paths plus optional `--css` and
`--template-css`. It uses direct PDF decoration/glyph bindings, checks complete
pagination, closes preparation before painting and publishes through a neighboring
temporary file. The single-font fixture explicitly selects `hyphens:none`.

Verification passed: `go test ./...`, `go test -race ./...`, `go build ./...`
and `go vet ./...`. Tests inspect serialized PDF geometry, font bytes and glyph
positions, exercise automatic flow, and preserve output on a second-page paint
failure. The two-page [example](../examples/content.html) passes `qpdf --check`;
both pages were rendered with Poppler and visually inspected.

## 2. Integrate the assembled publication and article-start policy

Use the existing `hugo-adapter` assembly output as the application input. Follow
the [publication and article-boundary contract](MULTI-SOURCE-CONTENT.md).

- Agree the renderer-facing artifact contract. The adapter currently has internal
  Go packages and a CLI; do not assume those internals are importable by TySE.
- Load its normalized publication HTML and supply captured CSS/resources through
  the owning modules' supported APIs. Check actual typesetter compatibility,
  including whitespace, hyphenation, images and other unsupported content.
- Retain member order, source metadata and normalized anchor identities. Select
  the requested page-template collection explicitly.
- Add the publication-wide `page|continuous` article-start setting, defaulting to
  `page` (proposed CLI flag: `--article-start`). Validate it before layout.
- Integrate a supported policy hook with the owning module. The adapter currently
  hardcodes `break-before: page` between members; distinguish these generated
  breaks from authored breaks so continuous mode can preserve author intent.
  Keep the retained assembly immutable and record the effective job policy.
- Apply the policy before content preparation. Run one pagination job and one
  PDF document in both modes. No direct multi-source composition is needed.

Acceptance:

- With the setting omitted, short successive articles start on different pages.
  The first article follows any prefatory material on a new page; an article at
  the beginning of a page does not create an extra blank page.
- In continuous mode, two short articles can share a page. An explicit authored
  page break still takes effect in either mode.
- Member order, source metadata and retained material remain correct in both
  modes, without duplication or omission. Invalid policy values fail clearly.
- A later-article failure prevents publication of the whole job and leaves the
  retained assembly and any existing PDF unchanged.

## 3. Complete the application input policy

- Adapt strict `tycli` font-mapping parsing and path rules. Build selected faces
  with typography's existing mapping and coverage services; avoid depending on
  the TUI module or duplicating font matching.
- Integrate an agreed explicit-marker provider from its owning module for
  default/manual hyphenation. Keep unsupported automatic or mixed policies
  visible as library errors.
- Settle template eligibility and expose only useful, supported configuration.
- Add separate content/template stylesheet options if included in the initial
  CLI contract; preserve the loaders' cascade and diagnostic behavior.
- Provide concise filename/stage/page diagnostics, normal help behavior,
  nonzero failure exits and cancellation at supported pipeline boundaries.

Acceptance: font rules and explicit fallbacks affect the actual embedded fonts
and glyph IDs; invalid configuration fails clearly. Unsupported content and
PDF capabilities produce errors without substituting content or damaging output.

## 4. Validate and document the complete CLI

Keep regression coverage focused on TySE's contracts:

- Real-font assembly fixtures containing one and several articles, both
  article-start policies, authored breaks, continued boxes and supported atomic
  interiors. Include prefatory content and already-at-page-start cases.
- Parsed PDF checks for page count/sizes, embedded fonts and retained glyph
  placement; visually inspect representative rendered pages. PDF text extraction
  is not a suitable oracle for the current backend.
- Negative cases for missing inputs, invalid mappings/templates, incomplete
  pagination, later-page render failures, serialization errors and cancellation.
- Verify output preservation and temporary-file cleanup, including failures
  after earlier pages have succeeded.
- Run relevant Go tests, build and vet. Test races where new code actually shares
  mutable services. Reusable shaping/layout regressions belong upstream.

Document a working invocation, the publication artifact handoff, template/font
configuration, both article-start modes and the supported profile. Include
source/font provenance for fixtures; do not rely on workstation-installed fonts.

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
| Hugo assembly handoff | `hugo-adapter` owns HTML/manifest/resource assembly; agree a public artifact boundary and qualify it against the typesetter. | Required input path; existing assembly is not a PDF compatibility guarantee. |
| Configurable article starts | TySE owns the `page|continuous` job option; agree the generated-break policy hook with `hugo-adapter` and any other owning module. | Required for the initial CLI; current hardcoded CSS is not yet a complete configurable contract. |
| Folios and numbered TOC | TySE chooses future publication policy; layout/rendering owners supply the required capabilities. | Deferred beyond the initial CLI; not an integration prerequisite. |
| Explicit soft-hyphen provider | Agree a reusable owner among `khipu`/`typography`/`hyphenate`; `tytui/pipeline/hyphens.go` demonstrates the small existing policy. | Needed before claiming support for default/manual source policy. |
| Any exposed library defect or unsupported required behavior | Record input, observed result, required result and owning module; another contributor changes that module. | Keep the affected capability pending rather than adding a private algorithm. |

These are repository handoff notes. They do not create external issues or assign
work to another person automatically. See [HANDOFFS.md](HANDOFFS.md) for the
concrete follow-up contracts and current milestone evidence.
