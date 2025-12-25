# Workflow Management Go REST API

## Getting Started

### 1. Install dependencies
```
go mod tidy
```

### 2. Run the server (auto-migrates the database)
```
go run main.go
```

- The server will start on [http://localhost:8080](http://localhost:8080)
- The SQLite database file (`tasks.db`) will be created automatically.

## API Endpoints

- `POST   /tasks/`    - Create a new task
- `GET    /tasks/`    - List all tasks
- `GET    /tasks/:id` - Get a task by ID
- `PUT    /tasks/:id` - Update a task by ID
- `DELETE /tasks/:id` - Delete a task by ID

## Notes
- The database migration is handled automatically on server start.
- You can change the port by setting the `PORT` environment variable.

## Installation

- cgo: C compiler "gcc" not found: exec: "gcc": executable file not found in %PATH%
    https://cygwin.com/install.html

## Swagger
- http://localhost:8080/swagger/index.html
