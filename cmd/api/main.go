package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/cloudwithbaks/baks/internal/apiserver"
	"github.com/cloudwithbaks/baks/internal/paths"
	"github.com/cloudwithbaks/baks/internal/secretdata"
	"github.com/cloudwithbaks/baks/internal/store"
)

func main() {
	addr := envOr("BAKS_API_ADDR", ":43122")
	baseDomain := envOr("BAKS_BASE_DOMAIN", "localhost")
	tlsMode := envOr("BAKS_TLS_MODE", "internal")
	proxyPort := 43180
	if v := os.Getenv("BAKS_PROXY_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			proxyPort = p
		}
	}
	dbURL := envOr("BAKS_DATABASE_URL", envOr("DATABASE_URL", "postgres://baks:baks@127.0.0.1:43132/baks?sslmode=disable"))
	dataDir := envOr("BAKS_DATA_DIR", paths.DefaultAPIDataDir())

	st, err := store.Open(dbURL, dataDir)
	if err != nil {
		log.Fatalf("postgres store: %v\nIs Postgres up? Try: docker compose up -d postgres", err)
	}
	defer st.Close()

	box, err := secretdata.Open(dataDir)
	if err != nil {
		log.Fatalf("secrets key: %v", err)
	}
	st.SetSecretBox(box)
	switch box.Source {
	case "env":
		log.Printf("secrets: AES-256-GCM via %s", secretdata.EnvKey)
	case "file":
		log.Printf("secrets: AES-256-GCM key file %s (set %s to override)", box.Path, secretdata.EnvKey)
	case "generated":
		log.Printf("secrets: generated AES-256-GCM key at %s — set %s for production", box.Path, secretdata.EnvKey)
	}

	srv := apiserver.New(st, baseDomain, proxyPort, tlsMode)
	srv.GitHub = apiserver.GitHubConfig{
		ClientID:     os.Getenv("BAKS_GITHUB_CLIENT_ID"),
		ClientSecret: os.Getenv("BAKS_GITHUB_CLIENT_SECRET"),
		RedirectURL:  envOr("BAKS_GITHUB_REDIRECT_URL", "http://127.0.0.1:43122/v1/github/oauth/callback"),
		PublicURL:    envOr("BAKS_PUBLIC_URL", "http://127.0.0.1:43122"),
		FixtureSrc:   envOr("BAKS_FIXTURE_SRC", "examples/hello"),
		DataDir:      dataDir,
		DashboardURL: envOr("BAKS_DASHBOARD_URL", "http://127.0.0.1:43121"),
	}

	scheme := "https"
	if strings.EqualFold(tlsMode, "off") {
		scheme = "http"
	}
	log.Printf("Cloud with Baks API listening on %s", addr)
	log.Printf("store: postgres (%s)", redactDB(dbURL))
	log.Printf("data dir: %s", dataDir)
	log.Printf("TLS mode: %s", normalizeTLS(tlsMode))
	log.Printf("App URLs will look like %s://<slug>.%s:%d", scheme, baseDomain, proxyPort)
	if srv.HTTPPort > 0 && scheme == "https" {
		log.Printf("App HTTP demo URLs: http://<slug>.%s:%d (no cert warning)", baseDomain, srv.HTTPPort)
	}
	if srv.GitHub.ClientID != "" {
		log.Printf("GitHub OAuth: configured (redirect %s)", srv.GitHub.RedirectURL)
	} else {
		log.Printf("GitHub OAuth: not configured — use PAT or fixture (dev) connect")
	}
	log.Printf("GitHub webhook: %s/v1/webhooks/github", strings.TrimRight(srv.GitHub.PublicURL, "/"))

	if err := http.ListenAndServe(addr, srv.Handler()); err != nil {
		log.Fatal(err)
	}
}

func normalizeTLS(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "off", "http", "disabled", "none":
		return "off"
	case "acme", "letsencrypt", "le":
		return "acme"
	default:
		return "internal"
	}
}

func redactDB(u string) string {
	// postgres://user:pass@host/db → postgres://user@host/db
	if i := indexOf(u, "://"); i >= 0 {
		rest := u[i+3:]
		if at := indexOf(rest, "@"); at >= 0 {
			userinfo := rest[:at]
			if c := indexOf(userinfo, ":"); c >= 0 {
				return u[:i+3] + userinfo[:c] + "@" + rest[at+1:]
			}
		}
	}
	return u
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
