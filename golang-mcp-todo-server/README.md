# Golang MCP Todo Server

A production-ready **Model Context Protocol (MCP)** server implementation in Go for task management. This project demonstrates all three MCP primitives: **Tools**, **Resources**, and **Prompts** with interactive, multi-turn workflows.

## 📚 What is MCP?

The **Model Context Protocol (MCP)** is an open protocol that enables AI assistants like Claude to interact with external tools, data sources, and workflows in a standardized way. MCP servers expose capabilities through three core primitives:

- **Tools**: Execute actions and return results (like API endpoints)
- **Resources**: Provide read-only data access (like databases or file systems)
- **Prompts**: Guide multi-turn conversations with template-based workflows

This project is a complete, educational implementation that showcases how these primitives work together to create powerful AI-assisted workflows.

**Learn more**: [Official MCP Documentation](https://modelcontextprotocol.io)

---

## 🎯 Project Overview

This MCP server provides a complete task management system with:

- ✅ **6 Tools** for task operations (create, list, update, delete, mark complete, statistics)
- 📊 **4 Resources** for data access (all tasks, stats, templates, individual tasks)
- 💬 **4 Interactive Prompts** for guided workflows (task creation, daily planning, weekly review, task breakdown)
- 🔒 **Thread-safe** in-memory storage with proper locking
- 📡 **JSON-RPC 2.0** protocol over stdio
- 🏗️ **Clean architecture** with proper separation of concerns

---

## 🏗️ Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    Claude Desktop                       │
└────────────────────┬────────────────────────────────────┘
                     │ JSON-RPC 2.0
                     │ (stdio)
┌────────────────────▼────────────────────────────────────┐
│                 MCP Todo Server                         │
│  ┌──────────────────────────────────────────────────┐  │
│  │           Protocol Layer (JSON-RPC)              │  │
│  └──────────┬───────────────────────────────────────┘  │
│             │                                           │
│  ┌──────────▼───────────┬──────────────┬──────────┐    │
│  │   Tools Registry     │   Resources  │ Prompts  │    │
│  │   (6 tools)          │   (4 URIs)   │ (4 tmpl) │    │
│  └──────────┬───────────┴──────┬───────┴────┬─────┘    │
│             │                   │            │          │
│  ┌──────────▼──────────────────▼────────────▼─────┐    │
│  │          Task Service (Business Logic)         │    │
│  └──────────┬──────────────────────────────────────┘   │
│             │                                           │
│  ┌──────────▼──────────────────────────────────────┐   │
│  │   In-Memory Storage (Thread-Safe with Mutex)   │    │
│  └─────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────┘
```

---

## 🚀 Features

### Tools (6 Total)

1. **`create_task`** - Create a new task with title, description, priority, due date, and tags
2. **`list_tasks`** - List all tasks with optional filtering by status, priority, or tags
3. **`update_task`** - Update an existing task's properties
4. **`delete_task`** - Delete a task by ID
5. **`mark_complete`** - Mark a task as completed
6. **`get_statistics`** - Get task statistics and analytics

### Resources (4 Total)

1. **`task://all`** - All tasks as JSON array
2. **`task://stats`** - Task statistics and summary
3. **`task://templates`** - Common task templates (bug, feature, docs, chore)
4. **`task://{id}`** - Individual task by ID

### Prompts (4 Interactive Workflows)

1. **`create_task_guided`** - Step-by-step guided task creation
2. **`daily_planning`** - Interactive daily task planning session
3. **`weekly_review`** - Weekly productivity review and planning
4. **`task_breakdown`** - Break complex tasks into subtasks

---

## 📦 Installation & Setup

### Prerequisites

- Go 1.21 or higher
- Claude Desktop (for testing)

### Build Instructions

```bash
# Clone or navigate to the project directory
cd golang-mcp-todo-server

# Build the server
go build -o mcp-todo-server ./cmd/server

# The binary is now ready at ./mcp-todo-server
```

### Running the Server

The server communicates via stdio and is designed to be launched by Claude Desktop:

```bash
./mcp-todo-server
```

---

## ⚙️ Configuration for Claude Desktop

### macOS

Edit `~/Library/Application Support/Claude/claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "todo": {
      "command": "/absolute/path/to/golang-mcp-todo-server/mcp-todo-server"
    }
  }
}
```

### Windows

Edit `%APPDATA%\Claude\claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "todo": {
      "command": "C:\\path\\to\\golang-mcp-todo-server\\mcp-todo-server.exe"
    }
  }
}
```

### Testing the Connection

1. Restart Claude Desktop
2. Look for the 🔌 icon in the chat interface
3. Try asking: **"What tools do you have available?"**
4. Claude should list the 6 task management tools

---

## 🎓 MCP Concepts Demonstrated

### 1. Tools - Execute Actions

Tools are like API endpoints that perform actions and return results.

**Example**: Creating a task

```
User: Create a high-priority task to fix the login bug
Claude: [Calls create_task tool]
        → Returns: Task created with ID task-abc-123
```

### 2. Resources - Access Data

Resources provide read-only access to data, similar to REST GET endpoints.

**Example**: Viewing all tasks

```
User: Show me all my tasks
Claude: [Reads task://all resource]
        → Returns: JSON array of all tasks
```

### 3. Prompts - Guide Conversations

Prompts are interactive templates that guide multi-turn conversations.

**Example**: Guided task creation

```
User: Help me create a task
Claude: [Uses create_task_guided prompt]
        "What type of task? (bug/feature/chore/docs)"
User: bug
Claude: "What's the title?"
User: Fix login validation
Claude: [Continues gathering info, then calls create_task tool]
```

---

## 🛠️ Available Tools

### 1. create_task

Create a new task with full details.

**Parameters**:
- `title` (required): Task title
- `description` (required): Detailed description
- `priority` (required): "low", "medium", or "high"
- `dueDate` (optional): Date in YYYY-MM-DD format
- `tags` (optional): Array of tag strings

**Example**:
```
User: Create a high-priority task to implement OAuth with due date 2025-12-01
Claude: [Calls create_task]
        ✅ Task created: "Implement OAuth"
```

### 2. list_tasks

List and filter tasks.

**Parameters**:
- `status` (optional): "pending", "in-progress", or "completed"
- `priority` (optional): "low", "medium", or "high"
- `tags` (optional): Array of tags to filter by

**Example**:
```
User: Show me all high-priority pending tasks
Claude: [Calls list_tasks with status="pending", priority="high"]
        Found 3 tasks: ...
```

### 3. update_task

Update an existing task's properties.

**Parameters**:
- `id` (required): Task ID
- `title`, `description`, `status`, `priority`, `dueDate`, `tags` (all optional)

**Example**:
```
User: Change task-001 priority to high
Claude: [Calls update_task]
        ✅ Task updated
```

### 4. delete_task

Delete a task by ID.

**Parameters**:
- `id` (required): Task ID

### 5. mark_complete

Mark a task as completed.

**Parameters**:
- `id` (required): Task ID

### 6. get_statistics

Get task statistics and analytics.

**Returns**:
- Total task count
- Counts by status (pending, in-progress, completed)
- Counts by priority (low, medium, high)
- Completion rate
- Average completion time

---

## 📊 Available Resources

### task://all

Returns all tasks as a JSON array, sorted by priority and creation date.

**Usage**:
```
User: Show me all tasks
Claude: [Reads task://all resource]
```

### task://stats

Returns aggregated task statistics.

**Example Output**:
```json
{
  "total": 7,
  "byStatus": {
    "pending": 3,
    "in-progress": 2,
    "completed": 2
  },
  "byPriority": {
    "low": 2,
    "medium": 3,
    "high": 2
  },
  "completionRate": 0.29,
  "averageCompletionTime": "3.5 days"
}
```

### task://templates

Returns predefined task templates for common scenarios:
- Bug Fix
- Feature
- Documentation
- Chore

### task://{id}

Returns a single task by ID.

**Example**: `task://task-001`

---

## 💬 Available Prompts

### 1. create_task_guided

**Purpose**: Step-by-step guided task creation

**Arguments**:
- `taskType` (optional): "bug", "feature", "chore", or "documentation"

**Interaction Flow**:
```
User: I want to create a task
Claude: [Uses prompt] "What type of task?"
User: bug
Claude: "What's the title?"
User: Fix login validation
Claude: "Describe the issue..."
[Continues gathering info]
Claude: [Calls create_task tool]
        ✅ Task created!
```

### 2. daily_planning

**Purpose**: Interactive daily task planning

**Arguments**:
- `focus` (optional): Primary focus area for the day

**Interaction Flow**:
```
User: Help me plan my day
Claude: [Uses prompt] "What's your focus today?"
User: Bug fixes
Claude: [Calls list_tasks]
        "Here are your high-priority bugs..."
        "Which tasks do you want to prioritize?"
```

### 3. weekly_review

**Purpose**: Weekly productivity review and planning

**Arguments**:
- `weekNumber` (optional): Week to review
- `reviewType` (optional): "summary" or "detailed"

**Interaction Flow**:
```
User: I want to do my weekly review
Claude: [Uses prompt] "Summary or detailed?"
User: Detailed
Claude: [Calls get_statistics, list_tasks]
        "Here's your performance this week..."
        "You completed 8 tasks..."
        "Are there any in-progress tasks you've finished?"
```

### 4. task_breakdown

**Purpose**: Break down complex tasks into subtasks

**Arguments**:
- `taskId` (required): ID of task to break down
- `granularity` (optional): "high-level", "detailed", or "very-detailed"

**Interaction Flow**:
```
User: Break down task-001
Claude: [Uses prompt, reads task details]
        "I'll break down 'Implement OAuth' into subtasks"
        "How granular? (high-level/detailed/very-detailed)"
User: Detailed
Claude: [Suggests 7 subtasks]
        "Should I create these as new tasks?"
User: Yes
Claude: [Calls create_task multiple times]
        ✅ Created 7 subtasks
```

---

## 📋 Example Interactions

### Example 1: Create a Task

```
User: Create a task to fix the email validation bug with high priority,
      due by next Friday, tagged with "bug" and "frontend"

Claude: [Calls create_task tool]
        {
          "name": "create_task",
          "arguments": {
            "title": "Fix email validation bug",
            "description": "Email validation is not working correctly",
            "priority": "high",
            "dueDate": "2025-11-22",
            "tags": ["bug", "frontend"]
          }
        }

        ✅ Task created successfully!
        ID: 7b3f9e8c-4d2a-4f1b-9c3e-5a7b8d9e0f1a
        Title: Fix email validation bug
        Priority: high
        Due: 2025-11-22
```

### Example 2: Daily Planning

```
User: Help me plan my day

Claude: [Uses daily_planning prompt]
        Good morning! What's your primary focus for today?

User: I want to focus on bug fixes

Claude: [Calls list_tasks with status="pending", priority="high"]

        I found 2 high-priority bugs:
        1. Fix email validation bug (task-001)
        2. Fix login validation bug (task-005)

        Which would you like to start with?

User: Let's start with task-005

Claude: [Calls update_task to set status="in-progress"]
        ✅ Marked task-005 as in-progress

        You're all set! Focus on fixing the login validation bug first.
```

### Example 3: View Statistics

```
User: Show me my task statistics

Claude: [Calls get_statistics tool]

        📊 Task Statistics:

        Total Tasks: 7

        By Status:
        - Pending: 3 tasks
        - In Progress: 2 tasks
        - Completed: 2 tasks

        By Priority:
        - High: 3 tasks
        - Medium: 2 tasks
        - Low: 2 tasks

        Completion Rate: 29%
        Average Time to Complete: 3.5 days
```

---

## 🔧 Development

### Project Structure

```
golang-mcp-todo-server/
├── cmd/
│   └── server/
│       └── main.go                    # Server entry point
├── internal/
│   ├── server/
│   │   └── mcp_server.go             # Core MCP server
│   ├── protocol/
│   │   ├── jsonrpc.go                # JSON-RPC handler
│   │   ├── transport.go              # Stdio transport
│   │   └── types.go                  # Protocol types
│   ├── handlers/
│   │   ├── initialize.go             # Initialize handler
│   │   ├── tools.go                  # Tools handlers
│   │   ├── resources.go              # Resources handlers
│   │   └── prompts.go                # Prompts handlers
│   ├── domain/
│   │   ├── task.go                   # Task model
│   │   ├── storage.go                # In-memory storage
│   │   ├── service.go                # Business logic
│   │   ├── seed.go                   # Sample data
│   │   └── uuid.go                   # UUID generator
│   ├── tools/
│   │   └── registry.go               # Tool definitions
│   ├── resources/
│   │   └── registry.go               # Resource providers
│   └── prompts/
│       └── registry.go               # Prompt templates
├── go.mod
└── README.md
```

### Adding New Tools

1. Add tool definition in `internal/tools/registry.go` → `GetDefinitions()`
2. Implement tool handler in `internal/tools/registry.go` → `Call()`
3. Add business logic in `internal/domain/service.go` if needed

### Adding New Resources

1. Add resource definition in `internal/resources/registry.go` → `GetDefinitions()`
2. Implement resource provider in `internal/resources/registry.go` → `Read()`

### Adding New Prompts

1. Add prompt definition in `internal/prompts/registry.go` → `GetDefinitions()`
2. Implement prompt template in `internal/prompts/registry.go` → `Get()`

---

## 🐛 Troubleshooting

### Server Not Appearing in Claude Desktop

1. Check the config file path is correct
2. Ensure the binary path is **absolute**, not relative
3. Restart Claude Desktop completely
4. Check Claude Desktop logs for errors

### Build Errors

```bash
# Clear Go cache
go clean -modcache

# Rebuild
go build -o mcp-todo-server ./cmd/server
```

### Debugging

The server logs to stderr (stdout is reserved for JSON-RPC):

```bash
# Run manually to see logs
./mcp-todo-server
```

Logs show:
- `[INFO]` - Normal operations
- `[WARN]` - Warnings
- `[ERROR]` - Errors

---

## 📖 Protocol Flow

### 1. Initialize

```
Client → Server: initialize request
Server → Client: capabilities (tools, resources, prompts)
```

### 2. List Tools

```
Client → Server: tools/list
Server → Client: [create_task, list_tasks, ...]
```

### 3. Call Tool

```
Client → Server: tools/call { name: "create_task", arguments: {...} }
Server → Client: { content: [...], isError: false }
```

### 4. Read Resource

```
Client → Server: resources/read { uri: "task://all" }
Server → Client: { contents: [{ uri, text }] }
```

### 5. Get Prompt

```
Client → Server: prompts/get { name: "create_task_guided", arguments: {...} }
Server → Client: { messages: [{ role: "user", content: {...} }] }
```

---

## 📜 License

This project is created for educational purposes to demonstrate MCP concepts.

---

## 🤝 Contributing

This is a learning project. Feel free to:
- Study the code to understand MCP
- Use it as a template for your own MCP servers
- Adapt it for different use cases

---

## 🙏 Acknowledgments

- **Anthropic** for creating the Model Context Protocol
- **Claude** for the excellent AI assistance capabilities
- The **MCP community** for documentation and examples

---

## 📚 Additional Resources

- [MCP Documentation](https://modelcontextprotocol.io)
- [MCP Specification](https://spec.modelcontextprotocol.io)
- [Claude Desktop](https://claude.ai/download)

---

**Built with ❤️ to learn MCP concepts**
