#!/usr/bin/env bash
# Cloud with Baks — one-command install / bootstrap for a fresh VPS or laptop.
# Usage:  ./scripts/install.sh [--skip-web] [--force] […]
#         make bootstrap
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

echo "Cloud with Baks — install"
echo "  root: $ROOT"
echo

need() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "error: missing required tool: $1" >&2
    echo "  $2" >&2
    exit 1
  fi
}

need go "Install Go 1.22+ from https://go.dev/dl/"
need git "apt install git"

if ! command -v docker >/dev/null 2>&1; then
  echo "Docker not found. On Ubuntu/Debian you can install with:"
  echo "  sudo apt-get update && sudo apt-get install -y docker.io docker-compose-v2"
  echo "  sudo usermod -aG docker \"\$USER\"   # then re-login, or use sudo"
  echo
  if [[ "${BAKS_INSTALL_DOCKER:-}" == "1" ]]; then
    echo "BAKS_INSTALL_DOCKER=1 — attempting apt install…"
    sudo apt-get update
    sudo DEBIAN_FRONTEND=noninteractive apt-get install -y docker.io docker-compose-v2 curl ca-certificates
    # buildx plugin (optional but recommended)
    mkdir -p "$HOME/.docker/cli-plugins"
    ARCH="$(uname -m)"
    case "$ARCH" in
      x86_64|amd64) BX_ARCH=amd64 ;;
      aarch64|arm64) BX_ARCH=arm64 ;;
      *) BX_ARCH=amd64 ;;
    esac
    curl -fsSL "https://github.com/docker/buildx/releases/download/v0.19.3/buildx-v0.19.3.linux-${BX_ARCH}" \
      -o "$HOME/.docker/cli-plugins/docker-buildx"
    chmod +x "$HOME/.docker/cli-plugins/docker-buildx"
  else
    echo "Re-run after installing Docker, or set BAKS_INSTALL_DOCKER=1 to auto-install on apt systems."
    exit 1
  fi
fi

if ! command -v caddy >/dev/null 2>&1; then
  echo "Caddy not found on PATH."
  if [[ "${BAKS_INSTALL_CADDY:-}" == "1" ]]; then
    echo "BAKS_INSTALL_CADDY=1 — installing Caddy via apt…"
    sudo apt-get update
    sudo DEBIAN_FRONTEND=noninteractive apt-get install -y debian-keyring debian-archive-keyring apt-transport-https curl
    curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
    curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list >/dev/null
    sudo apt-get update
    sudo DEBIAN_FRONTEND=noninteractive apt-get install -y caddy
    # package may enable systemd unit that binds :80 — stop if no systemd / conflict
    sudo systemctl stop caddy 2>/dev/null || true
    sudo systemctl disable caddy 2>/dev/null || true
  else
    echo "Install Caddy (https://caddyserver.com/docs/install) or set BAKS_INSTALL_CADDY=1"
    echo "Continuing — baks doctor will fail the caddy check until it is installed."
  fi
fi

echo "Building CLI…"
mkdir -p bin
go build -o bin/baks ./cmd/baks

echo
echo "Running pre-flight doctor (expect failures before bootstrap)…"
set +e
./bin/baks doctor
DOC_RC=$?
set -e
echo

echo "Bootstrapping…"
./bin/baks init "$@"

echo
echo "Install complete. CLI: $ROOT/bin/baks"
echo "Put bin/ on your PATH, or invoke it directly."
exit 0
