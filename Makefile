.PHONY: build test clean run-example

# Build the rebabel binary
build:
	go build -o rebabel ./cmd/rebabel

# Run tests
test:
	go test ./...

# Clean build artifacts
clean:
	rm -f rebabel rebabel.exe
	go clean

# Run example workflow
run-example: build
	./rebabel run examples/workflow.yaml --inputs examples/inputs.json

# Install dependencies
deps:
	go mod download
	go mod tidy
