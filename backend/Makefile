# Database commands
postgres:
	docker run --name postgres17 -p 5432:5432 -e POSTGRES_USER=root -e POSTGRES_PASSWORD=secret -d postgres:17-alpine

createdb:
	docker exec -it postgres17 createdb --username=root --owner=root acadsync

dropdb:
	docker exec -it postgres17 dropdb acadsync

migrateup:
	migrate -path db/migration -database "postgresql://root:secret@localhost:5432/acadsync?sslmode=disable" -verbose up

migratedown:
	migrate -path db/migration -database "postgresql://root:secret@localhost:5432/acadsync?sslmode=disable" -verbose down

sqlc:
	sqlc generate

# Database management helpers
pg-start:
	docker start postgres17

pg-stop:
	docker stop postgres17

pg-status:
	docker ps | grep postgres17

migrateforce:
	migrate -path db/migration -database "postgresql://root:secret@localhost:5432/acadsync?sslmode=disable" -verbose force $(V)

migratestatus:
	migrate -path db/migration -database "postgresql://root:secret@localhost:5432/acadsync?sslmode=disable" version

# Database reset helpers
db-reset: migratedown migrateup
	@echo "Database reset complete"

db-fresh: dropdb createdb migrateup
	@echo "Fresh database created and migrated"

# Development commands
dev:
	go run cmd/server/main.go

build:
	go build -o bin/server cmd/server/main.go

# Testing commands
test:
	go test -v ./...

test-race:
	go test -race -v ./...

test-concurrent:
	go test -v ./internal/service -run TestConcurrent

test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

benchmark:
	go test -bench=. -benchmem ./...

# Docker commands
docker-build:
	docker build -t acadsync-backend .

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

docker-clean:
	docker-compose down -v
	docker system prune -f

# Integration testing
test-integration:
	docker-compose -f docker-compose.test.yml up --build --abort-on-container-exit
	docker-compose -f docker-compose.test.yml down

# Code quality
lint:
	golangci-lint run

fmt:
	go fmt ./...

vet:
	go vet ./...

# Dependencies
deps:
	go mod download
	go mod tidy

# Generate code
generate:
	go generate ./...
	sqlc generate

# Clean
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

# Production deployment
deploy-staging:
	@echo "Deploying to staging..."
	docker build -t acadsync-backend:staging .
	# Add your staging deployment commands here

deploy-prod:
	@echo "Deploying to production..."
	docker build -t acadsync-backend:prod .
	# Add your production deployment commands here

# Health checks
health-check:
	curl -f http://localhost:8080/health || exit 1

# File operations
minio-setup:
	docker run --rm -it --network host minio/mc:latest /bin/sh -c "\
		mc alias set local http://localhost:9000 minioadmin minioadmin123; \
		mc mb local/acadsync-documents --ignore-existing; \
		mc policy set public local/acadsync-documents; \
		echo 'MinIO bucket setup complete';"

# WebSocket testing
ws-test:
	@echo "Testing WebSocket connection..."
	# Add WebSocket testing commands here

# All-in-one commands
setup: deps generate migrateup minio-setup
	@echo "Setup complete!"

dev-setup: docker-up setup
	@echo "Development environment ready!"

ci: lint vet test-race test-coverage
	@echo "CI pipeline complete!"

.PHONY: postgres createdb dropdb migrateup migratedown dev build test test-race test-concurrent test-coverage benchmark docker-build docker-up docker-down docker-logs docker-clean test-integration lint fmt vet deps generate clean deploy-staging deploy-prod health-check minio-setup ws-test setup dev-setup ci