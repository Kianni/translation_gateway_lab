.PHONY: build up down logs clean test

build:
	docker compose build

up:
	docker compose up --build

down:
	docker compose down

logs:
	docker compose logs -f

clean:
	docker compose down -v
	docker system prune -f

test:
	cd translator-api && go test ./...

test-verbose:
	cd translator-api && go test -v ./...

