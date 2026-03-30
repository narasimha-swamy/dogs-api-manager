.PHONY: build run test test-coverage lint clean docker-build docker-run docker-up docker-down docker-logs

APP_NAME := dogs-api
PORT := 8080

## Build the application
build:
	go build -o $(APP_NAME) ./cmd/server

## Run the application locally
run: build
	./$(APP_NAME)

## Run all tests
test:
	go test -v -cover ./...

## Generate test coverage report
test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## Run linter
lint:
	golangci-lint run ./...

## Clean build artifacts
clean:
	rm -f $(APP_NAME) $(APP_NAME).exe coverage.out coverage.html

## Build Docker image
docker-build:
	docker build -t $(APP_NAME) .

## Run Docker container
docker-run: docker-build
	docker run -p $(PORT):$(PORT) -v dogs-data:/app/data $(APP_NAME)

## Start with docker-compose
docker-up:
	docker-compose up --build -d

## Stop docker-compose
docker-down:
	docker-compose down

## View docker-compose logs
docker-logs:
	docker-compose logs -f

## Show help
help:
	@echo "Available targets:"
	@echo "  build          - Build the Go binary"
	@echo "  run            - Build and run locally"
	@echo "  test           - Run all tests"
	@echo "  test-coverage  - Generate HTML coverage report"
	@echo "  clean          - Remove build artifacts"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-up      - Start with docker-compose"
	@echo "  docker-down    - Stop docker-compose"
	@echo "  docker-logs    - View container logs"
