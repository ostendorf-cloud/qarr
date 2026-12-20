// SPDX-License-Identifier: Apache-2.0

// Command qarr-api serves the key-protected API that draws QR codes.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/ostendorf-cloud/qarr/internal/config"
	"github.com/ostendorf-cloud/qarr/internal/server"
	"github.com/ostendorf-cloud/qarr/internal/version"
)

const name = "qarr-api"

func main() {
	os.Exit(run(os.Args[1:]))
}

// run wires the process and returns its exit code.
func run(args []string) int {
	command := "serve"
	if len(args) > 0 {
		command = args[0]
	}
	switch command {
	case "--version", "version":
		fmt.Println(version.Line(name))
		return 0
	case "serve", "healthcheck":
	default:
		fmt.Fprintf(os.Stderr, "%s: unknown command %q, use serve, healthcheck, version or --version\n", name, command)
		return 2
	}

	cfg, err := config.Load(os.Getenv, os.ReadFile)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	if err != nil {
		logger.Error("invalid configuration", "error", err)
		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	if command == "healthcheck" {
		if err := server.Healthcheck(ctx, cfg); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
			return 1
		}
		return 0
	}

	srv, err := server.New(cfg, logger)
	if err != nil {
		logger.Error("cannot start", "error", err)
		return 1
	}
	if err := srv.Serve(ctx); err != nil {
		logger.Error("stopped with an error", "error", err)
		return 1
	}
	return 0
}
