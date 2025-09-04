createdb:
	docker exec -it postgres17 createdb --username=root --owner=root acadsync
dropdb:
	docker exec -it postgres17 dropdb --username=root --owner=root acadsync
.PHONY: createdb dropdb