package tools

import (
	"encoding/json"
	"fmt"

	"github.com/kis9a/qf-mcp/internal/errors"
)

type GetListResult struct {
	Items   []QuickfixItem         `json:"items"`
	Title   string                 `json:"title"`
	Size    int                    `json:"size"`
	Idx     int                    `json:"idx"`
	Context map[string]interface{} `json:"context,omitempty"`
}

type QuickfixItem struct {
	Idx   int    `json:"idx"`
	File  string `json:"file"`
	Lnum  int    `json:"lnum"`
	Col   int    `json:"col"`
	Text  string `json:"text"`
	Type  string `json:"type,omitempty"`
	Valid int    `json:"valid"`
	Bufnr int    `json:"bufnr,omitempty"`
}

// GetList implements the qf.get_list MCP tool
// Gets all items from the quickfix list
func (t *Tools) GetList(qid string) (*GetListResult, error) {
	t.logger.Info().Str("qid", qid).Msg("Getting quickfix list")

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

	var idx int
	switch v := qfInfo["idx"].(type) {
	case float64:
		idx = int(v)
	case int:
		idx = v
	case int64:
		idx = int(v)
	default:
		t.logger.Warn().Interface("idx_type", qfInfo["idx"]).Msg("Unexpected idx type, defaulting to 0")
		idx = 0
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
	if !ok {
		return nil, errors.New(
			errors.ErrUnknown,
			"quickfix items has unexpected type",
			nil,
		)
	}

	result := &GetListResult{
		Items: make([]QuickfixItem, 0, len(items)),
		Size:  len(items),
		Idx:   idx,
	}

	for i, itemRaw := range items {
		itemMap, ok := itemRaw.(map[string]interface{})
		if !ok {
			t.logger.Warn().Int("index", i).Msg("Skipping invalid item")
			continue
		}

		item := QuickfixItem{
			Idx: i + 1,
		}

		if bufnrRaw, ok := itemMap["bufnr"]; ok {
			var bufnr int
			switch v := bufnrRaw.(type) {
			case float64:
				bufnr = int(v)
			case int:
				bufnr = v
			case int64:
				bufnr = int(v)
			}

			item.Bufnr = bufnr

			if bufnr > 0 {
				var filename string
				if err := t.nvim.Call("bufname", &filename, bufnr); err != nil {
					t.logger.Warn().Err(err).Int("bufnr", bufnr).Msg("Failed to resolve buffer name")
				} else {
					item.File = filename
				}
			}
		}

		if item.File == "" {
			if filenameStr, ok := itemMap["filename"].(string); ok {
				item.File = filenameStr
			}
		}

		if lnumRaw, ok := itemMap["lnum"]; ok {
			switch v := lnumRaw.(type) {
			case float64:
				item.Lnum = int(v)
			case int:
				item.Lnum = v
			case int64:
				item.Lnum = int(v)
			}
		}

		if colRaw, ok := itemMap["col"]; ok {
			switch v := colRaw.(type) {
			case float64:
				item.Col = int(v)
			case int:
				item.Col = v
			case int64:
				item.Col = int(v)
			}
		}

		if text, ok := itemMap["text"].(string); ok {
			item.Text = text
		}

		if typeStr, ok := itemMap["type"].(string); ok {
			item.Type = typeStr
		}

		if validRaw, ok := itemMap["valid"]; ok {
			switch v := validRaw.(type) {
			case float64:
				item.Valid = int(v)
			case int:
				item.Valid = v
			case int64:
				item.Valid = int(v)
			}
		}

		result.Items = append(result.Items, item)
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
		Int("total_items", result.Size).
		Int("current_idx", result.Idx).
		Str("title", result.Title).
		Msg("Successfully retrieved quickfix list")

	return result, nil
}

func GetListInputSchema() map[string]interface{} {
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

func parseGetListParams(args map[string]interface{}) (string, error) {
	qid := ""
	if qidRaw, ok := args["qid"]; ok {
		if qidStr, ok := qidRaw.(string); ok {
			qid = qidStr
		}
	}
	return qid, nil
}

func FormatGetListResult(result *GetListResult) string {
	if result == nil {
		return "No quickfix list found"
	}

	output := fmt.Sprintf("Quickfix List: %s\n", result.Title)
	output += fmt.Sprintf("Total items: %d, Current position: %d\n\n", result.Size, result.Idx)

	for _, item := range result.Items {
		cursor := " "
		if item.Idx == result.Idx {
			cursor = ">"
		}
		output += fmt.Sprintf("%s %d. %s", cursor, item.Idx, item.File)
		if item.Lnum > 0 {
			output += fmt.Sprintf(":%d", item.Lnum)
			if item.Col > 0 {
				output += fmt.Sprintf(":%d", item.Col)
			}
		}
		if item.Text != "" {
			output += fmt.Sprintf(" | %s", item.Text)
		}
		output += "\n"
	}

	if result.Context != nil && len(result.Context) > 0 {
		contextJSON, err := json.MarshalIndent(result.Context, "", "  ")
		if err == nil {
			output += fmt.Sprintf("\nContext: %s\n", string(contextJSON))
		}
	}

	return output
}
