package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/puneetsingh24/mcp-study/golang-mcp-todo-server/internal/domain"
	"github.com/puneetsingh24/mcp-study/golang-mcp-todo-server/internal/server"
)

func main() {
	// Set up logging to stderr (stdout is reserved for JSON-RPC)
	log.SetOutput(os.Stderr)
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	log.Println("[INFO] Starting MCP Todo Server...")

	// Create in-memory storage
	storage := domain.NewInMemoryStorage()

	// Seed with sample data
	domain.SeedData(storage)

	// Create and start MCP server
	mcpServer := server.NewMCPServer(storage)

	// Set up graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Run server in goroutine
	errChan := make(chan error, 1)
	go func() {
		errChan <- mcpServer.Run()
	}()

	// Wait for shutdown signal or error
	select {
	case <-sigChan:
		log.Println("[INFO] Received shutdown signal")
	case err := <-errChan:
		if err != nil {
			log.Printf("[ERROR] Server error: %v", err)
			os.Exit(1)
		}
	}

	log.Println("[INFO] Server shutdown complete")
}
