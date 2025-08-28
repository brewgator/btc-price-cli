.PHONY: build run clean test setup

APP_NAME = bitcoin-price

# Setup creates .env file from .env.example if it doesn't exist
setup:
	@if [ ! -f .env ]; then \
		echo "Creating .env file from .env.example..."; \
		cp .env.example .env; \
		echo "Please edit .env file with your API key"; \
	else \
		echo ".env file already exists"; \
	fi

build:
	go build -o bin/$(APP_NAME) ./cmd/$(APP_NAME)

run: setup
	go run ./cmd/$(APP_NAME)

run-eur: setup
	go run ./cmd/$(APP_NAME) -currency=eur

clean:
	rm -rf bin/

test:
	go test ./...

install: setup
	go install ./cmd/$(APP_NAME)

.DEFAULT_GOAL := setup