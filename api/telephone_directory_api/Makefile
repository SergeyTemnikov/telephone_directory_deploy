.PHONY: run migrate-up migrate-down migrate-version migrate-new

MIGRATIONS_PATH=file://migrations
CONFIG=./config/local.yaml

run:
	@echo "Starting application..."
	CONFIG_PATH=$(CONFIG) go run cmd/api/main.go

migrate-up:
	@echo "Applying migrations..."
	CONFIG_PATH=$(CONFIG_PATH) go run cmd/migrate/main.go -command up

migrate-down:
	@echo "Rolling back migrations..."
	CONFIG_PATH=$(CONFIG_PATH) go run cmd/migrate/main.go -command down

migrate-version:
	@echo "Current migration version:"
	CONFIG_PATH=$(CONFIG_PATH) go run cmd/migrate/main.go -command version

migrate-fix:
	@echo "Fixing dirty migration state..."
	CONFIG_PATH=$(CONFIG_PATH) go run cmd/migrate/main.go -command fix

migrate-force:
ifndef version
	$(error version is not set. Usage: make migrate-force version=1)
endif
	@echo "Forcing version $(version)..."
	CONFIG_PATH=$(CONFIG_PATH) go run cmd/migrate/main.go -command force -version $(version)

migrate-new:
ifndef name
	$(error name is not set. Usage: make migrate-new name=000004_add_feature)
endif
	@echo "Creating new migration: $(name)"
	migrate create -ext sql -dir migrations -seq $(name)

swag:
	@echo "Update swagger docs..."
	swag init -g cmd/api/main.go -o ./docs

test:
	@echo "Start tests..."
	go test ./internal/repository
	go test ./internal/service
	go test ./internal/handlers/...