.PHONY: test-unit test-integration test-e2e \
	test-load-upload test-load-download \
	monitor-db-connections \
	dev dev-down

test-unit:
	go test $(shell find . -name '*_unit_test.go' -exec dirname {} \; | sort -u | xargs go list)

test-integration:
	go test -v -timeout 120s $(shell find . -name '*_integration_test.go' -exec dirname {} \; | sort -u | xargs go list)

test-e2e:
	go test -v -timeout 120s $(shell find . -name '*_e2e_test.go' -exec dirname {} \; | sort -u | xargs go list)

dev:
	cp -n docker/dev/.env.example docker/dev/.env 2>/dev/null || true
	docker compose -f docker/dev/docker-compose.yml up --build -d

dev-down:
	docker compose -f docker/dev/docker-compose.yml down

K6_BASE_URL ?= http://localhost:8080/api/v1
K6_RUN = k6 run --env BASE_URL=$(K6_BASE_URL)

test-load-upload:
	$(K6_RUN) k6/upload-load.js

test-load-download:
	$(K6_RUN) k6/download-load.js

monitor-db-connections:
	docker compose -f docker/dev/docker-compose.yml exec -T postgres \
		sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB" -c "SELECT state, count(*) FROM pg_stat_activity WHERE datname = current_database() GROUP BY state ORDER BY state;"'
