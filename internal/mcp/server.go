// Package mcp wraps the Model Context Protocol server for stdio transport.
package mcp

import (
	"context"
	"sync"
	"time"

	"github.com/kis9a/qf-mcp/internal/logz"
	"github.com/kis9a/qf-mcp/internal/nvim"
	"github.com/kis9a/qf-mcp/internal/tools"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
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

// leaveTimeout is how long requests may still run after the client has left.
const leaveTimeout = 2 * time.Second

// watchedTransport closes left when nothing more can be read from the client.
// The session itself only ends after every request has been answered, and a
// Neovim that hangs never answers.
type watchedTransport struct {
	mcp.Transport
	left chan struct{}
}

func (t *watchedTransport) Connect(ctx context.Context) (mcp.Connection, error) {
	conn, err := t.Transport.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &watchedConn{Connection: conn, left: t.left}, nil
}

type watchedConn struct {
	mcp.Connection
	once sync.Once
	left chan struct{}
}

func (c *watchedConn) Read(ctx context.Context) (jsonrpc.Message, error) {
	msg, err := c.Connection.Read(ctx)
	if err != nil {
		c.once.Do(func() { close(c.left) })
	}
	return msg, err
}

// Run serves on stdio until ctx is done or the client closes the connection.
func (s *Server) Run(ctx context.Context) error {
	logz.Logger.Info().Msg("Starting MCP server on stdio transport")

	transport := &watchedTransport{Transport: &mcp.StdioTransport{}, left: make(chan struct{})}

	logz.Logger.Info().Msg("MCP server transport initialized")

	session, err := s.mcpServer.Connect(ctx, transport, nil)
	if err != nil {
		logz.Logger.Error().Err(err).Msg("Failed to connect MCP server")
		return err
	}

	logz.Logger.Info().Msg("MCP server running and waiting for messages")

	ended := make(chan error, 1)
	go func() { ended <- session.Wait() }()
	select {
	case <-ctx.Done():
	case err := <-ended:
		logz.Logger.Info().Err(err).Msg("MCP client left")
	case <-transport.left:
		select {
		case <-ctx.Done():
		case <-ended:
		case <-time.After(leaveTimeout):
			logz.Logger.Warn().Msg("MCP client left while Neovim did not answer")
		}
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
