package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/cloudwithbaks/baks/internal/agent"
	"github.com/cloudwithbaks/baks/internal/paths"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "version", "--version", "-v":
			fmt.Printf("baks-agent %s\n", agent.Version)
			return
		case "help", "--help", "-h":
			printUsage()
			return
		}
	}

	proxyPort := 43180
	if v := os.Getenv("BAKS_PROXY_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			proxyPort = p
		}
	}
	httpPort := 0
	if v := os.Getenv("BAKS_HTTP_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			httpPort = p
		}
	}

	cfg := agent.Config{
		APIURL:       envOr("BAKS_API_URL", "http://127.0.0.1:43122"),
		AgentID:      envOr("BAKS_AGENT_ID", "agent_local"),
		AgentToken:   strings.TrimSpace(os.Getenv("BAKS_AGENT_TOKEN")),
		WorkDir:      envOr("BAKS_AGENT_HOME", paths.DefaultAgentHome()),
		Registry:     envOr("BAKS_REGISTRY", "127.0.0.1:43125"),
		ProxyPort:    proxyPort,
		HTTPPort:     httpPort,
		BaseDomain:   envOr("BAKS_BASE_DOMAIN", "localhost"),
		TLSMode:      envOr("BAKS_TLS_MODE", "internal"),
		ListenAddr:   envOr("BAKS_AGENT_ADDR", ":43123"),
		PollInterval: 2 * time.Second,
	}

	if cfg.AgentToken == "" {
		fmt.Fprintf(os.Stderr, "warning: BAKS_AGENT_TOKEN unset — control plane will reject agent calls (run baks init)\n")
	}

	if err := agent.Run(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "agent error: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Print(`baks-agent — Cloud with Baks VPS daemon

Usage:
  baks-agent
  baks-agent version

Connects to the control plane, claims deploy/rollback jobs, builds with Docker
BuildKit, pushes to a local registry, runs containers with --restart unless-stopped,
publishes HTTPS URLs via Caddy (internal CA by default), and exposes container logs
over a local HTTP port.

Environment:
  BAKS_API_URL       Control plane URL (default http://127.0.0.1:43122)
  BAKS_AGENT_TOKEN   Shared secret for /v1/agent/* (required; from baks init)
  BAKS_AGENT_ID      Agent id (default agent_local)
  BAKS_AGENT_HOME    Work directory (default ~/.local/share/baks/agent)
  BAKS_AGENT_ADDR    Local log HTTP listen addr (default :43123)
  BAKS_REGISTRY      Local registry host:port (default 127.0.0.1:43125)
  BAKS_PROXY_PORT    Caddy HTTPS listen port (default 43180)
  BAKS_HTTP_PORT     Optional HTTP port when TLS on (default proxy+1)
  BAKS_BASE_DOMAIN   Base domain for apps (default localhost)
  BAKS_TLS_MODE      internal | off | acme (default internal)
`)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
