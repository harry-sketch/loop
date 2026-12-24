.PHONY: build run

build:
	@go build -o bin/api ./cmd/api/main.go

run:build
	@./bin/api

migration-up:
	@go run ./cmd/migrate up

migration-down:
	@go run ./cmd/migrate down



