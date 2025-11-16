package protocol

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
)

// Transport handles stdio communication for JSON-RPC messages
type Transport struct {
	reader *bufio.Reader
	writer *bufio.Writer
}

// NewTransport creates a new stdio transport
func NewTransport(input io.Reader, output io.Writer) *Transport {
	return &Transport{
		reader: bufio.NewReader(input),
		writer: bufio.NewWriter(output),
	}
}

// NewStdioTransport creates a transport using stdin/stdout
func NewStdioTransport() *Transport {
	return NewTransport(os.Stdin, os.Stdout)
}

// ReadRequest reads a JSON-RPC request from the input stream
// Each request must be a complete JSON object on a single line
func (t *Transport) ReadRequest() (*JSONRPCRequest, error) {
	line, err := t.reader.ReadBytes('\n')
	if err != nil {
		if err == io.EOF {
			return nil, err
		}
		return nil, fmt.Errorf("failed to read request: %w", err)
	}

	var req JSONRPCRequest
	if err := json.Unmarshal(line, &req); err != nil {
		log.Printf("[ERROR] Failed to parse JSON-RPC request: %v - Raw: %s", err, string(line))
		return nil, &JSONRPCError{
			Code:    ParseError,
			Message: "Parse error",
			Data:    err.Error(),
		}
	}

	// Validate JSON-RPC version
	if req.JSONRPC != "2.0" {
		return nil, &JSONRPCError{
			Code:    InvalidRequest,
			Message: "Invalid Request - jsonrpc must be '2.0'",
		}
	}

	// Validate method is present
	if req.Method == "" {
		return nil, &JSONRPCError{
			Code:    InvalidRequest,
			Message: "Invalid Request - method is required",
		}
	}

	log.Printf("[INFO] Received request - Method: %s, ID: %v", req.Method, req.ID)
	return &req, nil
}

// WriteResponse writes a JSON-RPC response to the output stream
func (t *Transport) WriteResponse(resp *JSONRPCResponse) error {
	data, err := json.Marshal(resp)
	if err != nil {
		return fmt.Errorf("failed to marshal response: %w", err)
	}

	// Write the JSON object followed by a newline
	if _, err := t.writer.Write(data); err != nil {
		return fmt.Errorf("failed to write response: %w", err)
	}
	if err := t.writer.WriteByte('\n'); err != nil {
		return fmt.Errorf("failed to write newline: %w", err)
	}

	// Flush to ensure the response is sent immediately
	if err := t.writer.Flush(); err != nil {
		return fmt.Errorf("failed to flush response: %w", err)
	}

	log.Printf("[INFO] Sent response - ID: %v", resp.ID)
	return nil
}

// WriteError writes a JSON-RPC error response
func (t *Transport) WriteError(id interface{}, code int, message string, data interface{}) error {
	resp := &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error: &JSONRPCError{
			Code:    code,
			Message: message,
			Data:    data,
		},
	}
	return t.WriteResponse(resp)
}

// WriteResult writes a JSON-RPC success response
func (t *Transport) WriteResult(id interface{}, result interface{}) error {
	resp := &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	}
	return t.WriteResponse(resp)
}
