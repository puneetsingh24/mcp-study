package domain

import (
	"log"
	"time"
)

// SeedData populates the storage with sample tasks
func SeedData(storage Storage) {
	now := time.Now()

	tasks := []Task{
		// Task 1
		{
			ID:          "task-001",
			Title:       "Implement user authentication",
			Description: "Add OAuth 2.0 and JWT-based authentication to the API",
			Status:      StatusPending,
			Priority:    PriorityHigh,
			DueDate:     stringPtr("2025-11-25"),
			Tags:        []string{"auth", "security", "backend"},
			CreatedAt:   now.AddDate(0, 0, -5),
			UpdatedAt:   now.AddDate(0, 0, -5),
			CompletedAt: nil,
		},
		// Task 2
		{
			ID:          "task-002",
			Title:       "Write API documentation",
			Description: "Document all REST endpoints with OpenAPI spec",
			Status:      StatusInProgress,
			Priority:    PriorityMedium,
			DueDate:     stringPtr("2025-11-30"),
			Tags:        []string{"docs", "api"},
			CreatedAt:   now.AddDate(0, 0, -10),
			UpdatedAt:   now.AddDate(0, 0, -2),
			CompletedAt: nil,
		},
		// Task 3
		{
			ID:          "task-003",
			Title:       "Set up CI/CD pipeline",
			Description: "Configure GitHub Actions for automated testing and deployment",
			Status:      StatusCompleted,
			Priority:    PriorityHigh,
			DueDate:     nil,
			Tags:        []string{"devops", "ci-cd"},
			CreatedAt:   now.AddDate(0, 0, -15),
			UpdatedAt:   now.AddDate(0, 0, -1),
			CompletedAt: timePtr(now.AddDate(0, 0, -1)),
		},
		// Task 4
		{
			ID:          "task-004",
			Title:       "Update README with setup instructions",
			Description: "Add clear setup and installation instructions for new developers",
			Status:      StatusPending,
			Priority:    PriorityLow,
			DueDate:     nil,
			Tags:        []string{"docs", "onboarding"},
			CreatedAt:   now.AddDate(0, 0, -3),
			UpdatedAt:   now.AddDate(0, 0, -3),
			CompletedAt: nil,
		},
		// Task 5
		{
			ID:          "task-005",
			Title:       "Fix login validation bug",
			Description: "Login form accepts empty passwords, need to add client and server-side validation",
			Status:      StatusPending,
			Priority:    PriorityMedium,
			DueDate:     stringPtr("2025-11-18"),
			Tags:        []string{"bug", "frontend", "validation"},
			CreatedAt:   now.AddDate(0, 0, -2),
			UpdatedAt:   now.AddDate(0, 0, -2),
			CompletedAt: nil,
		},
		// Task 6
		{
			ID:          "task-006",
			Title:       "Code review for PR #123",
			Description: "Review database migration code and provide feedback",
			Status:      StatusCompleted,
			Priority:    PriorityLow,
			DueDate:     nil,
			Tags:        []string{"code-review", "database"},
			CreatedAt:   now.AddDate(0, 0, -7),
			UpdatedAt:   now.AddDate(0, 0, -4),
			CompletedAt: timePtr(now.AddDate(0, 0, -4)),
		},
		// Task 7
		{
			ID:          "task-007",
			Title:       "Optimize database queries",
			Description: "Add indexes and optimize slow queries identified in production",
			Status:      StatusInProgress,
			Priority:    PriorityHigh,
			DueDate:     stringPtr("2025-11-20"),
			Tags:        []string{"performance", "database", "backend"},
			CreatedAt:   now.AddDate(0, 0, -4),
			UpdatedAt:   now.AddDate(0, 0, -1),
			CompletedAt: nil,
		},
	}

	for _, task := range tasks {
		if err := storage.Create(task); err != nil {
			log.Printf("[WARN] Failed to seed task %s: %v", task.ID, err)
		} else {
			log.Printf("[INFO] Seeded task: %s", task.ID)
		}
	}

	log.Printf("[INFO] Seeded %d tasks", len(tasks))
}

// stringPtr returns a pointer to a string
func stringPtr(s string) *string {
	return &s
}

// timePtr returns a pointer to a time.Time
func timePtr(t time.Time) *time.Time {
	return &t
}
