.PHONY: help run build test docker-up docker-down migrate-up migrate-down migrate-create clean

help:
	@echo "Available commands:"
	@echo "  make run            - Run the application"
	@echo "  make build          - Build the binary"
	@echo "  make test           - Run tests"
	@echo "  make docker-up      - Start Docker services"
	@echo "  make docker-down    - Stop Docker services"
	@echo "  make migrate-up     - Run database migrations"
	@echo "  make migrate-down   - Rollback database migrations"
	@echo "  make migrate-create - Create a new migration (use NAME=your_migration_name)"
	@echo "  make clean          - Clean build artifacts"

run:
	@echo "Running application..."
	@go run cmd/api/main.go

build:
	@echo "Building binary..."
	@go build -o bin/main cmd/api/main.go
	@echo "Binary created at bin/main"

test:
	@echo "Running tests..."
	@go test -v ./...

docker-up:
	@echo "Starting Docker services..."
	@docker-compose up -d
	@echo "Services started. Waiting for services to be ready..."
	@sleep 5

docker-down:
	@echo "Stopping Docker services..."
	@docker-compose down

docker-logs:
	@docker-compose logs -f

migrate-up:
	@echo "Running migrations..."
	@migrate -path migrations -database "mysql://root:secret@tcp(localhost:3306)/skyhouse" -verbose up

migrate-down:
	@echo "Rolling back migrations..."
	@migrate -path migrations -database "mysql://root:secret@tcp(localhost:3306)/skyhouse" -verbose down

migrate-create:
	@if [ -z "$(NAME)" ]; then \
		echo "Error: NAME is required. Usage: make migrate-create NAME=your_migration_name"; \
		exit 1; \
	fi
	@echo "Creating migration: $(NAME)"
	@migrate create -ext sql -dir migrations -seq $(NAME)

clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@go clean
	@echo "Clean complete"

install-tools:
	@echo "Installing development tools..."
	@go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	@echo "Tools installed successfully"
