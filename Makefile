.PHONY: lint fmt test check

lint:
	golangci-lint run ./...

fmt:
	golangci-lint fmt ./...

test:
	go test -cover ./...

check: fmt lint test
