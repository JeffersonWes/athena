# Planora - Scaffold Repo

This scaffold includes a minimal Go backend, incremental SQL migrations for golang-migrate, Docker Compose for local dev, a Makefile, and a tiny Flutter mock.

## Quick start (local dev)

Requirements:
- Docker & Docker Compose
- Go 1.20+
- flutter (optional for frontend mock)
- migrate CLI (optional for migrations)

1. Start services:
```bash
docker compose up -d
```

2. Build & run backend:
```bash
cd backend
go run ./cmd/server
```

3. Test ping:
```
curl http://localhost:8080/ping
```

4. To run migrations (if migrate CLI installed):
```bash
migrate -path ./migrations -database "postgres://acadsync:secret@localhost:5432/planora?sslmode=disable" up
```

