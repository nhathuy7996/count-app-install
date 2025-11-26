.PHONY: help build run test clean docker-build docker-run

help: ## Hiển thị help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

build: ## Build binary
	go build -o bin/playstore-service cmd/server/main.go

run: ## Chạy service
	go run cmd/server/main.go

test: ## Chạy tests
	go test -v ./...

clean: ## Xóa binary và cache
	rm -rf bin/
	go clean -cache -testcache

deps: ## Download dependencies
	go mod download
	go mod tidy

fmt: ## Format code
	go fmt ./...

lint: ## Chạy linter
	golangci-lint run

docker-build: ## Build Docker image
	docker build -t playstore-service:latest .

docker-run: ## Chạy Docker container
	docker run -p 8080:8080 \
		-v $(PWD)/config.yaml:/root/config.yaml \
		-v $(PWD)/credentials.json:/root/credentials.json \
		playstore-service:latest

.DEFAULT_GOAL := help
