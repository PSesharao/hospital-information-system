.PHONY: db-up db-down db-logs db-reset run seed

db-up:
	docker-compose up -d

db-down:
	docker-compose down

db-logs:
	docker-compose logs -f postgres

db-reset:
	docker-compose down -v
	docker-compose up -d

seed:
	go run scripts/seed.go

run:
	go run main.go
