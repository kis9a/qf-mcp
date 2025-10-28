package nvim

import (
	"os"
	"testing"
)

// getTestAddress returns a Neovim address for testing
// Checks NVIM_TEST_ADDRESS env var first, then NVIM_LISTEN_ADDRESS
func getTestAddress(t *testing.T) string {
	// Check for explicit test address
	addr := os.Getenv("NVIM_TEST_ADDRESS")
	if addr != "" {
		return addr
	}

	// Fall back to standard address
	addr = os.Getenv("NVIM_LISTEN_ADDRESS")
	if addr != "" {
		return addr
	}

	t.Skip("No Neovim instance available for testing. Set NVIM_TEST_ADDRESS or NVIM_LISTEN_ADDRESS environment variable.")
	return ""
}

func TestConnectSuccess(t *testing.T) {
	addr := getTestAddress(t)

	client, err := Connect(addr)
	if err != nil {
		t.Fatalf("Failed to connect to Neovim at %s: %v", addr, err)
	}
	defer client.Close()

	if client.nvim == nil {
		t.Fatal("Connected client has nil nvim instance")
	}

	if client.timeout != DefaultTimeout {
		t.Errorf("Expected default timeout %v, got %v", DefaultTimeout, client.timeout)
	}
}

func TestConnectInvalidAddress(t *testing.T) {
	// Test with non-existent socket
	_, err := Connect("/tmp/nonexistent-nvim-socket-12345.sock")
	if err == nil {
		t.Fatal("Expected error when connecting to non-existent socket, got nil")
	}
}

func TestCommandExecution(t *testing.T) {
	addr := getTestAddress(t)

	client, err := Connect(addr)
	if err != nil {
		t.Skipf("Cannot connect to Neovim for testing: %v", err)
	}
	defer client.Close()

	// Test simple echo command
	err = client.Command("echo 'test'")
	if err != nil {
		t.Errorf("Failed to execute echo command: %v", err)
	}

	// Test let command
	err = client.Command("let g:test_var = 'hello'")
	if err != nil {
		t.Errorf("Failed to execute let command: %v", err)
	}

	// Verify the variable was set
	var result string
	err = client.Eval("g:test_var", &result)
	if err != nil {
		t.Errorf("Failed to evaluate g:test_var: %v", err)
	}
	if result != "hello" {
		t.Errorf("Expected g:test_var to be 'hello', got '%s'", result)
	}
}

func TestEvalExpression(t *testing.T) {
	addr := getTestAddress(t)

	client, err := Connect(addr)
	if err != nil {
		t.Skipf("Cannot connect to Neovim for testing: %v", err)
	}
	defer client.Close()

	// Test evaluating v:version
	var version int
	err = client.Eval("v:version", &version)
	if err != nil {
		t.Errorf("Failed to evaluate v:version: %v", err)
	}
	if version == 0 {
		t.Error("Expected non-zero version number")
	}

	// Test evaluating a string expression
	var result string
	err = client.Eval("'test_string'", &result)
	if err != nil {
		t.Errorf("Failed to evaluate string expression: %v", err)
	}
	if result != "test_string" {
		t.Errorf("Expected 'test_string', got '%s'", result)
	}

	// Test evaluating a numeric expression
	var num int
	err = client.Eval("2 + 2", &num)
	if err != nil {
		t.Errorf("Failed to evaluate numeric expression: %v", err)
	}
	if num != 4 {
		t.Errorf("Expected 4, got %d", num)
	}
}

func TestHasFunc(t *testing.T) {
	addr := getTestAddress(t)

	client, err := Connect(addr)
	if err != nil {
		t.Skipf("Cannot connect to Neovim for testing: %v", err)
	}
	defer client.Close()

	// Test for a function that should exist
	exists, err := client.HasFunc("getqflist")
	if err != nil {
		t.Errorf("Failed to check for getqflist function: %v", err)
	}
	if !exists {
		t.Error("Expected getqflist function to exist")
	}

	// Test for a function that should not exist
	exists, err = client.HasFunc("nonexistent_function_12345")
	if err != nil {
		t.Errorf("Failed to check for nonexistent function: %v", err)
	}
	if exists {
		t.Error("Expected nonexistent_function_12345 to not exist")
	}
}

func TestCheckQfHooks(t *testing.T) {
	addr := getTestAddress(t)

	client, err := Connect(addr)
	if err != nil {
		t.Skipf("Cannot connect to Neovim for testing: %v", err)
	}
	defer client.Close()

	// Check if vim-qfhooks is installed
	err = client.CheckQfHooks()

	// Note: This test will fail if vim-qfhooks is not installed
	// We just verify that the check runs without panicking
	// The actual result depends on whether the plugin is loaded
	if err != nil {
		t.Logf("vim-qfhooks check returned error (this is OK if plugin not installed): %v", err)
	} else {
		t.Log("vim-qfhooks plugin is installed and detected")
	}
}

func TestCallFunction(t *testing.T) {
	addr := getTestAddress(t)

	client, err := Connect(addr)
	if err != nil {
		t.Skipf("Cannot connect to Neovim for testing: %v", err)
	}
	defer client.Close()

	// Test calling exists() function
	var exists int
	err = client.Call("exists", &exists, "*getqflist")
	if err != nil {
		t.Errorf("Failed to call exists function: %v", err)
	}
	if exists == 0 {
		t.Error("Expected getqflist function to exist")
	}

	// Test calling strlen() function
	var length int
	err = client.Call("strlen", &length, "hello")
	if err != nil {
		t.Errorf("Failed to call strlen function: %v", err)
	}
	if length != 5 {
		t.Errorf("Expected strlen('hello') to be 5, got %d", length)
	}
}

func TestParseAddress(t *testing.T) {
	tests := []struct {
		name        string
		address     string
		shouldError bool
	}{
		{"valid tcp address", "localhost:6666", false},
		{"valid tcp with IP", "127.0.0.1:6666", false},
		{"empty address", "", true},
		{"invalid tcp missing port", "localhost:", true},
		{"invalid tcp missing host", ":6666", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseAddress(tt.address)
			if tt.shouldError && err == nil {
				t.Errorf("Expected error for address '%s', got nil", tt.address)
			}
			if !tt.shouldError && err != nil {
				t.Errorf("Expected no error for address '%s', got %v", tt.address, err)
			}
		})
	}
}

func TestSetTimeout(t *testing.T) {
	addr := getTestAddress(t)

	client, err := Connect(addr)
	if err != nil {
		t.Skipf("Cannot connect to Neovim for testing: %v", err)
	}
	defer client.Close()

	// Verify default timeout
	if client.timeout != DefaultTimeout {
		t.Errorf("Expected default timeout %v, got %v", DefaultTimeout, client.timeout)
	}

	// Set custom timeout
	newTimeout := DefaultTimeout * 2
	client.SetTimeout(newTimeout)

	if client.timeout != newTimeout {
		t.Errorf("Expected timeout %v after SetTimeout, got %v", newTimeout, client.timeout)
	}
}
