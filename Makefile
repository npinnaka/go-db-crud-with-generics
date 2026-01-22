.PHONY: build test run db-up db-down migrate-up migrate-down
db-up:
	docker compose up -d

db-down:
	docker compose down

build:
	go build -o app main.go

test:
	go test ./...

run: build
	./app

migrate-up: build
	./app -up

migrate-down: build
	./app -down