# Prepared-project input, version 1

Implemented in TySE on 2026-12-06. This is the consumer format for Hugo preparation
to produce; it is not the current Hugo-adapter assembly/result format. Producing
and publishing it in the adapter remains a [handoff](HANDOFFS.md#hugo-prepared-project-handoff).

```sh
tyse --publication /path/to/prepared-project \
  --template pages.html --output book.pdf
```

`--publication` takes a directory, not an HTML file or manifest. The directory must
contain `tyse-project.json`. `--template`, `--output` and optional `--template-css`
work as in manual mode. Combining `--publication` with `--html`, `--css`, `--font`
or `--fonts` is a usage error, including explicitly empty conflicting flags.
Manual `--html` with exactly one of `--font`/`--fonts` remains supported.

## Descriptor and inventory

The descriptor is one UTF-8 JSON object with these exact fields:

| Field | Contract |
| --- | --- |
| `schema_version` | Integer `1`. Unknown versions fail. |
| `generation` | Nonblank producer-assigned generation identity, retained for diagnostics. |
| `html` | Project-relative normalized HTML file. |
| `styles` | Ordered array of project-relative stylesheet files; `[]` is allowed. Applied after embedded head styles, in this order. |
| `manifest` | Project-relative member manifest. Retained as an opaque JSON object with its exact bytes. |
| `fonts` | Project-relative resolved font mapping, normally `fonts.yaml`. |
| `files` | Inventory array. Every entry has exactly `path`, `size` (bytes), and `sha256` (64 lowercase hexadecimal characters). |

For example, the shape below describes a publication without external CSS.
Replace the illustrative sizes and hashes with those of the actual files:

```json
{
  "schema_version": 1,
  "generation": "publication-001",
  "html": "_tyse/document.html",
  "styles": [],
  "manifest": "_tyse/manifest.json",
  "fonts": "fonts.yaml",
  "files": [
    {"path": "_tyse/document.html", "size": 1234, "sha256": "<64 hex characters>"},
    {"path": "_tyse/manifest.json", "size": 456, "sha256": "<64 hex characters>"},
    {"path": "fonts.yaml", "size": 100, "sha256": "<64 hex characters>"},
    {"path": "fonts/body.ttf", "size": 123456, "sha256": "<64 hex characters>"}
  ]
}
```

Unknown, duplicate, differently cased or null fields and trailing JSON documents
are errors. All fields are required. Inventory paths must be unique; designated
HTML/manifest/mapping/styles must be distinct and present in the inventory.
`tyse-project.json` itself is reserved and must not inventory itself.

Paths use canonical relative slash syntax: no absolute paths, `.`/`..` segments,
backslashes, drive names or URLs. Reads are confined with Go's `os.Root`; escaping
symlinks are rejected as well. Relative symlinks contained in the project may be
read, but producers should materialize files for portability. Inputs must be
regular files. Current bounds are 1 MiB for the descriptor, 4096 inventoried files,
64 MiB per file, and 512 MiB of inventoried data in total.

Every inventoried file is checked for its byte size and SHA-256, including reports,
resources and fonts unused by this document. The producer must inventory the
complete resource closure and preparation evidence. TySE does not infer a closure
from URLs or require unlisted files to be absent; unlisted files are never used
as project font or content inputs. Hashes detect inconsistent files relative to
the descriptor; they do not authenticate the producer or certify PDF compatibility.

## Font mapping and retained bytes

The existing [mapping format](../README.md#font-mappings) is unchanged. For example:

```yaml
default: fonts/body.ttf
fallbacks:
  - fonts/hebrew.ttf
rules:
  - weight: 700
    path: fonts/bold.ttf
```

`fontfind collect` already produces this resolved format. Its requirements file
with `path`/`find` source objects is a separate preparation input, not a render
mapping. TySE invokes neither fontfind nor a catalog, cache, download or FontTools
provider. Hash-bearing font filenames are accepted but not required; the inventory
digest is authoritative. Collector ownership metadata is not the project inventory.

Mapping paths are relative to the mapping file's directory. They must be relative
and resolve to inventoried files inside the project. A nested mapping may use
`../fonts/face.ttf` if the result remains inside the project. Absolute paths, URLs,
escaping references and uninventoried faces fail, even for unused rules/fallbacks.
Manual mappings retain their existing ability to reference external files.

The loader verifies and retains each file once. HTML/CSS and the mapping are read
from those snapshots; font resources are constructed from the same verified bytes
and passed to OpenType's resource loader. Font identity uses the project-relative
path and bytes, so relocating the package does not change it. Changing/removing
source files after capture does not change that render. Keep published generations
immutable: this is per-file hash verification, not an atomic filesystem snapshot.

The descriptor and every inventoried file are protected against PDF replacement,
including hard-link/symlink aliases and unused evidence files. Template inputs are
protected too. Existing PDF publication remains atomic: failures leave the previous
output unchanged. Put outputs outside retained project generations.

## Scope and producer handoff

The loader retains the member manifest's exact bytes, order, titles, source
metadata and anchors. It does not import Hugo's internal types or independently
validate the manifest against its selection request or the HTML DOM. That remains
the preparation owner's job. The current renderer paginates the declared HTML in
its existing order and honors the computed publication CSS. Article starts are
controlled by that CSS alone; there is no separate CLI/job setting or manifest
field. Preparation supplies the default print CSS and captures user overrides in
`styles` order, with inventory hashes. CSS changes require a newly prepared
generation. The renderer does not reorder content from the manifest, inject
article breaks independently of CSS, add page numbers or build a numbered TOC.

The HTML/CSS must satisfy the current library profile, including `hyphens:none`.
In particular, `pagelayout/content` rejects `<link rel="stylesheet">` even when
the corresponding stylesheet text is supplied. Current Hugo assembly contains
such links. Preparation needs a qualified typesetter representation with explicit
ordered CSS, or the owning loader must expose a supported binding API. TySE does
not strip these elements or rewrite retained inputs. Inventoried images and other
resources are verified and retained, but do not become supported rendering inputs
merely by appearing in the inventory.

The adapter still needs to orchestrate collection, record requirements/catalog and
tool identities, apply match-confidence and font-profile acceptance, retain the
complete package, and publish this descriptor with one immutable generation.
Templates remain explicit CLI inputs. See [handoffs](HANDOFFS.md) for these changes
and default/user publication stylesheet integration.

Verification uses synthetic consumer fixtures with real sibling OpenType fonts:
equivalent manual/project PDFs, ordered CSS, relocation, retained-byte rendering
after deleting source files, strict descriptor/mapping errors, path confinement,
all-input output protection, cancellation and later-page failure preservation.
This establishes the consumer input path; it is not an end-to-end Hugo qualification.
