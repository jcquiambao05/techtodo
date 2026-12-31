.PHONY: test web build run

# Run the Go checks and tests.
test:
	go vet ./...
	go test -race ./...

# Build the web page into web/dist.
web:
	cd web && npm ci && npm run build

# Build one binary that contains the web page.
build: web
	go build -o bin/techtodo ./cmd/techtodo

run: build
	./bin/techtodo
