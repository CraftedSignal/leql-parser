.DEFAULT_GOAL := build

.PHONY: all build test lint fmt generate clean

all: test

build:
	GOWORK=off go build -mod=readonly ./...
	# Select the existing parser dependency too so multiple-package builds discard output.
	cd cmd/generated-corpus && GOWORK=off go build -mod=readonly ./... github.com/craftedsignal/leql-parser

test:
	go test -v -race ./...

lint:
	golangci-lint run --config=.github/golangci.yml

fmt:
	gofmt -s -w .
	goimports -w -local github.com/craftedsignal/leql-parser .

generate:
	@echo "Generating parser from ANTLR grammar..."
	@command -v antlr >/dev/null 2>&1 || { echo "antlr is required but not installed. Install with: brew install antlr"; exit 1; }
	antlr -Dlanguage=Go -visitor -listener -package leql -o . LEQLLexer.g4 LEQLParser.g4
	@echo "Done."

clean:
	go clean -testcache

benchmark:
	go test -bench=. -benchmem ./...

coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
