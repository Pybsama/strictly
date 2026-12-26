BINARY_NAME=strictly
BUILD_DIR=bin

.PHONY: build test test-race dogfood clean

build:
	CGO_ENABLED=0 go build -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/strictly

test:
	go test ./...

test-race:
	go test -race -cover ./...

dogfood: build
	./$(BUILD_DIR)/$(BINARY_NAME) check .

clean:
	rm -rf $(BUILD_DIR) coverage.out
