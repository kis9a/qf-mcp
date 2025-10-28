// Package tools implements MCP tools for Neovim quickfix list management.
package tools

import (
	"github.com/kis9a/qf-mcp/internal/nvim"
	"github.com/rs/zerolog"
)

type QFItem struct {
	File string `json:"file"`
	Lnum int    `json:"lnum"`
	Col  int    `json:"col,omitempty"`
	Text string `json:"text"`
}

type SetListParams struct {
	Items           []QFItem `json:"items"`
	Title           string   `json:"title,omitempty"`
	ContextKey      string   `json:"contextKey,omitempty"`
	UseLocationList bool     `json:"useLocationList,omitempty"`
	Action          string   `json:"action,omitempty"` // 'r' (replace, default), 'a' (append), ' ' (new stack entry)
}

type SetListResult struct {
	QID     string `json:"qid"`
	Warning string `json:"warning,omitempty"`
}

type GetItemResult struct {
	File    string                 `json:"file"`
	Lnum    int                    `json:"lnum"`
	Col     int                    `json:"col"`
	Text    string                 `json:"text"`
	Title   string                 `json:"title"`
	Context map[string]interface{} `json:"context,omitempty"`
}

type JumpParams struct {
	QID string `json:"qid,omitempty"`
	Op  string `json:"op"`
}

type Hook struct {
	Cmds     []string `json:"cmds"`
	Stage    string   `json:"stage"`
	Hook     string   `json:"hook"`
	Priority int      `json:"priority,omitempty"`
}

type AddHooksParams struct {
	ContextKey   string `json:"contextKey,omitempty"`
	TitlePattern string `json:"titlePattern,omitempty"`
	Hooks        []Hook `json:"hooks"`
}

type VimCmdParams struct {
	Cmd string `json:"cmd"`
}

type HealthCheckResult struct {
	NeovimConnected  bool              `json:"neovimConnected"`
	QfHooksInstalled bool              `json:"qfhooksInstalled"`
	Version          map[string]string `json:"version,omitempty"`
	Error            string            `json:"error,omitempty"`
}

// Tools provides MCP tool implementations that interact with Vim quickfix
type Tools struct {
	nvim   *nvim.Client
	logger zerolog.Logger
}

// NewTools creates a new Tools instance
func NewTools(nvimClient *nvim.Client, logger zerolog.Logger) *Tools {
	return &Tools{
		nvim:   nvimClient,
		logger: logger,
	}
}
