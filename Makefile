.PHONY: tidy build run test docker-up docker-down migrate-local

tidy:
	go mod tidy

build:
	go build -o bin/api ./cmd/api

run:
	go run ./cmd/api

test:
	go test ./...

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down

# Local postgres only (API runs on host)
docker-db:
	docker compose up -d postgres

logs:
	docker compose logs -f api
