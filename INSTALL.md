# Installation Guide

This guide walks you through installing and configuring the qf-mcp server.

## Table of Contents

- [Prerequisites](#prerequisites)
- [Method 1: Build from Source](#method-1-build-from-source)
- [Method 2: Pre-built Binaries](#method-2-pre-built-binaries-future)
- [Neovim Setup](#neovim-setup)
- [MCP Client Setup](#mcp-client-setup)
- [Verification](#verification)
- [Troubleshooting](#troubleshooting)

## Prerequisites

Before installing, ensure you have:

### Required

- **Neovim 0.9 or later**
  ```bash
  nvim --version
  # Should show NVIM v0.9.0 or higher
  ```

- **Go 1.23 or later** (for building from source)
  ```bash
  go version
  # Should show go1.23 or higher
  ```

### Optional

- **Hook system plugin** - Enables advanced hook functionality
  - Note: Core MCP server features work without this

## Method 1: Build from Source

This is currently the recommended installation method.

### Step 1: Clone the Repository

```bash
# Clone the repository
git clone https://github.com/kis9a/qf-mcp.git

# Navigate to the directory
cd qf-mcp
```

### Step 2: Install Dependencies

```bash
# Download Go module dependencies
go mod download

# Verify dependencies
go mod verify
```

### Step 3: Build the Binary

```bash
# Build the binary
go build -o qf-mcp ./cmd/qf-mcp

# Verify the build
./qf-mcp --help
```

You should see output showing the available command-line flags.

### Step 4: Install to PATH

Choose one of the following installation locations:

**Option A: User binary directory (recommended)**
```bash
# Create bin directory if it doesn't exist
mkdir -p ~/bin

# Copy binary
cp qf-mcp ~/bin/

# Add to PATH if not already (add to ~/.bashrc or ~/.zshrc)
export PATH="$HOME/bin:$PATH"
```

**Option B: System-wide installation**
```bash
# Requires sudo
sudo cp qf-mcp /usr/local/bin/

# Verify
which qf-mcp
# Should output: /usr/local/bin/qf-mcp
```

**Option C: Use in place**
```bash
# Just use the binary from the build directory
# Provide full path when configuring MCP clients
```

### Step 5: Verify Installation

```bash
# Check the binary is accessible
qf-mcp --help

# Should display usage information
```

## Method 2: Pre-built Binaries (Future)

Pre-built binaries will be available in future releases on the GitHub releases page.

## Neovim Setup

### Option 1: Start Neovim with --listen Flag

The simplest approach is to start Neovim with the `--listen` flag:

```bash
# Using a Unix socket (recommended)
nvim --listen /tmp/nvim.sock

# Or using TCP
nvim --listen localhost:6666
```

**Pros:**
- Simple and explicit
- Easy to debug

**Cons:**
- Must remember to use flag every time
- Need to pass socket path to MCP server

### Option 2: Auto-start Server in init.vim/init.lua

Configure Neovim to automatically start the RPC server on launch.

**For init.vim:**
```vim
" Add to ~/.config/nvim/init.vim or ~/.vimrc

" Start RPC server automatically
if has('nvim')
    call serverstart('/tmp/nvim.sock')
endif
```

**For init.lua:**
```lua
-- Add to ~/.config/nvim/init.lua

-- Start RPC server automatically
if vim.fn.has('nvim') == 1 then
    vim.fn.serverstart('/tmp/nvim.sock')
end
```

**Pros:**
- Automatic, no need to remember
- Consistent socket path

**Cons:**
- Socket persists between sessions (need to clean up)
- May conflict if multiple Neovim instances

### Option 3: Dynamic Socket per Session

Create a unique socket for each session:

```lua
-- Add to ~/.config/nvim/init.lua

local socket_dir = vim.fn.stdpath('run') or '/tmp'
local socket_path = socket_dir .. '/nvim-' .. vim.fn.getpid() .. '.sock'
vim.fn.serverstart(socket_path)

-- Optionally, write to a known location
local socket_link = '/tmp/nvim.sock'
vim.fn.system({'ln', '-sf', socket_path, socket_link})
```

**Pros:**
- No conflicts between sessions
- Clean per-session setup

**Cons:**
- More complex configuration

### Install Hook System Plugin (Optional)

The hook system plugin enables advanced hook functionality. It's optional - core features work without it.

Installation instructions for the hook system plugin will be provided separately if needed.
```

## MCP Client Setup

### Claude Desktop

Claude Desktop is the most common MCP client.

#### Step 1: Locate Configuration File

The configuration file location depends on your OS:

- **macOS:** `~/Library/Application Support/Claude/claude_desktop_config.json`
- **Linux:** `~/.config/Claude/claude_desktop_config.json`
- **Windows:** `%APPDATA%\Claude\claude_desktop_config.json`

#### Step 2: Edit Configuration

Create or edit the `claude_desktop_config.json` file:

```json
{
  "mcpServers": {
    "qf-mcp": {
      "command": "/usr/local/bin/qf-mcp",
      "args": [
        "--nvim-address",
        "/tmp/nvim.sock"
      ],
      "env": {
        "LOG_LEVEL": "info"
      }
    }
  }
}
```

**Important:** Update the `command` path to match where you installed `qf-mcp`.

**Find your qf-mcp path:**
```bash
which qf-mcp
# Use this path in the "command" field
```

#### Step 3: Restart Claude Desktop

Completely quit and restart Claude Desktop for changes to take effect.

### Alternative: Use Environment Variable

Instead of specifying `--nvim-address` in args, you can use the `NVIM_LISTEN_ADDRESS` environment variable:

```json
{
  "mcpServers": {
    "qf-mcp": {
      "command": "/usr/local/bin/qf-mcp",
      "env": {
        "NVIM_LISTEN_ADDRESS": "/tmp/nvim.sock",
        "LOG_LEVEL": "info"
      }
    }
  }
}
```

### Other MCP Clients

For other MCP clients, consult their documentation on adding MCP servers. Generally, you'll need to:

1. Specify the command: `/path/to/qf-mcp`
2. Provide the Neovim address via `--nvim-address` flag or `NVIM_LISTEN_ADDRESS` env var
3. Configure stdio transport (most MCP servers use stdio)

## Verification

### Step 1: Verify Neovim is Listening

```bash
# Check socket exists
ls -l /tmp/nvim.sock

# Should show something like:
# srw------- 1 user user 0 Jan 1 12:00 /tmp/nvim.sock
```

### Step 2: Test MCP Server Manually

Start the MCP server and test basic connectivity:

```bash
# Start Neovim in one terminal
nvim --listen /tmp/nvim.sock

# In another terminal, start the MCP server
qf-mcp --nvim-address /tmp/nvim.sock
```

You should see:
```
=== qf-mcp Server ===
Starting MCP server on stdio transport...
Logs will appear below (JSON format)

{"level":"info","address":"/tmp/nvim.sock","message":"Using --nvim-address from command line"}
{"level":"info","message":"MCP server initialized successfully"}
```

Press Ctrl+C to stop the server.

### Step 3: Test in Claude Desktop

1. Start Neovim with `--listen /tmp/nvim.sock`
2. Open Claude Desktop
3. Look for the hammer icon (🔨) in the input area
4. Click it to see available tools
5. You should see:
   - `qf.set_list`
   - `qf.get_cursor_item`
   - `qf.jump`
   - `qf.add_hooks` (only with `--allow-hooks`)
   - `vim.cmd`
   - `health_check`

### Step 4: Run Health Check

In Claude Desktop, send this message:

```
Use the health_check tool to verify the qf-mcp server is working correctly.
```

Claude should respond with the health check results, showing:
- `neovimConnected: true`
- `qfhooksInstalled: true` (if hook system installed) or `false` (if not)

### Step 5: Test Basic Functionality

Try this workflow in Claude:

```
Create a quickfix list with these items:
- File: /tmp/test1.txt, Line: 10, Text: "Test error 1"
- File: /tmp/test2.txt, Line: 20, Text: "Test error 2"

Then jump to the first item and show me the details.
```

Claude should:
1. Use `qf.set_list` to create the list
2. Use `qf.jump` to navigate to the first item
3. Use `qf.get_cursor_item` to retrieve details

## Troubleshooting

### MCP Server Not Found in Claude Desktop

**Symptom:** Tools don't appear in Claude Desktop

**Solutions:**
1. Check the configuration file path is correct for your OS
2. Verify JSON syntax is valid (use a JSON validator)
3. Ensure `command` path points to the actual binary
   ```bash
   # Test the path from config
   /usr/local/bin/qf-mcp --help
   ```
4. Check Claude Desktop logs:
   - macOS: `~/Library/Logs/Claude/mcp*.log`
   - Look for error messages about the server

### Connection Refused

**Symptom:** `Failed to connect to Neovim`

**Solutions:**
1. Verify Neovim is running:
   ```bash
   ls -l /tmp/nvim.sock
   ```
2. Check socket path matches in both places:
   - Neovim: `--listen /tmp/nvim.sock`
   - MCP config: `"args": ["--nvim-address", "/tmp/nvim.sock"]`
3. Try connecting manually:
   ```bash
   # Install nvim-tools
   npm install -g neovim

   # Test connection
   node -e "const neovim = require('neovim'); neovim.attach({socket: '/tmp/nvim.sock'}).then(n => n.command('echo \"connected\"'))"
   ```

### Permission Denied

**Symptom:** Cannot connect to socket

**Solutions:**
1. Check socket permissions:
   ```bash
   ls -l /tmp/nvim.sock
   ```
2. Ensure MCP server runs as same user as Neovim
3. Use a socket in your home directory:
   ```bash
   nvim --listen ~/.nvim.sock
   ```

### Server Starts But Tools Don't Work

**Symptom:** Tools appear but fail when used

**Solutions:**
1. Check Neovim is responsive:
   ```vim
   :echo "Neovim is responsive"
   ```
2. Run health check in Claude to see specific error
3. Check MCP server logs in Claude Desktop logs directory
4. Verify Neovim version is 0.9+:
   ```bash
   nvim --version
   ```

### Hook System Not Detected

**Symptom:** `qfhooksInstalled: false` in health check

**This is OK:** The server works without the hook system. You'll just miss advanced hook features.

**To enable hooks:**
1. Install the vim-qfhooks plugin
2. Restart Neovim
3. Verify the plugin is loaded
4. To let the client add hooks itself, start the server with `--allow-hooks`. Hooks can run any Vim command

### Build Errors

**Symptom:** `go build` fails

**Solutions:**
1. Verify Go version:
   ```bash
   go version  # Should be 1.23+
   ```
2. Clean and retry:
   ```bash
   go clean -cache
   go mod tidy
   go build -o qf-mcp ./cmd/qf-mcp
   ```
3. Check for Go environment issues:
   ```bash
   go env
   ```

## Next Steps

Once installed and verified:

1. Read the [README.md](README.md) for tool documentation
2. Try the example workflows in Claude Desktop
3. Explore the `qf.add_hooks` tool for advanced automation

## Getting Help

If you encounter issues not covered here:

- Check [GitHub Issues](https://github.com/kis9a/qf-mcp/issues)
- Review Claude Desktop logs for error details
- Join [GitHub Discussions](https://github.com/kis9a/qf-mcp/discussions)

## Updating

To update to the latest version:

```bash
# Pull latest changes
cd qf-mcp
git pull

# Rebuild
go build -o qf-mcp ./cmd/qf-mcp

# Reinstall
cp qf-mcp ~/bin/  # or your installation location

# Restart Claude Desktop
```
