#!/bin/bash
# Setup script for vim-qfhooks MCP integration tests
# This script starts a headless Neovim instance for testing

set -e

# Use a unique socket path to avoid conflicts
NVIM_LISTEN="/tmp/nvim-test-$$.sock"

# Clean up any existing socket
rm -f "$NVIM_LISTEN"

echo "=== vim-qfhooks MCP Test Setup ==="
echo ""
echo "Starting headless Neovim instance..."
echo "Socket: $NVIM_LISTEN"
echo ""

# Start Neovim in headless mode
nvim --listen "$NVIM_LISTEN" \
     --headless \
     --cmd "set noswapfile" \
     --cmd "set hidden" &

NVIM_PID=$!

# Function to clean up on exit
cleanup() {
    echo ""
    echo "Cleaning up..."
    if [ -n "$NVIM_PID" ]; then
        kill "$NVIM_PID" 2>/dev/null || true
        wait "$NVIM_PID" 2>/dev/null || true
    fi
    rm -f "$NVIM_LISTEN"
    echo "Done."
}

# Register cleanup on exit
trap cleanup EXIT INT TERM

# Wait for Neovim to be ready
echo "Waiting for Neovim to start..."
sleep 1

# Verify Neovim is running
if ! kill -0 "$NVIM_PID" 2>/dev/null; then
    echo "ERROR: Neovim failed to start"
    exit 1
fi

# Verify socket exists
if [ ! -S "$NVIM_LISTEN" ]; then
    echo "ERROR: Neovim socket not created at $NVIM_LISTEN"
    exit 1
fi

echo "Neovim is ready!"
echo ""
echo "Environment variables:"
echo "  export NVIM_TEST_ADDRESS=$NVIM_LISTEN"
echo "  export NVIM_PID=$NVIM_PID"
echo ""
echo "Run tests with:"
echo "  NVIM_TEST_ADDRESS=$NVIM_LISTEN go test ./test/... -v"
echo ""
echo "Or in a separate terminal:"
echo "  export NVIM_TEST_ADDRESS=$NVIM_LISTEN"
echo "  go test ./test/... -v"
echo ""
echo "Press Ctrl+C to stop Neovim and exit"
echo ""

# Export for current shell
export NVIM_TEST_ADDRESS="$NVIM_LISTEN"
export NVIM_PID="$NVIM_PID"

# If a command was provided, execute it
if [ $# -gt 0 ]; then
    echo "Executing: $@"
    echo ""
    "$@"
    exit_code=$?
    echo ""
    echo "Command exited with code: $exit_code"
    exit $exit_code
else
    # Otherwise, wait for user interrupt
    wait "$NVIM_PID"
fi
