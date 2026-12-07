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
	// Return through this helper so signal cleanup runs before main calls os.Exit.
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	return cli.Run(ctx, os.Args, os.Stdout, os.Stderr)
}
