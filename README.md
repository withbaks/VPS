# Cloud with Baks

Self-hosted PaaS for your VPS.
Deploy from a directory or GitHub, get an HTTPS URL, scale on one host.
Bootstrap with `make bootstrap`, then sign in and deploy from the dashboard (or `baks login` + `baks deploy`).
**Brand:** Cloud with Baks (`cloudwithbaks`) · **CLI:** `baks`

## Fresh VPS / laptop (start here)

No tribal knowledge required. On a clean machine with Go 1.22+:

```bash
# Optional auto-install of Docker + Caddy on apt-based hosts:
#   BAKS_INSTALL_DOCKER=1 BAKS_INSTALL_CADDY=1 make bootstrap

make bootstrap          # or: ./scripts/install.sh
# runs doctor (expect failures) -> writes env -> Postgres -> builds -> starts API + agent (+ dashboard)

./bin/baks doctor       # should be mostly green
# Dashboard http://127.0.0.1:43121 → Sign in (email + name) → Deploy app → Open URL
# Or CLI: ./bin/baks login --email you@example.com --name You
#         ./bin/baks deploy --name hello --dir examples/hello
# Open (no cert warning): http://hello.localhost:43181
# HTTPS: https://hello.localhost:43180
```

**Open without a cert scare.** Prefer the HTTP demo URL (`http://hello.localhost:43181`). App HTTPS uses Caddy's local CA (not Let's Encrypt): `curl -k https://hello.localhost:43180`, or trust `$BAKS_AGENT_HOME/caddy/data/caddy/pki/authorities/local/root.crt` (default agent home: `~/.local/share/baks/agent`). Dashboard: [http://127.0.0.1:43121](http://127.0.0.1:43121) - Sign in, then **Deploy app** for the hello example.

| Command | What it does |
|---|---|
| `baks doctor` | Pass/fail/warn checks: Docker, BuildKit/buildx, Compose, ports, Postgres, API/agent, TLS mode, tools |
| `baks init` | Writes `$BAKS_DATA_DIR/baks.env`, configures insecure-registries, `compose up` Postgres, builds `bin/*`, starts API + agent (dev PIDs) |
| `make bootstrap` / `scripts/install.sh` | Builds CLI, pre-flight doctor, then `baks init` |
| `baks init --systemd` | Same prep, but writes unit files under `$BAKS_DATA_DIR/systemd` instead of starting dev processes |
| `baks init --skip-web` | Skip the Next.js dashboard |

Defaults written into the env file: API `:43122`, agent `:43123`, Postgres `127.0.0.1:43132`, Caddy HTTPS `:43180`, Caddy HTTP demo `:43181`, registry `127.0.0.1:43125`, dashboard `:43121`, `BAKS_TLS_MODE=internal`, `BAKS_AUTH_REQUIRED=true`, `BAKS_ALLOW_DEV_LOGIN=true`, generated `BAKS_AGENT_TOKEN` + `BAKS_GITHUB_WEBHOOK_SECRET`, data dirs under `~/.local/share/baks/{api,agent}` (or `$XDG_DATA_HOME/baks/...`).

Logs/PIDs: `$BAKS_DATA_DIR/logs/*.log` and `$BAKS_DATA_DIR/run/*.pid`.

## More capabilities

Deep feature docs, ports, layout, and manual bring-up live below. Day-one users can stop at Fresh VPS.

## Layout

```
apps/web           Next.js dashboard
cmd/api            Go control-plane HTTP API
cmd/baks           Go CLI (`baks doctor|init|login|team|deploy|scale|preview|policy|addon|model|secret|metrics|github|…`)
cmd/agent          Go VPS agent (build/run/scale/destroy + Docker + Caddy + addons + models + metrics)
internal/store     Postgres desired-state store (users, teams, apps, previews, policy, deploys, …)
internal/secretdata AES-256-GCM box + BAKS_SECRETS_KEY loading
internal/manifest  baks.toml / baks.yaml parser
internal/apiserver HTTP handlers
internal/github    OAuth / PAT / webhook / fixture helpers
internal/agent     Build / run / rollback / destroy / proxy / addon + model reconciliation
examples/hello     Sample single-service app (also fixture repo)
examples/data-demo Sample app that probes DATABASE_URL + REDIS_URL
examples/chat-demo Sample app that chats via MODEL_URL
examples/model-stub Demo OpenAI-compatible inference stub (CPU-friendly; no large weights)
examples/shop      Multi-service FE+API demo (baks.toml)
scripts/install.sh One-command bootstrap (doctor → init)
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

## Horizontal scale (single host)

Scale a running app to **N container replicas** on the same VPS. The agent starts `baks-<slug>-r1` … `baks-<slug>-rN`, publishes a host port per replica, and rewrites Caddy so `reverse_proxy` load-balances with `lb_policy round_robin`. Scale-down updates the edge first (drain), then `docker stop` + remove extras.

```bash
baks deploy --name hello --dir examples/hello --env GREETING='Hello from Cloud with Baks'
baks scale hello --replicas 3
# prove LB - /whoami returns BAKS_REPLICA + hostname
for i in 1 2 3 4 5 6; do curl -4ks https://hello.localhost:43180/whoami; echo; done
baks status   # apps show ×N and upstream ports
baks metrics --app hello   # one series per replica container
baks scale hello --replicas 1   # clean scale-down
```

Multi-service apps: target one process with `--service` (defaults to primary/public):

```bash
baks scale shop --replicas 2 --service api
```

API:

| Method | Path | Purpose |
|---|---|---|
| `POST` | `/v1/apps/{id}/scale` | `{ "replicas": N, "service?: "api" }` - queue scale job |

Dashboard: **Horizontal scale** section (replica input + Scale). Status payload includes `scaling` (`singleHost`, `totalReplicas`, `maxReplicas`).

**Limits:** 1-16 replicas per app/service on one host. Private Docker DNS aliases for multi-service still point at replica 1 (Caddy LB is for public HTTPS).

### Path to a second node (not implemented)

Today the control plane talks to **one** agent. A later multi-node slice would: register multiple agents, place replica subsets per node, and point Caddy (or an L4 LB) at cross-host upstreams. No Kubernetes required for that path - same Docker + agent model, with placement in desired state.

## Rolling deploys

When an app has **more than one replica**, `baks deploy` defaults to strategy **`rolling`**: for each replica the agent drains that upstream from Caddy, replaces the container with the new image, waits for health, then promotes it back into the load balancer. Progress is reported as `replicasUpdated` / `replicasTotal` plus a `step` string (CLI poll + dashboard progress bar).

```bash
baks scale hello --replicas 3
baks deploy --name hello --dir examples/hello \
  --env GREETING='Rolling hello' --strategy rolling
# CLI prints: [starting|rolling 1/3] Rolling 1/3 - healthy r1 …
baks rollback --name hello   # still works with N replicas (rolling by default)
# Force all-at-once replace (legacy behavior):
baks deploy --name hello --dir examples/hello --strategy recreate
```

| Strategy | When | Behavior |
|---|---|---|
| `rolling` | Default if replicas &gt; 1 | Drain → replace → health-gate → promote (batch size 1) |
| `recreate` | Default if replicas = 1; also scale jobs | Replace replicas, then update the edge |

If a health check fails mid-rollout, the agent **aborts**: stops promoting further replicas, restores the previous image on replicas already updated, republishes healthy upstreams, and marks the deploy `failed`. Instant `baks rollback` still swaps to `previousImage` across all replicas.

Status payload includes `rollouts` (`strategies`, `defaultWhenN`, `activeRolling`). Deploy records expose `strategy`, `replicasUpdated`, `replicasTotal`, `step`.

## Preview deploys + CI/CD policy

Ephemeral apps get their own slug and HTTPS URL (for example `https://pr-12-hello.localhost:43180`) so a PR or `baks deploy --preview` never replaces production.

**Defaults**

| Trigger | Target |
|---|---|
| Push / deploy to `main` or `master` | Production app |
| GitHub `pull_request` opened / synchronized / reopened | Preview `pr-<n>-<app>` |
| `baks deploy --preview --pr <n>` | Preview (local `--dir` or `--repo`) |
| PR closed / `baks preview destroy` / TTL expiry | Tear down containers + Caddy route |

```bash
# Production (unchanged)
baks deploy --name hello --dir examples/hello --env GREETING='Production hello'

# Preview - separate URL, production stays up
baks deploy --preview --pr 12 --name hello --dir examples/hello \
  --env GREETING='Preview PR #12'
curl -k https://hello.localhost:43180/
curl -k https://pr-12-hello.localhost:43180/

baks preview list
baks policy show
baks preview destroy pr-12-hello
```

Fixture / dev GitHub mode works without real credentials:

```bash
baks github connect --dev
baks deploy --name hello --repo dev/hello
# Simulate a PR open webhook (no signature required when secret empty / fixture):
BODY='{"action":"opened","number":12,"pull_request":{"number":12,"head":{"ref":"feat","sha":"abc"},"base":{"ref":"main"}},"repository":{"full_name":"dev/hello"}}'
curl -s -X POST http://127.0.0.1:43122/v1/webhooks/github \
  -H 'X-GitHub-Event: pull_request' -H 'Content-Type: application/json' -d "$BODY"
```

Policy API / CLI:

| Method | Path | Purpose |
|---|---|---|
| `GET` / `PUT` | `/v1/policy` | Read / update deploy policy |
| `GET` | `/v1/previews` | List active preview apps |
| `POST` | `/v1/previews` | Create preview deploy |
| `DELETE` | `/v1/previews/{id}` | Queue teardown |

`baks policy set --prod main,master --preview-pr true --ttl 72`

Dashboard: **Preview deploys** section lists live previews with Open / Tear down.

## Basic metrics

The VPS agent samples Docker stats every **5s** for containers labeled `baks.managed=true` (CPU %, memory usage/limit, restart count) and posts them to the control plane. Postgres keeps about **15 minutes** of history. Not a Prometheus/Grafana stack - clear numbers + light history.

```bash
baks deploy --name hello --dir examples/hello
# wait a few seconds for samples
baks metrics --app hello
baks status   # shows metrics: collecting
curl -s http://127.0.0.1:43122/v1/apps/hello/metrics | jq '.series[0].current'
```

API:

| Method | Path | Purpose |
|---|---|---|
| `POST` | `/v1/agent/metrics` | Agent ingest |
| `GET` | `/v1/apps/{id}/metrics?limit=60` | Current + recent history for one app |
| `GET` | `/v1/metrics` | Summary across apps |

Dashboard: **Basic metrics** section on the selected app (CPU / memory sparklines + restart count). Multi-service apps show one series per service container.

## Encrypted secrets

App secrets are stored **encrypted at rest** in Postgres (`app_secrets.ciphertext`) with **AES-256-GCM**. The same secrets box also seals **GitHub connection tokens** and **addon database passwords** (legacy plaintext rows are accepted on read and re-sealed on next write). Plain deploy `--env` stays separate; secrets win over plain env on the same key, then addon `DATABASE_URL` / `REDIS_URL` still win so managed addons are not broken.

```bash
baks secret set --app hello GREETING='From encrypted secret'
baks secret list --app hello          # values masked
baks secret reveal --app hello GREETING   # audited
# restart is queued by default when the app already has an image
curl -k https://hello.localhost:43180/
# prove ciphertext (not plaintext) in DB:
psql "$BAKS_DATABASE_URL" -c "SELECT key, left(ciphertext,40) FROM app_secrets;"
baks secret unset --app hello GREETING
```

Dashboard: **Encrypted secrets** section on the selected app (set / reveal / unset).

### Key management (`BAKS_SECRETS_KEY`)

| Source | Behavior |
|---|---|
| `BAKS_SECRETS_KEY` env | Preferred. 32 raw bytes, 64-char hex, or standard/base64 of 32 bytes. |
| `$BAKS_DATA_DIR/secrets.key` | Used when the env var is unset (default data dir `~/.local/share/baks/api`). |
| Auto-generated | If neither exists, API writes a random base64 key to `secrets.key` (mode `0600`) and logs a warning. Fine for local/dev; **set a stable key before production**. |

Generate a key:

```bash
# base64 (recommended)
export BAKS_SECRETS_KEY="$(openssl rand -base64 32)"
# or hex
export BAKS_SECRETS_KEY="$(openssl rand -hex 32)"
```

Losing the key makes existing ciphertext unreadable. Back up `BAKS_SECRETS_KEY` (or `secrets.key`) with the same care as the Postgres volume. Multi-node key distribution / external KMS are out of scope for this slice.

Merge order into containers at deploy/restart: **plain env → secrets → addon/model URLs** → agent defaults (`PORT`) → multi-service sibling `*_URL`.

## Open-source model hosting

First-class model services (same sidecar pattern as addons). Create a service, get internal + public endpoints, attach to an app to inject `MODEL_URL`.

**Demo vs production:** the default image is `baks-model-stub:local` - a tiny **OpenAI-compatible stub** built from `examples/model-stub`. It answers `/v1/chat/completions` without downloading multi‑GB weights, which fits CPU-only / disk-limited VMs. For real models later, swap the sidecar image for Ollama / vLLM (GPU optional).

```bash
baks model create --name demo
# wait until status=running
baks model list
baks model url demo
# public:  https://model-demo.localhost:43180
# internal (injected): http://baks-addon-demo:8080

baks deploy --name chat --dir examples/chat-demo
baks model attach --app chat --model demo

curl -k https://chat.localhost:43180/api/status
curl -k -X POST https://chat.localhost:43180/api/chat \
  -H 'content-type: application/json' \
  -d '{"message":"Hello from Cloud with Baks"}'

# Directly hit the model endpoint:
curl -k https://model-demo.localhost:43180/v1/chat/completions \
  -H 'content-type: application/json' \
  -d '{"model":"baks-demo-tiny","messages":[{"role":"user","content":"hi"}]}'

baks model stop demo
```

Dashboard: **Model hosting** - create / attach / stop.

Set `BAKS_MODEL_STUB_DIR` if the agent should build the stub from a non-default path (defaults to `examples/model-stub` / `/workspace/examples/model-stub`).

## Multi-user / teams

Basic multi-tenant access for a personal PaaS - not enterprise IAM.

- **Users** via dev email login (`POST /v1/auth/dev-login`) or an API token
- **Teams** with `owner` / `member` roles
- **Apps, addons, and models** scoped to the active team (`X-Baks-Team`)
- **API tokens** for the CLI (`Authorization: Bearer …`)
- Existing single-user data migrates into the seeded **personal** team (`dev@localhost`)

```bash
# Soft mode (default): unauthenticated local calls map to personal / dev@localhost.
# Explicit login for isolation demos:
baks login --email alice@example.com
baks team create Acme
baks deploy --name alice-app --dir examples/hello

baks login --email bob@example.com
baks team create BobCo
baks deploy --name bob-app --dir examples/hello

# Alice cannot see Bob's apps:
baks login --email alice@example.com
baks team use acme
baks status   # only Acme resources

# Invite Bob into Acme:
baks team invite bob@example.com --role member
# Bob: baks login --email bob@example.com && baks team use acme
```

Well-known local token for the seeded user: `baks_dev_token_local_default`  
(`baks login --token baks_dev_token_local_default`)

Authentication is **always required** for user API routes. Soft anonymous mode is removed (`BAKS_AUTH_REQUIRED=false` is ignored with a warning). Agent routes (`/v1/agent/*`) always require `BAKS_AGENT_TOKEN`.

`POST /v1/auth/dev-login` is allowed from loopback, or when `BAKS_ALLOW_DEV_LOGIN=true` (written by `baks init` for laptop DX). On an exposed VPS set `BAKS_ALLOW_DEV_LOGIN=false` and mint tokens over an SSH tunnel to localhost, or use `POST /v1/auth/token-login` with an existing token.

Dashboard: **Teams** - sign in, switch team, create team, invite members. Status phase is `teams`.

### Teams smoke (Docker-backed)

Prereqs: Docker daemon, Compose Postgres, API, agent, and Caddy running (see [Run locally](#run-locally-end-to-end)). This proves team isolation **and** a real `baks deploy` URL (not API-only).

```bash
export BAKS_API_URL=http://127.0.0.1:43122
export BAKS_DATABASE_URL='postgres://baks:baks@127.0.0.1:43132/baks?sslmode=disable'

# Alice / Acme
export BAKS_CONFIG=/tmp/baks-alice.json
go run ./cmd/baks login --email alice@example.com --name Alice
go run ./cmd/baks team create Acme
go run ./cmd/baks deploy --name alice-app --dir examples/hello
# expect Live: https://alice-app.localhost:43180

# Bob / BobCo
export BAKS_CONFIG=/tmp/baks-bob.json
go run ./cmd/baks login --email bob@example.com --name Bob
go run ./cmd/baks team create BobCo
go run ./cmd/baks deploy --name bob-app --dir examples/hello
# expect Live: https://bob-app.localhost:43180

# Isolation (API)
curl -s -H "Authorization: Bearer $(jq -r .token /tmp/baks-alice.json)" -H "X-Baks-Team: acme" \
  http://127.0.0.1:43122/v1/apps   # alice-app only
curl -s -H "Authorization: Bearer $(jq -r .token /tmp/baks-bob.json)" -H "X-Baks-Team: bobco" \
  http://127.0.0.1:43122/v1/apps   # bob-app only
curl -s -H "Authorization: Bearer $(jq -r .token /tmp/baks-alice.json)" -H "X-Baks-Team: bobco" \
  http://127.0.0.1:43122/v1/apps   # {"error":"not a member of that team"}

# Live HTTPS (internal CA)
CA=$BAKS_AGENT_HOME/caddy/data/caddy/pki/authorities/local/root.crt
# default BAKS_AGENT_HOME=~/.local/share/baks/agent
curl --cacert "${CA:-$HOME/.local/share/baks/agent/caddy/data/caddy/pki/authorities/local/root.crt}" \
  https://alice-app.localhost:43180/
curl --cacert "${CA:-$HOME/.local/share/baks/agent/caddy/data/caddy/pki/authorities/local/root.crt}" \
  https://bob-app.localhost:43180/

# Invite
export BAKS_CONFIG=/tmp/baks-alice.json
go run ./cmd/baks team invite bob@example.com --role member
export BAKS_CONFIG=/tmp/baks-bob.json
go run ./cmd/baks team use acme
# Bob now lists alice-app on Acme
```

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

Push-to-deploy webhook (HMAC required outside fixture/dev GitHub mode):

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
| `acme` | Caddy obtains **public Let’s Encrypt** certs (HTTP-01). Needs a real `BAKS_BASE_DOMAIN`, DNS pointing at this host, and inbound **TCP 80 + 443**. Defaults edge ports to 443/80. |

Local CA root (after the agent has issued a cert):

```text
$BAKS_AGENT_HOME/caddy/data/caddy/pki/authorities/local/root.crt
```

## Public VPS (Let’s Encrypt)

Laptop demos stay on `internal` + ports `43180`/`43181`. On a real VPS with a domain:

1. Point DNS **A/AAAA** for each app host (for example `hello.example.com`) or a wildcard `*.example.com` at this machine. HTTP-01 does **not** issue a bare wildcard cert without a DNS challenge; a wildcard DNS record still helps route each slug hostname.
2. Open firewall inbound **80** and **443**.
3. Bootstrap with ACME:

```bash
baks init --tls acme --domain example.com --acme-email you@example.com
# or set BAKS_TLS_MODE=acme BAKS_BASE_DOMAIN=example.com BAKS_ACME_EMAIL=you@example.com
```

4. Deploy and open the public URL (no custom port):

```bash
baks login --email you@example.com --name You
baks deploy --name hello --dir examples/hello
# https://hello.example.com
```

`baks doctor` warns when ACME is enabled without a public-looking domain or email, and checks whether 80/443 are in use.

## Run locally (end-to-end)

Prefer **[Fresh VPS / laptop](#fresh-vps--laptop-start-here)** (`make bootstrap`) for day-one bring-up. The steps below are the manual equivalent.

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
Models: [http://127.0.0.1:43122/v1/models](http://127.0.0.1:43122/v1/models)

### 3. VPS agent

```bash
go run ./cmd/agent
```

Starts Caddy with HTTPS on `:43180` (internal CA), claims deploy/rollback/restart jobs, reconciles addon + model sidecars, serves logs on `:43123`.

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

### 6b. Model hosting + chat demo

```bash
go run ./cmd/baks model create --name demo
# wait until baks model list shows running
go run ./cmd/baks deploy --name chat --dir examples/chat-demo
go run ./cmd/baks model attach --app chat --model demo
curl -k https://model-demo.localhost:43180/v1/models
curl -k -X POST https://chat.localhost:43180/api/chat \
  -H 'content-type: application/json' \
  -d '{"message":"ping"}'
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

### 8. Encrypted secret → deploy proof

```bash
export BAKS_SECRETS_KEY="$(openssl rand -base64 32)"   # optional; else auto key file
go run ./cmd/baks deploy --name hello --dir examples/hello
go run ./cmd/baks secret set --app hello GREETING='Secret from BAKS'
# app restarts; page shows the secret greeting
curl -k https://hello.localhost:43180/
psql 'postgres://baks:baks@127.0.0.1:43132/baks?sslmode=disable' \
  -c "SELECT key, ciphertext FROM app_secrets WHERE key='GREETING';"
```

### 9. Basic metrics

```bash
go run ./cmd/baks deploy --name hello --dir examples/hello
sleep 12   # agent samples every 5s
go run ./cmd/baks metrics --app hello
curl -s http://127.0.0.1:43122/v1/apps/hello/metrics | jq .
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
| Push webhook + HMAC verify | Real (`POST /v1/webhooks/github`; secret required outside fixture/dev) |
| Docker BuildKit build | Real |
| Local registry push/pull | Real (HTTP, insecure-registry) |
| Container run + `--restart unless-stopped` | Real |
| Env vars | Real (`--env KEY=VALUE`) |
| Managed Postgres / Redis addons | Real (sidecars on `baks-net`, inject `DATABASE_URL` / `REDIS_URL`) |
| Open-source model hosting | Real (demo OpenAI-compatible stub image; inject `MODEL_URL`; public Caddy route). Full-weight Ollama/vLLM/GPU is optional/later - documented honestly as demo vs production. |
| Multi-user / teams | Real (users, teams, owner/member, API tokens, team-scoped apps/addons/models; soft auth for local demos) |
| Multi-service apps (`baks.toml`) | Real (per-service build/run, private DNS aliases, public Caddy routes) |
| SSO / SAML / fine-grained RBAC / billing / audit product | **Out of scope** |
| Health check | Real (image `HEALTHCHECK` + agent HTTP probe) |
| Caddy reverse proxy | Real **HTTPS** on `:43180` (internal CA by default) |
| Base domain / custom domain stub | Real |
| Redeploy + rollback | Real (previous image retained) |
| Log tail / stream | Real (agent HTTP → API → CLI/dashboard) |
| Basic metrics (CPU / mem / restarts) | Real (Docker stats → agent → Postgres → API / CLI / dashboard) |
| Encrypted secrets | Real (AES-256-GCM at rest; inject on deploy/restart) |
| Multi-node | **Out of scope** |
| Prometheus / Grafana / alerting product | **Out of scope** |
| External KMS / multi-node key distribution | **Out of scope** (single-host AES key via env/file) |

## Makefile helpers

```bash
make bootstrap # scripts/install.sh → doctor + baks init (primary onboarding)
make doctor    # bin/baks doctor
make init      # bin/baks init
make postgres  # docker compose up -d postgres
make build     # bin/api bin/baks bin/agent
make api
make agent
make web
make cli ARGS='addon create postgres --name appdb'
make cli ARGS='model create --name demo'
make cli ARGS='deploy --name chat --dir examples/chat-demo'
```

## Environment

| Variable | Default | Used by |
|---|---|---|
| `BAKS_DATABASE_URL` / `DATABASE_URL` | `postgres://baks:baks@127.0.0.1:43132/baks?sslmode=disable` | API |
| `BAKS_DATA_DIR` | `~/.local/share/baks/api` (`$XDG_DATA_HOME/baks/api`) | API artifacts + fixture bare repos |
| `BAKS_API_ADDR` | `:43122` | API listen |
| `BAKS_API_URL` | `http://127.0.0.1:43122` | CLI + agent + Next proxy |
| `BAKS_PUBLIC_URL` | `http://127.0.0.1:43122` | Webhook URL advertised to clients |
| `BAKS_DASHBOARD_URL` | `http://127.0.0.1:43121` | OAuth callback redirect target + CORS allowlist |
| `BAKS_GITHUB_CLIENT_ID` | _(empty)_ | GitHub OAuth app |
| `BAKS_GITHUB_CLIENT_SECRET` | _(empty)_ | GitHub OAuth app |
| `BAKS_GITHUB_REDIRECT_URL` | `http://127.0.0.1:43122/v1/github/oauth/callback` | OAuth callback |
| `BAKS_GITHUB_WEBHOOK_SECRET` | _(generated by `baks init`)_ | Default webhook HMAC secret for new links |
| `BAKS_FIXTURE_SRC` | `examples/hello` | Source tree for fixture bare repo |
| `BAKS_AGENT_HOME` | `~/.local/share/baks/agent` | Agent work dir + Caddyfile + local CA |
| `BAKS_AGENT_ADDR` | `:43123` | Agent log HTTP |
| `BAKS_REGISTRY` | `127.0.0.1:43125` | Local registry |
| `BAKS_PROXY_PORT` | `43180` (`443` when TLS=acme) | Caddy HTTPS |
| `BAKS_HTTP_PORT` | `43181` (`80` when TLS=acme) | Caddy HTTP (when TLS on) |
| `BAKS_BASE_DOMAIN` | `localhost` | App hostnames (`*.localhost`); public DNS name required for acme |
| `BAKS_TLS_MODE` | `internal` | `internal` \| `off` \| `acme` |
| `BAKS_ACME_EMAIL` | _(empty)_ | Agent - Let's Encrypt account email (recommended for acme) |
| `BAKS_MODEL_STUB_DIR` | `examples/model-stub` (auto-discover) | Agent - build context for demo model image |
| `BAKS_AGENT_TOKEN` | _(generated by `baks init`)_ | API + agent - shared secret for `/v1/agent/*` |
| `BAKS_AUTH_REQUIRED` | always on (`false` ignored) | API - Bearer token required for user routes |
| `BAKS_ALLOW_DEV_LOGIN` | `true` (from init; set `false` on exposed VPS) | API - allow non-loopback `dev-login` |
| `BAKS_CORS_ORIGINS` | _(empty; falls back to dashboard URL)_ | API - comma-separated allowed browser origins |
| `BAKS_API_TOKEN` | _(empty)_ | CLI - overrides `~/.config/baks/config.json` token |
| `BAKS_TEAM` | _(empty)_ | CLI - overrides config team (`X-Baks-Team`) |
| `BAKS_CONFIG` | `~/.config/baks/config.json` | CLI - config path |
| `NEXT_PUBLIC_BAKS_API_URL` | `http://127.0.0.1:43122` | Dashboard (display + OAuth start) |
