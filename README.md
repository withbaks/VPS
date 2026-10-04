# Cloud with Baks

Self-hosted personal PaaS for your VPS. Ship side projects with `baks deploy` from a **local directory**, a **`baks.toml` multi-service app**, or a **linked GitHub repo**, get reachable **HTTPS** URL(s), attach **managed Postgres / Redis** sidecars, keep metadata in Postgres, roll back, and tail per-service logs.

**Brand:** Cloud with Baks (`cloudwithbaks`)  
**CLI:** `baks`

This slice adds **multi-service apps** (frontend + API as one app group, private DNS on `baks-net`, public services via Caddy) on top of managed addons + GitHub + TLS + rollback.

## Layout

```
apps/web           Next.js dashboard
cmd/api            Go control-plane HTTP API
cmd/baks           Go CLI (`baks deploy|addon|github|rollback|logs|domain|status`)
cmd/agent          Go VPS agent (multi-service build/run + Docker + Caddy + addons)
internal/store     Postgres desired-state store (apps, services, deploys, addons)
internal/manifest  baks.toml / baks.yaml parser
internal/apiserver HTTP handlers
internal/github    OAuth / PAT / webhook / fixture helpers
internal/agent     Build / run / rollback / proxy / addon reconciliation
examples/hello     Sample single-service app (also fixture repo)
examples/data-demo Sample app that probes DATABASE_URL + REDIS_URL
examples/shop      Multi-service FE+API demo (baks.toml)
docker-compose.yml Local control-plane Postgres (port 43132)
```

## Prerequisites

- Go 1.22+ (toolchain may auto-download a newer Go for module deps)
- Node.js 20+ and npm
- Docker Engine + **Buildx** + Compose (daemon running)
- Caddy (`caddy` on `PATH`)
- Git (`git` on `PATH` for repo deploys)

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
| Control-plane Postgres | 43132 |
| Addon host ports | 43350+ |
| Caddy HTTPS    | 43180 |
| Caddy HTTP     | 43181 |
| App containers | 43200+ |

App URLs look like `https://<slug>.localhost:43180` (`*.localhost` → `127.0.0.1`).  
Secondary public services use `https://<service>-<slug>.localhost:43180`.

## Multi-service apps

Describe services in `baks.toml` (or `baks.yaml`) at the project root:

```toml
name = "shop"

[[services]]
name = "web"
path = "web"
port = 8080
public = true
primary = true
health = "/health"

[[services]]
name = "api"
path = "api"
port = 8080
public = true
health = "/health"
```

```bash
baks deploy --dir examples/shop
# primary URL:  https://shop.localhost:43180
# api URL:      https://api-shop.localhost:43180
# private DNS:  http://api:8080  (from the web container on baks-net)

curl -k https://shop.localhost:43180/api/hello
curl -k https://api-shop.localhost:43180/api/status
baks logs --name shop --service api
```

The agent builds each service context, runs containers on `baks-net` with network aliases (`api`, `api.shop`), injects sibling `API_URL` / `WEB_URL` env vars, and exposes public services through Caddy. Single-service deploys (root `Dockerfile`, no manifest) keep working unchanged.

Dashboard: each app lists its services (public URL or private DNS) and a **Log service** selector.

## Managed Postgres + Redis addons

Create sidecars on the VPS (official `postgres:16-alpine` / `redis:7-alpine` images), attach them to an app, and the control plane injects connection env vars on deploy/restart.

```bash
baks addon create postgres --name appdb
baks addon create redis --name appcache
# wait until status=running
baks addon list

baks deploy --name data --dir examples/data-demo
baks addon attach --app data --addon appdb
baks addon attach --app data --addon appcache
# attach queues a restart with DATABASE_URL / REDIS_URL

curl -k https://data.localhost:43180/
# or: baks addon creds appdb   # reveal full URL on demand
```

Dashboard: create / attach / reveal / destroy under **Managed addons**. List views mask passwords; use **Reveal** or `baks addon creds`.

Addons share Docker network `baks-net` with app containers. Host ports bind to `127.0.0.1` only for optional local debugging.

On some hosts (nftables + `bridge-nf-call-iptables`), Docker bridge ICC is blocked. The agent sets `net.bridge.bridge-nf-call-iptables=0` when ensuring `baks-net`. If sidecars cannot talk to apps, run:

```bash
sudo sysctl -w net.bridge.bridge-nf-call-iptables=0
```

## GitHub connect

Three ways to connect (pick one):

| Mode | How | When |
|---|---|---|
| **Fixture (dev)** | `baks github connect --dev` or dashboard **Connect fixture (dev)** | No GitHub credentials. Builds a local bare git repo from `examples/hello` (`dev/hello`). |
| **PAT** | `baks github connect --token ghp_…` or paste token in dashboard | Local / single-operator. Needs `repo` scope for private repos. |
| **OAuth** | Dashboard **OAuth with GitHub** (when configured) | Set `BAKS_GITHUB_CLIENT_ID` + `BAKS_GITHUB_CLIENT_SECRET`. |

Then link and deploy:

```bash
baks github connect --dev
baks deploy --name hello --repo dev/hello --env GREETING='From git fixture'
# or, after linking once:
baks deploy --name hello
```

Push-to-deploy webhook (signature verified when a secret is set):

```text
POST http://127.0.0.1:43122/v1/webhooks/github
```

Local `--dir` upload still works unchanged:

```bash
baks deploy --name hello --dir examples/hello
```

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

## Run locally (end-to-end)

### 0. Docker daemon

```bash
# if dockerd is not already running
sudo dockerd >/tmp/dockerd.log 2>&1 &
```

### 1. Postgres (control plane metadata)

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
Status: [http://127.0.0.1:43122/v1/status](http://127.0.0.1:43122/v1/status)  
Addons: [http://127.0.0.1:43122/v1/addons](http://127.0.0.1:43122/v1/addons)

### 3. VPS agent

```bash
go run ./cmd/agent
```

Starts Caddy with HTTPS on `:43180` (internal CA), claims deploy/rollback/restart jobs, reconciles addon sidecars, serves logs on `:43123`.

### 4. Dashboard

```bash
cd apps/web
npm install
npm run dev
```

Open [http://127.0.0.1:43121](http://127.0.0.1:43121).

### 5. Multi-service shop (FE + API)

```bash
go run ./cmd/baks deploy --dir examples/shop
curl -k https://shop.localhost:43180/api/hello
curl -k https://api-shop.localhost:43180/api/status
go run ./cmd/baks logs --name shop --service web --tail 40
```

### 6. Deploy sample + attach addons

```bash
go run ./cmd/baks addon create postgres --name appdb
go run ./cmd/baks addon create redis --name appcache
go run ./cmd/baks deploy --name data --dir examples/data-demo
# wait for addons running, then:
go run ./cmd/baks addon attach --app data --addon appdb
go run ./cmd/baks addon attach --app data --addon appcache
```

When it finishes:

```text
Live: https://data.localhost:43180
```

### 7. Classic hello deploy (still works)

```bash
go run ./cmd/baks github connect --dev
go run ./cmd/baks deploy \
  --name hello \
  --repo dev/hello \
  --env GREETING='HTTPS from linked repo'
# or local:
go run ./cmd/baks deploy --name hello --dir examples/hello
```

Status / custom domain / rollback / logs:

```bash
go run ./cmd/baks status
go run ./cmd/baks domain --name hello --host hello-demo.localhost
go run ./cmd/baks rollback --name hello
go run ./cmd/baks logs --name hello --tail 50
```

## What is real vs mocked

| Piece | Local MVP |
|---|---|
| Control plane API | Real (**Postgres** store) |
| Agent heartbeat + job claim | Real |
| `baks deploy --dir` source upload | Real (tar.gz multipart) |
| GitHub fixture (dev) connect | Real local bare git repo from `examples/hello` |
| GitHub PAT connect | Real (calls `api.github.com`) |
| GitHub OAuth | Real when client id/secret set; otherwise UI hides OAuth button |
| Repo link + clone on agent | Real (`git clone` → BuildKit) |
| Push webhook + HMAC verify | Real (`POST /v1/webhooks/github`) |
| Docker BuildKit build | Real |
| Local registry push/pull | Real (HTTP, insecure-registry) |
| Container run + `--restart unless-stopped` | Real |
| Env vars | Real (`--env KEY=VALUE`) |
| Managed Postgres / Redis addons | Real (sidecars on `baks-net`, inject `DATABASE_URL` / `REDIS_URL`) |
| Multi-service apps (`baks.toml`) | Real (per-service build/run, private DNS aliases, public Caddy routes) |
| Health check | Real (image `HEALTHCHECK` + agent HTTP probe) |
| Caddy reverse proxy | Real **HTTPS** on `:43180` (internal CA by default) |
| Base domain / custom domain stub | Real |
| Redeploy + rollback | Real (previous image retained) |
| Log tail / stream | Real (agent HTTP → API → CLI/dashboard) |
| Multi-node | **Out of scope** |
| Full secrets manager productization | **Out of scope** (basic masked env + on-demand reveal) |

## Makefile helpers

```bash
make postgres # docker compose up -d postgres
make build    # bin/api bin/baks bin/agent
make api
make agent
make web
make cli ARGS='addon create postgres --name appdb'
make cli ARGS='deploy --name data --dir examples/data-demo'
```

## Environment

| Variable | Default | Used by |
|---|---|---|
| `BAKS_DATABASE_URL` / `DATABASE_URL` | `postgres://baks:baks@127.0.0.1:43132/baks?sslmode=disable` | API |
| `BAKS_DATA_DIR` | `/tmp/baks-api` | API artifacts + fixture bare repos |
| `BAKS_API_ADDR` | `:43122` | API listen |
| `BAKS_API_URL` | `http://127.0.0.1:43122` | CLI + agent + Next proxy |
| `BAKS_PUBLIC_URL` | `http://127.0.0.1:43122` | Webhook URL advertised to clients |
| `BAKS_DASHBOARD_URL` | `http://127.0.0.1:43121` | OAuth callback redirect target |
| `BAKS_GITHUB_CLIENT_ID` | _(empty)_ | GitHub OAuth app |
| `BAKS_GITHUB_CLIENT_SECRET` | _(empty)_ | GitHub OAuth app |
| `BAKS_GITHUB_REDIRECT_URL` | `http://127.0.0.1:43122/v1/github/oauth/callback` | OAuth callback |
| `BAKS_GITHUB_WEBHOOK_SECRET` | _(empty)_ | Default webhook secret for new links |
| `BAKS_FIXTURE_SRC` | `examples/hello` | Source tree for fixture bare repo |
| `BAKS_AGENT_HOME` | `/tmp/baks-agent` | Agent work dir + Caddyfile + local CA |
| `BAKS_AGENT_ADDR` | `:43123` | Agent log HTTP |
| `BAKS_REGISTRY` | `127.0.0.1:43125` | Local registry |
| `BAKS_PROXY_PORT` | `43180` | Caddy HTTPS |
| `BAKS_HTTP_PORT` | `43181` | Caddy HTTP (when TLS on) |
| `BAKS_BASE_DOMAIN` | `localhost` | App hostnames (`*.localhost`) |
| `BAKS_TLS_MODE` | `internal` | `internal` \| `off` \| `acme` |
| `NEXT_PUBLIC_BAKS_API_URL` | `http://127.0.0.1:43122` | Dashboard (display + OAuth start) |
