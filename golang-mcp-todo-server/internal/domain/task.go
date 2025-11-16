package domain

import (
	"fmt"
	"time"
)

// Task represents a todo task
type Task struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      string     `json:"status"`      // pending, in-progress, completed
	Priority    string     `json:"priority"`    // low, medium, high
	DueDate     *string    `json:"dueDate"`     // YYYY-MM-DD or nil
	Tags        []string   `json:"tags"`        // Optional array of strings
	CreatedAt   time.Time  `json:"createdAt"`   // Auto-set on creation
	UpdatedAt   time.Time  `json:"updatedAt"`   // Auto-updated on any change
	CompletedAt *time.Time `json:"completedAt"` // Set when status becomes "completed"
}

// Valid status values
const (
	StatusPending    = "pending"
	StatusInProgress = "in-progress"
	StatusCompleted  = "completed"
)

// Valid priority values
const (
	PriorityLow    = "low"
	PriorityMedium = "medium"
	PriorityHigh   = "high"
)

// Validate checks if a task has valid field values
func (t *Task) Validate() error {
	if t.Title == "" {
		return fmt.Errorf("title is required")
	}
	if t.Description == "" {
		return fmt.Errorf("description is required")
	}
	if !isValidStatus(t.Status) {
		return fmt.Errorf("invalid status: %s (must be pending, in-progress, or completed)", t.Status)
	}
	if !isValidPriority(t.Priority) {
		return fmt.Errorf("invalid priority: %s (must be low, medium, or high)", t.Priority)
	}
	if t.DueDate != nil {
		if err := validateDateFormat(*t.DueDate); err != nil {
			return err
		}
	}
	return nil
}

// isValidStatus checks if a status value is valid
func isValidStatus(status string) bool {
	return status == StatusPending || status == StatusInProgress || status == StatusCompleted
}

// isValidPriority checks if a priority value is valid
func isValidPriority(priority string) bool {
	return priority == PriorityLow || priority == PriorityMedium || priority == PriorityHigh
}

// validateDateFormat validates a date string in YYYY-MM-DD format
func validateDateFormat(date string) error {
	_, err := time.Parse("2006-01-02", date)
	if err != nil {
		return fmt.Errorf("invalid date format: %s (must be YYYY-MM-DD)", date)
	}
	return nil
}

// GetPriorityOrder returns a numeric value for priority sorting (higher is more important)
func GetPriorityOrder(priority string) int {
	switch priority {
	case PriorityHigh:
		return 3
	case PriorityMedium:
		return 2
	case PriorityLow:
		return 1
	default:
		return 0
	}
}
