.PHONY: test test-unit test-integration test-e2e test-verbose test-coverage

test:
	go test ./...

test-unit:
	go test $(shell find . -name '*_unit_test.go' -exec dirname {} \; | sort -u | xargs go list)

test-integration:
	go test -v -timeout 120s $(shell find . -name '*_integration_test.go' -exec dirname {} \; | sort -u | xargs go list)

test-e2e:
	go test -v -timeout 120s $(shell find . -name '*_e2e_test.go' -exec dirname {} \; | sort -u | xargs go list)

test-verbose:
	go test -v ./...

test-coverage:
	go test -coverprofile=coverage.out ./... && go tool cover -html=coverage.out
