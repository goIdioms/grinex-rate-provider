.PHONY: build test docker-build run lint proto clean migrate-up migrate-down docker-up docker-down docker-logs

APP_NAME=usdt-rate-service
CMD_PATH=./cmd/server

build:
	go build -o $(APP_NAME) $(CMD_PATH)

test:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

docker-build:
	docker build -t $(APP_NAME):latest .

run:
	@if [ ! -f .env ]; then echo "Error: .env file not found. Copy .env.example to .env first."; exit 1; fi
	go run $(CMD_PATH)

lint:
	golangci-lint run ./...

proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/rates.proto

clean:
	rm -f $(APP_NAME)
	rm -f coverage.out

migrate-up:
	@if [ ! -f .env ]; then echo "Error: .env file not found."; exit 1; fi
	. .env && migrate -path migrations -database "postgres://$$DB_USER:$$DB_PASSWORD@$$DB_HOST:$$DB_PORT/$$DB_NAME?sslmode=$$DB_SSLMODE" up

migrate-down:
	@if [ ! -f .env ]; then echo "Error: .env file not found."; exit 1; fi
	. .env && migrate -path migrations -database "postgres://$$DB_USER:$$DB_PASSWORD@$$DB_HOST:$$DB_PORT/$$DB_NAME?sslmode=$$DB_SSLMODE" down

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f app
