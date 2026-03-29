# Stability Team Technical Test - Solution

This repository contains an improved version of the Task Manager API built with Go and Fiber. The focus of these updates was to enhance stability, concurrency safety, and code correctness.

## Analysis of Issues & Fixes

### 1. Concurrency Issues (Race Conditions)
- **Issue:** The original code used a global `Tasks` slice that was accessed and modified by multiple concurrent requests without any synchronization. This could lead to data corruption or crashes under high load.
- **Fix:** Implemented `sync.RWMutex` in the `store` package to ensure thread-safe access to shared data.

### 2. Pointer to Loop Variable Bug
- **Issue:** In `GetTaskByID`, the code was returning the address of the loop variable (`&t`). In Go, loop variables are often reused, which means multiple calls could end up pointing to the same (often incorrect) memory location.
- **Fix:** Modified the function to return a copy of the task or find the element by index to ensure memory safety.

### 3. Logic & Efficiency in Deletion
- **Issue:** The `DeleteTask` function would continue iterating through the slice even after the target task was found and deleted. It also lacked a way to inform the caller if the task didn't exist.
- **Fix:** Added an early `return` once the task is found and updated the function to return an `error` if the ID is not found.

### 4. Missing Error Handling & HTTP Standards
- **Issue:** Handlers ignored errors from ID parsing (`strconv.Atoi`) and returned `200 OK` even for failed operations (like task not found).
- **Fix:** 
    - Added validation for ID format (returns `400 Bad Request`).
    - Added checks for task existence (returns `404 Not Found`).
    - Used `201 Created` for successful POST requests.

### 5. Input Validation
- **Issue:** The API allowed creating tasks with empty titles and relied on the client to provide an ID.
- **Fix:** 
    - Added validation to ensure titles are not empty.
    - Implemented automatic ID generation on the server side.

## Improvements Added

- **Thread-Safety:** Integrated `sync.RWMutex` for production-ready data handling.
- **Standardized API Responses:** All responses now follow a consistent JSON format with `data`, `message`, or `error` fields.
- **Automatic ID Management:** The server now assigns unique IDs automatically, preventing client-side ID collisions.
- **Robust Validation:** Basic input sanitization (trimming whitespace) and requirement checks for the `title` field.

## Setup

Install dependencies:
```bash
go mod tidy
```

Run the server:
```bash
go run main.go
```

Server will run at:
`http://localhost:3000`

## Available Endpoints

- `GET /tasks` - List all tasks
- `GET /tasks/:id` - Get a specific task
- `POST /tasks` - Create a task (JSON: `{"title": "Task Name"}`)
- `PUT /tasks/:id` - Update task title (JSON: `{"title": "New Title"}`)
- `POST /tasks/:id/done` - Mark task as done
- `DELETE /tasks/:id` - Delete a task