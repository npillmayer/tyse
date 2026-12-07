# publication

Use `publication.Load` from code inside the TySE module to verify a prepared
project and read its retained bytes. The directory must contain
`tyse-project.json` in the [version-1 format](../../doc/PREPARED-PROJECT.md).

## Load and read a project

Run this program where `prepared-project/` contains the complete input package:

```go
package main

import (
    "context"
    "fmt"
    "io"

    "github.com/npillmayer/tyse/internal/publication"
)

func main() {
    project, err := publication.Load(context.Background(), "prepared-project")
    if err != nil {
        panic(err)
    }
    html, err := project.Open(project.Descriptor.HTML)
    if err != nil {
        panic(err)
    }
    data, err := io.ReadAll(html)
    if err != nil {
        panic(err)
    }
    fmt.Printf("generation=%s HTML=%d bytes\n", project.Descriptor.Generation, len(data))
}
```

Use a nonnil context. Errors return a nil snapshot and include project/file
context; wrapped filesystem and cancellation errors work with `errors.Is`.
`Open` returns a new reader at offset zero and needs no closing. It reads retained
bytes even if the original directory has moved or been deleted.

Treat `project.Descriptor` and `project.Directory` as read-only, including the
slices inside the descriptor. Share a snapshot using separate readers; synchronize
access to any reader shared between goroutines.

## Write a descriptor for staged files

First stage supported HTML, a JSON member manifest, `fonts.yaml` and the concrete
fonts it references. Include any CSS, resources and preparation evidence. The
following program inventories every regular file in `prepared-project/` except
the descriptor itself; it expects the named HTML, CSS, manifest and mapping to exist:

```go
package main

import (
    "crypto/sha256"
    "encoding/json"
    "fmt"
    "io/fs"
    "os"
    "path/filepath"

    "github.com/npillmayer/tyse/internal/publication"
)

func main() {
    dir := "prepared-project"
    descriptor := publication.Descriptor{
        SchemaVersion: 1,
        Generation:    "publication-001",
        HTML:          "_tyse/document.html",
        Styles:        []string{"tyse/print.css"},
        Manifest:      "_tyse/manifest.json",
        Fonts:         "fonts.yaml",
    }
    err := filepath.WalkDir(dir, func(name string, entry fs.DirEntry, walkErr error) error {
        if walkErr != nil {
            return walkErr
        }
        if entry.IsDir() {
            return nil
        }
        relative, err := filepath.Rel(dir, name)
        if err != nil {
            return err
        }
        relative = filepath.ToSlash(relative)
        if relative == publication.DescriptorName {
            return nil
        }
        info, err := entry.Info()
        if err != nil {
            return err
        }
        if !info.Mode().IsRegular() {
            return fmt.Errorf("materialize nonregular input %q first", name)
        }
        data, err := os.ReadFile(name)
        if err != nil {
            return err
        }
        descriptor.Files = append(descriptor.Files, publication.FileEntry{
            Path: relative, Size: int64(len(data)),
            SHA256: fmt.Sprintf("%x", sha256.Sum256(data)),
        })
        return nil
    })
    if err != nil {
        panic(err)
    }
    data, err := json.MarshalIndent(descriptor, "", "  ")
    if err != nil {
        panic(err)
    }
    if err := os.WriteFile(filepath.Join(dir, publication.DescriptorName), data, 0600); err != nil {
        panic(err)
    }
}
```

Run this only in a staging directory with stable files, then validate with `Load`
before publishing the complete generation. Set `Styles` to `[]string{}` when
there is no external CSS; a nil slice serializes as `null` and is rejected. Include
all mapped fonts, even unused rules/fallbacks. Keep render outputs outside the
staging package so they do not become inputs.

## Resolve fonts and protect output

For each mapping reference, call
`project.FontPath(project.Descriptor.Fonts, reference)`, then pass the returned
root-relative name to `project.Open`. For example, a mapping at `config/fonts.yaml`
may refer to `../fonts/body.ttf` if `fonts/body.ttf` is inventoried. Absolute paths,
URLs, escapes and uninventoried fonts are errors. This helper does not parse YAML
or load a font; the [typeset package](../typeset/README.md) handles rendering.

`project.SourceName(name)` supplies a load-time diagnostic path. It does not
validate the name or read verified data. Use `Open` for payload bytes.

Use both `project.Inputs()` and `project.Aliases(info)` when checking an output:
`Inputs` returns unordered load-time paths, and `Aliases` compares a destination's
`os.FileInfo` with retained identities. It returns false for nil info. The descriptor,
unused fonts and evidence files all count as inputs. Use `typeset.RenderFile` when
you want these checks as part of PDF publication.

## Supply valid project data

- Use schema version `1`, a nonblank generation label and all required JSON fields.
- Use unique canonical relative slash paths. Designated HTML, CSS, manifest and
  mapping inputs must be distinct and inventoried. Do not inventory the descriptor.
- Record byte counts and lowercase 64-character SHA-256 digests without a prefix.
- Supply regular files and keep symlinks inside the project; materialized files
  make relocation easier. Paths cannot contain absolute, drive or URL syntax.
- Stay within 1 MiB for the descriptor, 4096 files, 64 MiB per file and 512 MiB total.

`Load` verifies every inventory entry, not only files used by the document. It
retains the manifest as an opaque JSON object. The producer must ensure that
manifest metadata and HTML agree. Font syntax, glyph coverage and HTML/CSS support
are checked by rendering, not by this loader. Inventory hashes establish consistency
with the descriptor, not producer authenticity. Keep the generation immutable while
loading; individual file checks are not an atomic filesystem snapshot.

Inspect the API or run the Go examples from the module root:

```sh
go doc ./internal/publication
go test ./internal/publication -run Example -v
```
