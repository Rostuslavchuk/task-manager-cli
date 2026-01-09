# Task Manager CLI

A powerful command-line task management application built with Go, featuring CSV-based data persistence, elegant table formatting, and intuitive command-line interface for efficient task tracking.

## 🎯 Overview

This project provides a comprehensive task management solution directly from your terminal:
- **Command-Line Interface**: Intuitive CLI commands for task operations
- **CSV Data Storage**: Lightweight, human-readable data persistence
- **Task Lifecycle**: Complete CRUD operations for task management
- **Time Tracking**: Automatic timestamp tracking with relative time display
- **Beautiful Tables**: Markdown-formatted table output for enhanced readability
- **Status Management**: Track task completion status efficiently

## 🛠️ Technology Stack

- **Language**: Go 1.21+
- **Data Storage**: CSV file-based persistence
- **CLI Framework**: Native Go command-line argument parsing
- **Table Formatting**: `tablewriter` library with Markdown renderer
- **Time Utilities**: `timediff` for human-readable time differences
- **CSV Processing**: `gocsv` for efficient CSV serialization/deserialization

## 🚀 Features

### Core Functionality
- **Task Creation**: Add new tasks with automatic ID assignment
- **Task Listing**: View active tasks or all tasks with detailed information
- **Task Completion**: Mark tasks as completed with status tracking
- **Task Deletion**: Remove tasks from the system
- **Time Tracking**: Automatic creation timestamps with relative time display
- **Status Filtering**: View only active tasks or include completed ones

### Data Model
```go
type Task struct {
    ID      int       `csv:"id"`
    Task    string    `csv:"task"`
    Created time.Time `csv:"created"`
    Done    string    `csv:"done"`
}
```

### Command Interface
- **add**: Create new tasks
- **list**: Display tasks (active or all)
- **complete**: Mark tasks as completed
- **remove**: Delete tasks from the system

## 📋 Prerequisites

- Go 1.21 or higher installed
- Git for cloning the repository

## 🛠️ Installation

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd todo
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Build the application**
   ```bash
   go build -o task-manager main.go
   ```

4. **Make it executable (optional)**
   ```bash
   chmod +x task-manager
   ```

## 🎮 Usage

### Running the Application

```bash
# Using go run
go run main.go [command] [arguments]

# Using built binary
./task-manager [command] [arguments]
```

### Commands Reference

#### 1. Add a New Task
```bash
go run main.go add "Complete project documentation"
```

#### 2. List Active Tasks
```bash
go run main.go list
```

#### 3. List All Tasks (Including Completed)
```bash
go run main.go list --all
```

#### 4. Mark Task as Completed
```bash
go run main.go complete 1
```

#### 5. Remove a Task
```bash
go run main.go remove 1
```

#### 6. Show Help
```bash
go run main.go
```

### Example Workflow

```bash
# Add some tasks
go run main.go add "Write project README"
go run main.go add "Review pull requests"
go run main.go add "Update dependencies"

# List active tasks
go run main.go list

# Mark a task as completed
go run main.go complete 1

# List all tasks to see status
go run main.go list --all

# Remove a task
go run main.go remove 2
```

### Output Examples

#### Task List Output
```
| ID | Task                    | Created        |
|----|-------------------------|----------------|
| 1  | Write project README    | 2 hours ago    |
| 2  | Review pull requests    | 1 hour ago     |
| 3  | Update dependencies     | 30 minutes ago |
```

#### All Tasks Output
```
| ID | Task                    | Created        | Done   |
|----|-------------------------|----------------|--------|
| 1  | Write project README    | 2 hours ago    | TRUE   |
| 2  | Review pull requests    | 1 hour ago     | FALSE  |
| 3  | Update dependencies     | 30 minutes ago | FALSE  |
```

#### Help Output
```
| Command          | Description                    |
|------------------|--------------------------------|
| add {Action}     | Add new action                 |
| remove {ID}      | Delete by ID                   |
| list             | See active                     |
| list {--all}     | See all                        |
| complete {ID}    | Mark as completed              |
```

## 🏗️ Project Structure

```
todo/
├── main.go              # Main application entry point
├── file.csv             # Data storage file (auto-created)
├── go.mod               # Go module file
├── go.sum               # Go module checksums
└── README.md            # This file
```

## 🧩 Core Components

### Data Management
```go
type File struct {
    Path string
    Full bool
    Data string
    Cmd  string
}
```

### Key Systems

1. **File Operations**
   - Automatic CSV file creation
   - Safe file reading/writing with proper error handling
   - Data persistence between sessions

2. **Task Management**
   - Automatic ID assignment and incrementation
   - Timestamp tracking for task creation
   - Status management (TRUE/FALSE for completion)

3. **Table Rendering**
   - Markdown-formatted tables for clean output
   - Dynamic header generation based on data structure
   - Responsive column alignment

4. **Time Display**
   - Human-readable relative time differences
   - Automatic formatting (e.g., "2 hours ago", "30 minutes ago")

## 🔧 Configuration

### Data Storage
- **File Location**: `./file.csv` in the project directory
- **File Format**: CSV with headers (id, task, created, done)
- **Auto-creation**: File is created automatically if it doesn't exist
- **Backup**: Simple file copying for manual backups

### Time Format
- **Storage**: RFC3339 timestamp format
- **Display**: Human-readable relative time differences
- **Timezone**: System local time

### Status Values
- **Active**: `"FALSE"`
- **Completed**: `"TRUE"`

## 🎯 Performance Considerations

- **Memory Efficiency**: Streaming CSV processing for large datasets
- **File I/O**: Minimal file operations with proper error handling
- **Table Rendering**: Efficient string building for output
- **Time Calculations**: Cached time differences for display

## 🧪 Advanced Usage

### Data Export
The CSV file can be easily imported into spreadsheet applications:
- Microsoft Excel
- Google Sheets
- LibreOffice Calc

### Automation
Integrate with shell scripts for automated task management:
```bash
#!/bin/bash
# Daily task reminder
echo "Active tasks:"
./task-manager list
```

### Backup Strategy
```bash
# Create backup
cp file.csv backup_$(date +%Y%m%d).csv

# Restore from backup
cp backup_20240101.csv file.csv
```

## 🚧 Development Notes

### Extending the Application
- Add priority levels for tasks
- Implement due dates and reminders
- Add task categories or tags
- Create search and filter functionality
- Add task dependencies
- Implement data export to multiple formats

### Potential Improvements
- Add configuration file support
- Implement data validation
- Add undo/redo functionality
- Create interactive mode with menu system
- Add task templates
- Implement recurring tasks

### Known Limitations
- No data validation for task content
- No priority or due date support
- No search functionality
- No task categories
- No undo functionality
- Single-user only (no multi-user support)

## 📄 License

This project is open source and available under the [MIT License](LICENSE).

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request. For major changes, please open an issue first to discuss what you would like to change.

## 📞 Contact

For questions or support regarding this task manager, please open an issue in the repository.

---

**Built with ❤️ using Go**
