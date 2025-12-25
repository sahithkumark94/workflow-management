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

## API Endpoints

- `POST   /tasks/`    - Create a new task
- `GET    /tasks/`    - List all tasks
- `GET    /tasks/:id` - Get a task by ID
- `PUT    /tasks/:id` - Update a task by ID
- `DELETE /tasks/:id` - Delete a task by ID

## Notes
- The database migration is handled automatically on server start.
- You can change the port by setting the `PORT` environment variable.


## Installing TDM-GCC (C Compiler for Windows)

If you see an error like `cgo: C compiler "gcc" not found`, you need to install a C compiler. On Windows, the easiest way is TDM-GCC:

1. Download the TDM-GCC installer from: https://jmeubank.github.io/tdm-gcc/
2. Run the installer and follow the prompts to install (choose 64-bit or 32-bit as needed).
3. During installation, make sure to add TDM-GCC to your system PATH (the installer usually does this automatically).
4. After installation, open a new terminal and verify installation with:
	```
	gcc --version
	```
	You should see version information if it is installed correctly.


Now you can run your Go project with SQLite (the default database):
```
go run main.go
```

## Swagger
- http://localhost:8080/swagger/index.html
