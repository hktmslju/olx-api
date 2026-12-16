# .PHONY: build run

build:
# 	 @go build -o bin/main main.go
	@go build -o bin/api ./cmd/api

run: build    # this dependency will help to execute build first and then run in a single "make run" command
	@./bin/api

migrate-up:
	@echo "Running database migrations..."
	@go run ./cmd/migrate up

migrate-down:
	@echo "Rolling back database migrations..."
	@go run ./cmd/migrate down 