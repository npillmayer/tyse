# cli

Call `cli.Run` from code inside the TySE module to parse flags and render without
terminating the calling process. Pass the executable name as `args[0]`, a nonnil
context and usable stdout/stderr writers. Run does not close the writers.

## Invoke the CLI

This program runs from the module root with the supplied example files:

```go
package main

import (
    "context"
    "os"

    "github.com/npillmayer/tyse/internal/cli"
)

func main() {
    if err := os.MkdirAll("output/pdf", 0755); err != nil {
        panic(err)
    }
    args := []string{
        "tyse", "--html", "examples/content.html",
        "--template", "examples/pages.html",
        "--fonts", "examples/fonts.yaml",
        "--output", "output/pdf/example.pdf",
    }
    code := cli.Run(context.Background(), args, os.Stdout, os.Stderr)
    os.Exit(code)
}
```

For project input, pass `--publication DIR`, `--template FILE` and `--output FILE`.
Project mode rejects `--html`, `--css`, `--font` and `--fonts`. Manual mode requires
`--html` and exactly one font option. See [command usage](../../cmd/tyse/README.md).

## Capture help or diagnostics

```go
package main

import (
    "bytes"
    "context"
    "fmt"

    "github.com/npillmayer/tyse/internal/cli"
)

func main() {
    var stdout, stderr bytes.Buffer
    code := cli.Run(context.Background(), []string{"tyse", "--help"}, &stdout, &stderr)
    fmt.Printf("exit=%d\n%s", code, stdout.String())
    if stderr.Len() != 0 {
        fmt.Print(stderr.String())
    }
}
```

Help/version use stdout. Errors and successful render summaries use stderr.
Use independent buffers for concurrent calls, or synchronize shared writers.

| Return code | Handle as |
| --- | --- |
| `0` | Success. |
| `2` | Invalid arguments or an output path aliasing an input. |
| `1` | Input, rendering, output or help-writer error. |
| `130` | Context cancellation. |

A nil context returns `1`. The caller installs any signal handling; cancel the
supplied context to request interruption at supported rendering boundaries.
The [command entry point](../../cmd/tyse/main.go) shows signal-aware invocation.

Run the package's Go examples from the module root:

```sh
go test ./internal/cli -run Example -v
go doc ./internal/cli.Run
```
