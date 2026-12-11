package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/arbourd/dotfiles/internal/cli"
	"github.com/arbourd/dotfiles/internal/env"
)

// Release builds set version and commit through linker flags.
var (
	version = "dev"
	commit  = "unknown"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := cli.Main(ctx, env.FromOS(), version, commit, os.Args[1:])
	stop()
	os.Exit(code)
}
