# Cloud with Baks

Self-hosted personal PaaS for your VPS. Ship side projects with `baks deploy`, get a reachable **HTTPS** URL on your base domain, keep metadata in Postgres, roll back to the previous image, and tail logs from the CLI or dashboard.

**Brand:** Cloud with Baks (`cloudwithbaks`)  
**CLI:** `baks`

This slice productizes **TLS + base domain** on the working deploy/persistence stack: control plane (Postgres) → VPS agent → Docker BuildKit → local registry → container → **Caddy HTTPS** → dashboard / CLI.

## Layout

```
apps/web           Next.js dashboard
cmd/api            Go control-plane HTTP API
cmd/baks           Go CLI (`baks deploy|rollback|logs|domain|status`)
cmd/agent          Go VPS agent (Docker + Caddy TLS + log server)
internal/store     Postgres desired-state store
internal/apiserver HTTP handlers
internal/agent     Build / run / rollback / proxy reconciliation
examples/hello     Sample app with Dockerfile
docker-compose.yml Local Postgres (port 43132)
```

## Prerequisites

- Go 1.22+ (toolchain may auto-download a newer Go for module deps)
- Node.js 20+ and npm
- Docker Engine + **Buildx** + Compose (daemon running)
- Caddy (`caddy` on `PATH`)

Install Buildx if `docker build` complains about a missing buildx component:

```bash
mkdir -p ~/.docker/cli-plugins
curl -fsSL https://github.com/docker/buildx/releases/download/v0.19.3/buildx-v0.19.3.linux-amd64 \
  -o ~/.docker/cli-plugins/docker-buildx
chmod +x ~/.docker/cli-plugins/docker-buildx
```

Local registry uses HTTP on `127.0.0.1:43125`. Configure Docker:

```json
{ "insecure-registries": ["127.0.0.1:43125", "localhost:43125"] }
```

## Ports (uncommon on purpose)

| Service        | Port  |
|----------------|-------|
| Dashboard      | 43121 |
| Control plane  | 43122 |
| Agent HTTP     | 43123 |
| Local registry | 43125 |
| Postgres       | 43132 |
| Caddy HTTPS    | 43180 |
| Caddy HTTP     | 43181 |
| App containers | 43200+ |

App URLs look like `https://<slug>.localhost:43180` (`*.localhost` → `127.0.0.1`).

## TLS modes

| `BAKS_TLS_MODE` | Behavior |
|---|---|
| `internal` (default) | Caddy **local CA** (`tls internal` / `local_certs`). Works offline / on cloud VMs without public DNS. Browsers need the CA trusted, or use `curl -k` / `curl --cacert …`. **Not** public Let’s Encrypt. |
| `off` | Plain HTTP (previous local behavior). |
| `acme` | Caddy attempts **public Let’s Encrypt**. Needs a real base domain with DNS pointing at this host and inbound HTTP/HTTPS. Impractical on most ephemeral cloud-agent VMs. |

Local CA root (after the agent has issued a cert):

```text
$BAKS_AGENT_HOME/caddy/data/caddy/pki/authorities/local/root.crt
```

Example:

```bash
curl --cacert /tmp/baks-agent/caddy/data/caddy/pki/authorities/local/root.crt \
  https://hello.localhost:43180/health
# or for demos:
curl -k https://hello.localhost:43180/health
```

Set a demo-friendly base domain if you want nip.io-style names (still local CA unless `acme`):

```bash
export BAKS_BASE_DOMAIN=127.0.0.1.nip.io   # API + agent
```

## Run locally (end-to-end)

### 0. Docker daemon

```bash
# if dockerd is not already running
sudo dockerd >/tmp/dockerd.log 2>&1 &
```

### 1. Postgres

```bash
docker compose up -d postgres
# postgres://baks:baks@127.0.0.1:43132/baks?sslmode=disable
```

### 2. Control plane API

```bash
go run ./cmd/api
# BAKS_TLS_MODE=internal BAKS_BASE_DOMAIN=localhost by default
```

Health: [http://127.0.0.1:43122/health](http://127.0.0.1:43122/health)  
Status (TLS + example URL): [http://127.0.0.1:43122/v1/status](http://127.0.0.1:43122/v1/status)

### 3. VPS agent

```bash
go run ./cmd/agent
```

Starts Caddy with HTTPS on `:43180` (internal CA), claims deploy/rollback jobs, serves logs on `:43123`.

### 4. Dashboard

```bash
cd apps/web
npm install
npm run dev
```

Open [http://127.0.0.1:43121](http://127.0.0.1:43121).

### 5. Deploy the sample app

```bash
go run ./cmd/baks deploy \
  --name hello \
  --dir examples/hello \
  --env GREETING='HTTPS on my VPS'
```

When it finishes:

```text
Live: https://hello.localhost:43180
```

Status / custom domain stub:

```bash
go run ./cmd/baks status
go run ./cmd/baks domain --name hello --host hello-demo.localhost
curl -k https://hello-demo.localhost:43180/health
```

Rollback and logs still work:

```bash
go run ./cmd/baks rollback --name hello
go run ./cmd/baks logs --name hello --tail 50
```

## What is real vs mocked

| Piece | Local MVP |
|---|---|
| Control plane API | Real (**Postgres** store) |
| Agent heartbeat + job claim | Real |
| `baks deploy` source upload | Real (tar.gz multipart; artifacts on disk) |
| Docker BuildKit build | Real |
| Local registry push/pull | Real (HTTP, insecure-registry) |
| Container run + `--restart unless-stopped` | Real |
| Env vars | Real (`--env KEY=VALUE`) |
| Health check | Real (image `HEALTHCHECK` + agent HTTP probe) |
| Caddy reverse proxy | Real **HTTPS** on `:43180` (internal CA by default) |
| Base domain | Real (`BAKS_BASE_DOMAIN`) |
| Custom domain stub | Real (API + Caddy route; local-CA certs unless `acme`) |
| Redeploy + rollback | Real (previous image retained) |
| Log tail / stream | Real (agent HTTP → API → CLI/dashboard) |
| Public Let’s Encrypt | Available via `BAKS_TLS_MODE=acme` when DNS/public ports allow |
| GitHub OAuth | **Out of scope** |
| Postgres / Redis *app addons* | **Out of scope** |
| Multi-node | **Out of scope** |

## Makefile helpers

```bash
make postgres # docker compose up -d postgres
make build    # bin/api bin/baks bin/agent
make api
make agent
make web
make cli ARGS='deploy --name hello --dir examples/hello'
```

## Environment

| Variable | Default | Used by |
|---|---|---|
| `BAKS_DATABASE_URL` / `DATABASE_URL` | `postgres://baks:baks@127.0.0.1:43132/baks?sslmode=disable` | API |
| `BAKS_DATA_DIR` | `/tmp/baks-api` | API artifact files |
| `BAKS_API_ADDR` | `:43122` | API listen |
| `BAKS_API_URL` | `http://127.0.0.1:43122` | CLI + agent + Next proxy |
| `BAKS_AGENT_HOME` | `/tmp/baks-agent` | Agent work dir + Caddyfile + local CA |
| `BAKS_AGENT_ADDR` | `:43123` | Agent log HTTP |
| `BAKS_REGISTRY` | `127.0.0.1:43125` | Local registry |
| `BAKS_PROXY_PORT` | `43180` | Caddy HTTPS |
| `BAKS_HTTP_PORT` | `43181` | Caddy HTTP (when TLS on) |
| `BAKS_BASE_DOMAIN` | `localhost` | App hostnames (`*.localhost`) |
| `BAKS_TLS_MODE` | `internal` | `internal` \| `off` \| `acme` |
| `NEXT_PUBLIC_BAKS_API_URL` | `http://127.0.0.1:43122` | Dashboard (display) |
