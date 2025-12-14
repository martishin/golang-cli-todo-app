test:
	go test ./...

build:
	mkdir -p bin
	go build -o bin/tasks .

e2e: build
	@echo "Using /tmp/tasks.csv for testing"
	@rm -f /tmp/tasks.csv
	@echo "--- Adding tasks ---"
	@bin/tasks --file /tmp/tasks.csv add "Tidy my desk"
	@bin/tasks --file /tmp/tasks.csv add "Change keyboard mapping"
	@echo "--- Listing tasks ---"
	@bin/tasks --file /tmp/tasks.csv list
	@echo "--- Completing task 0 ---"
	@bin/tasks --file /tmp/tasks.csv complete 0
	@bin/tasks --file /tmp/tasks.csv get 0
	@echo "--- Deleting task 1 ---"
	@bin/tasks --file /tmp/tasks.csv delete 1
	@bin/tasks --file /tmp/tasks.csv get 1
	@echo "--- Listing tasks ---"
	@bin/tasks --file /tmp/tasks.csv list
	@rm -f /tmp/tasks.csv
