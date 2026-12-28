package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/kis9a/qf-mcp/internal/logz"
	"github.com/kis9a/qf-mcp/internal/mcp"
)

func main() {
	nvimAddress := flag.String("nvim-address", "", "Neovim RPC address (Unix socket path or TCP address like localhost:6666). If not specified, uses NVIM_LISTEN_ADDRESS environment variable.")
	allowHooks := flag.Bool("allow-hooks", false, "Also offer qf.add_hooks, which lets the client run any Vim command (needs vim-qfhooks).")
	flag.Parse()

	logz.Init()

	fmt.Fprintln(os.Stderr, "=== vim-qfhooks MCP Server ===")
	fmt.Fprintln(os.Stderr, "Starting MCP server on stdio transport...")
	fmt.Fprintln(os.Stderr, "Logs will appear below (JSON format)")
	fmt.Fprintln(os.Stderr, "")

	addr := *nvimAddress
	if addr == "" {
		addr = os.Getenv("NVIM_LISTEN_ADDRESS")
		if addr != "" {
			logz.Logger.Info().
				Str("address", addr).
				Msg("Using NVIM_LISTEN_ADDRESS from environment")
		}
	} else {
		logz.Logger.Info().
			Str("address", addr).
			Msg("Using --nvim-address from command line")
	}

	server, err := mcp.NewServer(addr, *allowHooks)
	if err != nil {
		logz.Logger.Fatal().Err(err).Msg("Failed to create MCP server")
	}

	logz.Logger.Info().Msg("MCP server initialized successfully")

	// Until here a signal just ends the process: a Neovim that hangs would hold up
	// an orderly exit.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		logz.Logger.Info().
			Str("signal", sig.String()).
			Msg("Received shutdown signal")
		cancel()
	}()

	if err := server.Run(ctx); err != nil && err != context.Canceled {
		logz.Logger.Error().Err(err).Msg("MCP server error")
		os.Exit(1)
	}

	logz.Logger.Info().Msg("MCP server stopped gracefully")
}
