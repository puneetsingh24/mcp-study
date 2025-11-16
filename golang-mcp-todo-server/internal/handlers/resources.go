package handlers

import (
	"encoding/json"

	"github.com/puneetsingh24/mcp-study/golang-mcp-todo-server/internal/protocol"
	"github.com/puneetsingh24/mcp-study/golang-mcp-todo-server/internal/resources"
)

// ResourcesHandler handles resources-related requests
type ResourcesHandler struct {
	registry *resources.Registry
}

// NewResourcesHandler creates a new resources handler
func NewResourcesHandler(registry *resources.Registry) *ResourcesHandler {
	return &ResourcesHandler{
		registry: registry,
	}
}

// HandleList processes the resources/list request
func (h *ResourcesHandler) HandleList(params json.RawMessage) (interface{}, error) {
	return protocol.ResourcesListResult{
		Resources: h.registry.GetDefinitions(),
	}, nil
}

// HandleRead processes the resources/read request
func (h *ResourcesHandler) HandleRead(params json.RawMessage) (interface{}, error) {
	var readParams protocol.ResourceReadParams
	if err := json.Unmarshal(params, &readParams); err != nil {
		return nil, protocol.NewJSONRPCError(protocol.InvalidParams, "Invalid resource read params", err.Error())
	}

	// Validate URI
	if readParams.URI == "" {
		return nil, protocol.NewJSONRPCError(protocol.InvalidParams, "Resource URI is required", nil)
	}

	// Read the resource
	result, err := h.registry.Read(readParams.URI)
	if err != nil {
		return nil, protocol.NewJSONRPCError(protocol.InternalError, "Resource read failed", err.Error())
	}

	return result, nil
}
