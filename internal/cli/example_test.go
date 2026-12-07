package cli_test

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/npillmayer/tyse/internal/cli"
)

func ExampleRun() {
	var stdout, stderr bytes.Buffer
	code := cli.Run(context.Background(), []string{"tyse", "--help"}, &stdout, &stderr)
	fmt.Println("exit:", code)
	fmt.Println("publication option:", strings.Contains(stdout.String(), "--publication"))
	fmt.Println("diagnostics:", stderr.Len())
	// Output:
	// exit: 0
	// publication option: true
	// diagnostics: 0
}
