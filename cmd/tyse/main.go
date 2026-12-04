// Command tyse renders a single HTML document through the sibling typesetting modules.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/npillmayer/tyse/internal/cli"
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	return cli.Run(ctx, os.Args, os.Stdout, os.Stderr)
}
