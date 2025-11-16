package protocol

import (
	"encoding/json"
	"fmt"
	"log"
)

// Handler is a function that processes a JSON-RPC request and returns a result
type Handler func(params json.RawMessage) (interface{}, error)

// JSONRPCHandler manages JSON-RPC method handlers
type JSONRPCHandler struct {
	handlers map[string]Handler
}

// NewJSONRPCHandler creates a new JSON-RPC handler
func NewJSONRPCHandler() *JSONRPCHandler {
	return &JSONRPCHandler{
		handlers: make(map[string]Handler),
	}
}

// Register registers a handler for a specific method
func (h *JSONRPCHandler) Register(method string, handler Handler) {
	h.handlers[method] = handler
	log.Printf("[INFO] Registered handler for method: %s", method)
}

// Handle processes a JSON-RPC request and returns a response
func (h *JSONRPCHandler) Handle(req *JSONRPCRequest) *JSONRPCResponse {
	// Look up the handler for this method
	handler, exists := h.handlers[req.Method]
	if !exists {
		log.Printf("[WARN] Method not found: %s", req.Method)
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &JSONRPCError{
				Code:    MethodNotFound,
				Message: fmt.Sprintf("Method not found: %s", req.Method),
			},
		}
	}

	// Call the handler
	result, err := handler(req.Params)
	if err != nil {
		// Check if it's already a JSONRPCError
		if jsonrpcErr, ok := err.(*JSONRPCError); ok {
			return &JSONRPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   jsonrpcErr,
			}
		}

		// Otherwise, wrap it as an internal error
		log.Printf("[ERROR] Handler error for method %s: %v", req.Method, err)
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &JSONRPCError{
				Code:    InternalError,
				Message: "Internal error",
				Data:    err.Error(),
			},
		}
	}

	// Return success response
	return &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  result,
	}
}

// NewJSONRPCError creates a new JSON-RPC error
func NewJSONRPCError(code int, message string, data interface{}) *JSONRPCError {
	return &JSONRPCError{
		Code:    code,
		Message: message,
		Data:    data,
	}
}

// Error implements the error interface for JSONRPCError
func (e *JSONRPCError) Error() string {
	if e.Data != nil {
		return fmt.Sprintf("JSON-RPC Error %d: %s - %v", e.Code, e.Message, e.Data)
	}
	return fmt.Sprintf("JSON-RPC Error %d: %s", e.Code, e.Message)
}
