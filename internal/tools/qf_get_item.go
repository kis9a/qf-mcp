package tools

import (
	"encoding/json"
	"fmt"

	"github.com/kis9a/qf-mcp/internal/errors"
)

// GetCursorItem implements the qf.get_cursor_item MCP tool
// Gets the current quickfix item under the cursor
func (t *Tools) GetCursorItem(qid string) (*GetItemResult, error) {
	t.logger.Info().Str("qid", qid).Msg("Getting current quickfix item")

	opts := map[string]interface{}{
		"idx":     0,
		"items":   1,
		"title":   1,
		"context": 1,
	}

	var qfInfo map[string]interface{}
	if err := t.nvim.Call("getqflist", &qfInfo, opts); err != nil {
		return nil, errors.Newf(
			errors.ErrUnknown,
			err,
			"failed to get quickfix list info",
		)
	}

	t.logger.Debug().Interface("qfinfo", qfInfo).Msg("Retrieved quickfix info")

	// In headless Neovim, idx may be 0 even when items exist
	// In this case, default to the first item (idx=1)
	var idx int
	switch v := qfInfo["idx"].(type) {
	case float64:
		idx = int(v)
	case int:
		idx = v
	case int64:
		idx = int(v)
	default:
		return nil, errors.Newf(
			errors.ErrUnknown,
			nil,
			"failed to get idx from quickfix list: unexpected type %T, value: %v",
			qfInfo["idx"],
			qfInfo["idx"],
		)
	}

	// If idx is 0 (headless mode or no cursor position), default to first item
	if idx == 0 {
		idx = 1
		t.logger.Debug().Msg("Quickfix idx is 0 (headless mode), defaulting to first item")
	}

	itemsRaw, ok := qfInfo["items"]
	if !ok {
		return nil, errors.New(
			errors.ErrUnknown,
			"failed to get items from quickfix list",
			nil,
		)
	}

	items, ok := itemsRaw.([]interface{})
	if !ok || len(items) == 0 {
		return nil, errors.New(
			errors.ErrUnknown,
			"quickfix list has no items",
			nil,
		)
	}

	if idx < 1 || idx > len(items) {
		return nil, errors.Newf(
			errors.ErrUnknown,
			nil,
			"invalid quickfix index: %d (list has %d items)",
			idx,
			len(items),
		)
	}

	currentItem, ok := items[idx-1].(map[string]interface{})
	if !ok {
		return nil, errors.New(
			errors.ErrUnknown,
			"failed to parse current quickfix item",
			nil,
		)
	}

	result := &GetItemResult{}

	if bufnrRaw, ok := currentItem["bufnr"]; ok {
		var bufnr int
		switch v := bufnrRaw.(type) {
		case float64:
			bufnr = int(v)
		case int:
			bufnr = v
		case int64:
			bufnr = int(v)
		}

		if bufnr > 0 {
			var filename string
			if err := t.nvim.Call("bufname", &filename, bufnr); err != nil {
				t.logger.Warn().Err(err).Int("bufnr", bufnr).Msg("Failed to resolve buffer name")
				result.File = ""
			} else {
				result.File = filename
			}
		}
	}

	if result.File == "" {
		if filenameStr, ok := currentItem["filename"].(string); ok {
			result.File = filenameStr
		}
	}

	if lnumRaw, ok := currentItem["lnum"]; ok {
		switch v := lnumRaw.(type) {
		case float64:
			result.Lnum = int(v)
		case int:
			result.Lnum = v
		case int64:
			result.Lnum = int(v)
		}
	}

	if colRaw, ok := currentItem["col"]; ok {
		switch v := colRaw.(type) {
		case float64:
			result.Col = int(v)
		case int:
			result.Col = v
		case int64:
			result.Col = int(v)
		}
	}

	if text, ok := currentItem["text"].(string); ok {
		result.Text = text
	}

	if title, ok := qfInfo["title"].(string); ok {
		result.Title = title
	}

	if contextRaw, ok := qfInfo["context"]; ok && contextRaw != nil {
		if contextMap, ok := contextRaw.(map[string]interface{}); ok {
			result.Context = contextMap
		}
	}

	t.logger.Info().
		Str("file", result.File).
		Int("lnum", result.Lnum).
		Int("col", result.Col).
		Str("text", result.Text).
		Msg("Successfully retrieved current quickfix item")

	return result, nil
}

func GetItemInputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"qid": map[string]interface{}{
				"type":        "string",
				"description": "Quickfix ID (optional, reserved for future use)",
			},
		},
		"required": []string{},
	}
}

func parseGetItemParams(args map[string]interface{}) (string, error) {
	qid := ""
	if qidRaw, ok := args["qid"]; ok {
		if qidStr, ok := qidRaw.(string); ok {
			qid = qidStr
		}
	}
	return qid, nil
}

func FormatGetItemResult(result *GetItemResult) string {
	if result == nil {
		return "No item found"
	}

	output := fmt.Sprintf("File: %s\n", result.File)
	output += fmt.Sprintf("Line: %d, Column: %d\n", result.Lnum, result.Col)
	output += fmt.Sprintf("Text: %s\n", result.Text)

	if result.Title != "" {
		output += fmt.Sprintf("Title: %s\n", result.Title)
	}

	if result.Context != nil && len(result.Context) > 0 {
		contextJSON, err := json.MarshalIndent(result.Context, "", "  ")
		if err == nil {
			output += fmt.Sprintf("Context: %s\n", string(contextJSON))
		}
	}

	return output
}
