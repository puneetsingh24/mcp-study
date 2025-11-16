package domain

import (
	"fmt"
	"time"
)

// TaskService provides business logic for task operations
type TaskService struct {
	storage Storage
}

// NewTaskService creates a new task service
func NewTaskService(storage Storage) *TaskService {
	return &TaskService{
		storage: storage,
	}
}

// CreateTask creates a new task with validation
func (s *TaskService) CreateTask(title, description, priority string, dueDate *string, tags []string) (Task, error) {
	// Validate inputs
	if title == "" {
		return Task{}, fmt.Errorf("title is required")
	}
	if description == "" {
		return Task{}, fmt.Errorf("description is required")
	}
	if !isValidPriority(priority) {
		return Task{}, fmt.Errorf("invalid priority: %s (must be low, medium, or high)", priority)
	}
	if dueDate != nil {
		if err := validateDateFormat(*dueDate); err != nil {
			return Task{}, err
		}
	}

	// Create task
	now := time.Now()
	task := Task{
		ID:          GenerateUUID(),
		Title:       title,
		Description: description,
		Status:      StatusPending,
		Priority:    priority,
		DueDate:     dueDate,
		Tags:        tags,
		CreatedAt:   now,
		UpdatedAt:   now,
		CompletedAt: nil,
	}

	// Save to storage
	if err := s.storage.Create(task); err != nil {
		return Task{}, fmt.Errorf("failed to create task: %w", err)
	}

	return task, nil
}

// ListTasks retrieves all tasks with optional filtering and sorting
func (s *TaskService) ListTasks(status, priority string, tags []string) ([]Task, error) {
	var tasks []Task
	var err error

	// Build filters
	filters := make(map[string]interface{})
	if status != "" {
		if !isValidStatus(status) {
			return nil, fmt.Errorf("invalid status: %s", status)
		}
		filters["status"] = status
	}
	if priority != "" {
		if !isValidPriority(priority) {
			return nil, fmt.Errorf("invalid priority: %s", priority)
		}
		filters["priority"] = priority
	}
	if len(tags) > 0 {
		filters["tags"] = tags
	}

	// Get tasks
	if len(filters) > 0 {
		tasks, err = s.storage.Filter(filters)
	} else {
		tasks, err = s.storage.GetAll()
	}

	if err != nil {
		return nil, fmt.Errorf("failed to list tasks: %w", err)
	}

	// Sort tasks by priority and createdAt
	SortTasks(tasks)

	return tasks, nil
}

// UpdateTask updates an existing task
func (s *TaskService) UpdateTask(id string, updates map[string]interface{}) (Task, error) {
	// Get existing task first to validate it exists
	_, err := s.storage.Get(id)
	if err != nil {
		return Task{}, fmt.Errorf("task not found: %s", id)
	}

	// Validate updates
	if status, ok := updates["status"].(string); ok {
		if !isValidStatus(status) {
			return Task{}, fmt.Errorf("invalid status: %s", status)
		}
	}
	if priority, ok := updates["priority"].(string); ok {
		if !isValidPriority(priority) {
			return Task{}, fmt.Errorf("invalid priority: %s", priority)
		}
	}
	if dueDatePtr, ok := updates["dueDate"].(*string); ok && dueDatePtr != nil {
		if err := validateDateFormat(*dueDatePtr); err != nil {
			return Task{}, err
		}
	}

	// Always update the updatedAt timestamp
	updates["updatedAt"] = time.Now()

	// If status is being changed to completed, set completedAt
	if status, ok := updates["status"].(string); ok && status == StatusCompleted {
		now := time.Now()
		updates["completedAt"] = &now
	}

	// Apply updates
	task, err := s.storage.Update(id, updates)
	if err != nil {
		return Task{}, fmt.Errorf("failed to update task: %w", err)
	}

	return task, nil
}

// DeleteTask removes a task by ID
func (s *TaskService) DeleteTask(id string) (Task, error) {
	// Get the task before deleting to return it
	task, err := s.storage.Get(id)
	if err != nil {
		return Task{}, fmt.Errorf("task not found: %s", id)
	}

	// Delete the task
	if err := s.storage.Delete(id); err != nil {
		return Task{}, fmt.Errorf("failed to delete task: %w", err)
	}

	return task, nil
}

// MarkComplete marks a task as completed
func (s *TaskService) MarkComplete(id string) (Task, error) {
	updates := map[string]interface{}{
		"status": StatusCompleted,
	}
	return s.UpdateTask(id, updates)
}

// GetStatistics calculates task statistics
func (s *TaskService) GetStatistics() (map[string]interface{}, error) {
	tasks, err := s.storage.GetAll()
	if err != nil {
		return nil, fmt.Errorf("failed to get tasks: %w", err)
	}

	stats := map[string]interface{}{
		"total": len(tasks),
		"byStatus": map[string]int{
			StatusPending:    0,
			StatusInProgress: 0,
			StatusCompleted:  0,
		},
		"byPriority": map[string]int{
			PriorityLow:    0,
			PriorityMedium: 0,
			PriorityHigh:   0,
		},
	}

	// Count by status and priority
	completedCount := 0
	var totalCompletionTime time.Duration
	completedWithDuration := 0

	for _, task := range tasks {
		// Count by status
		byStatus := stats["byStatus"].(map[string]int)
		byStatus[task.Status]++

		// Count by priority
		byPriority := stats["byPriority"].(map[string]int)
		byPriority[task.Priority]++

		// Calculate completion time
		if task.Status == StatusCompleted && task.CompletedAt != nil {
			completedCount++
			duration := task.CompletedAt.Sub(task.CreatedAt)
			totalCompletionTime += duration
			completedWithDuration++
		}
	}

	// Calculate completion rate
	completionRate := 0.0
	if len(tasks) > 0 {
		completionRate = float64(completedCount) / float64(len(tasks))
	}
	stats["completionRate"] = completionRate

	// Calculate average completion time
	if completedWithDuration > 0 {
		avgDuration := totalCompletionTime / time.Duration(completedWithDuration)
		days := avgDuration.Hours() / 24
		stats["averageCompletionTime"] = fmt.Sprintf("%.1f days", days)
	} else {
		stats["averageCompletionTime"] = "N/A"
	}

	return stats, nil
}

// GetTask retrieves a single task by ID
func (s *TaskService) GetTask(id string) (Task, error) {
	return s.storage.Get(id)
}
