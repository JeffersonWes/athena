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

.PHONY: postgres createdb dropdb migrateup migratedown