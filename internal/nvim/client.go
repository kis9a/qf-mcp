// Package nvim provides a Neovim RPC client with timeout protection.
package nvim

import (
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/kis9a/qf-mcp/internal/errors"
	"github.com/kis9a/qf-mcp/internal/logz"
	"github.com/neovim/go-client/nvim"
)

// DefaultTimeout is the default timeout for Neovim operations
const DefaultTimeout = 30 * time.Second

// Client wraps the Neovim RPC client with timeout handling
type Client struct {
	nvim      *nvim.Nvim
	timeout   time.Duration
	serveErr  chan error // Channel to receive Serve() errors
	closeOnce sync.Once  // Ensures Close() is called only once
}

// Connect creates a new Neovim client connected to the specified address
// Address can be:
//   - Unix socket path (e.g., /tmp/nvim.sock)
//   - TCP address (e.g., localhost:6666)
func Connect(address string) (*Client, error) {
	normalizedAddr, err := ParseAddress(address)
	if err != nil {
		return nil, err
	}

	var conn net.Conn
	if strings.Contains(normalizedAddr, ":") {
		conn, err = net.Dial("tcp", normalizedAddr)
	} else {
		conn, err = net.Dial("unix", normalizedAddr)
	}

	if err != nil {
		return nil, errors.Newf(
			errors.ErrConnectionFailed,
			err,
			"failed to connect to Neovim at %s",
			normalizedAddr,
		)
	}

	nvimClient, err := nvim.New(conn, conn, conn, nil)
	if err != nil {
		conn.Close()
		return nil, errors.Newf(
			errors.ErrConnectionFailed,
			err,
			"failed to create Neovim client for %s",
			normalizedAddr,
		)
	}

	// Create client with error channel
	client := &Client{
		nvim:     nvimClient,
		timeout:  DefaultTimeout,
		serveErr: make(chan error, 1),
	}

	// This is CRITICAL - the go-client library requires this to handle RPC responses
	// We capture any errors from Serve() for proper error handling
	go func() {
		if err := nvimClient.Serve(); err != nil {
			logz.Logger.Error().Err(err).Msg("RPC handler error")
			select {
			case client.serveErr <- err:
			default:
				// Channel already has an error, don't block
			}
		}
	}()

	// Give the message handler a moment to start
	time.Sleep(100 * time.Millisecond)

	var version interface{}
	if err := client.Eval("v:version", &version); err != nil {
		conn.Close()
		return nil, errors.Newf(
			errors.ErrConnectionFailed,
			err,
			"connected to %s but failed to verify Neovim instance",
			normalizedAddr,
		)
	}

	return client, nil
}

func (c *Client) Close() error {
	var closeErr error
	c.closeOnce.Do(func() {
		if c.nvim != nil {
			closeErr = c.nvim.Close()
		}
		// Close the error channel to prevent goroutine leaks
		if c.serveErr != nil {
			close(c.serveErr)
		}
	})
	return closeErr
}

// CommandCtx executes a Vim command with context support (e.g., "echo 'hello'")
func (c *Client) CommandCtx(ctx context.Context, cmd string) error {
	if c.nvim == nil {
		return errors.New(
			errors.ErrNeovimNotConnected,
			"Neovim client not connected",
			nil,
		)
	}

	// Apply timeout to the provided context
	timeoutCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- c.nvim.Command(cmd)
	}()

	select {
	case err := <-done:
		if err != nil {
			return errors.Newf(
				errors.ErrUnknown,
				err,
				"failed to execute command: %s",
				cmd,
			)
		}
		return nil
	case <-timeoutCtx.Done():
		if timeoutCtx.Err() == context.DeadlineExceeded {
			return errors.Newf(
				errors.ErrTimeout,
				timeoutCtx.Err(),
				"command execution timed out after %v: %s",
				c.timeout,
				cmd,
			)
		}
		return errors.Newf(
			errors.ErrUnknown,
			timeoutCtx.Err(),
			"command execution canceled: %s",
			cmd,
		)
	}
}

// Command executes a Vim command (e.g., "echo 'hello'")
// Deprecated: Use CommandCtx for better context propagation
func (c *Client) Command(cmd string) error {
	return c.CommandCtx(context.Background(), cmd)
}

// EvalCtx evaluates a Vim expression with context support and stores the result in the provided interface
// Example: var version int; client.EvalCtx(ctx, "v:version", &version)
func (c *Client) EvalCtx(ctx context.Context, expr string, result interface{}) error {
	if c.nvim == nil {
		return errors.New(
			errors.ErrNeovimNotConnected,
			"Neovim client not connected",
			nil,
		)
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- c.nvim.Eval(expr, result)
	}()

	select {
	case err := <-done:
		if err != nil {
			return errors.Newf(
				errors.ErrUnknown,
				err,
				"failed to evaluate expression: %s",
				expr,
			)
		}
		return nil
	case <-timeoutCtx.Done():
		if timeoutCtx.Err() == context.DeadlineExceeded {
			return errors.Newf(
				errors.ErrTimeout,
				timeoutCtx.Err(),
				"expression evaluation timed out after %v: %s",
				c.timeout,
				expr,
			)
		}
		return errors.Newf(
			errors.ErrUnknown,
			timeoutCtx.Err(),
			"expression evaluation canceled: %s",
			expr,
		)
	}
}

// Eval evaluates a Vim expression and stores the result in the provided interface
// Example: var version int; client.Eval("v:version", &version)
// Deprecated: Use EvalCtx for better context propagation
func (c *Client) Eval(expr string, result interface{}) error {
	return c.EvalCtx(context.Background(), expr, result)
}

// CallCtx calls a Vim function with context support and stores the result in the provided interface
// Example: var exists int; client.CallCtx(ctx, "exists", &exists, "*getqflist")
func (c *Client) CallCtx(ctx context.Context, fn string, result interface{}, args ...interface{}) error {
	if c.nvim == nil {
		return errors.New(
			errors.ErrNeovimNotConnected,
			"Neovim client not connected",
			nil,
		)
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- c.nvim.Call(fn, result, args...)
	}()

	select {
	case err := <-done:
		if err != nil {
			return errors.Newf(
				errors.ErrUnknown,
				err,
				"failed to call function: %s",
				fn,
			)
		}
		return nil
	case <-timeoutCtx.Done():
		if timeoutCtx.Err() == context.DeadlineExceeded {
			return errors.Newf(
				errors.ErrTimeout,
				timeoutCtx.Err(),
				"function call timed out after %v: %s",
				c.timeout,
				fn,
			)
		}
		return errors.Newf(
			errors.ErrUnknown,
			timeoutCtx.Err(),
			"function call canceled: %s",
			fn,
		)
	}
}

// Call calls a Vim function and stores the result in the provided interface
// Example: var exists int; client.Call("exists", &exists, "*getqflist")
// Deprecated: Use CallCtx for better context propagation
func (c *Client) Call(fn string, result interface{}, args ...interface{}) error {
	return c.CallCtx(context.Background(), fn, result, args...)
}

func (c *Client) HasFunc(fn string) (bool, error) {
	var exists int
	pattern := fmt.Sprintf("*%s", fn)
	if err := c.Call("exists", &exists, pattern); err != nil {
		return false, err
	}
	return exists != 0, nil
}

// CheckQfHooks verifies that the hook system is available
// Returns nil if the hook system is detected, error otherwise
func (c *Client) CheckQfHooks() error {
	// Check for g:loaded_qfhooks variable which is set by the hook system plugin
	// This is more reliable than checking for specific functions
	var loaded int
	err := c.Eval("exists('g:loaded_qfhooks')", &loaded)
	if err != nil {
		return errors.Newf(
			errors.ErrUnknown,
			err,
			"failed to check for hook system availability",
		)
	}

	if loaded != 1 {
		return errors.New(
			errors.ErrHookSystemNotAvailable,
			"hook system is not available",
			nil,
		)
	}

	return nil
}

func (c *Client) SetTimeout(timeout time.Duration) {
	c.timeout = timeout
}
