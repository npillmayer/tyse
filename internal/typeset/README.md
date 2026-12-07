# typeset

Use this package from code inside the TySE module to render a complete PDF.
Choose `RenderFile` to write a destination with input-alias protection, or `Render`
to receive bytes in memory. All rendering calls require a nonnil context.

## Render a PDF file

Run this program with the module root as its working directory:

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/npillmayer/tyse/internal/typeset"
)

func main() {
    if err := os.MkdirAll("output/pdf", 0755); err != nil {
        panic(err)
    }
    summary, err := typeset.RenderFile(context.Background(), typeset.Options{
        HTMLFile:     "examples/content.html",
        TemplateFile: "examples/pages.html",
        FontsFile:    "examples/fonts.yaml",
    }, "output/pdf/example.pdf")
    if err != nil {
        panic(err)
    }
    fmt.Printf("%d pages, %d painted glyphs\n", summary.Pages, summary.Glyphs)
}
```

`Glyphs` counts painted occurrences, not characters or unique glyph IDs. A failure
returns a zero summary and preserves the previous destination. Use
`errors.Is(err, typeset.ErrOutputAliasesInput)` to identify an output that aliases
an input, and `errors.Is(err, context.Canceled)` to identify cancellation.

## Select inputs

| Field | Use |
| --- | --- |
| `PublicationDir` | Prepared project directory; excludes manual content/font fields. |
| `HTMLFile` | Manual-mode HTML document. |
| `TemplateFile` | Required HTML page-template collection in either mode. |
| `FontFile` | Manual-mode single static TrueType face. |
| `FontsFile` | Manual-mode resolved YAML font mapping. |
| `CSSFile` | Extra manual-mode content CSS, following embedded head styles. |
| `TemplateCSSFile` | Extra template CSS in either mode. |

Manual mode requires `HTMLFile` and exactly one of `FontFile` and `FontsFile`.
Project mode requires `PublicationDir` and leaves `HTMLFile`, `FontFile`,
`FontsFile` and `CSSFile` empty. Optional empty paths mean no additional input.
Relative paths use the working directory; paths inside a mapping use that file's
directory. See [font mapping syntax](../../README.md#font-mappings).

For a prepared project, use these options with `Render` or `RenderFile`:

```go
opts := typeset.Options{
    PublicationDir:  "prepared-project",
    TemplateFile:    "pages.html",
    TemplateCSSFile: "page-overrides.css",
}
```

The project must conform to the [input format](../../doc/PREPARED-PROJECT.md).
All inventoried files are checked and retained; rendering uses the checked font
bytes. Project content CSS comes from the ordered descriptor `styles` array.
To change styles, prepare a new generation with matching hashes.

## Render in memory

```go
package main

import (
    "context"
    "fmt"

    "github.com/npillmayer/tyse/internal/typeset"
)

func main() {
    data, summary, err := typeset.Render(context.Background(), typeset.Options{
        HTMLFile:     "examples/content.html",
        TemplateFile: "examples/pages.html",
        FontFile:     "../opentype/testdata/fonts/GentiumPlus-R.ttf",
    })
    if err != nil {
        panic(err)
    }
    fmt.Printf("%d PDF bytes, %d pages\n", len(data), summary.Pages)
    // Pass data to an in-memory PDF consumer or a caller-owned output service.
}
```

On error, `Render` returns nil bytes and a zero summary. It writes no files and
cannot check a future destination for aliases. Prefer `RenderFile` for ordinary
file output. `WriteFile(ctx, destination, data)` is available for complete bytes
whose destination the caller has already checked: it neither validates PDF syntax
nor checks input aliases.

## Prepare renderable content

Use `hyphens:none` content and static, single-face monochrome TrueType fonts
supported by the loaders. All mapped fonts, including unused rules/fallbacks,
are loaded. Font coverage comes only from the selected mapping; no font discovery
or synthetic bold/italic styling occurs.

Supply content CSS explicitly or embed it in the head. Linked stylesheet elements
are rejected; declaring their CSS separately does not suppress that error.
Article starts follow the normal CSS cascade, for example
`main > section { break-before: page; }`. Template CSS styles page templates only.
Unsupported HTML/CSS, incomplete pagination and painting failures return errors.

## Publish and cancel

The destination parent must exist. `RenderFile` rejects input aliases, including
all inventoried project files. Publication writes a private 0600 neighboring file
and renames it after successful serialization. Existing output survives errors;
replacement does not retain its old permissions. Keep source paths stable during
a render and keep outputs outside immutable project generations.

Cancel the supplied context to stop at supported boundaries. Synchronous library
calls are not forcibly interrupted. Rename commits an output; cancellation after
that commit does not roll it back. Atomic visibility does not imply crash durability.

Run the Go examples or inspect the API from the module root:

```sh
go test ./internal/typeset -run Example -v
go doc ./internal/typeset
```
