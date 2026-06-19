MIGRATIONS_DIR=./migrations
MIGRATE_BIN=migrate
EXT=sql

.PHONY: vet
vet: ## Run go vet against code.
	go vet ./...

.PHONY: fmt
fmt: ## Run go fmt against code.
	go fmt ./...

.PHONY: build
build: fmt vet ## dependency.
	go build -o bin/auth cmd/main.go

.PHONY: swag-init
swag-init: ## Generate Swagger documentation
	swag init -g ./cmd/main.go

.PHONY: swag-clean
swag-clean: ## Clean Swagger documentation
	rm -rf ./docs

.PHONY: swag
swag: swag-clean swag-init ## Clean and regenerate Swagger docs

.PHONY: run
run: fmt vet ## Run a controller from your host.
	go run ./cmd/main.go

.PHONY: air
air: ## Run application with live reload using Air.
	air

.PHONY: docker-build
docker-build: ## Build docker image with the manager.
	docker build -t catalog-server:local .

.PHONY: migrate-create
# Usage: make migrate-create NAME=create_users_table
migrate-create:
ifndef NAME
	$(error Usage: make migrate-create NAME=your_migration_name)
endif
	@$(MIGRATE_BIN) create -ext $(EXT) -dir $(MIGRATIONS_DIR) -seq $(NAME)

.PHONY: migrate-up
# Usage: make migrate-create NAME=create_users_table
migrate-up:
ifndef N
	$(error Usage: make migrate-up N=up_count)
endif
	@$(MIGRATE_BIN) -source "file://$(MIGRATIONS_DIR)" -database "postgres://admin:password@localhost:5432/loksewa_db_v1?sslmode=disable&timezone=utc" up $(N)

