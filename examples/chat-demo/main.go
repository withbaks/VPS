package main

import (
	"bytes"
	"encoding/json"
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
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/api/status", handleStatus)
	mux.HandleFunc("/api/chat", handleChat)
	mux.HandleFunc("/", handleHome)
	log.Printf("chat-demo listening on :%s (MODEL_URL=%s)", port, envOr("MODEL_URL", "(unset)"))
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func envOr(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func modelBase() string {
	return strings.TrimRight(strings.TrimSpace(os.Getenv("MODEL_URL")), "/")
}

func handleStatus(w http.ResponseWriter, r *http.Request) {
	base := modelBase()
	out := map[string]any{
		"modelUrlSet": base != "",
		"modelUrl":    base,
		"time":        time.Now().UTC().Format(time.RFC3339),
	}
	if base == "" {
		out["ok"] = false
		out["detail"] = "MODEL_URL not injected — attach a model service to this app"
		writeJSON(w, out)
		return
	}
	resp, err := http.Get(base + "/health")
	if err != nil {
		out["ok"] = false
		out["detail"] = err.Error()
		writeJSON(w, out)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 256))
	out["ok"] = resp.StatusCode == 200
	out["detail"] = strings.TrimSpace(string(body))
	out["healthStatus"] = resp.StatusCode
	writeJSON(w, out)
}

func handleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	base := modelBase()
	if base == "" {
		writeJSONStatus(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": "MODEL_URL is not set — create a model and attach it to this app",
		})
		return
	}
	var req struct {
		Message string `json:"message"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req)
	msg := strings.TrimSpace(req.Message)
	if msg == "" {
		msg = "Say hello from Cloud with Baks"
	}
	payload, _ := json.Marshal(map[string]any{
		"model": "baks-demo-tiny",
		"messages": []map[string]string{
			{"role": "user", "content": msg},
		},
	})
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Post(base+"/v1/chat/completions", "application/json", bytes.NewReader(payload))
	if err != nil {
		writeJSONStatus(w, http.StatusBadGateway, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		writeJSONStatus(w, http.StatusBadGateway, map[string]any{
			"ok":     false,
			"error":  fmt.Sprintf("model returned %s", resp.Status),
			"body":   string(raw),
			"target": base + "/v1/chat/completions",
		})
		return
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Model string `json:"model"`
	}
	_ = json.Unmarshal(raw, &parsed)
	reply := ""
	if len(parsed.Choices) > 0 {
		reply = parsed.Choices[0].Message.Content
	}
	writeJSON(w, map[string]any{
		"ok":      true,
		"message": msg,
		"reply":   reply,
		"model":   parsed.Model,
		"modelUrl": base,
	})
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	base := modelBase()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8"/>
  <meta name="viewport" content="width=device-width, initial-scale=1"/>
  <title>Cloud with Baks — chat demo</title>
  <style>
    :root { color-scheme: light; }
    body {
      margin: 0; min-height: 100vh;
      font-family: "Iowan Old Style", "Palatino Linotype", Palatino, serif;
      background:
        radial-gradient(circle at 12%% 20%%, rgba(31,77,69,0.18), transparent 45%%),
        radial-gradient(circle at 88%% 10%%, rgba(196,106,27,0.14), transparent 40%%),
        #eef4f1;
      color: #0d1f1a;
    }
    main { max-width: 40rem; margin: 0 auto; padding: 3rem 1.5rem; }
    h1 { font-size: clamp(1.8rem, 4vw, 2.6rem); margin: 0 0 0.35rem; letter-spacing: -0.02em; }
    .sub { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; color: #4d635c; margin: 0 0 1.5rem; font-size: 0.85rem; }
    .panel {
      border: 1px solid rgba(13,31,26,0.12); border-radius: 12px;
      background: rgba(255,255,255,0.75); padding: 1rem 1.15rem;
    }
    label { display:block; font-size: 0.85rem; margin-bottom: 0.4rem; color: #3d554e; }
    textarea {
      width: 100%%; min-height: 5.5rem; box-sizing: border-box;
      border: 1px solid rgba(13,31,26,0.18); border-radius: 8px;
      padding: 0.75rem; font: inherit; resize: vertical; background: #fff;
    }
    button {
      margin-top: 0.75rem; border: 0; border-radius: 8px;
      background: #1f4d45; color: #f4faf7; padding: 0.65rem 1.1rem;
      font: inherit; cursor: pointer;
    }
    button:disabled { opacity: 0.55; cursor: wait; }
    #out {
      margin-top: 1rem; white-space: pre-wrap; font-family: ui-monospace, Menlo, monospace;
      font-size: 0.85rem; color: #1a2e28; min-height: 3rem;
    }
    .ok { color: #1f4d45; } .bad { color: #9a3412; }
  </style>
</head>
<body>
  <main>
    <h1>Cloud with Baks</h1>
    <p class="sub">chat-demo · MODEL_URL=%s</p>
    <div class="panel">
      <label for="msg">Message</label>
      <textarea id="msg">What can this hosted model do?</textarea>
      <button id="send" type="button">Send chat completion</button>
      <div id="out">Checking model…</div>
    </div>
  </main>
  <script>
    const out = document.getElementById('out');
    const send = document.getElementById('send');
    async function refreshStatus() {
      try {
        const r = await fetch('/api/status');
        const j = await r.json();
        out.className = j.ok ? 'ok' : 'bad';
        out.textContent = j.ok
          ? 'Model reachable at ' + (j.modelUrl || '') + ' · ' + (j.detail || 'ok')
          : 'Model not ready: ' + (j.detail || 'unknown');
      } catch (e) {
        out.className = 'bad';
        out.textContent = String(e);
      }
    }
    send.addEventListener('click', async () => {
      send.disabled = true;
      out.className = '';
      out.textContent = 'Calling MODEL_URL /v1/chat/completions…';
      try {
        const r = await fetch('/api/chat', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ message: document.getElementById('msg').value }),
        });
        const j = await r.json();
        out.className = j.ok ? 'ok' : 'bad';
        out.textContent = j.ok ? (j.reply || JSON.stringify(j, null, 2)) : (j.error || JSON.stringify(j, null, 2));
      } catch (e) {
        out.className = 'bad';
        out.textContent = String(e);
      } finally {
        send.disabled = false;
      }
    });
    refreshStatus();
  </script>
</body>
</html>`, htmlEscape(base))
}

func htmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	if s == "" {
		return "(unset — attach a model)"
	}
	return r.Replace(s)
}

func writeJSON(w http.ResponseWriter, v any) {
	writeJSONStatus(w, http.StatusOK, v)
}

func writeJSONStatus(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
