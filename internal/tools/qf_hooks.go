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

	if err := t.nvim.CheckQfHooks(); err != nil {
		return nil, err
	}

	cmd, err := buildAddHooksCommand(varName, key, params.Hooks)
	if err != nil {
		return nil, errors.Newf(errors.ErrUnknown, err, "failed to build hooks configuration")
	}
	if err := t.nvim.Command(cmd); err != nil {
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

// buildAddHooksCommand returns the :let that sets the hooks of one key and
// leaves the other keys alone. It is Vim script and not Lua because vim.g.x is
// a copy: changing an entry of it changes nothing. The key and the hooks are
// passed as JSON in a single-quoted string, where only a quote is special.
func buildAddHooksCommand(varName, key string, hooks []Hook) (string, error) {
	hooks = append([]Hook(nil), hooks...)
	for i := range hooks {
		if hooks[i].Priority == 0 {
			hooks[i].Priority = 10
		}
	}
	k, err := vimJSON(key)
	if err != nil {
		return "", err
	}
	v, err := vimJSON(hooks)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("let g:%s[%s] = %s", varName, k, v), nil
}

// vimJSON returns a Vim expression that evaluates to v.
func vimJSON(v interface{}) (string, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return "json_decode('" + strings.ReplaceAll(string(data), "'", "''") + "')", nil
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
