.PHONY: run serve dev build test test-acceptance seed sqlc swagger clean docker-up docker-down migrate-up migrate-down migrate-status new-migration

run:
	go run main.go

serve:
	go run main.go serve

dev:
	@which air > /dev/null 2>&1 && air || $(shell go env GOPATH)/bin/air

build:
	go build -o bin/api main.go

test:
	go test -v ./...

test-acceptance:
	go run main.go test-acceptance

seed:
	go run main.go seed

sqlc:
	sqlc generate

swagger:
	go run main.go swagger

clean:
	rm -rf bin/ tmp/ reservation.db

docker-up:
	docker compose up -d

docker-down:
	docker compose down

migrate-up:
	go run main.go migrate up

migrate-down:
	go run main.go migrate down

migrate-status:
	go run main.go migrate status

new-migration:
	@if [ -n "$(name)" ]; then \
		go run main.go new-migration $(name); \
	else \
		read -p "Enter migration name: " n; go run main.go new-migration $$n; \
	fi
