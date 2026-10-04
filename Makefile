.PHONY: api web cli agent build test tidy demo-deps postgres bootstrap doctor init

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

test:
	go test ./...

build:
	mkdir -p bin
	go build -o bin/api ./cmd/api
	go build -o bin/baks ./cmd/baks
	go build -o bin/agent ./cmd/agent

# Fresh VPS / laptop: install deps hints + doctor + Postgres + API + agent (+ web)
bootstrap:
	@chmod +x scripts/install.sh
	./scripts/install.sh $(ARGS)

doctor: build
	./bin/baks doctor $(ARGS)

init: build
	./bin/baks init $(ARGS)

tidy:
	go mod tidy

demo-deps: postgres
	@command -v docker >/dev/null || (echo "docker required" && exit 1)
	@command -v caddy >/dev/null || (echo "caddy required" && exit 1)
	docker info >/dev/null
