.PHONY: run setup deps clean

# Default target - setup and run
run: setup
	go run ./cmd/server

# Setup environment
setup: deps
	@if [ ! -f .env ]; then \
		cp .env.example .env; \
		echo "Created .env from .env.example"; \
	fi

# Install dependencies
deps:
	go mod download

# Clean database and start fresh
clean:
	rm -f rizon.db
	@echo "Database removed"
