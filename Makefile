.PHONY: run api

run: api

api:
	go run ./cmd/api/main.go
