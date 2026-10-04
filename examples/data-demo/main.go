package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type checkResult struct {
	Service string `json:"service"`
	OK      bool   `json:"ok"`
	Detail  string `json:"detail"`
	EnvKey  string `json:"envKey"`
	Present bool   `json:"present"`
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"checks": runChecks(),
			"time":   time.Now().UTC().Format(time.RFC3339),
		})
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		checks := runChecks()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8"/>
  <meta name="viewport" content="width=device-width, initial-scale=1"/>
  <title>Cloud with Baks — data demo</title>
  <style>
    :root { color-scheme: light; }
    body {
      margin: 0; min-height: 100vh;
      font-family: "Iowan Old Style", "Palatino Linotype", Palatino, serif;
      background:
        radial-gradient(circle at 15%% 25%%, rgba(196,106,27,0.16), transparent 42%%),
        radial-gradient(circle at 85%% 15%%, rgba(31,77,69,0.18), transparent 48%%),
        #eef4f1;
      color: #0d1f1a;
    }
    main { max-width: 40rem; margin: 0 auto; padding: 3rem 1.5rem; }
    h1 { font-size: clamp(1.8rem, 4vw, 2.6rem); margin: 0 0 0.4rem; letter-spacing: -0.02em; }
    .sub { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; color: #4d635c; margin: 0 0 2rem; }
    .card {
      border: 1px solid rgba(13,31,26,0.12); border-radius: 12px;
      background: rgba(255,255,255,0.72); padding: 1rem 1.15rem; margin-bottom: 0.85rem;
    }
    .row { display: flex; justify-content: space-between; gap: 1rem; align-items: baseline; }
    .ok { color: #1f4d45; font-weight: 600; }
    .bad { color: #9a3412; font-weight: 600; }
    .muted { color: #5c746c; font-family: ui-monospace, Menlo, monospace; font-size: 0.85rem; }
    code { font-family: ui-monospace, Menlo, monospace; font-size: 0.8rem; }
  </style>
</head>
<body>
  <main>
    <h1>Cloud with Baks</h1>
    <p class="sub">data demo — attached Postgres / Redis addons</p>
`)
		for _, c := range checks {
			cls := "bad"
			label := "missing"
			if c.OK {
				cls = "ok"
				label = "connected"
			} else if c.Present {
				label = "error"
			}
			fmt.Fprintf(w, `
    <div class="card">
      <div class="row">
        <strong>%s</strong>
        <span class="%s">%s</span>
      </div>
      <p class="muted" style="margin:0.55rem 0 0">env <code>%s</code></p>
      <p class="muted" style="margin:0.35rem 0 0">%s</p>
    </div>`, c.Service, cls, label, c.EnvKey, htmlEscape(c.Detail))
		}
		fmt.Fprint(w, `
  </main>
</body>
</html>`)
	})

	addr := ":" + port
	log.Printf("data-demo listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func runChecks() []checkResult {
	return []checkResult{checkPostgres(), checkRedis()}
}

func checkPostgres() checkResult {
	raw := os.Getenv("DATABASE_URL")
	res := checkResult{Service: "Postgres", EnvKey: "DATABASE_URL", Present: raw != ""}
	if raw == "" {
		res.Detail = "DATABASE_URL not set — attach a postgres addon"
		return res
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, raw)
	if err != nil {
		res.Detail = "connect failed: " + err.Error()
		return res
	}
	defer conn.Close(ctx)
	var n int
	if err := conn.QueryRow(ctx, "select 1").Scan(&n); err != nil {
		res.Detail = "query failed: " + err.Error()
		return res
	}
	res.OK = true
	res.Detail = fmt.Sprintf("SELECT 1 → %d via %s", n, redactURL(raw))
	return res
}

func checkRedis() checkResult {
	raw := os.Getenv("REDIS_URL")
	res := checkResult{Service: "Redis", EnvKey: "REDIS_URL", Present: raw != ""}
	if raw == "" {
		res.Detail = "REDIS_URL not set — attach a redis addon"
		return res
	}
	host, pass, err := parseRedisURL(raw)
	if err != nil {
		res.Detail = err.Error()
		return res
	}
	conn, err := net.DialTimeout("tcp", host, 3*time.Second)
	if err != nil {
		res.Detail = "dial failed: " + err.Error()
		return res
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	if pass != "" {
		fmt.Fprintf(conn, "*2\r\n$4\r\nAUTH\r\n$%d\r\n%s\r\n", len(pass), pass)
		buf := make([]byte, 64)
		n, _ := conn.Read(buf)
		if !strings.HasPrefix(string(buf[:n]), "+OK") {
			res.Detail = "AUTH failed: " + strings.TrimSpace(string(buf[:n]))
			return res
		}
	}
	_, _ = conn.Write([]byte("*1\r\n$4\r\nPING\r\n"))
	buf := make([]byte, 64)
	n, err := conn.Read(buf)
	if err != nil {
		res.Detail = "PING failed: " + err.Error()
		return res
	}
	if !strings.Contains(string(buf[:n]), "PONG") {
		res.Detail = "unexpected: " + strings.TrimSpace(string(buf[:n]))
		return res
	}
	res.OK = true
	res.Detail = "PONG via " + redactURL(raw)
	return res
}

func parseRedisURL(raw string) (host, password string, err error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", "", err
	}
	host = u.Host
	if host == "" {
		return "", "", fmt.Errorf("REDIS_URL missing host")
	}
	if !strings.Contains(host, ":") {
		host += ":6379"
	}
	if u.User != nil {
		password, _ = u.User.Password()
	}
	return host, password, nil
}

func redactURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "(url)"
	}
	if u.User != nil {
		user := u.User.Username()
		if _, ok := u.User.Password(); ok {
			u.User = url.UserPassword(user, "****")
		}
	}
	return u.String()
}

func htmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}
