# tyse command

Run commands below from the TySE module root. Use Go 1.27.4 or newer and the
sibling checkouts named in [go.mod](../../go.mod).

## Render local HTML

```sh
mkdir -p bin output/pdf
go build -o bin/tyse ./cmd/tyse
bin/tyse --html examples/content.html \
  --template examples/pages.html \
  --font ../opentype/testdata/fonts/GentiumPlus-R.ttf \
  --output output/pdf/example.pdf
```

Replace `--font FILE` with `--fonts examples/fonts.yaml` to use a mapping of
style rules and fallback fonts. Choose exactly one font option in manual mode.
Use `--css FILE` for additional content CSS and `--template-css FILE` for page
template CSS. Relative option paths use the working directory; font-mapping paths
use the mapping's directory.

## Render a prepared project

```sh
bin/tyse --publication /path/to/prepared-project \
  --template examples/pages.html \
  --output output/pdf/publication.pdf
```

The directory must contain the [version-1 descriptor](../../doc/PREPARED-PROJECT.md)
and all inventoried files. Do not combine `--publication` with manual HTML, content
CSS or font flags. `--template-css` is available in both input modes. Change project
styles during preparation and update the inventory; article starts follow CSS.

## Inspect options and handle failures

```sh
bin/tyse --help
bin/tyse --version
```

Use `hyphens:none` content and supported static TrueType fonts. Supply CSS as
embedded head styles or explicit files; linked stylesheet elements are rejected.
See the [usage guide](../../README.md) for mappings and supported inputs.

Create the output's parent directory before invoking TySE. Successful rendering
replaces the destination atomically; failures preserve its previous contents.
Input files cannot also be output files. PDF output to stdout is unsupported.

| Exit code | Meaning |
| --- | --- |
| `0` | Success, help or version. |
| `2` | Argument error or output aliasing an input. |
| `1` | Processing or output error. |
| `130` | Cancellation. |

Help/version text goes to stdout; completion messages and errors go to stderr.
Ctrl+C or SIGTERM requests cancellation. A synchronous layout operation may finish
before cancellation is observed.
