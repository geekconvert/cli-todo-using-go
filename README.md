# CLI Todo App (Go)

A simple command-line todo application written in Go.

## Setup

### Prerequisites

- Go 1.18 or later installed on your system

### Installation

```bash
# Clone or download the project
git clone <repository-url>
cd cli-todo-using-go

# Initialize Go module (if not already done)
go mod init cli-todo-using-go

# Download dependencies (if any)
go mod tidy

# Run the application
go run .
```

### Build executable (optional)

```bash
# Build the application
go build -o todo .

# Run the built executable
./todo -list
```

## Commands

### List todos

```bash
go run . -list
```

### Add a todo

```bash
go run . -add "Your todo item"
```

### Edit a todo

```bash
go run . -edit "index:new title"
```

### Toggle todo status (complete/incomplete)

```bash
go run . -toggle index
```

### Delete a todo

```bash
go run . -delete index
```

## Example Usage

```bash
# Add some todo items
go run . -add "Buy groceries"
go run . -add "Walk the dog"
go run . -add "Read a book"

# List all todos
go run . -list

# Toggle the first todo (mark as complete)
go run . -toggle 1

# Edit the second todo
go run . -edit "2:Take the dog for a walk"

# Delete the third todo
go run . -delete 3

# List all todos again to see changes
go run . -list
```

## Notes

- Todo items are automatically saved to `todos.json`
- Index numbers start from 1
- When editing, use the format `index:new_title`
- All changes are persisted between runs
