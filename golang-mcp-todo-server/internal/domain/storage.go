package domain

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

// Storage defines the interface for task storage operations
type Storage interface {
	Create(task Task) error
	Get(id string) (Task, error)
	GetAll() ([]Task, error)
	Update(id string, updates map[string]interface{}) (Task, error)
	Delete(id string) error
	Filter(filters map[string]interface{}) ([]Task, error)
}

// InMemoryStorage is a thread-safe in-memory storage implementation
type InMemoryStorage struct {
	mu    sync.RWMutex
	tasks map[string]Task
}

// NewInMemoryStorage creates a new in-memory storage
func NewInMemoryStorage() *InMemoryStorage {
	return &InMemoryStorage{
		tasks: make(map[string]Task),
	}
}

// Create adds a new task to storage
func (s *InMemoryStorage) Create(task Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[task.ID]; exists {
		return fmt.Errorf("task with ID %s already exists", task.ID)
	}

	s.tasks[task.ID] = task
	return nil
}

// Get retrieves a task by ID
func (s *InMemoryStorage) Get(id string) (Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, exists := s.tasks[id]
	if !exists {
		return Task{}, fmt.Errorf("task not found: %s", id)
	}

	return task, nil
}

// GetAll retrieves all tasks
func (s *InMemoryStorage) GetAll() ([]Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}

	return tasks, nil
}

// Update updates a task with the provided fields
func (s *InMemoryStorage) Update(id string, updates map[string]interface{}) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[id]
	if !exists {
		return Task{}, fmt.Errorf("task not found: %s", id)
	}

	// Apply updates
	if title, ok := updates["title"].(string); ok {
		task.Title = title
	}
	if description, ok := updates["description"].(string); ok {
		task.Description = description
	}
	if status, ok := updates["status"].(string); ok {
		task.Status = status
	}
	if priority, ok := updates["priority"].(string); ok {
		task.Priority = priority
	}
	if dueDate, ok := updates["dueDate"].(*string); ok {
		task.DueDate = dueDate
	}
	if tags, ok := updates["tags"].([]string); ok {
		task.Tags = tags
	}
	if completedAt, ok := updates["completedAt"].(*time.Time); ok {
		task.CompletedAt = completedAt
	}
	if updatedAt, ok := updates["updatedAt"].(time.Time); ok {
		task.UpdatedAt = updatedAt
	}

	s.tasks[id] = task
	return task, nil
}

// Delete removes a task by ID
func (s *InMemoryStorage) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[id]; !exists {
		return fmt.Errorf("task not found: %s", id)
	}

	delete(s.tasks, id)
	return nil
}

// Filter retrieves tasks matching the given filters
func (s *InMemoryStorage) Filter(filters map[string]interface{}) ([]Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []Task
	for _, task := range s.tasks {
		if matchesFilters(task, filters) {
			result = append(result, task)
		}
	}

	return result, nil
}

// matchesFilters checks if a task matches all given filters
func matchesFilters(task Task, filters map[string]interface{}) bool {
	if status, ok := filters["status"].(string); ok {
		if task.Status != status {
			return false
		}
	}

	if priority, ok := filters["priority"].(string); ok {
		if task.Priority != priority {
			return false
		}
	}

	if tags, ok := filters["tags"].([]string); ok {
		if !hasAnyTag(task.Tags, tags) {
			return false
		}
	}

	return true
}

// hasAnyTag checks if task has any of the specified tags
func hasAnyTag(taskTags []string, filterTags []string) bool {
	tagSet := make(map[string]bool)
	for _, tag := range taskTags {
		tagSet[tag] = true
	}

	for _, filterTag := range filterTags {
		if tagSet[filterTag] {
			return true
		}
	}

	return false
}

// SortTasks sorts tasks by priority (high > medium > low) and then by createdAt (newest first)
func SortTasks(tasks []Task) {
	sort.Slice(tasks, func(i, j int) bool {
		// First, compare by priority (higher priority first)
		priI := GetPriorityOrder(tasks[i].Priority)
		priJ := GetPriorityOrder(tasks[j].Priority)
		if priI != priJ {
			return priI > priJ
		}

		// If priorities are equal, sort by createdAt (newest first)
		return tasks[i].CreatedAt.After(tasks[j].CreatedAt)
	})
}
