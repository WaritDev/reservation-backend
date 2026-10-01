.PHONY: run build test clean docker-up docker-down migrate-up migrate-down migrate-status

run:
	go run cmd/api/main.go

build:
	go build -o bin/api cmd/api/main.go

test:
	go test -v ./...

clean:
	rm -rf bin/ reservation.db

docker-up:
	docker compose up -d

docker-down:
	docker compose down

migrate-up:
	go run cmd/migrate/main.go up

migrate-down:
	go run cmd/migrate/main.go down

migrate-status:
	go run cmd/migrate/main.go status
