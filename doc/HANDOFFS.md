# Sibling-module handoffs

Status: 2026-12-06. FONTFIND-01/02/03 and project font collection are implemented
upstream. The adopted workflow is Hugo preparation with `fontfind collect`,
followed by TySE rendering the complete prepared project. The pending work is
adapter orchestration/publication, generation of the consumer descriptor, and
preparation acceptance/consumer qualification. TySE now implements `--publication`
and the [version-1 project contract](PREPARED-PROJECT.md).

These are repository handoff notes, not external issue submissions. Sibling
changes remain with their owners. Hugo integration is still pending; the TySE
project loader is implemented and tested with synthetic consumer fixtures.
Existing manual `--html` and path-based `--font`/`--fonts` rendering continues to work.

## FONTFIND-01: verified installed-font matches

Owner: `fontfind`. Status: **completed upstream**, confirmed in the 2026-12-06
module review. Strict saved-catalog lookup distinguishes requested attributes
from actual metadata/evidence, reports mismatch/ambiguity and preserves provider
errors. Strict cache acceptance is separate from the legacy lookup path; legacy
directory fallback remains explicitly unverified rather than copying the request
into actual metadata. Fontconfig and saved macOS/Windows catalog support are
implemented. Native Windows exporter execution remains an upstream validation
item; portable contracts and controlled tests are implemented.

Evidence: [upstream status and scope](../../fontfind/doc/HANDOFFS.md#fontfind-01-verified-installed-font-matches),
[findings](../../fontfind/doc/FINDINGS.md), and
[strict lookup](../../fontfind/locate/strict.go).

Preparation now uses `collect`, which calls the separate ordered-preference
catalog matcher. Its `HIGH`/`MODERATE`/`LOW` confidence results are not the strict
API's exact-match guarantee. Defining and evaluating project acceptance policy
is remaining application work, not an unimplemented FONTFIND-01 fix.

## FONTFIND-02: resource origin and local path access

Owner: `fontfind`. Status: **completed upstream** for installed catalogs,
directory fallback, Google and embedded resources, with controlled provenance
and cache tests. `Provenance()` distinguishes provider, byte source and origin;
`LocalPath()` reports an optional OS path only when the retained filesystem
explicitly supplies that capability. `Path()` remains filesystem-relative.
Virtual/embedded sources do not acquire a host path from an absolute-looking
catalog label. Symlink identity checks remain a caller responsibility.

Evidence: [upstream contract](../../fontfind/doc/HANDOFFS.md#fontfind-02-resource-origin-and-local-path-access),
[provenance API](../../fontfind/provenance.go), and
[tests](../../fontfind/provenance_test.go).

The collector can materialize obtained bytes even from sources without local
paths. TySE renders those project files and protects their known input locations;
original source paths and runtime discovery provenance are no longer prerequisites
for project rendering. Preserve original provenance in the preparation report.

## FONTFIND-03: honor IO for selected-font filesystems

Owner: `fontfind`. Status: **completed upstream**. Catalog and selected-font
filesystem access honor the supplied `IO.DirFS`, including the retained FS used
for later reads and targeted metadata reads. Nil/system IO still uses the host.
Virtual bytes take precedence over conflicting host files; virtual read errors
do not fall through to host files. The earlier 2026-12-04 bypass probe describes
the old implementation and is no longer an outstanding defect.

Evidence: [upstream status](../../fontfind/doc/HANDOFFS.md#fontfind-03-honor-io-for-selected-font-filesystems),
[IO regressions](../../fontfind/locate/systemfont/io_test.go), and
[current provider](../../fontfind/locate/systemfont/systemfont.go).

Legacy directory enumeration remains host-based; this does not change the
saved-catalog collection contract. TySE needs no IO workaround or runtime
fontfind dependency for the prepared-project workflow.

## Project font collection — completed upstream

Owner: `fontfind`. The [collection package](../../fontfind/collection/README.md)
and [`fontfind collect` CLI](../../fontfind/cmd/fontfind/README.md) accept explicit
YAML requirements, obtain all sources, optionally download/prepare under caller
capabilities, and publish project fonts plus TySE's resolved `fonts.yaml`.
Requirements use source objects with `path` or list-based `find` preferences;
the generated mapping uses path strings and rule paths. They are distinct schemas.

Fonts have content-hash filenames and identical bytes share a file. Mapping paths
are relative to the project. Repeated collection verifies/reuses existing files;
ordinary runs retain old fonts. Mapping publication follows complete font creation;
cleanup failures can occur after `published` or `unchanged`. The ownership inventory
supports cleanup and is not a complete project descriptor or renderer trust record.

The 2026-12-06 local integration probe built current fontfind and TySE, collected
two licensed fixture fonts through a controlled catalog and explicit paths, and
verified an unchanged repeat run. Moving the project preserved a byte-identical
two-page PDF; qpdf checks and font filename hashes passed. This is direct
collection-to-TySE evidence. Hugo orchestration, real Google downloads, real
FontTools execution and general font/PDF compatibility were not established by
that probe. Broader upstream test results remain documented by fontfind's owner.

## Hugo prepared-project handoff

Owner: `hugo-adapter` / its preparation runner, with TySE consuming a public
artifact contract. Status: **producer changes pending**; TySE consumption is implemented.

Current gap: the adapter's [validator](../../hugo-adapter/internal/assembly/validate.go)
captures the HTML/manifest and reachable HTML/CSS resource closure. Its
[assembler](../../hugo-adapter/internal/app/assembly.go) retains that inventory and
still lists font selection/typesetting as pending. Writing `fonts.yaml` or a
`fonts/` directory to raw Hugo output alone does not capture it in the validated
assembly. The adapter's internal Go packages are not a public TySE import surface.

Required contract and orchestration:

1. Configure an authored font-requirements file or retain one generated by Hugo.
   Use fontfind's existing schema. Preserve the requirements' asset base when
   paths are relative; capture/rebase deliberately if the file is relocated.
2. Stage normalized HTML, manifest and resources, then invoke the existing
   `fontfind collect --requirements FILE --output STAGING --json` operation.
   Select/record the executable, saved catalogs, timeout, cache, download and
   preparation capabilities explicitly. Refresh catalogs separately. FontTools
   execution requires an explicit interpreter; requirements do not grant it.
3. Evaluate the collection exit status, report and acceptance/profile policy.
   Capture JSON from stdout as preparation evidence; do not assume every failed
   invocation emits a report. A late error may accompany a usable mapping, but
   the initial runner must keep the previous project current on any command,
   report, policy or compatibility failure.
4. Extend capture/inventory to the resolved mapping and every referenced project
   font, including unused rules and fallbacks with no CSS URL reference. Record
   content digests plus the report, requirements/catalog identities and relevant
   tool/preparation settings. Preserve normalized content paths and member IDs.
5. Publish one complete immutable project generation. It may derive from an
   existing retained assembly, but must not mutate that assembly in place. The
   collector's mapping commit is not the whole-project commit. Avoid concurrent
   Hugo/collector mutations and pruning while old mappings have readers.
6. Emit the implemented [version-1 consumer descriptor](PREPARED-PROJECT.md) as
   `tyse-project.json` at the project root. Supply `schema_version`, `generation`,
   `html`, ordered `styles`, `manifest`, `fonts` and `files` entries containing
   `path`, byte `size` and lowercase `sha256`. Every referenced font and evidence
   file belongs in the inventory. This differs from the adapter's internal
   `result.json`/`inventory.json`; TySE does not import those internal contracts.
   The user selects it with `--publication DIR`; templates remain explicit.
7. Qualify the HTML representation against the content loader. Reproduction:
   `<link rel="stylesheet" href="/tyse/print.css">` fails with `input.resource`
   even when that CSS is passed via `LoadOptions.Stylesheets`. Current normalized
   Hugo assembly contains such links. Produce a separately identified typesetter
   representation with ordered explicit CSS and no unsupported link elements,
   or agree a public binding API with `pagelayout/content`. Preserve member IDs,
   order and source identity, record any transformation before capture/hashing,
   and do not mutate a retained assembly. TySE preserves the source rejection.
   Its regression is `TestProjectFailuresPreserveOutput/linked_CSS` in
   [project_test.go](../internal/typeset/project_test.go).

Acceptance:

- A selected Hugo assembly plus successful collection produces one retained
  project whose mapping references only inventoried project fonts. Unreferenced
  source-machine/cache locations are evidence, not runtime dependencies.
- The project relocates and renders without original installed fonts, catalogs
  or shared caches. Missing/tampered mapping or font files are detected.
- No-match, unacceptable confidence, obtaining/instancing failure, unsupported
  consumer font profile, cancellation, report failure or inventory/promotion
  failure leaves the previous current project unchanged. Cover usable mappings
  accompanied by late collector errors separately from success.
- Member order, source metadata, stylesheet order, normalized anchors and source
  assembly identities remain intact. Fonts are not discovered through CSS at
  rendering time, and no library algorithms are copied into TySE.

TySE implements the project-input loader and retained-byte rendering pipeline.
It preserves manual invocation, verifies the complete inventory, loads the same
checked font snapshots, rejects escaping paths and protects project inputs from
PDF replacement. It retains the member manifest's exact JSON bytes; validating
selection/manifest/DOM agreement remains the producer's job. No new fontfind
import or acquisition service is used by the renderer. Relocation, equivalence to
manual output, stylesheet order, source deletion after capture, tampering, aliases
and failed-output preservation are tested. This does not certify current Hugo
assembly as renderable; the linked-CSS and broader profile handoffs remain open.
See the [design](DESIGN.md#prepared-projects-and-font-collection) and
[publication contract](MULTI-SOURCE-CONTENT.md).

## Font acceptance and typesetter compatibility

Owners: preparation runner for acceptance policy; `fontfind` for matching and
obtaining; `typography`/`opentype`/`docrender` for consumer validation. Status:
**pending policy and integration**, not a reopening of FONTFIND-01/02/03.

`collect` rejects `NONE`, but can publish `HIGH`, `MODERATE` or `LOW` selections.
The project must declare acceptable confidence and alternatives before promotion;
the default/override rules remain to be agreed. A later preference or substring
can be MODERATE; unknown requested metadata can be LOW. Do not equate exit zero
with strict exact matching, or infer confidence for explicit-path requirements.
Use the collection report in staging rather than changing TySE's renderer into
a second font matcher. Preserve selected and prepared actual metadata distinctly.

[Obtaining](../../fontfind/obtain.go) accepts static TrueType and CFF; the current
[docrender profile](../../docrender/pdf/doc.go) accepts only static, single-face
monochrome TrueType outlines. Typography's retained resource limit is 64 MiB,
while uncached fontfind collection can accept larger fonts. A collected or
prepared font therefore needs a consumer-profile check before the project is
labeled TySE-compatible. Collection does not establish glyph coverage or layout.

Agree a reusable validation entry point/profile with the owning modules and
record its identity in the project. TySE must not duplicate font parsers or
pretend that an exported extension proves support. Record a precise upstream
API handoff if required validation is not exposed.

Acceptance: supported obtained/prepared TrueType files pass; CFF and other
excluded formats/limits fail with source/requirement context and preserve the
previous project. Test confidence policy independently of obtaining and PDF
compatibility. Normal TySE rendering still reports content-specific coverage,
shaping, pagination or paint failures without damaging existing output.

## Publication CSS for article starts

Owner: `hugo-adapter` / publication preparation for default print CSS and ordered
user stylesheets. Status: **producer CSS integration and qualification pending**.
TySE already supplies captured CSS to the content loader and honors the cascade.
The earlier application-option/generated-break-hook proposal is withdrawn.

The adapter currently emits `main > section + section { break-before: page; }`
in [print.css](../../hugo-adapter/integration/oink/static/tyse/print.css). This covers
later members but excludes the first article after prefatory content.

Required producer work:

1. Replace that default rule with `main > section { break-before: page; }` for the
   current member-wrapper structure. Keep it overridable, without `!important`.
   Replacing the sibling selector matters: leaving it in place would give it
   greater specificity than a later `main > section` continuous-flow override.
2. Support and capture user publication CSS after the default stylesheet in the
   descriptor's ordered `styles` array. Include all CSS bytes/hashes in the project
   inventory. Users can set `main > section { break-before: auto; }` or target
   individual members; all declarations follow ordinary cascade rules.
3. Qualify default starts, the first article after prefatory material, no extra
   leading/coincident blank page, short articles sharing a page under the CSS
   override, and targeted per-article breaks. Preserve normalized identities,
   member order and the immutable prepared project.

No article-start request/manifest field, TySE flag, job option or special
classification of generated versus authored breaks is needed. TySE does not
inject or remove breaks independently of CSS. A changed stylesheet produces a
new prepared generation; it is not an edit to a retained project during rendering.
The separate linked-stylesheet/profile handoff above remains necessary.
See the [agreed publication contract](MULTI-SOURCE-CONTENT.md#article-start-policy).

## Explicit-marker hyphenation provider

Owner to agree among `khipu`, `typography` and `hyphenate`.

The [preparation adapter](../../pagelayout/preparation/typography/bridge.go) requires
a supplied explicit-marker hyphenator for `hyphens:manual`, even when no soft
hyphen occurs. Manual is the source default. The small provider in
[tytui/pipeline](../../tytui/pipeline/hyphens.go) is not exported reusable library
functionality. Select a reusable owner and publish its construction contract.

Reproduction with milestone 1: a plain `<body><p>Text.</p></body>` fails preparation
without the marker provider; `hyphens:none` is the explicit supported profile.
The regression is `TestRenderFailuresPublishNothing/manual_policy` in
[render_test.go](../internal/typeset/render_test.go). TySE does not change author
styles or duplicate the marker algorithm to hide the missing service.

Acceptance later: default/manual content works through an explicitly supplied
provider with retained source mapping and existing continuation semantics.
Automatic and mixed-policy support remain separate upstream decisions.

## Qualify the publication's HTML/CSS and resources

Owners: adapter for its output profile; `pagelayout`/`typography`/`docrender` for
their corresponding reusable capabilities.

The assembly milestone is not a PDF compatibility certification. Its stylesheet
and resource capture include cases beyond the current typesetter profile, such
as preformatted content, images and tables. Qualify an actual normalized assembly
against each stage and record minimal failing inputs before requesting changes.
The initial TySE fixtures use supported block/inline content and solid paint.

PDF rendering currently requires static single-face monochrome TrueType outlines
and supported opaque/transparent paint. Partial alpha is rejected. A later-page
partial-alpha rejection is covered by the CLI regression; the old output survives.
These are explicit profile limits, not permission to approximate unsupported input.

## Later: folios and numbered contents

Printed page numbers, page-label schemes, target-to-page resolution and numbered
TOC layout are deferred. Preserve the existing source metadata and anchors for
later work; do not add generated material or placeholder page references to the
first milestone. Reusable implementation belongs with the layout/rendering owners.
