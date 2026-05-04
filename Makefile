.PHONY: build test lint clean

build:
	go build -o bin/minicode ./cmd/minicode

test:
	go test ./internal/... -v -cover

lint:
	go vet ./...

clean:
	rm -rf bin/
