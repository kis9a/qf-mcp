package tools

import (
	"context"
	"fmt"

	"github.com/kis9a/qf-mcp/internal/nvim"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rs/zerolog"
)

// RegisterTools registers the MCP tools with the server. qf.add_hooks lets the
// client run any Vim command, so it is registered only when allowHooks is set.
func RegisterTools(server *mcp.Server, nvimClient *nvim.Client, logger zerolog.Logger, allowHooks bool) error {
	tools := NewTools(nvimClient, logger)

	logger.Info().Msg("Registering MCP tools")

	registerSetListTool(server, tools)
	logger.Info().Msg("Registered tool: qf.set_list")

	registerGetItemTool(server, tools)
	logger.Info().Msg("Registered tool: qf.get_cursor_item")

	registerGetListTool(server, tools)
	logger.Info().Msg("Registered tool: qf.get_list")

	registerJumpTool(server, tools)
	logger.Info().Msg("Registered tool: qf.jump")

	if allowHooks {
		registerAddHooksTool(server, tools)
		logger.Info().Msg("Registered tool: qf.add_hooks")
	}

	registerVimCmdTool(server, tools)
	logger.Info().Msg("Registered tool: vim.cmd")

	registerHealthCheckTool(server, tools)
	logger.Info().Msg("Registered tool: health_check")

	logger.Info().Msg("Successfully registered all MCP tools")
	return nil
}

func registerSetListTool(server *mcp.Server, tools *Tools) {
	handler := func(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, err := parseToolArguments(req.Params.Arguments)
		if err != nil {
			return errorResult(err.Error())
		}

		params, err := parseSetListParams(args)
		if err != nil {
			return errorResult(err.Error())
		}

		result, err := tools.SetList(params)
		if err != nil {
			return errorResult(err.Error())
		}

		return marshalToolResult(result)
	}

	server.AddTool(&mcp.Tool{
		Name:        "qf.set_list",
		Description: "Set quickfix or location list items with optional title and context. Supports both standard Vim setqflist and optimized qfhooks API when available.",
		InputSchema: SetListInputSchema(),
	}, handler)
}

func registerGetItemTool(server *mcp.Server, tools *Tools) {
	handler := func(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, err := parseToolArguments(req.Params.Arguments)
		if err != nil {
			return errorResult(err.Error())
		}

		qid, err := parseGetItemParams(args)
		if err != nil {
			return errorResult(err.Error())
		}

		result, err := tools.GetCursorItem(qid)
		if err != nil {
			return errorResult(err.Error())
		}

		return marshalToolResult(result)
	}

	server.AddTool(&mcp.Tool{
		Name:        "qf.get_cursor_item",
		Description: "Get the current quickfix item under the cursor, including file path, line number, column, text, title, and context metadata.",
		InputSchema: GetItemInputSchema(),
	}, handler)
}

func registerJumpTool(server *mcp.Server, tools *Tools) {
	handler := func(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, err := parseToolArguments(req.Params.Arguments)
		if err != nil {
			return errorResult(err.Error())
		}

		params, err := parseJumpParams(args)
		if err != nil {
			return errorResult(err.Error())
		}

		if err := tools.Jump(params); err != nil {
			return errorResult(err.Error())
		}

		message := FormatJumpResult(params.Op)
		return successResult(message)
	}

	server.AddTool(&mcp.Tool{
		Name:        "qf.jump",
		Description: "Navigate the quickfix list. Supports operations: next, prev, first, last, open, close, cc. Uses qfhooks commands when available, falls back to standard Vim commands.",
		InputSchema: JumpInputSchema(),
	}, handler)
}

func registerAddHooksTool(server *mcp.Server, tools *Tools) {
	handler := func(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, err := parseToolArguments(req.Params.Arguments)
		if err != nil {
			return errorResult(err.Error())
		}

		params, err := parseAddHooksParams(args)
		if err != nil {
			return errorResult(err.Error())
		}

		result, err := tools.AddHooks(params)
		if err != nil {
			return errorResult(err.Error())
		}

		return marshalToolResult(result)
	}

	server.AddTool(&mcp.Tool{
		Name:        "qf.add_hooks",
		Description: "Add qfhooks hooks to context or title configuration, replacing the hooks of that key. Hooks run any Vim command when the quickfix list is used.",
		InputSchema: AddHooksInputSchema(),
	}, handler)
}

func registerVimCmdTool(server *mcp.Server, tools *Tools) {
	handler := func(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, err := parseToolArguments(req.Params.Arguments)
		if err != nil {
			return errorResult(err.Error())
		}

		params, err := parseVimCmdParams(args)
		if err != nil {
			return errorResult(err.Error())
		}

		if err := tools.VimCmd(params); err != nil {
			return errorResult(err.Error())
		}

		return successResult(fmt.Sprintf("Command executed successfully: %s", params.Cmd))
	}

	server.AddTool(&mcp.Tool{
		Name:        "vim.cmd",
		Description: "Execute whitelisted Vim commands. Only safe, pre-approved commands are allowed for security.",
		InputSchema: VimCmdInputSchema(),
	}, handler)
}

func registerHealthCheckTool(server *mcp.Server, tools *Tools) {
	handler := func(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		result, err := tools.HealthCheck()
		if err != nil {
			return errorResult(err.Error())
		}

		return marshalToolResult(result)
	}

	server.AddTool(&mcp.Tool{
		Name:        "health_check",
		Description: "Verify Neovim connection and vim-qfhooks installation. Returns connection status, plugin availability, and version information.",
		InputSchema: HealthCheckInputSchema(),
	}, handler)
}

func registerGetListTool(server *mcp.Server, tools *Tools) {
	handler := func(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, err := parseToolArguments(req.Params.Arguments)
		if err != nil {
			return errorResult(err.Error())
		}

		qid, err := parseGetListParams(args)
		if err != nil {
			return errorResult(err.Error())
		}

		result, err := tools.GetList(qid)
		if err != nil {
			return errorResult(err.Error())
		}

		return marshalToolResult(result)
	}

	server.AddTool(&mcp.Tool{
		Name:        "qf.get_list",
		Description: "Get all items from the quickfix list, including file paths, line numbers, columns, text, and metadata. Returns the complete list with current cursor position.",
		InputSchema: GetListInputSchema(),
	}, handler)
}
