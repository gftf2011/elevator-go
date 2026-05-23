.PHONY: test test-unit test-verbose test-coverage

test:
	go test ./...

test-unit:
	go test -short ./...

test-verbose:
	go test -v ./...

test-coverage:
	go test -coverprofile=coverage.out ./... && go tool cover -html=coverage.out
