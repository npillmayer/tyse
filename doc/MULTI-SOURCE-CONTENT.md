# Publication input and article boundaries

Status: prepared-project workflow adopted on 2026-12-06. Font collection is
implemented upstream and TySE implements the [version-1 project input](PREPARED-PROJECT.md).
Publication CSS is authoritative for article starts. Hugo orchestration/descriptor
generation, profile qualification and default/user stylesheet integration remain
pending.

## Decisions

- Consume a prepared project containing `hugo-adapter`'s normalized assembled
  publication, ordered member manifest, captured styles/resources, resolved
  font mapping and collected project fonts.
- Run `fontfind collect` during Hugo preparation, using explicit requirements
  and capabilities. TySE renders the resulting files without font-name discovery.
- Load one logical document, run one pagination job and produce one PDF.
- Make publication CSS authoritative for article starts. Default print CSS should
  start each article on a new page; user CSS can select continuous flow and
  per-article breaks through the normal cascade.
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
pagelayout's existing single-document API. Captured CSS must be passed to the
content loader. It rejects linked stylesheet elements even when their CSS text
is supplied; the producer/loader handoff must address that before raw adapter
assembly can render. The existing
assembly captures reachable HTML/CSS resources, but does not yet retain an
arbitrary font mapping and all its referenced fonts. Resource, font and supported
typesetter/PDF profile compatibility still need validation. The adapter's internal
Go packages are not an importable application API. TySE now consumes the public
[version-1 descriptor](PREPARED-PROJECT.md); preparation must emit it for the
normalized result, styles/resources, font package and complete inventory.

### Prepared font package

The preparation runner stages the assembly and invokes `fontfind collect` with
fontfind's requirements schema. The collector produces the existing path-based
`fonts.yaml` format and concrete files in `fonts/`. Requirements and collection
reports remain preparation inputs/evidence; they are not render mappings.

Capture the resolved mapping and every referenced font, including fallbacks and
unused rules without CSS URL references. Evaluate collection status, match
acceptance and consumer compatibility before publishing one complete immutable
project generation. Retain the report, input identities and content hashes with
the project. The collector's mapping publication is only one part of that
whole-project operation; do not modify an already retained assembly in place.

TySE implements project inventory validation and loads the same checked font bytes into
its existing rendering pipeline. The project must relocate and render without
the original font installations or collection caches. Page templates remain an
explicit TySE input initially. See the [font collection design](DESIGN.md#prepared-projects-and-font-collection)
and [Hugo preparation handoff](HANDOFFS.md#hugo-prepared-project-handoff) for the
remaining contract and acceptance work.

## Article-start policy

Publication CSS is the sole authority for article starts. TySE applies the
computed `break-before` values through the existing content and pagination
services. No separate CLI option, render-job setting or manifest field is planned.

For the adapter's current member-wrapper structure, the default print stylesheet
should use:

```css
main > section { break-before: page; }
```

This targets every article, including the first after prefatory content. The
current adapter instead uses `main > section + section`, which excludes the first
article. Replace that rule in the default stylesheet rather than keeping both:
the sibling selector is more specific and would defeat a later override using
only `main > section`.

A user publication stylesheet loaded after the default can choose continuous flow:

```css
main > section { break-before: auto; }
```

This permits the next article to share the current page when it fits; it does not
prevent natural pagination. Users may also target individual articles or internal
elements. Specificity, inline precedence and `!important` apply normally. TySE does
not promise to preserve a declaration that the cascade overrides, nor classify
breaks as generated versus authored to give them extra precedence.

Preparation captures the default and user stylesheets in the descriptor's ordered
`styles` array and includes their hashes in the inventory. The loader applies
these after embedded head styles, retaining the normal cascade. Changing article
starts means preparing a new project with the chosen CSS; project mode does not
accept an external `--css` override or modify retained artifacts. Manual mode
continues to accept `--css` for its explicit HTML input.

Member order, normalized identities and one global pagination sequence are
unchanged. The existing paginator avoids extra blank pages for initial/coincident
breaks. Its left/right/recto/verso values currently force a boundary without parity
or automatic blank-page insertion; recto-only starts are not part of this default.

Acceptance covers default CSS placing every article on a new page, the first
article after prefatory content, no extra page at an existing boundary, short
articles sharing a page with the CSS override, targeted per-article declarations,
unchanged member order and complete-output failure handling. Remaining work belongs
to producer stylesheet integration and qualification; the
[handoff](HANDOFFS.md#publication-css-for-article-starts) requires no new TySE policy API.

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
