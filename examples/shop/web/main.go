package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	// Private Docker DNS name injected by the agent (API_URL=http://api:8080).
	apiURL := os.Getenv("API_URL")
	if apiURL == "" {
		apiURL = "http://api:8080"
	}
	apiURL = strings.TrimRight(apiURL, "/")

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("ok"))
	})

	// Browser hits the public web service; web proxies to private API over baks-net.
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		target := apiURL + r.URL.Path
		if r.URL.RawQuery != "" {
			target += "?" + r.URL.RawQuery
		}
		req, err := http.NewRequestWithContext(r.Context(), r.Method, target, r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		req.Header = r.Header.Clone()
		client := &http.Client{Timeout: 8 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			http.Error(w, "api unreachable via private DNS: "+err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		for k, vals := range resp.Header {
			for _, v := range vals {
				w.Header().Add(k, v)
			}
		}
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8"/>
  <meta name="viewport" content="width=device-width, initial-scale=1"/>
  <title>Cloud with Baks — Shop</title>
  <link rel="preconnect" href="https://fonts.googleapis.com"/>
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin/>
  <link href="https://fonts.googleapis.com/css2?family=Fraunces:opsz,wght@9..144,600;9..144,700&family=IBM+Plex+Mono:wght@400;500&display=swap" rel="stylesheet"/>
  <style>
    :root {
      --ink: #14231c;
      --moss: #1f4d45;
      --signal: #c46a1b;
      --fog: #e8f1ec;
      --card: rgba(255,255,255,0.72);
    }
    * { box-sizing: border-box; }
    body {
      margin: 0; min-height: 100vh; color: var(--ink);
      font-family: "IBM Plex Mono", ui-monospace, monospace;
      background:
        radial-gradient(ellipse 80%% 60%% at 10%% 0%%, rgba(196,106,27,0.22), transparent 55%%),
        radial-gradient(ellipse 70%% 50%% at 90%% 20%%, rgba(31,77,69,0.2), transparent 50%%),
        linear-gradient(165deg, #f3faf6 0%%, #dfece6 45%%, #c9ddd4 100%%);
    }
    main {
      max-width: 40rem; margin: 0 auto; padding: 12vh 1.5rem 4rem;
      animation: rise 0.7s ease-out both;
    }
    @keyframes rise {
      from { opacity: 0; transform: translateY(12px); }
      to { opacity: 1; transform: none; }
    }
    .brand {
      font-family: Fraunces, Georgia, serif;
      font-size: clamp(2.4rem, 7vw, 3.6rem);
      font-weight: 700; letter-spacing: -0.03em; line-height: 1.05;
      margin: 0 0 0.75rem;
    }
    .brand span { color: var(--moss); }
    .lede { margin: 0 0 1.75rem; color: #3d5a50; font-size: 0.95rem; line-height: 1.55; max-width: 32rem; }
    .panel {
      background: var(--card); backdrop-filter: blur(8px);
      border: 1px solid rgba(31,77,69,0.18); border-radius: 14px; padding: 1.25rem 1.35rem;
      box-shadow: 0 18px 40px rgba(20,35,28,0.08);
      animation: rise 0.8s 0.12s ease-out both;
    }
    button {
      appearance: none; border: 0; cursor: pointer;
      background: var(--signal); color: #fff; font: inherit; font-weight: 500;
      padding: 0.65rem 1rem; border-radius: 8px;
      transition: transform 0.15s ease, filter 0.15s ease;
    }
    button:hover { filter: brightness(1.05); transform: translateY(-1px); }
    button:active { transform: none; }
    pre {
      margin: 1rem 0 0; padding: 0.9rem 1rem; border-radius: 8px;
      background: #12201b; color: #d7efe4; font-size: 0.8rem; line-height: 1.45;
      overflow-x: auto; min-height: 5.5rem; white-space: pre-wrap;
    }
    .meta { margin-top: 1rem; font-size: 0.75rem; color: #5a7268; animation: rise 0.8s 0.22s ease-out both; }
    .meta code { color: var(--moss); }
  </style>
</head>
<body>
  <main>
    <h1 class="brand">Cloud with <span>Baks</span></h1>
    <p class="lede">Multi-service demo: this public web process proxies to a private <code>api</code> container over Docker DNS on <code>baks-net</code>.</p>
    <div class="panel">
      <button type="button" id="ping">Call /api/hello via web → api</button>
      <pre id="out">Waiting…</pre>
    </div>
    <p class="meta">Upstream: <code>%s</code></p>
  </main>
  <script>
    const out = document.getElementById("out");
    async function ping() {
      out.textContent = "Fetching…";
      try {
        const res = await fetch("/api/hello");
        const text = await res.text();
        out.textContent = res.status + "\\n" + text;
      } catch (err) {
        out.textContent = String(err);
      }
    }
    document.getElementById("ping").addEventListener("click", ping);
    ping();
  </script>
</body>
</html>
`, apiURL)
	})

	addr := ":" + port
	log.Printf("shop-web listening on %s (API_URL=%s)", addr, apiURL)
	log.Fatal(http.ListenAndServe(addr, mux))
}
