.PHONY: up down run test integration-test bench migrate-up

up:
	docker compose up -d --build

down:
	docker compose down

run:
	go run ./cmd/app

test:
	go test -race ./...

integration-test:
	go test -count=1 -tags=integration -v ./test/integration

bench:
	go test -tags=integration -run '^$$' -bench=BenchmarkRead -benchmem ./test/integration

migrate-up:
	docker compose up -d --wait postgres
	docker compose run --rm migrate
