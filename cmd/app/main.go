package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"documents/config"
	"documents/internal/app"
)

func main() {
	c, err := config.New()
	if err != nil {
		slog.Error("config.New", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := app.Run(ctx, c); err != nil {
		slog.Error("app.Run", "error", err)
		os.Exit(1)
	}
}
