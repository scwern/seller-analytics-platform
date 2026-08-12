.PHONY: infra-up infra-down migrate seed run-order run-stock run-analytics test test-integration lint fmt

infra-up:
	docker compose up -d postgres kafka kafka-init

infra-down:
	docker compose down

migrate:
	docker compose run --rm migrate

seed:
	go run ./cmd/seed -sellers 10 -products 500 -orders 10000 -days 90

run-order:
	go run ./cmd/order-service

run-stock:
	go run ./cmd/stock-service

run-analytics:
	go run ./cmd/analytics-service

test:
	go test -race ./...

test-integration:
	go test -tags=integration -count=1 ./...

fmt:
	gofmt -w ./cmd ./internal

lint:
	go vet ./...
