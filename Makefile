.PHONY: test test-unit test-integration test-e2e test-verbose test-coverage dev dev-down dev-logs dev-logs-api dev-logs-batch run-api run-batch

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

run-api:
	go run ./src/main/api

run-batch:
	go run ./src/main/batch

dev:
	docker compose -f docker/dev/docker-compose.yml up --build -d

dev-down:
	docker compose -f docker/dev/docker-compose.yml down

dev-logs:
	docker compose -f docker/dev/docker-compose.yml logs -f

dev-logs-api:
	docker compose -f docker/dev/docker-compose.yml logs -f api

dev-logs-batch:
	docker compose -f docker/dev/docker-compose.yml logs -f batch
