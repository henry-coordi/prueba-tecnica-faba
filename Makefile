.PHONY: build test fmt lint clean run

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=gofmt
BINARY_NAME=twitter-api
BINARY_PATH=./bin/$(BINARY_NAME)

all: test build

build:
	$(GOBUILD) -o $(BINARY_PATH) -v ./cmd/api

test:
	$(GOTEST) -v ./...

test-coverage:
	$(GOTEST) -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

test-race:
	$(GOTEST) -race -short ./...

clean:
	$(GOCLEAN)
	rm -f $(BINARY_PATH)
	rm -f coverage.out coverage.html

run:
	$(GOBUILD) -o $(BINARY_PATH) -v ./cmd/api
	$(BINARY_PATH)

run-dev:
	$(GOCMD) run ./cmd/api

fmt:
	$(GOFMT) -s -w .

vet:
	$(GOCMD) vet ./...

lint: fmt vet

deps:
	$(GOMOD) download
	$(GOMOD) verify

tidy:
	$(GOMOD) tidy

docker-build:
	docker build -t twitter-poc .

docker-run:
	docker run -p 8080:8080 twitter-poc

# Development helpers
dev: lint test run-dev

# CI/CD helpers
ci: deps lint test-race test-coverage

install-tools:
	$(GOGET) golang.org/x/tools/cmd/goimports
	$(GOGET) honnef.co/go/tools/cmd/staticcheck