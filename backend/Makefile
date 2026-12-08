.PHONY: up down migrate-up migrate-down run build test

include .env
export

up:
	docker compose up -d

down:
	docker compose down

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down 1

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./...
