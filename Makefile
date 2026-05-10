.PHONY: run api tui swag

run: api

api:
	go run ./cmd/api/main.go

tui:
	go run ./cmd/tui

swag:
	swag init -g cmd/api/main.go -o docs
