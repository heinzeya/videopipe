APP_NAME := videopipe
BUILD_DIR := bin

.PHONY: build run test lint clean install

build:
	go build -o $(BUILD_DIR)/$(APP_NAME) ./cmd/videopipe

run:
	go run ./cmd/videopipe

test:
	go test -race -cover ./...

lint:
	go vet ./...

clean:
	rm -rf $(BUILD_DIR)

install:
	go install ./cmd/videopipe