run:
    docker compose -f ../docker-compose.yml up --build

migrate-up:
    migrate -path ./migrations -database "$$DATABASE_URL" up

migrate-down:
    migrate -path ./migrations -database "$$DATABASE_URL" down 1

test:
    go test ./...

down:
    docker compose -f ../docker-compose.yml down
