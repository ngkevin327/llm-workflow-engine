.PHONY: test lint vet build run

test:
	go test ./...

lint:
	golangci-lint run ./...

vet:
	go vet ./...

build:
	go build -o bin/api ./cmd/api

run:
	go run ./cmd/api
