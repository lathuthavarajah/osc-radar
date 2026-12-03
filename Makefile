.PHONY: build test vet

build:
	go build -trimpath -o bin/ ./cmd/osc-radar

test:
	go test ./...

vet:
	go vet ./...
