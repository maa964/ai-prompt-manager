BINARY := promptctl
BUILD_DIR := bin

.PHONY: build test lint clean run-example

## build: compile the CLI binary to ./bin/promptctl
build:
	go build -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY) ./cmd/promptctl

## test: run all unit tests
test:
	go test ./...

## lint: run go vet
lint:
	go vet ./...

## clean: remove build artifacts
clean:
	rm -rf $(BUILD_DIR) logs/prompts.jsonl

## run-example: quick smoke test
run-example: build
	./$(BUILD_DIR)/$(BINARY) list
	./$(BUILD_DIR)/$(BINARY) render coder task="fix build error"
	./$(BUILD_DIR)/$(BINARY) render reviewer lang="Go" code="func main(){}"
