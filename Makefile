.PHONY: test integration-test lint
test:
	go test -count=1 ./...

integration-test:
	go test -count=1 -tags=integration ./...

# Install with: go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
lint:
	golangci-lint run ./...