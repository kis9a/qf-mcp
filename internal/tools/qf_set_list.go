package tools

import (
	"encoding/json"
	"fmt"

	"github.com/kis9a/qf-mcp/internal/errors"
)

// SetList implements the qf.set_list MCP tool
// Sets quickfix or location list items with optional title and context
func (t *Tools) SetList(params SetListParams) (SetListResult, error) {
	t.logger.Info().
		Int("items_count", len(params.Items)).
		Str("title", params.Title).
		Str("context_key", params.ContextKey).
		Bool("use_location_list", params.UseLocationList).
		Msg("Setting quickfix/location list")

	if len(params.Items) == 0 {
		return SetListResult{}, errors.New(
			errors.ErrInvalidInput,
			"items array cannot be empty",
			nil,
		)
	}

	hasHookAPI, err := t.nvim.HasFunc("qfhooks#api#set_qf")
	if err != nil {
		t.logger.Warn().Err(err).Msg("Failed to check for hook API, falling back to standard setqflist")
		hasHookAPI = false
	}

	var warning string
	var cmdErr error
	if hasHookAPI && !params.UseLocationList {
		warning, cmdErr = t.setListViaHookAPI(params)
	} else {
		warning, cmdErr = t.setListViaStandardAPI(params)
	}

	if cmdErr != nil {
		return SetListResult{}, cmdErr
	}

	// For now we return a static ID, in future we could query actual Vim qfid
	qid := "qf:primary"
	if params.UseLocationList {
		qid = "loc:primary"
	}

	t.logger.Info().Str("qid", qid).Msg("Successfully set quickfix/location list")

	return SetListResult{
		QID:     qid,
		Warning: warning,
	}, nil
}

func (t *Tools) setListViaHookAPI(params SetListParams) (string, error) {
	t.logger.Debug().Msg("Using hook API path")

	var warning string
	// Note: Hook API may not support action parameter
	// It typically replaces the list by default
	if params.Action != "" && params.Action != "r" {
		warning = fmt.Sprintf("Action parameter '%s' is not supported via hook API, using default behavior (replace)", params.Action)
		t.logger.Warn().
			Str("action", params.Action).
			Msg(warning)
	}

	vimItems := make([]map[string]interface{}, len(params.Items))
	for i, item := range params.Items {
		vimItem := map[string]interface{}{
			"filename": item.File,
			"lnum":     item.Lnum,
			"text":     item.Text,
		}
		if item.Col > 0 {
			vimItem["col"] = item.Col
		}
		vimItems[i] = vimItem
	}

	args := []interface{}{vimItems}

	if params.Title != "" {
		args = append(args, params.Title)
	} else {
		args = append(args, "")
	}

	if params.ContextKey != "" {
		args = append(args, params.ContextKey)
	} else {
		args = append(args, "")
	}

	var result interface{}
	if err := t.nvim.Call("qfhooks#api#set_qf", &result, args...); err != nil {
		return "", errors.Newf(
			errors.ErrUnknown,
			err,
			"failed to set quickfix list via hook API",
		)
	}

	return warning, nil
}

func (t *Tools) setListViaStandardAPI(params SetListParams) (string, error) {
	t.logger.Debug().Msg("Using standard Vim setqflist/setloclist")

	vimItems := make([]map[string]interface{}, len(params.Items))
	for i, item := range params.Items {
		vimItem := map[string]interface{}{
			"filename": item.File,
			"lnum":     item.Lnum,
			"text":     item.Text,
		}
		if item.Col > 0 {
			vimItem["col"] = item.Col
		}
		vimItems[i] = vimItem
	}

	setFuncName := "setqflist"
	if params.UseLocationList {
		setFuncName = "setloclist"
	}

	if params.Title != "" || params.ContextKey != "" {
		props := make(map[string]interface{})
		if params.Title != "" {
			props["title"] = params.Title
		}
		if params.ContextKey != "" {
			context := map[string]interface{}{
				"qfhooks": params.ContextKey,
			}
			props["context"] = context
		}

		var setArgs []interface{}
		if params.UseLocationList {
			setArgs = []interface{}{0, []interface{}{}, "r", props}
		} else {
			setArgs = []interface{}{[]interface{}{}, "r", props}
		}

		var result interface{}
		if err := t.nvim.Call(setFuncName, &result, setArgs...); err != nil {
			return "", errors.Newf(
				errors.ErrUnknown,
				err,
				"failed to set quickfix properties",
			)
		}
	}

	// Determine action: default to 'r' (replace), but allow user override
	action := params.Action
	if action == "" {
		action = "r" // Default to replace
	}

	// Validate action
	if action != "r" && action != "a" && action != " " {
		return "", errors.Newf(
			errors.ErrInvalidInput,
			nil,
			"invalid action '%s': must be 'r' (replace), 'a' (append), or ' ' (new)",
			action,
		)
	}

	var setArgs []interface{}
	if params.UseLocationList {
		setArgs = []interface{}{0, vimItems, action}
	} else {
		setArgs = []interface{}{vimItems, action}
	}

	var result interface{}
	if err := t.nvim.Call(setFuncName, &result, setArgs...); err != nil {
		return "", errors.Newf(
			errors.ErrUnknown,
			err,
			"failed to set quickfix items",
		)
	}

	return "", nil
}

func SetListInputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"items": map[string]interface{}{
				"type":        "array",
				"description": "Array of quickfix items to set",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"file": map[string]interface{}{
							"type":        "string",
							"description": "File path",
						},
						"lnum": map[string]interface{}{
							"type":        "integer",
							"description": "Line number (1-indexed)",
						},
						"col": map[string]interface{}{
							"type":        "integer",
							"description": "Column number (1-indexed, optional)",
						},
						"text": map[string]interface{}{
							"type":        "string",
							"description": "Error or warning message text",
						},
					},
					"required": []string{"file", "lnum", "text"},
				},
			},
			"title": map[string]interface{}{
				"type":        "string",
				"description": "Title for the quickfix list (optional)",
			},
			"contextKey": map[string]interface{}{
				"type":        "string",
				"description": "Context key for qfhooks integration (optional)",
			},
			"useLocationList": map[string]interface{}{
				"type":        "boolean",
				"description": "Use location list instead of quickfix list (optional, default: false)",
			},
			"action": map[string]interface{}{
				"type":        "string",
				"description": "Action to perform: 'r' (replace, default), 'a' (append to current list), ' ' (add new list to stack)",
				"enum":        []string{"r", "a", " "},
			},
		},
		"required": []string{"items"},
	}
}

func parseSetListParams(args map[string]interface{}) (SetListParams, error) {
	jsonBytes, err := json.Marshal(args)
	if err != nil {
		return SetListParams{}, errors.Newf(
			errors.ErrInvalidInput,
			err,
			"failed to marshal arguments",
		)
	}

	var params SetListParams
	if err := json.Unmarshal(jsonBytes, &params); err != nil {
		return SetListParams{}, errors.Newf(
			errors.ErrInvalidInput,
			err,
			"failed to parse arguments",
		)
	}

	if len(params.Items) == 0 {
		return SetListParams{}, errors.New(
			errors.ErrInvalidInput,
			"items array cannot be empty",
			nil,
		)
	}

	for i, item := range params.Items {
		if item.File == "" {
			return SetListParams{}, errors.Newf(
				errors.ErrInvalidInput,
				nil,
				"item[%d].file cannot be empty",
				i,
			)
		}
		if item.Lnum <= 0 {
			return SetListParams{}, errors.Newf(
				errors.ErrInvalidInput,
				nil,
				"item[%d].lnum must be positive (got %d)",
				i,
				item.Lnum,
			)
		}
		if item.Text == "" {
			return SetListParams{}, errors.Newf(
				errors.ErrInvalidInput,
				nil,
				"item[%d].text cannot be empty",
				i,
			)
		}
		if item.Col < 0 {
			return SetListParams{}, errors.Newf(
				errors.ErrInvalidInput,
				nil,
				"item[%d].col must be non-negative (got %d)",
				i,
				item.Col,
			)
		}
	}

	return params, nil
}

func FormatSetListResult(result SetListResult) string {
	msg := fmt.Sprintf("qid: %s", result.QID)
	if result.Warning != "" {
		msg += fmt.Sprintf(", warning: %s", result.Warning)
	}
	return msg
}
