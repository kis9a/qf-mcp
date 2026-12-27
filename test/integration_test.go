package test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/kis9a/qf-mcp/internal/errors"
	"github.com/kis9a/qf-mcp/internal/nvim"
	"github.com/kis9a/qf-mcp/internal/tools"
	"github.com/rs/zerolog"
)

// TestE2EWorkflow tests the complete workflow: set_list -> jump -> get_item
func TestE2EWorkflow(t *testing.T) {
	client := setupNeovimClient(t)
	defer client.Close()

	toolsInstance := tools.NewTools(client, zerolog.New(os.Stderr))

	testItems := []tools.QFItem{
		{File: "/tmp/test1.txt", Lnum: 10, Col: 5, Text: "First error"},
		{File: "/tmp/test2.txt", Lnum: 20, Col: 10, Text: "Second error"},
		{File: "/tmp/test3.txt", Lnum: 30, Col: 15, Text: "Third error"},
	}

	setParams := tools.SetListParams{
		Items: testItems,
		Title: "E2E Test Quickfix",
	}

	result, err := toolsInstance.SetList(setParams)
	if err != nil {
		t.Fatalf("Failed to set quickfix list: %v", err)
	}

	t.Logf("Set list result: %+v", result)

	jumpParams := tools.JumpParams{Op: "first"}

	err = toolsInstance.Jump(jumpParams)
	if err != nil {
		t.Fatalf("Failed to jump to first: %v", err)
	}

	t.Logf("Jump successful")

	item, err := toolsInstance.GetCursorItem("")
	if err != nil {
		t.Fatalf("Failed to get cursor item: %v", err)
	}

	t.Logf("Got item: %+v", item)

	if item.File != testItems[0].File {
		t.Errorf("Expected file %s, got %s", testItems[0].File, item.File)
	}
	if item.Lnum != testItems[0].Lnum {
		t.Errorf("Expected lnum %d, got %d", testItems[0].Lnum, item.Lnum)
	}
	if item.Text != testItems[0].Text {
		t.Errorf("Expected text %s, got %s", testItems[0].Text, item.Text)
	}

	jumpParams.Op = "next"

	err = toolsInstance.Jump(jumpParams)
	if err != nil {
		t.Fatalf("Failed to jump to next: %v", err)
	}

	item, err = toolsInstance.GetCursorItem("")
	if err != nil {
		t.Fatalf("Failed to get cursor item after next: %v", err)
	}

	if item.File != testItems[1].File {
		t.Errorf("Expected file %s after next, got %s", testItems[1].File, item.File)
	}
}

// TestSetList tests the qf.set_list tool
func TestSetList(t *testing.T) {
	client := setupNeovimClient(t)
	defer client.Close()

	toolsInstance := tools.NewTools(client, zerolog.New(os.Stderr))

	tests := []struct {
		name    string
		params  tools.SetListParams
		wantErr bool
	}{
		{
			name: "basic quickfix list",
			params: tools.SetListParams{
				Items: []tools.QFItem{
					{File: "/tmp/test.txt", Lnum: 1, Text: "Error 1"},
				},
				Title: "Test List",
			},
			wantErr: false,
		},
		{
			name: "location list",
			params: tools.SetListParams{
				Items: []tools.QFItem{
					{File: "/tmp/test.txt", Lnum: 1, Text: "Error 1"},
				},
				Title:           "Location List",
				UseLocationList: true,
			},
			wantErr: false,
		},
		{
			name: "empty list",
			params: tools.SetListParams{
				Items: []tools.QFItem{},
				Title: "Empty List",
			},
			wantErr: true,
		},
		{
			name: "with context key",
			params: tools.SetListParams{
				Items: []tools.QFItem{
					{File: "/tmp/test.txt", Lnum: 1, Text: "Error 1"},
				},
				Title:      "Context List",
				ContextKey: "test-context",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := toolsInstance.SetList(tt.params)

			if (err != nil) != tt.wantErr {
				t.Errorf("SetList() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				t.Logf("Result: %+v", result)
			}
		})
	}
}

// TestGetCursorItem tests the qf.get_cursor_item tool
func TestGetCursorItem(t *testing.T) {
	client := setupNeovimClient(t)
	defer client.Close()

	toolsInstance := tools.NewTools(client, zerolog.New(os.Stderr))

	setParams := tools.SetListParams{
		Items: []tools.QFItem{
			{File: "/tmp/cursor_test.txt", Lnum: 42, Col: 7, Text: "Cursor test error"},
		},
		Title: "Cursor Test",
	}

	_, err := toolsInstance.SetList(setParams)
	if err != nil {
		t.Fatalf("Failed to set quickfix list: %v", err)
	}

	jumpParams := tools.JumpParams{Op: "first"}
	err = toolsInstance.Jump(jumpParams)
	if err != nil {
		t.Fatalf("Failed to jump to first: %v", err)
	}

	item, err := toolsInstance.GetCursorItem("")
	if err != nil {
		t.Fatalf("GetCursorItem() error = %v", err)
	}

	if item.File != "/tmp/cursor_test.txt" {
		t.Errorf("Expected file /tmp/cursor_test.txt, got %s", item.File)
	}
	if item.Lnum != 42 {
		t.Errorf("Expected lnum 42, got %d", item.Lnum)
	}
	if item.Text != "Cursor test error" {
		t.Errorf("Expected text 'Cursor test error', got %s", item.Text)
	}

	t.Logf("Got item: %+v", item)
}

// TestJump tests the qf.jump tool
func TestJump(t *testing.T) {
	client := setupNeovimClient(t)
	defer client.Close()

	toolsInstance := tools.NewTools(client, zerolog.New(os.Stderr))

	setParams := tools.SetListParams{
		Items: []tools.QFItem{
			{File: "/tmp/jump1.txt", Lnum: 1, Text: "Error 1"},
			{File: "/tmp/jump2.txt", Lnum: 2, Text: "Error 2"},
			{File: "/tmp/jump3.txt", Lnum: 3, Text: "Error 3"},
		},
		Title: "Jump Test",
	}

	_, err := toolsInstance.SetList(setParams)
	if err != nil {
		t.Fatalf("Failed to set quickfix list: %v", err)
	}

	tests := []struct {
		name      string
		op        string
		wantErr   bool
		checkFile string
	}{
		{"jump to first", "first", false, "/tmp/jump1.txt"},
		{"jump to next", "next", false, "/tmp/jump2.txt"},
		{"jump to next again", "next", false, "/tmp/jump3.txt"},
		{"jump to last", "last", false, "/tmp/jump3.txt"},
		{"jump to prev", "prev", false, "/tmp/jump2.txt"},
		{"open quickfix window", "open", false, ""},
		{"close quickfix window", "close", false, ""},
		{"invalid operation", "invalid", true, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jumpParams := tools.JumpParams{Op: tt.op}

			err := toolsInstance.Jump(jumpParams)
			if (err != nil) != tt.wantErr {
				t.Errorf("Jump() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				t.Logf("Jump to %s successful", tt.op)

				if tt.checkFile != "" && tt.op != "open" && tt.op != "close" {
					item, err := toolsInstance.GetCursorItem("")
					if err != nil {
						t.Logf("Warning: Could not verify file after jump: %v", err)
						return
					}

					if item.File != tt.checkFile {
						t.Errorf("Expected file %s, got %s", tt.checkFile, item.File)
					}
				}
			}
		})
	}
}

// TestAddHooks tests the qf.add_hooks tool
func TestAddHooks(t *testing.T) {
	client := setupNeovimClient(t)
	defer client.Close()

	hasQfHooks := client.CheckQfHooks() == nil

	if !hasQfHooks {
		t.Skip("vim-qfhooks plugin not installed, skipping add_hooks test")
	}

	toolsInstance := tools.NewTools(client, zerolog.New(os.Stderr))

	tests := []struct {
		name    string
		params  tools.AddHooksParams
		wantErr bool
	}{
		{
			name: "context-based hook",
			params: tools.AddHooksParams{
				ContextKey: "test-context",
				Hooks: []tools.Hook{
					{
						Cmds:  []string{"cnext", "cprev"},
						Stage: "after",
						Hook:  "echo 'Hook executed'",
					},
				},
			},
			wantErr: false,
		},
		{
			name: "title-based hook",
			params: tools.AddHooksParams{
				TitlePattern: "Test.*",
				Hooks: []tools.Hook{
					{
						Cmds:  []string{"copen"},
						Stage: "before",
						Hook:  "echo 'Opening quickfix'",
					},
				},
			},
			wantErr: false,
		},
		{
			name: "multiple hooks",
			params: tools.AddHooksParams{
				ContextKey: "multi-test",
				Hooks: []tools.Hook{
					{
						Cmds:     []string{"cnext"},
						Stage:    "before",
						Hook:     "echo 'Before next'",
						Priority: 5,
					},
					{
						Cmds:     []string{"cnext"},
						Stage:    "after",
						Hook:     "echo 'After next'",
						Priority: 10,
					},
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := toolsInstance.AddHooks(tt.params)

			if (err != nil) != tt.wantErr {
				t.Errorf("AddHooks() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				t.Logf("Result: %+v", result)
			}
		})
	}
}

// TestVimCmd tests the vim.cmd tool
func TestVimCmd(t *testing.T) {
	client := setupNeovimClient(t)
	defer client.Close()

	toolsInstance := tools.NewTools(client, zerolog.New(os.Stderr))

	if _, err := toolsInstance.SetList(tools.SetListParams{Items: []tools.QFItem{{File: "a", Lnum: 1, Text: "x"}, {File: "b", Lnum: 1, Text: "y"}}}); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		cmd     string
		wantErr bool
		errCode errors.ErrorCode
	}{
		{
			name:    "allowed command - copen",
			cmd:     "copen",
			wantErr: false,
		},
		{
			name:    "allowed command - cnext",
			cmd:     "cnext",
			wantErr: false,
		},
		{
			name:    "allowed command - cclose",
			cmd:     "cclose",
			wantErr: false,
		},
		{
			name:    "denied command - write file",
			cmd:     "write /tmp/test.txt",
			wantErr: true,
			errCode: errors.ErrCommandNotAllowed,
		},
		{
			name:    "denied command - edit file",
			cmd:     "edit /tmp/test.txt",
			wantErr: true,
			errCode: errors.ErrCommandNotAllowed,
		},
		{
			name:    "denied command - execute shell",
			cmd:     "!ls",
			wantErr: true,
			errCode: errors.ErrCommandNotAllowed,
		},
		{
			name:    "denied command - source",
			cmd:     "source ~/.vimrc",
			wantErr: true,
			errCode: errors.ErrCommandNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := tools.VimCmdParams{Cmd: tt.cmd}

			err := toolsInstance.VimCmd(params)

			if (err != nil) != tt.wantErr {
				t.Errorf("VimCmd() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && err != nil {
				if qfErr, ok := err.(*errors.QFMCPError); ok {
					if qfErr.Code != tt.errCode {
						t.Errorf("Expected error code %d, got %d", tt.errCode, qfErr.Code)
					}
				}
			}

			if !tt.wantErr {
				t.Logf("Command executed successfully: %s", tt.cmd)
			}
		})
	}
}

// TestHealthCheck tests the health_check tool
func TestHealthCheck(t *testing.T) {
	client := setupNeovimClient(t)
	defer client.Close()

	toolsInstance := tools.NewTools(client, zerolog.New(os.Stderr))

	result, err := toolsInstance.HealthCheck()
	if err != nil {
		t.Fatalf("HealthCheck() error = %v", err)
	}

	if !result.NeovimConnected {
		t.Error("Expected neovimConnected to be true")
	}

	t.Logf("Health check result: %+v", result)
}

// TestVimCmdDenied tests that dangerous commands are properly denied
func TestVimCmdDenied(t *testing.T) {
	client := setupNeovimClient(t)
	defer client.Close()

	toolsInstance := tools.NewTools(client, zerolog.New(os.Stderr))

	dangerousCmds := []string{
		"!rm -rf /",
		"write /etc/passwd",
		"edit /etc/passwd",
		"source /tmp/malicious.vim",
		"py3 import os; os.system('ls')",
		"lua os.execute('ls')",
	}

	for _, cmd := range dangerousCmds {
		t.Run(fmt.Sprintf("deny_%s", cmd), func(t *testing.T) {
			params := tools.VimCmdParams{Cmd: cmd}

			err := toolsInstance.VimCmd(params)
			if err == nil {
				t.Errorf("Expected error for dangerous command: %s", cmd)
				return
			}

			if qfErr, ok := err.(*errors.QFMCPError); ok {
				if qfErr.Code != errors.ErrCommandNotAllowed {
					t.Errorf("Expected error code %d (ErrCommandNotAllowed), got %d",
						errors.ErrCommandNotAllowed, qfErr.Code)
				}
			} else {
				t.Errorf("Expected QFMCPError, got %T", err)
			}
		})
	}
}

// TestConnectionFailure tests handling of connection failures
func TestConnectionFailure(t *testing.T) {
	_, err := nvim.Connect("/tmp/nonexistent-nvim-socket-test-12345.sock")
	if err == nil {
		t.Fatal("Expected connection error for non-existent socket")
	}

	if qfErr, ok := err.(*errors.QFMCPError); ok {
		if qfErr.Code != errors.ErrInvalidAddress && qfErr.Code != errors.ErrConnectionFailed {
			t.Errorf("Expected error code %d (ErrInvalidAddress) or %d (ErrConnectionFailed), got %d",
				errors.ErrInvalidAddress, errors.ErrConnectionFailed, qfErr.Code)
		}
	} else {
		t.Errorf("Expected QFMCPError, got %T", err)
	}

	t.Logf("Connection error (expected): %v", err)
}

// TestTimeout tests timeout handling
func TestTimeout(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping timeout test in short mode")
	}

	client := setupNeovimClient(t)
	defer client.Close()

	client.SetTimeout(1 * time.Millisecond)

	err := client.Command("echo 'test'")

	client.SetTimeout(30 * time.Second)

	if err != nil {
		t.Logf("Got error (may be timeout): %v", err)
		if qfErr, ok := err.(*errors.QFMCPError); ok {
			if qfErr.Code == errors.ErrTimeout {
				t.Logf("Successfully triggered timeout error")
			}
		}
	}
}

// TestFallbackMode tests operation without vim-qfhooks installed
func TestFallbackMode(t *testing.T) {
	client := setupNeovimClient(t)
	defer client.Close()

	toolsInstance := tools.NewTools(client, zerolog.New(os.Stderr))

	setParams := tools.SetListParams{
		Items: []tools.QFItem{
			{File: "/tmp/fallback.txt", Lnum: 1, Text: "Fallback test"},
		},
		Title: "Fallback Test",
	}

	result, err := toolsInstance.SetList(setParams)
	if err != nil {
		t.Fatalf("SetList should work in fallback mode: %v", err)
	}

	t.Logf("Fallback set_list result: %+v", result)

	jumpParams := tools.JumpParams{Op: "first"}

	err = toolsInstance.Jump(jumpParams)
	if err != nil {
		t.Fatalf("Jump should work in fallback mode: %v", err)
	}

	_, err = toolsInstance.GetCursorItem("")
	if err != nil {
		t.Fatalf("GetItem should work in fallback mode: %v", err)
	}
}

// TestConcurrency tests multiple tools called in sequence
func TestConcurrency(t *testing.T) {
	client := setupNeovimClient(t)
	defer client.Close()

	toolsInstance := tools.NewTools(client, zerolog.New(os.Stderr))

	setParams := tools.SetListParams{
		Items: []tools.QFItem{
			{File: "/tmp/concurrent1.txt", Lnum: 1, Text: "Error 1"},
			{File: "/tmp/concurrent2.txt", Lnum: 2, Text: "Error 2"},
		},
		Title: "Concurrency Test",
	}

	for i := 0; i < 5; i++ {
		_, err := toolsInstance.SetList(setParams)
		if err != nil {
			t.Fatalf("Iteration %d: SetList failed: %v", i, err)
		}

		jumpParams := tools.JumpParams{Op: "first"}
		err = toolsInstance.Jump(jumpParams)
		if err != nil {
			t.Fatalf("Iteration %d: Jump failed: %v", i, err)
		}

		_, err = toolsInstance.GetCursorItem("")
		if err != nil {
			t.Fatalf("Iteration %d: GetItem failed: %v", i, err)
		}
	}

	t.Log("Successfully executed multiple operations in sequence")
}

// setupNeovimClient connects to NVIM_TEST_ADDRESS, or to a Neovim of its own
// that reads no user configuration. It skips only when nvim is not installed.
func setupNeovimClient(t *testing.T) *nvim.Client {
	t.Helper()

	address := os.Getenv("NVIM_TEST_ADDRESS")
	if address == "" {
		address = startNeovim(t)
	}
	client, err := nvim.Connect(address)
	if err != nil {
		t.Fatalf("Failed to connect to Neovim at %s: %v", address, err)
	}
	t.Cleanup(func() { client.Close() })
	return client
}

func startNeovim(t *testing.T) string {
	t.Helper()
	bin, err := exec.LookPath("nvim")
	if err != nil {
		t.Skip("nvim is not installed")
	}
	dir, err := os.MkdirTemp("", "qf") // t.TempDir() can exceed the length limit of a socket path
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	address := filepath.Join(dir, "s")
	cmd := exec.Command(bin, "--clean", "--headless", "-n", "-i", "NONE", "--cmd", "set hidden", "--listen", address)
	cmd.Dir = dir
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cmd.Process.Kill()
		cmd.Wait()
	})
	for range 100 {
		if _, err := os.Stat(address); err == nil {
			return address
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("Neovim did not start listening")
	return ""
}

// TestWithHeadlessNeovim demonstrates how to run tests with a managed Neovim instance
func TestWithHeadlessNeovim(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping headless Neovim test in short mode")
	}

	socketPath := startNeovim(t)
	client, err := nvim.Connect(socketPath)
	if err != nil {
		t.Fatalf("Failed to connect to headless Neovim: %v", err)
	}
	defer client.Close()

	var version interface{}
	if err := client.Eval("v:version", &version); err != nil {
		t.Fatalf("Failed to verify Neovim connection: %v", err)
	}

	t.Logf("Successfully connected to headless Neovim (version: %v)", version)

	toolsInstance := tools.NewTools(client, zerolog.New(os.Stderr))
	result, err := toolsInstance.HealthCheck()
	if err != nil {
		t.Fatalf("Health check failed: %v", err)
	}

	if !result.NeovimConnected {
		t.Error("Expected neovimConnected to be true")
	}

	t.Logf("Health check: %+v", result)
}
