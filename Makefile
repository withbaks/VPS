.PHONY: api web cli agent build tidy demo-deps postgres

postgres:
	docker compose up -d postgres

api:
	go run ./cmd/api

web:
	cd apps/web && npm run dev

cli:
	go run ./cmd/baks $(ARGS)

agent:
	go run ./cmd/agent

build:
	mkdir -p bin
	go build -o bin/api ./cmd/api
	go build -o bin/baks ./cmd/baks
	go build -o bin/agent ./cmd/agent

tidy:
	go mod tidy

demo-deps: postgres
	@command -v docker >/dev/null || (echo "docker required" && exit 1)
	@command -v caddy >/dev/null || (echo "caddy required" && exit 1)
	docker info >/dev/null
