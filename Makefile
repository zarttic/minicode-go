.PHONY: build test lint clean

# Detect Windows for .exe suffix
ifeq ($(OS),Windows_NT)
    BINARY = bin/minicode.exe
else
    BINARY = bin/minicode
endif

build:
	go build -o $(BINARY) ./cmd/minicode

test:
	go test ./internal/... -v -cover

lint:
	go vet ./...

clean:
	rm -rf bin/

# Windows shortcut
run: build
	$(BINARY)
