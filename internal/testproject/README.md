# testproject

Create a temporary prepared project in tests inside the TySE module. `New(t)`
writes two articles, ordered CSS, manifest/report JSON, a resolved mapping and
three real font files with an inventory. The test owns automatic cleanup.

The helper reads fonts at `../../../opentype/testdata/fonts` relative to the test's
working directory. Use it from packages two levels below the module root, such as
`internal/publication`, with the sibling OpenType checkout present. Fixture edits
and path names must be trusted test data.

## Render a fixture

Place this test in an internal package two levels below the module root. For an
existing package, change `example_test` to that package's external test name
(for example, `publication_test`):

```go
package example_test

import (
    "context"
    "testing"

    "github.com/npillmayer/tyse/internal/testproject"
    "github.com/npillmayer/tyse/internal/typeset"
)

func TestPreparedInput(t *testing.T) {
    project := testproject.New(t)
    _, summary, err := typeset.Render(context.Background(), typeset.Options{
        PublicationDir: project.Dir,
        TemplateFile:   "../../examples/pages.html",
    })
    if err != nil {
        t.Fatal(err)
    }
    if summary.Pages != 2 {
        t.Fatalf("pages=%d, want 2", summary.Pages)
    }
}
```

## Change valid content

Edit a payload, then call `Write` to write files and recompute the inventory:

```go
project := testproject.New(t)
project.Files["tyse/print.css"] = []byte(`
body { font-size: 20px; }
section + section { break-before: auto; }
`)
project.Write(t)
```

`Write` replaces `Descriptor.Files` with entries sorted by path, then writes the
descriptor. Other descriptor fields retain your edits. Deleting a map entry omits
it from the next inventory but does not delete an existing disk file; remove that
file explicitly when a test requires its absence.

## Construct failing inputs

To test descriptor validation, change metadata and call `WriteDescriptor`:

```go
project := testproject.New(t)
project.Descriptor.SchemaVersion = 999
project.WriteDescriptor(t)
```

To test tampering, change disk bytes without refreshing hashes:

```go
project := testproject.New(t)
name := filepath.Join(project.Dir, project.Descriptor.HTML)
if err := os.WriteFile(name, []byte("changed after inventory"), 0600); err != nil {
    t.Fatal(err)
}
```

The last example needs `os` and `path/filepath` imports. Both write helpers report
setup errors through `t.Fatal`. `WriteDescriptor` neither recomputes hashes nor
validates the descriptor, so it can write intentionally invalid metadata. Call
fixture mutation methods from one test goroutine.

These are synthetic consumer inputs. To test real font collection or Hugo
preparation, invoke those tools separately and load their resulting package.
