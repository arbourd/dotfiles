package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/arbourd/dotfiles/internal/cli"
	"github.com/arbourd/dotfiles/internal/env"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := cli.Main(ctx, env.FromOS(), version, os.Args[1:])
	stop()
	os.Exit(code)
}
