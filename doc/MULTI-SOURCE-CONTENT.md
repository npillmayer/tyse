# Publication input and article boundaries

Status: agreed direction, 2026-12-04. Implementation and the renderer-facing
artifact/policy handoff remain pending.

## Decisions

- Consume `hugo-adapter`'s normalized assembled publication, including its ordered
  member manifest and captured styles/resources.
- Load one logical document, run one pagination job and produce one PDF.
- Start each article on a new page by default. Allow an explicit publication-wide
  continuous-flow setting, preserving authored page breaks in either mode.
- Defer printed page numbers and a numbered TOC beyond the initial CLI.

Publication assembly stays in `hugo-adapter`; TySE does not require independent
HTML-file composition or separate per-article rendering for this input path.

## HTML and publication standards

HTML has no general declarative include that merges external HTML documents into
one normal document flow. An `iframe` embeds a separate document; it does not
splice its paragraphs into the surrounding document's pagination. See the
[HTML iframe specification](https://html.spec.whatwg.org/multipage/iframe-embed-object.html#the-iframe-element).

Related standards solve different problems:

- [XInclude](https://www.w3.org/TR/xinclude/) defines XML inclusion, requiring an
  XML processing model rather than ordinary HTML inclusion.
- [EPUB's spine](https://www.w3.org/TR/epub-33/#sec-spine-elem) defines the reading
  order of a publication's separate content documents. It is a useful conceptual
  precedent for an ordered manifest, not a way to merge HTML DOMs or determine
  this PDF's printed page references.

Hugo can generate a separate publication representation using
[custom output formats](https://gohugo.io/configuration/output-formats/), alongside
the normal website. Assembly then happens in the publishing pipeline, and the
result consumed by TySE can be ordinary single-document HTML.

## Existing Hugo adapter

The sibling [hugo-adapter](../../hugo-adapter/README.md) already implements an
HTML assembly milestone for a qualified Hugo/OINK setup. Its
[integration package](../../hugo-adapter/integration/oink/README.md) generates:

- `_tyse/document.html`: one publication document containing selected members.
- `_tyse/manifest.json`: explicit member order, titles, chapter numbers, source
  paths/URLs, stable anchors and the publication request.
- `tyse/print.css`, with resource capture in the managed assembly result.

The normalizer namespaces member IDs/references and resolves links relative to
their original source URLs. The assembly uses dedicated publication templates
and CSS; it is not a concatenation of arbitrary complete website pages and does
not promise to preserve each web page's stylesheet environment.

The [current CSS](../../hugo-adapter/integration/oink/static/tyse/print.css)
already applies `break-before: page` between member sections. The
[contents partial](../../hugo-adapter/integration/oink/layouts/_partials/tyse/contents.html)
produces member titles and links, without printed page numbers.

The chosen path loads this normalized assembly as one source document, using
pagelayout's existing single-document API. The adapter explicitly defers
typesetter and PDF qualification. Captured CSS must be passed to the content
loader; linked stylesheets are not fetched by that loader. Resource, font and
supported-profile compatibility still need validation. The adapter's internal Go
packages are not an importable application API; agree an artifact/CLI or public
package boundary that identifies the validated normalized result and its resources.

## Article-start policy

TySE exposes one publication-wide setting. The proposed CLI spelling is
`--article-start page|continuous`; the behaviors and default are settled even if
the final option name changes.

| Value | Behavior |
| --- | --- |
| `page` (default) | Each article starts on a new page, including the first article after any prefatory content. If it already starts at a page boundary, no extra blank page is inserted. |
| `continuous` | No automatic break is added at an article boundary. The next article can use the current page's remaining space; normal fitting and explicit authored breaks still apply. |

Both modes retain the same member order, normalized identities, typography and
one global pagination sequence. The policy changes only automatic article starts.
It does not request recto-only starts or parity-driven blank pages. The existing
paginator's left/right/recto/verso values currently force a boundary without
parity or automatic blank-page insertion.

Resolve the effective setting before content loading and preparation. Distinguish
assembly-generated boundary breaks from explicit authored breaks; continuous mode
must not indiscriminately clear `break-before` on article content. Preserve the
captured assembly bytes and their validation identity, recording the effective
policy as part of the render job instead of editing retained artifacts in place.

The current adapter CSS hardcodes breaks between member sections, and its request
schema has no article-start option. It also does not by itself establish the first
article's boundary after prefatory content. Agree a supported policy hook with the
adapter owner and any affected style/layout owner. Those sibling changes are
implemented separately; TySE wires the resulting contract into its job options.

Acceptance includes default new-page starts, two short articles sharing a page
in continuous mode, explicit authored breaks in both modes, prefatory content,
no extra leading blank page, unchanged member order and complete-output failure
handling. Both modes are part of the initial CLI target.

## Later: page numbers and numbered contents

Printed folios, page-label schemes and a numbered TOC are deferred. The initial
pipeline can retain an adapter-provided unnumbered contents list as ordinary
input within the supported profile. It does not add page-number placeholders,
target resolution or a TOC relayout pass. Existing physical page indexes remain
useful for diagnostics and validation.

For later work, the proposed ownership is:

- Hugo/adapter determines selection, reading order, titles, chapter numbers and
  stable targets. Hugo's [TableOfContents](https://gohugo.io/methods/page/tableofcontents/)
  provides heading links within a page; it does not know final PDF page locations.
- Layout determines where each retained target lands. TySE orchestrates a
  publication-wide target-to-page map and numbering policy using owner APIs.
- Rendering paints page numbers and produces PDF navigation if/when those
  capabilities are implemented. Physical PDF page indexes and displayed labels
  such as `iv` or `1` must be distinct.

Page counts alone are insufficient for a numbered TOC: it needs target locations.
The inspected paginator exposes physical `Page.Number()`, but that does not
establish generated footer, page-label, TOC-resolution or PDF-navigation support.
Those need explicit contracts and work in the appropriate sibling modules.

Later design should address reserved header/footer geometry, target-to-page
locations and TOC stabilization. A front TOC can change its own page count and
therefore shift later page references; a future implementation must validate
stabilization rather than assume two passes always suffice. These are future
design considerations, not requirements for completing the initial CLI.

CSS's [page counters](https://www.w3.org/TR/css-page-3/#page-based-counters) and
[generated-content cross-references](https://www.w3.org/TR/css-content-3/#cross-references)
are useful design references (both cited specifications are Working Drafts).
They are not claims of support in the current modules.

## Outside the initial scope

Direct composition of independently styled HTML documents and independent
per-article pagination are outside the initial CLI. The previously identified
multi-source pagelayout extension is not a dependency of the chosen Hugo assembly
path. Any later request for that capability needs its own owning-module contract.
