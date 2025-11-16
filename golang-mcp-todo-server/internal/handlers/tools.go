package handlers

import (
	"encoding/json"

	"github.com/puneetsingh24/mcp-study/golang-mcp-todo-server/internal/protocol"
	"github.com/puneetsingh24/mcp-study/golang-mcp-todo-server/internal/tools"
)

// ToolsHandler handles tools-related requests
type ToolsHandler struct {
	registry *tools.Registry
}

// NewToolsHandler creates a new tools handler
func NewToolsHandler(registry *tools.Registry) *ToolsHandler {
	return &ToolsHandler{
		registry: registry,
	}
}

// HandleList processes the tools/list request
func (h *ToolsHandler) HandleList(params json.RawMessage) (interface{}, error) {
	return protocol.ToolsListResult{
		Tools: h.registry.GetDefinitions(),
	}, nil
}

// HandleCall processes the tools/call request
func (h *ToolsHandler) HandleCall(params json.RawMessage) (interface{}, error) {
	var callParams protocol.ToolCallParams
	if err := json.Unmarshal(params, &callParams); err != nil {
		return nil, protocol.NewJSONRPCError(protocol.InvalidParams, "Invalid tool call params", err.Error())
	}

	// Validate tool name
	if callParams.Name == "" {
		return nil, protocol.NewJSONRPCError(protocol.InvalidParams, "Tool name is required", nil)
	}

	// Call the tool
	result, err := h.registry.Call(callParams.Name, callParams.Arguments)
	if err != nil {
		return nil, protocol.NewJSONRPCError(protocol.InternalError, "Tool execution failed", err.Error())
	}

	return result, nil
}
