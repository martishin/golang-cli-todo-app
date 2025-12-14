# 📝 Go CLI Todo App

A simple command-line **todo list manager** written in Go.  
Tasks are stored in a CSV file with file-locking, and the CLI supports full CRUD operations.

This project uses idiomatic Go, `cobra` for the CLI framework, and `timediff` for human-readable timestamps.

---

## 🚀 Features

- Add tasks
- List tasks
- Get a single task
- Mark tasks as completed/deleted
- CSV persistence with in-memory indexing

---

## 🛠 Running Locally

### Install dependencies

```bash
go mod download
```

### Build the CLI

```bash
make build
```

Output binary is stored in:

```
bin/tasks
```

---

## 🧪 End-to-End Test

Run a full CLI workflow using:

```bash
make e2e
```

Example output:

```
Using /tmp/tasks.csv for testing
--- Adding tasks ---
Task created:
ID:          0
Description: Tidy my desk
Created:     2025-12-14T02:43:51+01:00 (a few seconds ago)
Completed:   false
Deleted:     false
Task created:
ID:          1
Description: Change keyboard mapping
Created:     2025-12-14T02:43:51+01:00 (a few seconds ago)
Completed:   false
Deleted:     false
--- Listing tasks ---
ID  Description              Created            Completed  Deleted
0   Tidy my desk             a few seconds ago  false      false
1   Change keyboard mapping  a few seconds ago  false      false
--- Completing task 0 ---
Task 0 completed
ID:          0
Description: Tidy my desk
Created:     2025-12-14T02:43:51+01:00 (a few seconds ago)
Completed:   true
Deleted:     false
--- Deleting task 1 ---
Task 1 deleted
ID:          1
Description: Change keyboard mapping
Created:     2025-12-14T02:43:51+01:00 (a few seconds ago)
Completed:   false
Deleted:     true
--- Listing tasks ---
ID  Description              Created            Completed  Deleted
0   Tidy my desk             a few seconds ago  true       false
1   Change keyboard mapping  a few seconds ago  false      true
```

---

## 📘 Help Output

```
A simple CLI todo application that stores tasks in a CSV file.

Usage:
  golang-cli-todo-app [command]

Available Commands:
  add         Add a new task
  complete    Mark a task as completed
  completion  Generate the autocompletion script for the specified shell
  delete      Mark a task as deleted
  get         Show a single task
  help        Help about any command
  list        List all tasks

Flags:
  -f, --file string   path to tasks CSV file (default "/Users/monkey/tasks.csv")
  -h, --help          help for golang-cli-todo-app

Use "golang-cli-todo-app [command] --help" for more information about a command.
```

---

## 📦 Technologies Used

- **Go**
- **Cobra CLI**
- **timediff**
- **CSV persistence**
- **Makefile automation**

---

## 📄 License

MIT
