package tools

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/kis9a/qf-mcp/internal/errors"
)

// Jump implements the qf.jump MCP tool
// Navigates the quickfix list (next/prev/first/last/open/close)
func (t *Tools) Jump(params JumpParams) error {
	t.logger.Info().
		Str("op", params.Op).
		Str("qid", params.QID).
		Msg("Jumping in quickfix list")

	// Validate operation
	validOps := map[string]bool{
		"next":  true,
		"prev":  true,
		"first": true,
		"last":  true,
		"open":  true,
		"close": true,
		"cc":    true,
	}

	if !validOps[params.Op] {
		return errors.Newf(
			errors.ErrInvalidInput,
			nil,
			"invalid operation: %s (must be one of: next, prev, first, last, open, close, cc)",
			params.Op,
		)
	}

	// Check if qfhooks commands are available
	hasQfhooks := false
	if qfhooksCmd, err := t.getQfhooksCommand(params.Op); err == nil {
		// Check if the command exists
		var exists int
		checkCmd := fmt.Sprintf("exists(':%s')", qfhooksCmd)
		if err := t.nvim.Eval(checkCmd, &exists); err == nil && exists != 0 {
			hasQfhooks = true
			t.logger.Debug().
				Str("command", qfhooksCmd).
				Msg("Using qfhooks command")
		}
	}

	var cmd string
	if hasQfhooks {
		cmd, _ = t.getQfhooksCommand(params.Op)
	} else {
		cmd = t.getStandardCommand(params.Op)
		t.logger.Debug().
			Str("command", cmd).
			Msg("Using standard Vim command")
	}

	// Execute the command
	if err := t.nvim.Command(cmd); err != nil {
		// Check if it's an expected error (e.g., "no more items")
		errMsg := err.Error()
		if strings.Contains(errMsg, "No more items") ||
			strings.Contains(errMsg, "E553") ||
			strings.Contains(errMsg, "E42") {
			t.logger.Info().Str("command", cmd).Msg("Reached end of quickfix list")
			return errors.Newf(
				errors.ErrUnknown,
				err,
				"no more items in quickfix list",
			)
		}

		return errors.Newf(
			errors.ErrUnknown,
			err,
			"failed to execute jump command: %s",
			cmd,
		)
	}

	t.logger.Info().Str("command", cmd).Msg("Successfully executed jump command")
	return nil
}

func (t *Tools) getQfhooksCommand(op string) (string, error) {
	commands := map[string]string{
		"next":  "QFHooksCnext",
		"prev":  "QFHooksCprevious",
		"first": "QFHooksCfirst",
		"last":  "QFHooksClast",
		"open":  "QFHooksCopen",
		"close": "QFHooksCclose",
		"cc":    "QFHooksCc",
	}

	cmd, ok := commands[op]
	if !ok {
		return "", errors.Newf(
			errors.ErrInvalidInput,
			nil,
			"no qfhooks command mapping for operation: %s",
			op,
		)
	}

	return cmd, nil
}

func (t *Tools) getStandardCommand(op string) string {
	commands := map[string]string{
		"next":  "cnext",
		"prev":  "cprevious",
		"first": "cfirst",
		"last":  "clast",
		"open":  "copen",
		"close": "cclose",
		"cc":    "cc",
	}

	cmd, ok := commands[op]
	if !ok {
		return "cnext"
	}

	return cmd
}

func JumpInputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"qid": map[string]interface{}{
				"type":        "string",
				"description": "Quickfix ID (optional, reserved for future use)",
			},
			"op": map[string]interface{}{
				"type":        "string",
				"description": "Operation to perform",
				"enum": []string{
					"next",
					"prev",
					"first",
					"last",
					"open",
					"close",
					"cc",
				},
			},
		},
		"required": []string{"op"},
	}
}

func parseJumpParams(args map[string]interface{}) (JumpParams, error) {
	// Marshal and unmarshal to convert to struct
	jsonBytes, err := json.Marshal(args)
	if err != nil {
		return JumpParams{}, errors.Newf(
			errors.ErrInvalidInput,
			err,
			"failed to marshal arguments",
		)
	}

	var params JumpParams
	if err := json.Unmarshal(jsonBytes, &params); err != nil {
		return JumpParams{}, errors.Newf(
			errors.ErrInvalidInput,
			err,
			"failed to parse arguments",
		)
	}

	// Validate operation
	validOps := map[string]bool{
		"next":  true,
		"prev":  true,
		"first": true,
		"last":  true,
		"open":  true,
		"close": true,
		"cc":    true,
	}

	if !validOps[params.Op] {
		return JumpParams{}, errors.Newf(
			errors.ErrInvalidInput,
			nil,
			"invalid operation: %s",
			params.Op,
		)
	}

	return params, nil
}

func FormatJumpResult(op string) string {
	messages := map[string]string{
		"next":  "Moved to next quickfix item",
		"prev":  "Moved to previous quickfix item",
		"first": "Moved to first quickfix item",
		"last":  "Moved to last quickfix item",
		"open":  "Opened quickfix window",
		"close": "Closed quickfix window",
		"cc":    "Jumped to current quickfix item",
	}

	msg, ok := messages[op]
	if !ok {
		return fmt.Sprintf("Executed jump operation: %s", op)
	}

	return msg
}
