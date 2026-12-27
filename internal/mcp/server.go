// Package mcp wraps the Model Context Protocol server for stdio transport.
package mcp

import (
	"context"

	"github.com/kis9a/qf-mcp/internal/logz"
	"github.com/kis9a/qf-mcp/internal/nvim"
	"github.com/kis9a/qf-mcp/internal/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Server wraps the MCP server instance and Neovim client
type Server struct {
	mcpServer *mcp.Server
	nvim      *nvim.Client
}

// NewServer creates and configures a new MCP server instance
// If nvimAddress is empty, it will attempt to discover a Neovim instance
// allowHooks also offers qf.add_hooks, which can run any Vim command.
func NewServer(nvimAddress string, allowHooks bool) (*Server, error) {
	logz.Logger.Info().Msg("Creating new MCP server")

	var nvimClient *nvim.Client
	var err error

	if nvimAddress == "" {
		logz.Logger.Info().Msg("No Neovim address provided, attempting to discover")
		discoveredAddr, discErr := nvim.DiscoverNeovim()
		if discErr != nil {
			logz.Logger.Error().Err(discErr).Msg("Failed to discover Neovim instance")
			return nil, discErr
		}
		logz.Logger.Info().Str("address", discoveredAddr).Msg("Discovered Neovim instance")
		nvimClient, err = nvim.Connect(discoveredAddr)
	} else {
		logz.Logger.Info().Str("address", nvimAddress).Msg("Connecting to Neovim")
		nvimClient, err = nvim.Connect(nvimAddress)
	}

	if err != nil {
		logz.Logger.Error().Err(err).Msg("Failed to connect to Neovim")
		return nil, err
	}

	logz.Logger.Info().Msg("Successfully connected to Neovim")

	if err := nvimClient.CheckQfHooks(); err != nil {
		logz.Logger.Warn().Err(err).Msg("Hook system check failed")
		// Note: We log a warning but don't fail - core features work without hooks
	} else {
		logz.Logger.Info().Msg("Hook system detected and available")
	}

	impl := &mcp.Implementation{
		Name:    "qf-mcp",
		Version: "1.0.0",
	}
	mcpServer := mcp.NewServer(impl, nil)

	logz.Logger.Info().
		Str("name", "qf-mcp").
		Str("version", "1.0.0").
		Msg("MCP server created")

	if err := tools.RegisterTools(mcpServer, nvimClient, logz.Logger, allowHooks); err != nil {
		logz.Logger.Error().Err(err).Msg("Failed to register MCP tools")
		nvimClient.Close()
		return nil, err
	}

	return &Server{
		mcpServer: mcpServer,
		nvim:      nvimClient,
	}, nil
}

// Run serves on stdio until ctx is done or the client closes the connection.
func (s *Server) Run(ctx context.Context) error {
	logz.Logger.Info().Msg("Starting MCP server on stdio transport")

	transport := &mcp.StdioTransport{}

	logz.Logger.Info().Msg("MCP server transport initialized")

	session, err := s.mcpServer.Connect(ctx, transport, nil)
	if err != nil {
		logz.Logger.Error().Err(err).Msg("Failed to connect MCP server")
		return err
	}
	defer session.Close()

	logz.Logger.Info().Msg("MCP server running and waiting for messages")

	left := make(chan error, 1)
	go func() { left <- session.Wait() }()
	select {
	case <-ctx.Done():
	case err := <-left:
		logz.Logger.Info().Err(err).Msg("MCP client left")
	}
	logz.Logger.Info().Msg("MCP server shutting down")

	if s.nvim != nil {
		logz.Logger.Info().Msg("Closing Neovim connection")
		if err := s.nvim.Close(); err != nil {
			logz.Logger.Error().Err(err).Msg("Error closing Neovim connection")
		}
	}

	return ctx.Err()
}

func (s *Server) Close() error {
	if s.nvim != nil {
		return s.nvim.Close()
	}
	return nil
}
