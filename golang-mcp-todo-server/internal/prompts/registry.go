package prompts

import (
	"fmt"
	"strings"

	"github.com/puneetsingh24/mcp-study/golang-mcp-todo-server/internal/protocol"
)

// Registry manages all available prompts
type Registry struct{}

// NewRegistry creates a new prompts registry
func NewRegistry() *Registry {
	return &Registry{}
}

// GetDefinitions returns all prompt definitions
func (r *Registry) GetDefinitions() []protocol.PromptDefinition {
	return []protocol.PromptDefinition{
		{
			Name:        "create_task_guided",
			Description: "Guided workflow to create a new task with interactive questions",
			Arguments: []protocol.PromptArgument{
				{
					Name:        "taskType",
					Description: "Type of task (bug, feature, chore, documentation)",
					Required:    false,
				},
			},
		},
		{
			Name:        "daily_planning",
			Description: "Interactive daily task planning session",
			Arguments: []protocol.PromptArgument{
				{
					Name:        "focus",
					Description: "Primary focus area for the day (optional)",
					Required:    false,
				},
			},
		},
		{
			Name:        "weekly_review",
			Description: "Conduct a weekly review of tasks and productivity",
			Arguments: []protocol.PromptArgument{
				{
					Name:        "weekNumber",
					Description: "Week number to review (optional, defaults to current week)",
					Required:    false,
				},
				{
					Name:        "reviewType",
					Description: "Type of review: summary or detailed",
					Required:    false,
				},
			},
		},
		{
			Name:        "task_breakdown",
			Description: "Break down a complex task into smaller, manageable subtasks",
			Arguments: []protocol.PromptArgument{
				{
					Name:        "taskId",
					Description: "ID of the task to break down",
					Required:    true,
				},
				{
					Name:        "granularity",
					Description: "Level of detail: high-level, detailed, or very-detailed",
					Required:    false,
				},
			},
		},
	}
}

// Get retrieves a prompt template by name with the given arguments
func (r *Registry) Get(name string, arguments map[string]interface{}) (protocol.PromptGetResult, error) {
	switch name {
	case "create_task_guided":
		return r.createTaskGuided(arguments)
	case "daily_planning":
		return r.dailyPlanning(arguments)
	case "weekly_review":
		return r.weeklyReview(arguments)
	case "task_breakdown":
		return r.taskBreakdown(arguments)
	default:
		return protocol.PromptGetResult{}, fmt.Errorf("unknown prompt: %s", name)
	}
}

// createTaskGuided implements the create_task_guided prompt
func (r *Registry) createTaskGuided(args map[string]interface{}) (protocol.PromptGetResult, error) {
	taskType, _ := args["taskType"].(string)

	var template strings.Builder
	template.WriteString("I'll help you create a new task. Let me gather the necessary information step by step.\n\n")

	if taskType != "" {
		template.WriteString(fmt.Sprintf("Creating a %s task.\n", taskType))
	} else {
		template.WriteString("First, what type of task is this?\n")
		template.WriteString("- bug: For fixing issues\n")
		template.WriteString("- feature: For new functionality\n")
		template.WriteString("- chore: For maintenance work\n")
		template.WriteString("- documentation: For writing docs\n\n")
		template.WriteString("Please tell me the task type.\n\n")
	}

	template.WriteString("I'll need the following information to create your task:\n\n")
	template.WriteString("1. **Title**: What's a short, descriptive title for this task?\n")
	template.WriteString("   (Example: \"Fix login validation error\")\n\n")
	template.WriteString("2. **Description**: Can you describe what needs to be done in detail?\n")
	template.WriteString("   (Be as specific as possible - include steps, requirements, or acceptance criteria)\n\n")
	template.WriteString("3. **Priority**: What's the urgency level?\n")
	template.WriteString("   - low: Can wait, not urgent\n")
	template.WriteString("   - medium: Important but not critical\n")
	template.WriteString("   - high: Urgent, needs immediate attention\n\n")
	template.WriteString("4. **Due Date**: When should this be completed?\n")
	template.WriteString("   (Format: YYYY-MM-DD, or say \"none\" if no specific deadline)\n\n")
	template.WriteString("5. **Tags** (optional): Any tags to categorize this task?\n")
	template.WriteString("   (Example: backend, frontend, api, urgent)\n\n")
	template.WriteString("Please provide these details, and I'll create the task for you using the create_task tool.")

	return protocol.PromptGetResult{
		Messages: []protocol.PromptMessage{
			{
				Role: "user",
				Content: protocol.ContentUnion{
					Type: "text",
					Text: template.String(),
				},
			},
		},
	}, nil
}

// dailyPlanning implements the daily_planning prompt
func (r *Registry) dailyPlanning(args map[string]interface{}) (protocol.PromptGetResult, error) {
	focus, _ := args["focus"].(string)

	var template strings.Builder
	template.WriteString("Good morning! Let's plan your day effectively and set priorities.\n\n")

	if focus != "" {
		template.WriteString(fmt.Sprintf("I see your focus today is: %s\n\n", focus))
		template.WriteString("I'll help you organize tasks around this focus area.\n")
	} else {
		template.WriteString("First, what's your primary focus or goal for today?\n")
		template.WriteString("(Example: \"finish feature X\", \"bug fixes\", \"code reviews\", \"documentation\")\n\n")
	}

	template.WriteString("Let me check your current tasks to help you prioritize.\n\n")
	template.WriteString("I'll now:\n")
	template.WriteString("1. ✅ Review your pending and in-progress tasks\n")
	template.WriteString("2. ✅ Identify high-priority items that need attention\n")
	template.WriteString("3. ✅ Check what's due soon or overdue\n")
	template.WriteString("4. ✅ Help you decide what to tackle first\n\n")
	template.WriteString("Would you like to see:\n")
	template.WriteString("A) All pending tasks\n")
	template.WriteString("B) Only high-priority tasks\n")
	template.WriteString("C) Tasks due soon (next 3 days)\n")
	template.WriteString("D) All in-progress tasks\n\n")
	template.WriteString("Please choose, and I'll use the list_tasks tool to show you the relevant tasks.")

	return protocol.PromptGetResult{
		Messages: []protocol.PromptMessage{
			{
				Role: "user",
				Content: protocol.ContentUnion{
					Type: "text",
					Text: template.String(),
				},
			},
		},
	}, nil
}

// weeklyReview implements the weekly_review prompt
func (r *Registry) weeklyReview(args map[string]interface{}) (protocol.PromptGetResult, error) {
	weekNumber, _ := args["weekNumber"].(string)
	reviewType, _ := args["reviewType"].(string)

	var template strings.Builder
	template.WriteString("Let's review your task performance and plan for the upcoming week.\n\n")

	if weekNumber != "" {
		template.WriteString(fmt.Sprintf("Reviewing week %s\n", weekNumber))
	} else {
		template.WriteString("We'll review this current week's progress.\n")
	}

	if reviewType != "" {
		template.WriteString(fmt.Sprintf("\nPreparing a %s review.\n", reviewType))
	} else {
		template.WriteString("\nWould you like a \"summary\" (high-level overview) or \"detailed\" (task-by-task analysis)?\n")
	}

	template.WriteString("\nI'll analyze the following:\n\n")
	template.WriteString("📊 **Performance Metrics:**\n")
	template.WriteString("1. **Completed Tasks**: What you accomplished this week\n")
	template.WriteString("2. **Pending Tasks**: What's still in progress\n")
	template.WriteString("3. **Overdue Items**: Tasks that need attention\n")
	template.WriteString("4. **Productivity Patterns**: Your completion rates by priority level\n")
	template.WriteString("5. **Time Analysis**: Average time to complete tasks\n\n")
	template.WriteString("📋 **Review Process:**\n")
	template.WriteString("After analyzing, I'll help you:\n")
	template.WriteString("- ✅ Mark any finished tasks as complete\n")
	template.WriteString("- 🔄 Reprioritize pending items\n")
	template.WriteString("- 📅 Identify overdue tasks that need rescheduling\n")
	template.WriteString("- 🎯 Plan high-priority tasks for next week\n")
	template.WriteString("- 🗑️ Archive or delete outdated tasks\n\n")
	template.WriteString("Let me start by gathering statistics and current task status.\n\n")
	template.WriteString("Shall I proceed with the analysis?")

	return protocol.PromptGetResult{
		Messages: []protocol.PromptMessage{
			{
				Role: "user",
				Content: protocol.ContentUnion{
					Type: "text",
					Text: template.String(),
				},
			},
		},
	}, nil
}

// taskBreakdown implements the task_breakdown prompt
func (r *Registry) taskBreakdown(args map[string]interface{}) (protocol.PromptGetResult, error) {
	taskID, ok := args["taskId"].(string)
	if !ok || taskID == "" {
		return protocol.PromptGetResult{}, fmt.Errorf("taskId is required")
	}

	granularity, _ := args["granularity"].(string)

	var template strings.Builder
	template.WriteString(fmt.Sprintf("Let's break down task \"%s\" into manageable subtasks for better execution.\n\n", taskID))
	template.WriteString("I'll first retrieve the task details to understand what needs to be done.\n\n")
	template.WriteString("After reviewing the task, I'll help you:\n")
	template.WriteString("1. 🔍 Analyze the task complexity\n")
	template.WriteString("2. 📝 Identify logical subtasks or steps\n")
	template.WriteString("3. ⏱️ Estimate effort for each subtask (optional)\n")
	template.WriteString("4. 📋 Suggest an order of execution\n")
	template.WriteString("5. ✅ Create new tasks for each subtask\n")
	template.WriteString("6. 🔗 Link them back to the parent task\n\n")

	if granularity != "" {
		template.WriteString(fmt.Sprintf("Creating a %s breakdown.\n\n", granularity))
	} else {
		template.WriteString("How granular would you like the breakdown?\n")
		template.WriteString("- **high-level**: 3-5 major steps\n")
		template.WriteString("- **detailed**: 5-10 specific steps with some sub-steps\n")
		template.WriteString("- **very-detailed**: 10+ steps with time estimates and dependencies\n\n")
		template.WriteString("Please choose your preferred level of detail.\n\n")
	}

	template.WriteString("Let me fetch the task details first.")

	return protocol.PromptGetResult{
		Messages: []protocol.PromptMessage{
			{
				Role: "user",
				Content: protocol.ContentUnion{
					Type: "text",
					Text: template.String(),
				},
			},
		},
	}, nil
}
