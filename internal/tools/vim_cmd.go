package tools

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/kis9a/qf-mcp/internal/errors"
)

// allowedCommands defines the whitelist of permitted Vim commands.
// This prevents execution of potentially dangerous commands via the vim.cmd tool.
//
// SECURITY CONSIDERATIONS:
// - This whitelist is the primary security boundary for the vim.cmd tool
// - Commands that can execute arbitrary shell commands (!, system, etc.) are FORBIDDEN
// - File system operations are LIMITED to user-initiated actions within Neovim's scope
//
// Each command below is explicitly allowed for specific use cases:
var allowedCommands = []string{
	// Quickfix window management - core functionality for this MCP server
	"copen",  // Open quickfix window (safe: display only)
	"cclose", // Close quickfix window (safe: UI operation)
	"cc",     // Jump to quickfix item (safe: navigation within Neovim)
	"clist",  // List quickfix items (safe: read-only display)

	// Location list management - parallel to quickfix functionality
	"lopen",  // Open location list window (safe: display only)
	"lclose", // Close location list window (safe: UI operation)
	"ll",     // Jump to location list item (safe: navigation within Neovim)
	"llist",  // List location list items (safe: read-only display)

	// Quickfix navigation - essential for quickfix workflow
	"cnext",  // Jump to next quickfix item (safe: navigation)
	"cprev",  // Jump to previous quickfix item (safe: navigation)
	"cfirst", // Jump to first quickfix item (safe: navigation)
	"clast",  // Jump to last quickfix item (safe: navigation)
	"cnfile", // Jump to the first item in the next file (safe: navigation)
	"cpfile", // Jump to the last item in the previous file (safe: navigation)

	// Location list navigation - parallel to quickfix navigation
	"lnext",  // Jump to next location item (safe: navigation)
	"lprev",  // Jump to previous location item (safe: navigation)
	"lfirst", // Jump to first location item (safe: navigation)
	"llast",  // Jump to last location item (safe: navigation)
	"lnfile", // Jump to the first item in the next file (safe: navigation)
	"lpfile", // Jump to the last item in the previous file (safe: navigation)

	// Window positioning - enhances user experience
	"botright copen", // Open quickfix at bottom-right (safe: UI layout)
	"botright lopen", // Open location list at bottom-right (safe: UI layout)

	// Buffer management - SAFE operations (memory only, no file system)
	"bdelete", // Delete buffer (safe: memory operation, doesn't delete files)

	// Session management
	"quit", // Quit window (safe: user-initiated action, doesn't force quit all)

	// NOTE: The following commands are explicitly FORBIDDEN for security:
	// - "write" : Can overwrite arbitrary files with Neovim user privileges
	//             Risk: :write /etc/passwd, :write ~/.ssh/authorized_keys
	// - "edit"  : Can open arbitrary files, including system files
	//             Risk: :edit /dev/null, :edit /proc/..., memory exhaustion
	// - "!" commands : Can execute arbitrary shell commands
	// - "source" : Can execute arbitrary VimScript from files
	// - "py/py3/lua" : Can execute arbitrary code in embedded interpreters
}

// VimCmd executes a whitelisted Vim command
// Returns error code 4001 if command is not allowed
func (t *Tools) VimCmd(params VimCmdParams) error {
	cmd := strings.TrimSpace(params.Cmd)
	if cmd == "" {
		return errors.New(
			errors.ErrInvalidInput,
			"Command cannot be empty",
			nil,
		)
	}

	// Extract command name (first word or multi-word prefix)
	if !isCommandAllowed(cmd) {
		t.logger.Warn().
			Str("command", cmd).
			Msg("Attempted to execute non-whitelisted command")
		return errors.New(
			errors.ErrCommandNotAllowed,
			fmt.Sprintf("Command not allowed: %s", cmd),
			nil,
		)
	}

	// Execute the command
	t.logger.Info().Str("command", cmd).Msg("Executing whitelisted Vim command")
	err := t.nvim.Command(cmd)
	if err != nil {
		t.logger.Error().
			Err(err).
			Str("command", cmd).
			Msg("Failed to execute Vim command")
		return errors.Newf(
			errors.ErrUnknown,
			err,
			"failed to execute command: %s",
			cmd,
		)
	}

	t.logger.Debug().Str("command", cmd).Msg("Vim command executed successfully")
	return nil
}

// isCommandAllowed checks if a command is in the whitelist
// Handles both single-word and multi-word commands
//
// Security checks performed:
// 1. Dangerous character detection (prevents command chaining/injection)
// 2. Exact command matching (case-insensitive)
// 3. Prefix matching for commands with arguments (e.g., "edit file.txt")
func isCommandAllowed(cmd string) bool {
	cmd = strings.TrimSpace(cmd)
	cmdLower := strings.ToLower(cmd)

	// Dangerous characters that could enable command injection or chaining
	dangerousChars := []string{
		"|",  // Pipe - chains commands (e.g., "echo | !rm -rf /")
		";",  // Semicolon - command separator
		"\n", // Newline - could execute multiple commands
		"\r", // Carriage return - similar to newline
		"!",  // Bang - executes shell commands (e.g., "!ls")
		"<",  // Redirect input - could read from files
		">",  // Redirect output - could write to files
	}

	for _, char := range dangerousChars {
		if strings.Contains(cmd, char) {
			return false
		}
	}

	// Check exact matches first
	for _, allowed := range allowedCommands {
		if cmdLower == strings.ToLower(allowed) {
			return true
		}
	}

	// Check if command starts with an allowed prefix (for commands with arguments)
	// e.g., "edit file.txt" should match "edit"
	for _, allowed := range allowedCommands {
		allowedLower := strings.ToLower(allowed)
		// For multi-word allowed commands (like "botright copen")
		// check if the input starts with the exact allowed command
		if strings.HasPrefix(cmdLower+" ", allowedLower+" ") || cmdLower == allowedLower {
			return true
		}
	}

	// Check for single-word command base (first word)
	parts := strings.Fields(cmd)
	if len(parts) > 0 {
		firstWord := strings.ToLower(parts[0])
		for _, allowed := range allowedCommands {
			allowedParts := strings.Fields(strings.ToLower(allowed))
			if len(allowedParts) == 1 && allowedParts[0] == firstWord {
				return true
			}
		}
	}

	return false
}

func VimCmdInputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"cmd": map[string]interface{}{
				"type":        "string",
				"description": "Vim command to execute (must be whitelisted)",
			},
		},
		"required": []string{"cmd"},
	}
}

func parseVimCmdParams(args map[string]interface{}) (VimCmdParams, error) {
	data, err := json.Marshal(args)
	if err != nil {
		return VimCmdParams{}, errors.New(
			errors.ErrInvalidInput,
			fmt.Sprintf("failed to parse arguments: %v", err),
			err,
		)
	}

	var params VimCmdParams
	if err := json.Unmarshal(data, &params); err != nil {
		return VimCmdParams{}, errors.New(
			errors.ErrInvalidInput,
			fmt.Sprintf("failed to parse parameters: %v", err),
			err,
		)
	}

	return params, nil
}
