package main

import (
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

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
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
    p { margin: 0; font-family: ui-monospace, SFMono-Regular, Menlo, monospace; color: #4d635c; }
  </style>
</head>
<body>
  <main>
    <h1>%s</h1>
    <p>served by baks deploy</p>
  </main>
</body>
</html>
`, greeting)
	})

	addr := ":" + port
	log.Printf("hello listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
