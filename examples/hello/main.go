package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	greeting := os.Getenv("GREETING")
	if greeting == "" {
		greeting = "Hello from Cloud with Baks"
	}
	replica := os.Getenv("BAKS_REPLICA")
	if replica == "" {
		replica = "1"
	}
	replicas := os.Getenv("BAKS_REPLICAS")
	if replicas == "" {
		replicas = "1"
	}
	hostname, _ := os.Hostname()

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/whoami", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"replica":   replica,
			"replicas":  replicas,
			"hostname":  hostname,
			"greeting":  greeting,
			"app":       os.Getenv("BAKS_APP"),
			"service":   os.Getenv("BAKS_SERVICE"),
		})
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Baks-Replica", replica)
		fmt.Fprintf(w, `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8"/>
  <meta name="viewport" content="width=device-width, initial-scale=1"/>
  <title>Cloud with Baks</title>
  <style>
    :root { color-scheme: light; }
    body {
      margin: 0; min-height: 100vh; display: grid; place-items: center;
      font-family: "Iowan Old Style", "Palatino Linotype", Palatino, serif;
      background:
        radial-gradient(circle at 20%% 20%%, rgba(196,106,27,0.18), transparent 40%%),
        radial-gradient(circle at 80%% 10%%, rgba(31,77,69,0.16), transparent 45%%),
        #eef4f1;
      color: #0d1f1a;
    }
    main { text-align: center; padding: 2rem; }
    h1 { font-size: clamp(2rem, 5vw, 3.4rem); margin: 0 0 0.6rem; letter-spacing: -0.02em; }
    p { margin: 0.35rem 0 0; font-family: ui-monospace, SFMono-Regular, Menlo, monospace; color: #4d635c; }
  </style>
</head>
<body>
  <main>
    <h1>%s</h1>
    <p>served by baks deploy</p>
    <p>replica %s / %s · %s</p>
  </main>
</body>
</html>
`, greeting, replica, replicas, hostname)
	})

	addr := ":" + port
	log.Printf("hello listening on %s (replica %s/%s)", addr, replica, replicas)
	log.Fatal(http.ListenAndServe(addr, mux))
}
