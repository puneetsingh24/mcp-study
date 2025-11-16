package server

import (
	"io"
	"log"

	"github.com/puneetsingh24/mcp-study/golang-mcp-todo-server/internal/domain"
	"github.com/puneetsingh24/mcp-study/golang-mcp-todo-server/internal/handlers"
	"github.com/puneetsingh24/mcp-study/golang-mcp-todo-server/internal/prompts"
	"github.com/puneetsingh24/mcp-study/golang-mcp-todo-server/internal/protocol"
	"github.com/puneetsingh24/mcp-study/golang-mcp-todo-server/internal/resources"
	"github.com/puneetsingh24/mcp-study/golang-mcp-todo-server/internal/tools"
)

// MCPServer is the main MCP server
type MCPServer struct {
	transport         *protocol.Transport
	jsonrpcHandler    *protocol.JSONRPCHandler
	initializeHandler *handlers.InitializeHandler
	toolsHandler      *handlers.ToolsHandler
	resourcesHandler  *handlers.ResourcesHandler
	promptsHandler    *handlers.PromptsHandler
}

// NewMCPServer creates a new MCP server
func NewMCPServer(storage domain.Storage) *MCPServer {
	// Create service
	service := domain.NewTaskService(storage)

	// Create registries
	toolsRegistry := tools.NewRegistry(service)
	resourcesRegistry := resources.NewRegistry(service)
	promptsRegistry := prompts.NewRegistry()

	// Create handlers
	initializeHandler := handlers.NewInitializeHandler()
	toolsHandler := handlers.NewToolsHandler(toolsRegistry)
	resourcesHandler := handlers.NewResourcesHandler(resourcesRegistry)
	promptsHandler := handlers.NewPromptsHandler(promptsRegistry)

	// Create transport and JSON-RPC handler
	transport := protocol.NewStdioTransport()
	jsonrpcHandler := protocol.NewJSONRPCHandler()

	server := &MCPServer{
		transport:         transport,
		jsonrpcHandler:    jsonrpcHandler,
		initializeHandler: initializeHandler,
		toolsHandler:      toolsHandler,
		resourcesHandler:  resourcesHandler,
		promptsHandler:    promptsHandler,
	}

	// Register all methods
	server.registerHandlers()

	return server
}

// registerHandlers registers all MCP method handlers
func (s *MCPServer) registerHandlers() {
	// Initialize
	s.jsonrpcHandler.Register("initialize", s.initializeHandler.Handle)

	// Tools
	s.jsonrpcHandler.Register("tools/list", s.toolsHandler.HandleList)
	s.jsonrpcHandler.Register("tools/call", s.toolsHandler.HandleCall)

	// Resources
	s.jsonrpcHandler.Register("resources/list", s.resourcesHandler.HandleList)
	s.jsonrpcHandler.Register("resources/read", s.resourcesHandler.HandleRead)

	// Prompts
	s.jsonrpcHandler.Register("prompts/list", s.promptsHandler.HandleList)
	s.jsonrpcHandler.Register("prompts/get", s.promptsHandler.HandleGet)
}

// Run starts the MCP server and processes requests
func (s *MCPServer) Run() error {
	log.Println("[INFO] MCP Todo Server started - listening on stdio")

	for {
		// Read request
		req, err := s.transport.ReadRequest()
		if err != nil {
			if err == io.EOF {
				log.Println("[INFO] Client disconnected, shutting down")
				return nil
			}

			// If it's a JSON-RPC error, send error response
			if jsonrpcErr, ok := err.(*protocol.JSONRPCError); ok {
				s.transport.WriteError(nil, jsonrpcErr.Code, jsonrpcErr.Message, jsonrpcErr.Data)
				continue
			}

			log.Printf("[ERROR] Failed to read request: %v", err)
			continue
		}

		// Handle request
		resp := s.jsonrpcHandler.Handle(req)

		// Write response
		if err := s.transport.WriteResponse(resp); err != nil {
			log.Printf("[ERROR] Failed to write response: %v", err)
			continue
		}
	}
}
