# Sibling-module handoffs

Status: 2026-12-04. The single-document milestone builds and runs against the
current sibling checkouts without changing them. These notes describe follow-up
contracts and limits; they are not external issue submissions.

## Hugo assembly artifact handoff

Owner: `hugo-adapter`, with TySE consuming its public artifact contract.

The adapter already produces normalized HTML, an ordered member manifest and
captured resources. Its implementation packages are internal. Agree how a renderer
identifies a validated normalized assembly and resolves its HTML, styles, resource
bytes, source metadata and requested page template without importing internal Go
packages or editing retained artifacts.

TySE currently accepts `--html` and explicit CSS paths. The content loader does
not fetch linked CSS, images or fonts. Loading a raw generated HTML path is not
equivalent to consuming and validating the managed assembly result.

Acceptance for the next milestone: one selected assembly supplies the exact
normalized document and styles, preserves member order and provenance, and
reports missing/unsupported resources before publication. Keep the existing
assembly integrity checks at the agreed boundary.

References: [adapter README](../../hugo-adapter/README.md),
[assembly package](../../hugo-adapter/integration/oink/README.md).

## Configurable article starts

Owners: TySE for job configuration; `hugo-adapter` and any affected style/layout
owner for the generated-break contract.

The adapter currently emits `main > section + section { break-before: page; }`
in [print.css](../../hugo-adapter/integration/oink/static/tyse/print.css), and its
[request schema](../../hugo-adapter/internal/contract/request.go) has no article-start
option. This hardcoded rule does not establish the first article's start after
prefatory content.

Required behavior: `page` by default, configurable `continuous`. Preserve explicit
authored breaks in either mode, avoid an extra blank page when already at a page
boundary, and keep one global pagination job. Distinguish generated article breaks
from authored breaks through a supported policy hook; do not remove arbitrary
source `break-before` declarations or mutate retained assembly bytes.

TySE's milestone-1 command honors authored page breaks but does not recognize
article membership or expose `--article-start` yet. See the
[agreed publication contract](MULTI-SOURCE-CONTENT.md).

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
