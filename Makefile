.PHONY: run api tui

run: api

api:
	go run ./cmd/api/main.go

tui:
	go run ./cmd/tui
