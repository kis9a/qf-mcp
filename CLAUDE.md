# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Model Context Protocol (MCP) server that enables AI assistants to interact with Vim's quickfix and location lists through Neovim's RPC interface. The server exposes 7 MCP tools that allow programmatic control of quickfix navigation, hook management, and Vim command execution.

## Development Commands

### Build
```bash
go build -o qf-mcp ./cmd/qf-mcp
```

### Run Tests
```bash
# Unit tests
go test ./internal/... -v

# Integration tests (requires running Neovim instance)
# Terminal 1: Start Neovim
nvim --listen /tmp/nvim-test.sock --headless

# Terminal 2: Run integration tests
NVIM_TEST_ADDRESS=/tmp/nvim-test.sock go test ./test/... -v

# Or use the helper script (starts Neovim automatically)
./test/setup_test.sh go test ./test/... -v
```

### Run the Server
```bash
# With Unix socket
qf-mcp --nvim-address /tmp/nvim.sock

# Using environment variable
NVIM_LISTEN_ADDRESS=/tmp/nvim.sock qf-mcp

# With TCP socket
qf-mcp --nvim-address localhost:6666
```

## Architecture

The codebase follows a layered architecture:

```
cmd/qf-mcp/main.go
    ↓ creates
internal/mcp/server.go (MCP Server)
    ↓ registers
internal/tools/*.go (Tool implementations)
    ↓ uses
internal/nvim/client.go (Neovim RPC wrapper)
    ↓ communicates via msgpack-rpc
Neovim instance (--listen)
```

### Key Components

1. **MCP Layer** (`internal/mcp/server.go`)
   - Wraps the MCP SDK server
   - Manages stdio transport for MCP protocol
   - Handles server lifecycle and graceful shutdown
   - Connects to Neovim on startup

2. **Tools Layer** (`internal/tools/`)
   - Each tool has its own file: `qf_set_list.go`, `qf_get_item.go`, `qf_jump.go`, `qf_hooks.go`, `vim_cmd.go`, `health.go`, `qf_get_list.go`
   - `register.go` registers all tools with the MCP server
   - `types.go` defines shared data structures
   - Tools communicate with Neovim via the client wrapper

3. **Neovim Client** (`internal/nvim/`)
   - `client.go`: Wraps neovim/go-client with timeout handling (30s default)
   - `connection.go`: Handles address parsing and discovery
   - All RPC calls use goroutines + channels for timeout protection
   - Critical: `Serve()` must run in a goroutine for the RPC client to work

4. **Error Handling** (`internal/errors/errors.go`)
   - Structured error codes (1xxx for connection, 2xxx for validation, 4xxx for security, 5xxx for timeouts)
   - `QFMCPError` wraps errors with codes and context
   - All tool errors should return structured errors with appropriate codes

5. **Logging** (`internal/logz/logger.go`)
   - Uses zerolog for structured JSON logging
   - All logs go to stderr (stdout is reserved for MCP protocol)
   - Set LOG_LEVEL environment variable to control verbosity

## Critical Implementation Details

### Neovim RPC Client Pattern

When using the neovim/go-client library, you **must** start the message handler in a goroutine:

```go
nvimClient, _ := nvim.New(conn, conn, conn, nil)
go func() {
    nvimClient.Serve()  // REQUIRED - without this, RPC calls hang forever
}()
time.Sleep(100 * time.Millisecond)  // Give handler time to start
```

See `internal/nvim/client.go:67-75` for the canonical implementation.

### Timeout Pattern

All Neovim operations use a timeout pattern to prevent hangs:

```go
ctx, cancel := context.WithTimeout(context.Background(), c.timeout)
defer cancel()

done := make(chan error, 1)
go func() {
    done <- c.nvim.Call(fn, result, args...)
}()

select {
case err := <-done:
    return err
case <-ctx.Done():
    return errors.Newf(errors.ErrTimeout, ...)
}
```

This pattern is used in `Command()`, `Eval()`, and `Call()` methods in `internal/nvim/client.go`.

### Security: Command Whitelist

The `vim.cmd` tool enforces a strict command whitelist in `internal/tools/vim_cmd.go:13-36`. Only approved commands can be executed. When adding new commands:

1. Add to `allowedCommands` slice
2. Check for dangerous characters (pipes, semicolons, shell escapes)
3. Return `errors.ErrCommandNotAllowed` (code 4001) for violations

### Hook System Integration

The server has a graceful fallback strategy:
- Checks for hook system availability on startup
- Logs warning if not found but continues operation
- Tools that require hooks return specific errors at runtime
- `SetList` and `Jump` tools prefer hook API when available but fall back to standard Vim commands

Check implementation in `internal/nvim/client.go:238-262` and tool files.

## Testing Strategy

### Unit Tests
- Test individual tool parameter parsing and validation
- Mock Neovim client responses
- Focus on error handling and edge cases

### Integration Tests
- Require a real Neovim instance with `--listen` flag
- Use `setup_test.sh` to start Neovim in headless mode
- Test actual RPC communication and quickfix operations
- See `test/integration_test.go` for examples

### Manual Testing
1. Start Neovim: `nvim --listen /tmp/nvim.sock`
2. Build and run server: `go build -o qf-mcp ./cmd/qf-mcp && ./qf-mcp --nvim-address /tmp/nvim.sock`
3. Send MCP messages via stdin (JSON-RPC format)

## Debugging

### Enable Debug Logging
```bash
LOG_LEVEL=debug qf-mcp --nvim-address /tmp/nvim.sock
```

### Common Issues

**Timeout errors (5001)**:
- Check if Neovim is responsive
- Look for long-running processes in Neovim
- Verify the RPC connection with `:echo serverstart('/tmp/nvim.sock')` in Neovim

**Connection refused (1004)**:
- Verify Neovim is running: `ls -l /tmp/nvim.sock`
- Check socket permissions match the user running qf-mcp
- Ensure Neovim was started with `--listen` or `serverstart()` was called

**Command not allowed (4001)**:
- Command is not in whitelist - check `internal/tools/vim_cmd.go:13-36`
- Add to whitelist if safe, otherwise use `qf.add_hooks` for custom VimScript

## Dependencies

- `github.com/modelcontextprotocol/go-sdk` - MCP protocol implementation
- `github.com/neovim/go-client` - Neovim RPC client (msgpack-rpc)
- `github.com/rs/zerolog` - Structured logging

Go version: 1.23.0 (see `go.mod`)

## MCP Protocol Details

The server uses stdio transport:
- Reads JSON-RPC messages from stdin
- Writes responses to stdout
- Logs to stderr (never pollute stdout)

All tool handlers follow the pattern in `internal/tools/register.go`:
1. Parse `CallToolRequest.Params.Arguments` as JSON
2. Validate parameters against schema
3. Execute tool logic
4. Return `CallToolResult` with JSON content or error

## Code Patterns

### Error Returns
Always use structured errors:
```go
return errors.Newf(errors.ErrTimeout, err, "operation timed out: %s", op)
```

### Logging
Use structured logging with context:
```go
t.logger.Info().Str("command", cmd).Msg("Executing command")
```

### Tool Registration
Each tool needs:
1. Implementation in `internal/tools/tool_name.go`
2. Registration function in `internal/tools/register.go`
3. Input schema function
4. Parameter parsing function
