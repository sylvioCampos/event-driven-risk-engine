.PHONY: fmt lint test run

fmt:
	gofmt -w ./cmd ./internal

lint:
	gofmt -l ./cmd ./internal
	go vet ./...

test:
	go test -race ./...

run:
	go run ./cmd/riskctl
