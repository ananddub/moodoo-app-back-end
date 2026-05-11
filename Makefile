.PHONY: migrate-up migrate-down migrate-status migrate-create run dev reset-users create-bucket

# Load environment variables
include .env
export PGPASSWORD=$(DB_PASSWORD)

# Database URL
DB_URL := postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSL_MODE)

# Migration commands (uses goose env vars — works across goose v3.26+ and v3.27+)
export GOOSE_DRIVER=postgres
export GOOSE_DBSTRING=$(DB_URL)
export GOOSE_MIGRATION_DIR=sql/migrations

migrate-up:
	goose up

migrate-down:
	goose down

migrate-status:
	goose status

migrate-create:
	@read -p "Migration name: " name; \
	goose create $$name sql

# Reset user data only (cascades to JWTokens, workspace_members, resources)
reset-users:
	@echo "Resetting all user data..."
	@docker exec timescaledb psql -U $(DB_USER) -d $(DB_NAME) -c "TRUNCATE users CASCADE;"
	@echo "Done."

# Create MinIO bucket (run once after docker compose up if bucket doesn't exist)
create-bucket:
	@echo "Creating MinIO bucket '$(S3_BUCKET)'..."
	@docker run --rm \
		--network moodo-backend_openfga \
		--entrypoint /bin/sh \
		quay.io/minio/mc \
		-c "mc alias set local http://minio:9000 $(S3_ACCESSKEY) $(S3_SECRETKEY) --api S3v4 && mc mb --ignore-existing local/$(S3_BUCKET) && mc anonymous set public local/$(S3_BUCKET)"
	@echo "Done."

s3-shell:
	docker run -it bash mc

# Development commands
run: openapi3
	go run cmd/main.go

dev:
	go run cmd/main.go

# Start infra only (wait until healthy) + run app locally
start:
	docker compose up -d --wait timescaledb redis redpanda openfga minio mailhog
	go run cmd/main.go

# Tear down everything
stop:
	docker compose down

# Generate sqlc
generate:
	sqlc generate

# Generate swagger docs
swagger:
	swag init -g cmd/main.go --output docs --parseInternal --parseDependency

# Convert Swagger 2.0 to OpenAPI 3.0
openapi3: swagger
	curl -X POST "https://converter.swagger.io/api/convert" -H "accept: application/json" -H "Content-Type: application/json" -d @docs/swagger.json > docs/openapi3.json

# Generate docs and run server
docs-dev: openapi3
	go run cmd/main.go

# Docker commands
docker-up:
	docker compose up -d

docker-down:
	docker compose down

chrome:
	google-chrome --disable-web-security --user-data-dir=/tmp/chrome_dev http://localhost:3002/playground


build:
	go build -o moodo cmd/main.go

run-no:
	go run cmd/main.go

pgcli:
	pgcli -U $(DB_USER) -h $(DB_HOST) -p $(DB_PORT)  $(DB_NAME)

clean_cache_test:
	go clean -testcache

enable-podman:
	systemctl --user enable --now podman.socket

test: clean_cache_test
	go test ./... -v

up:
	docker compose up -d --build app

dev:
	@docker compose up -d --wait timescaledb redis redpanda openfga minio mailhog
	@go run cmd/main.go