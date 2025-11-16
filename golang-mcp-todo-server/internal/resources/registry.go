package resources

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/puneetsingh24/mcp-study/golang-mcp-todo-server/internal/domain"
	"github.com/puneetsingh24/mcp-study/golang-mcp-todo-server/internal/protocol"
)

// Registry manages all available resources
type Registry struct {
	service *domain.TaskService
}

// NewRegistry creates a new resources registry
func NewRegistry(service *domain.TaskService) *Registry {
	return &Registry{
		service: service,
	}
}

// GetDefinitions returns all resource definitions
func (r *Registry) GetDefinitions() []protocol.ResourceDefinition {
	return []protocol.ResourceDefinition{
		{
			URI:         "task://all",
			Name:        "All Tasks",
			Description: "All tasks in the system as JSON array",
			MimeType:    "application/json",
		},
		{
			URI:         "task://stats",
			Name:        "Task Statistics",
			Description: "Task statistics and summary",
			MimeType:    "application/json",
		},
		{
			URI:         "task://templates",
			Name:        "Task Templates",
			Description: "Common task templates for quick creation",
			MimeType:    "application/json",
		},
		{
			URI:         "task://{id}",
			Name:        "Individual Task",
			Description: "Individual task by ID",
			MimeType:    "application/json",
		},
	}
}

// Read retrieves a resource by URI
func (r *Registry) Read(uri string) (protocol.ResourceReadResult, error) {
	switch {
	case uri == "task://all":
		return r.getAllTasks()
	case uri == "task://stats":
		return r.getStatistics()
	case uri == "task://templates":
		return r.getTemplates()
	case strings.HasPrefix(uri, "task://") && uri != "task://all" && uri != "task://stats" && uri != "task://templates":
		// Extract task ID from URI (e.g., "task://uuid-123" → "uuid-123")
		taskID := strings.TrimPrefix(uri, "task://")
		return r.getTaskByID(uri, taskID)
	default:
		return protocol.ResourceReadResult{}, fmt.Errorf("unknown resource URI: %s", uri)
	}
}

// getAllTasks implements the task://all resource
func (r *Registry) getAllTasks() (protocol.ResourceReadResult, error) {
	tasks, err := r.service.ListTasks("", "", nil)
	if err != nil {
		return protocol.ResourceReadResult{}, err
	}

	tasksJSON, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return protocol.ResourceReadResult{}, err
	}

	return protocol.ResourceReadResult{
		Contents: []protocol.ResourceContent{
			{
				URI:      "task://all",
				MimeType: "application/json",
				Text:     string(tasksJSON),
			},
		},
	}, nil
}

// getStatistics implements the task://stats resource
func (r *Registry) getStatistics() (protocol.ResourceReadResult, error) {
	stats, err := r.service.GetStatistics()
	if err != nil {
		return protocol.ResourceReadResult{}, err
	}

	statsJSON, err := json.MarshalIndent(stats, "", "  ")
	if err != nil {
		return protocol.ResourceReadResult{}, err
	}

	return protocol.ResourceReadResult{
		Contents: []protocol.ResourceContent{
			{
				URI:      "task://stats",
				MimeType: "application/json",
				Text:     string(statsJSON),
			},
		},
	}, nil
}

// getTemplates implements the task://templates resource
func (r *Registry) getTemplates() (protocol.ResourceReadResult, error) {
	templates := map[string]interface{}{
		"templates": []map[string]interface{}{
			{
				"name":        "Bug Fix",
				"title":       "Fix: [Bug description]",
				"description": "Steps to reproduce:\n1. \n2. \n\nExpected behavior:\n\nActual behavior:",
				"priority":    "high",
				"tags":        []string{"bug", "fix"},
			},
			{
				"name":        "Feature",
				"title":       "Feature: [Feature name]",
				"description": "User story:\nAs a [user], I want [goal] so that [benefit]\n\nAcceptance criteria:\n- [ ] \n- [ ]",
				"priority":    "medium",
				"tags":        []string{"feature", "enhancement"},
			},
			{
				"name":        "Documentation",
				"title":       "Docs: [Topic]",
				"description": "Document the following:\n- \n- ",
				"priority":    "low",
				"tags":        []string{"docs", "documentation"},
			},
			{
				"name":        "Chore",
				"title":       "Chore: [Task name]",
				"description": "Maintenance task:\n",
				"priority":    "low",
				"tags":        []string{"chore", "maintenance"},
			},
		},
	}

	templatesJSON, err := json.MarshalIndent(templates, "", "  ")
	if err != nil {
		return protocol.ResourceReadResult{}, err
	}

	return protocol.ResourceReadResult{
		Contents: []protocol.ResourceContent{
			{
				URI:      "task://templates",
				MimeType: "application/json",
				Text:     string(templatesJSON),
			},
		},
	}, nil
}

// getTaskByID implements the task://{id} resource
func (r *Registry) getTaskByID(uri, taskID string) (protocol.ResourceReadResult, error) {
	task, err := r.service.GetTask(taskID)
	if err != nil {
		return protocol.ResourceReadResult{}, err
	}

	taskJSON, err := json.MarshalIndent(task, "", "  ")
	if err != nil {
		return protocol.ResourceReadResult{}, err
	}

	return protocol.ResourceReadResult{
		Contents: []protocol.ResourceContent{
			{
				URI:      uri,
				MimeType: "application/json",
				Text:     string(taskJSON),
			},
		},
	}, nil
}
