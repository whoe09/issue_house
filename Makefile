.PHONY: run build test lint

run:
	go run ./cmd/server

build:
	go build -o bin/issue_house ./cmd/server

test:
	CGO_ENABLED=1 go test -v -race -count=1 ./...

lint:
	golangci-lint run ./...