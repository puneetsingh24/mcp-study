package handlers

import (
	"encoding/json"

	"github.com/puneetsingh24/mcp-study/golang-mcp-todo-server/internal/protocol"
)

// InitializeHandler handles the initialize request
type InitializeHandler struct{}

// NewInitializeHandler creates a new initialize handler
func NewInitializeHandler() *InitializeHandler {
	return &InitializeHandler{}
}

// Handle processes the initialize request
func (h *InitializeHandler) Handle(params json.RawMessage) (interface{}, error) {
	var initParams protocol.InitializeParams
	if len(params) > 0 {
		if err := json.Unmarshal(params, &initParams); err != nil {
			return nil, protocol.NewJSONRPCError(protocol.InvalidParams, "Invalid initialize params", err.Error())
		}
	}

	// Return initialize result
	return protocol.InitializeResult{
		ProtocolVersion: "2024-11-05",
		Capabilities: protocol.Capabilities{
			Tools:     map[string]interface{}{},
			Resources: map[string]interface{}{},
			Prompts:   map[string]interface{}{},
		},
		ServerInfo: protocol.ServerInfo{
			Name:    "todo-mcp-server",
			Version: "1.0.0",
		},
	}, nil
}
