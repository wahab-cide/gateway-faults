.PHONY: build test vet fmt selftest

build:
	go build -o bin/ ./cmd/...

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

selftest: build
	bin/runner selftest
