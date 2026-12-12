.PHONY: build test vet check

build:
	go build ./cmd/go-craft

test:
	go test ./...

vet:
	go vet ./...

check: test vet
