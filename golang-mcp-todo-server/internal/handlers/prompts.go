package handlers

import (
	"encoding/json"

	"github.com/puneetsingh24/mcp-study/golang-mcp-todo-server/internal/prompts"
	"github.com/puneetsingh24/mcp-study/golang-mcp-todo-server/internal/protocol"
)

// PromptsHandler handles prompts-related requests
type PromptsHandler struct {
	registry *prompts.Registry
}

// NewPromptsHandler creates a new prompts handler
func NewPromptsHandler(registry *prompts.Registry) *PromptsHandler {
	return &PromptsHandler{
		registry: registry,
	}
}

// HandleList processes the prompts/list request
func (h *PromptsHandler) HandleList(params json.RawMessage) (interface{}, error) {
	return protocol.PromptsListResult{
		Prompts: h.registry.GetDefinitions(),
	}, nil
}

// HandleGet processes the prompts/get request
func (h *PromptsHandler) HandleGet(params json.RawMessage) (interface{}, error) {
	var getParams protocol.PromptGetParams
	if err := json.Unmarshal(params, &getParams); err != nil {
		return nil, protocol.NewJSONRPCError(protocol.InvalidParams, "Invalid prompt get params", err.Error())
	}

	// Validate prompt name
	if getParams.Name == "" {
		return nil, protocol.NewJSONRPCError(protocol.InvalidParams, "Prompt name is required", nil)
	}

	// Get the prompt
	result, err := h.registry.Get(getParams.Name, getParams.Arguments)
	if err != nil {
		return nil, protocol.NewJSONRPCError(protocol.InternalError, "Prompt get failed", err.Error())
	}

	return result, nil
}
