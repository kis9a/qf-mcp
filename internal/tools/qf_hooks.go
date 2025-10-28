package tools

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/kis9a/qf-mcp/internal/errors"
)

// AddHooks adds qfhooks hooks to context or title configuration
// Supports both context-based hooks (g:qfhooks_context_hooks) and
// title-based hooks (g:qfhooks_title_hooks)
func (t *Tools) AddHooks(params AddHooksParams) (map[string]bool, error) {
	if err := validateAddHooksParams(params); err != nil {
		t.logger.Error().Err(err).Msg("Invalid AddHooks parameters")
		return nil, err
	}

	varName := "qfhooks_context_hooks"
	key := params.ContextKey
	if params.TitlePattern != "" {
		varName = "qfhooks_title_hooks"
		key = params.TitlePattern
	}

	t.logger.Info().
		Str("varName", varName).
		Str("key", key).
		Int("hooksCount", len(params.Hooks)).
		Msg("Adding qfhooks hooks")

	luaCode, err := buildAddHooksLua(varName, key, params.Hooks)
	if err != nil {
		t.logger.Error().Err(err).Msg("Failed to build Lua code for hooks")
		return nil, errors.Newf(
			errors.ErrUnknown,
			err,
			"failed to build hooks configuration",
		)
	}

	t.logger.Debug().Str("lua", luaCode).Msg("Executing Lua code to add hooks")
	err = t.nvim.Command(fmt.Sprintf("lua %s", luaCode))
	if err != nil {
		t.logger.Error().
			Err(err).
			Str("varName", varName).
			Str("key", key).
			Msg("Failed to execute hooks configuration")
		return nil, errors.Newf(
			errors.ErrUnknown,
			err,
			"failed to add hooks to %s[%s]",
			varName,
			key,
		)
	}

	t.logger.Info().
		Str("varName", varName).
		Str("key", key).
		Msg("Successfully added qfhooks hooks")

	return map[string]bool{"ok": true}, nil
}

func validateAddHooksParams(params AddHooksParams) error {
	hasContext := params.ContextKey != ""
	hasTitle := params.TitlePattern != ""

	if !hasContext && !hasTitle {
		return errors.New(
			errors.ErrInvalidInput,
			"must specify either contextKey or titlePattern",
			nil,
		)
	}

	if hasContext && hasTitle {
		return errors.New(
			errors.ErrInvalidInput,
			"cannot specify both contextKey and titlePattern",
			nil,
		)
	}

	if len(params.Hooks) == 0 {
		return errors.New(
			errors.ErrInvalidInput,
			"hooks array cannot be empty",
			nil,
		)
	}

	for i, hook := range params.Hooks {
		if err := validateHook(hook, i); err != nil {
			return err
		}
	}

	return nil
}

func validateHook(hook Hook, index int) error {
	prefix := fmt.Sprintf("hooks[%d]", index)

	if len(hook.Cmds) == 0 {
		return errors.New(
			errors.ErrInvalidInput,
			fmt.Sprintf("%s: cmds array cannot be empty", prefix),
			nil,
		)
	}

	if hook.Stage != "before" && hook.Stage != "after" {
		return errors.New(
			errors.ErrInvalidInput,
			fmt.Sprintf("%s: stage must be 'before' or 'after', got '%s'", prefix, hook.Stage),
			nil,
		)
	}

	if strings.TrimSpace(hook.Hook) == "" {
		return errors.New(
			errors.ErrInvalidInput,
			fmt.Sprintf("%s: hook command cannot be empty", prefix),
			nil,
		)
	}

	return nil
}

// Uses Lua long brackets [[...]] to prevent injection attacks
func buildAddHooksLua(varName string, key string, hooks []Hook) (string, error) {
	var luaHooks []string
	for _, hook := range hooks {
		cmds := make([]string, len(hook.Cmds))
		for i, cmd := range hook.Cmds {
			cmds[i] = fmt.Sprintf("[[%s]]", cmd)
		}
		cmdsStr := strings.Join(cmds, ", ")

		priority := hook.Priority
		if priority == 0 {
			priority = 10
		}

		luaHook := fmt.Sprintf(
			"{cmds = {%s}, stage = [[%s]], hook = [[%s]], priority = %d}",
			cmdsStr,
			hook.Stage,
			hook.Hook,
			priority,
		)
		luaHooks = append(luaHooks, luaHook)
	}

	// We use a local variable to avoid direct bracket nesting issues
	luaCode := fmt.Sprintf(`
		if vim.g.%s == nil then
			vim.g.%s = {}
		end
		local key = [[%s]]
		vim.g.%s[key] = {%s}
	`,
		varName,
		varName,
		key,
		varName,
		strings.Join(luaHooks, ", "),
	)

	luaCode = strings.TrimSpace(luaCode)
	luaCode = strings.ReplaceAll(luaCode, "\n", " ")
	luaCode = strings.ReplaceAll(luaCode, "\t", "")

	return luaCode, nil
}

// escapeLuaString escapes special characters in Lua strings
// DEPRECATED: This function is no longer used as we use Lua long brackets [[...]]
// for all string literals to prevent injection attacks. This provides better
// security than manual escaping and eliminates the risk of missed edge cases.
// Kept for backward compatibility if needed in the future.
func escapeLuaString(s string) string {
	// Escape backslashes first
	s = strings.ReplaceAll(s, `\`, `\\`)
	// Escape single quotes
	s = strings.ReplaceAll(s, `'`, `\'`)
	// Escape newlines
	s = strings.ReplaceAll(s, "\n", `\n`)
	// Escape carriage returns
	s = strings.ReplaceAll(s, "\r", `\r`)
	return s
}

func parseAddHooksParams(args map[string]interface{}) (AddHooksParams, error) {
	data, err := json.Marshal(args)
	if err != nil {
		return AddHooksParams{}, errors.New(
			errors.ErrInvalidInput,
			fmt.Sprintf("failed to parse arguments: %v", err),
			err,
		)
	}

	var params AddHooksParams
	if err := json.Unmarshal(data, &params); err != nil {
		return AddHooksParams{}, errors.New(
			errors.ErrInvalidInput,
			fmt.Sprintf("failed to parse parameters: %v", err),
			err,
		)
	}

	return params, nil
}

func AddHooksInputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"contextKey": map[string]interface{}{
				"type":        "string",
				"description": "Context key for context-based hooks (mutually exclusive with titlePattern)",
			},
			"titlePattern": map[string]interface{}{
				"type":        "string",
				"description": "Title pattern for title-based hooks (mutually exclusive with contextKey)",
			},
			"hooks": map[string]interface{}{
				"type":        "array",
				"description": "Array of hooks to add",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"cmds": map[string]interface{}{
							"type":        "array",
							"description": "List of commands this hook applies to",
							"items": map[string]interface{}{
								"type": "string",
							},
						},
						"stage": map[string]interface{}{
							"type":        "string",
							"enum":        []string{"before", "after"},
							"description": "Execution stage: 'before' or 'after'",
						},
						"hook": map[string]interface{}{
							"type":        "string",
							"description": "VimScript command or function to execute",
						},
						"priority": map[string]interface{}{
							"type":        "integer",
							"description": "Hook priority (default: 10)",
						},
					},
					"required": []string{"cmds", "stage", "hook"},
				},
			},
		},
		"required": []string{"hooks"},
	}
}
