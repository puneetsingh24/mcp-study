package tools

import (
	"fmt"

	"github.com/puneetsingh24/mcp-study/golang-mcp-todo-server/internal/domain"
	"github.com/puneetsingh24/mcp-study/golang-mcp-todo-server/internal/protocol"
)

// Registry manages all available tools
type Registry struct {
	service *domain.TaskService
}

// NewRegistry creates a new tools registry
func NewRegistry(service *domain.TaskService) *Registry {
	return &Registry{
		service: service,
	}
}

// GetDefinitions returns all tool definitions
func (r *Registry) GetDefinitions() []protocol.ToolDefinition {
	return []protocol.ToolDefinition{
		{
			Name:        "create_task",
			Description: "Create a new task with title, description, and priority",
			InputSchema: protocol.InputSchema{
				Type: "object",
				Properties: map[string]protocol.PropertySchema{
					"title": {
						Type:        "string",
						Description: "Task title",
					},
					"description": {
						Type:        "string",
						Description: "Detailed task description",
					},
					"priority": {
						Type:        "string",
						Enum:        []string{"low", "medium", "high"},
						Description: "Task priority level",
					},
					"dueDate": {
						Type:        "string",
						Description: "Due date in YYYY-MM-DD format (optional)",
					},
					"tags": {
						Type: "array",
						Items: &protocol.PropertySchema{
							Type: "string",
						},
						Description: "Task tags (optional)",
					},
				},
				Required: []string{"title", "description", "priority"},
			},
		},
		{
			Name:        "list_tasks",
			Description: "List all tasks with optional filtering by status or priority",
			InputSchema: protocol.InputSchema{
				Type: "object",
				Properties: map[string]protocol.PropertySchema{
					"status": {
						Type:        "string",
						Enum:        []string{"pending", "in-progress", "completed"},
						Description: "Filter by status (optional)",
					},
					"priority": {
						Type:        "string",
						Enum:        []string{"low", "medium", "high"},
						Description: "Filter by priority (optional)",
					},
					"tags": {
						Type: "array",
						Items: &protocol.PropertySchema{
							Type: "string",
						},
						Description: "Filter by tags (optional)",
					},
				},
			},
		},
		{
			Name:        "update_task",
			Description: "Update an existing task's properties",
			InputSchema: protocol.InputSchema{
				Type: "object",
				Properties: map[string]protocol.PropertySchema{
					"id": {
						Type:        "string",
						Description: "Task ID",
					},
					"title": {
						Type:        "string",
						Description: "New title (optional)",
					},
					"description": {
						Type:        "string",
						Description: "New description (optional)",
					},
					"status": {
						Type:        "string",
						Enum:        []string{"pending", "in-progress", "completed"},
						Description: "New status (optional)",
					},
					"priority": {
						Type:        "string",
						Enum:        []string{"low", "medium", "high"},
						Description: "New priority (optional)",
					},
					"dueDate": {
						Type:        "string",
						Description: "New due date in YYYY-MM-DD format (optional)",
					},
					"tags": {
						Type: "array",
						Items: &protocol.PropertySchema{
							Type: "string",
						},
						Description: "New tags (optional, replaces existing)",
					},
				},
				Required: []string{"id"},
			},
		},
		{
			Name:        "delete_task",
			Description: "Delete a task by ID",
			InputSchema: protocol.InputSchema{
				Type: "object",
				Properties: map[string]protocol.PropertySchema{
					"id": {
						Type:        "string",
						Description: "Task ID to delete",
					},
				},
				Required: []string{"id"},
			},
		},
		{
			Name:        "mark_complete",
			Description: "Mark a task as completed",
			InputSchema: protocol.InputSchema{
				Type: "object",
				Properties: map[string]protocol.PropertySchema{
					"id": {
						Type:        "string",
						Description: "Task ID",
					},
				},
				Required: []string{"id"},
			},
		},
		{
			Name:        "get_statistics",
			Description: "Get task statistics and analytics",
			InputSchema: protocol.InputSchema{
				Type: "object",
				Properties: map[string]protocol.PropertySchema{
					"groupBy": {
						Type:        "string",
						Enum:        []string{"status", "priority", "none"},
						Description: "How to group statistics",
					},
				},
			},
		},
	}
}

// Call executes a tool by name with the given arguments
func (r *Registry) Call(name string, arguments map[string]interface{}) (protocol.ToolCallResult, error) {
	switch name {
	case "create_task":
		return r.createTask(arguments)
	case "list_tasks":
		return r.listTasks(arguments)
	case "update_task":
		return r.updateTask(arguments)
	case "delete_task":
		return r.deleteTask(arguments)
	case "mark_complete":
		return r.markComplete(arguments)
	case "get_statistics":
		return r.getStatistics(arguments)
	default:
		return protocol.ToolCallResult{}, fmt.Errorf("unknown tool: %s", name)
	}
}

// createTask implements the create_task tool
func (r *Registry) createTask(args map[string]interface{}) (protocol.ToolCallResult, error) {
	// Extract required fields
	title, ok := args["title"].(string)
	if !ok || title == "" {
		return protocol.ToolCallResult{IsError: true}, fmt.Errorf("title is required")
	}

	description, ok := args["description"].(string)
	if !ok || description == "" {
		return protocol.ToolCallResult{IsError: true}, fmt.Errorf("description is required")
	}

	priority, ok := args["priority"].(string)
	if !ok || priority == "" {
		return protocol.ToolCallResult{IsError: true}, fmt.Errorf("priority is required")
	}

	// Extract optional fields
	var dueDate *string
	if dd, ok := args["dueDate"].(string); ok && dd != "" {
		dueDate = &dd
	}

	var tags []string
	if t, ok := args["tags"].([]interface{}); ok {
		tags = make([]string, len(t))
		for i, tag := range t {
			tags[i] = tag.(string)
		}
	}

	// Create task
	task, err := r.service.CreateTask(title, description, priority, dueDate, tags)
	if err != nil {
		return protocol.ToolCallResult{IsError: true}, err
	}

	return protocol.ToolCallResult{
		Content: []protocol.Content{
			{
				Type: "text",
				Text: "Task created successfully",
				Data: task,
			},
		},
		IsError: false,
	}, nil
}

// listTasks implements the list_tasks tool
func (r *Registry) listTasks(args map[string]interface{}) (protocol.ToolCallResult, error) {
	// Extract optional filters
	status, _ := args["status"].(string)
	priority, _ := args["priority"].(string)

	var tags []string
	if t, ok := args["tags"].([]interface{}); ok {
		tags = make([]string, len(t))
		for i, tag := range t {
			tags[i] = tag.(string)
		}
	}

	// List tasks
	tasks, err := r.service.ListTasks(status, priority, tags)
	if err != nil {
		return protocol.ToolCallResult{IsError: true}, err
	}

	result := map[string]interface{}{
		"tasks": tasks,
		"count": len(tasks),
	}

	return protocol.ToolCallResult{
		Content: []protocol.Content{
			{
				Type: "text",
				Text: fmt.Sprintf("Found %d tasks", len(tasks)),
				Data: result,
			},
		},
		IsError: false,
	}, nil
}

// updateTask implements the update_task tool
func (r *Registry) updateTask(args map[string]interface{}) (protocol.ToolCallResult, error) {
	// Extract task ID
	id, ok := args["id"].(string)
	if !ok || id == "" {
		return protocol.ToolCallResult{IsError: true}, fmt.Errorf("id is required")
	}

	// Build updates map
	updates := make(map[string]interface{})

	if title, ok := args["title"].(string); ok && title != "" {
		updates["title"] = title
	}
	if description, ok := args["description"].(string); ok && description != "" {
		updates["description"] = description
	}
	if status, ok := args["status"].(string); ok && status != "" {
		updates["status"] = status
	}
	if priority, ok := args["priority"].(string); ok && priority != "" {
		updates["priority"] = priority
	}
	if dueDate, ok := args["dueDate"].(string); ok && dueDate != "" {
		updates["dueDate"] = &dueDate
	}
	if t, ok := args["tags"].([]interface{}); ok {
		tags := make([]string, len(t))
		for i, tag := range t {
			tags[i] = tag.(string)
		}
		updates["tags"] = tags
	}

	// Update task
	task, err := r.service.UpdateTask(id, updates)
	if err != nil {
		return protocol.ToolCallResult{IsError: true}, err
	}

	return protocol.ToolCallResult{
		Content: []protocol.Content{
			{
				Type: "text",
				Text: "Task updated successfully",
				Data: task,
			},
		},
		IsError: false,
	}, nil
}

// deleteTask implements the delete_task tool
func (r *Registry) deleteTask(args map[string]interface{}) (protocol.ToolCallResult, error) {
	// Extract task ID
	id, ok := args["id"].(string)
	if !ok || id == "" {
		return protocol.ToolCallResult{IsError: true}, fmt.Errorf("id is required")
	}

	// Delete task
	task, err := r.service.DeleteTask(id)
	if err != nil {
		return protocol.ToolCallResult{IsError: true}, err
	}

	result := map[string]interface{}{
		"success":     true,
		"message":     "Task deleted successfully",
		"deletedTask": map[string]string{
			"id":    task.ID,
			"title": task.Title,
		},
	}

	return protocol.ToolCallResult{
		Content: []protocol.Content{
			{
				Type: "text",
				Text: "Task deleted successfully",
				Data: result,
			},
		},
		IsError: false,
	}, nil
}

// markComplete implements the mark_complete tool
func (r *Registry) markComplete(args map[string]interface{}) (protocol.ToolCallResult, error) {
	// Extract task ID
	id, ok := args["id"].(string)
	if !ok || id == "" {
		return protocol.ToolCallResult{IsError: true}, fmt.Errorf("id is required")
	}

	// Mark task as complete
	task, err := r.service.MarkComplete(id)
	if err != nil {
		return protocol.ToolCallResult{IsError: true}, err
	}

	return protocol.ToolCallResult{
		Content: []protocol.Content{
			{
				Type: "text",
				Text: "Task marked as completed",
				Data: task,
			},
		},
		IsError: false,
	}, nil
}

// getStatistics implements the get_statistics tool
func (r *Registry) getStatistics(args map[string]interface{}) (protocol.ToolCallResult, error) {
	// Get statistics
	stats, err := r.service.GetStatistics()
	if err != nil {
		return protocol.ToolCallResult{IsError: true}, err
	}

	return protocol.ToolCallResult{
		Content: []protocol.Content{
			{
				Type: "text",
				Text: "Task statistics retrieved",
				Data: stats,
			},
		},
		IsError: false,
	}, nil
}
