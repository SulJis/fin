.PHONY: run api fmt fmt-check lint swag templ templ-fmt
.PHONY: test test-unit test-integration
.PHONY: migrate-up migrate-down migrate-version sqlc compose-up compose-down

FORMAT_FILES := $(shell find cmd db internal pkg -type f -name '*.go' \
	! -path '*/postgres/*.sql.go' ! -path '*/postgres/db.go' \
	! -path '*/postgres/models.go' ! -name '*_templ.go' | LC_ALL=C sort)
TOOLS_DIR := .tools/bin
GOIMPORTS := $(TOOLS_DIR)/goimports
GOFUMPT := $(TOOLS_DIR)/gofumpt

run: api

api:
	go run ./cmd/api/main.go

fmt: $(GOIMPORTS) $(GOFUMPT)
	$(GOIMPORTS) -w $(FORMAT_FILES)
	$(GOFUMPT) -w $(FORMAT_FILES)

fmt-check: $(GOIMPORTS) $(GOFUMPT)
	@test -z "$$($(GOIMPORTS) -l $(FORMAT_FILES))" || \
		($(GOIMPORTS) -d $(FORMAT_FILES); exit 1)
	@test -z "$$($(GOFUMPT) -l $(FORMAT_FILES))" || \
		($(GOFUMPT) -d $(FORMAT_FILES); exit 1)

$(TOOLS_DIR):
	mkdir -p $@

$(GOIMPORTS): go.mod go.sum | $(TOOLS_DIR)
	go build -o $@ golang.org/x/tools/cmd/goimports

$(GOFUMPT): go.mod go.sum | $(TOOLS_DIR)
	go build -o $@ mvdan.cc/gofumpt

lint:
	go tool golangci-lint run

swag:
	swag init -g cmd/api/main.go -o docs

templ:
	go tool templ generate

templ-fmt:
	go tool templ fmt .

test: test-unit

test-unit:
	go test ./...

test-integration:
	go test -tags=integration ./...

migrate-up:
	go run ./cmd/migrate up
migrate-down:
	go run ./cmd/migrate down
migrate-version:
	go run ./cmd/migrate version
sqlc:
	go tool sqlc generate
compose-up:
	docker compose --env-file deploy/.env -f deploy/compose.yaml up -d
compose-down:
	docker compose --env-file deploy/.env -f deploy/compose.yaml down
