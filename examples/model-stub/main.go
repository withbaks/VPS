package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

// Tiny OpenAI-compatible inference stub for Cloud with Baks demos.
// Honest about being a demo — no real weights. Swap the managed model
// image for Ollama / vLLM when you want production models on GPU/CPU.

const modelID = "baks-demo-tiny"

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
	mux.HandleFunc("/v1/models", handleModels)
	mux.HandleFunc("/v1/chat/completions", handleChat)
	mux.HandleFunc("/v1/completions", handleCompletions)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"service": "baks-model-stub",
			"model":   modelID,
			"note":    "Demo OpenAI-compatible stub — not a real LLM. Use for platform wiring; run Ollama/vLLM for production weights.",
			"endpoints": []string{
				"/health",
				"/v1/models",
				"/v1/chat/completions",
				"/v1/completions",
			},
		})
	})
	log.Printf("baks model stub listening on :%s (model=%s)", port, modelID)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func handleModels(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"object": "list",
		"data": []map[string]any{
			{
				"id":       modelID,
				"object":   "model",
				"created":  1700000000,
				"owned_by": "cloudwithbaks",
			},
		},
	})
}

func handleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	var req struct {
		Model    string `json:"model"`
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}
	_ = json.Unmarshal(body, &req)
	user := ""
	for i := len(req.Messages) - 1; i >= 0; i-- {
		if req.Messages[i].Role == "user" {
			user = strings.TrimSpace(req.Messages[i].Content)
			break
		}
	}
	if user == "" {
		user = "(empty)"
	}
	reply := fmt.Sprintf(
		"Cloud with Baks demo model (%s): I received %q. This is a lightweight OpenAI-compatible stub running on your VPS — not a full-weight LLM. Attach MODEL_URL to apps the same way you attach DATABASE_URL.",
		modelID, truncate(user, 180),
	)
	model := req.Model
	if model == "" {
		model = modelID
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"id":      fmt.Sprintf("chatcmpl-%d", time.Now().UnixNano()),
		"object":  "chat.completion",
		"created": time.Now().Unix(),
		"model":   model,
		"choices": []map[string]any{
			{
				"index": 0,
				"message": map[string]string{
					"role":    "assistant",
					"content": reply,
				},
				"finish_reason": "stop",
			},
		},
		"usage": map[string]int{"prompt_tokens": 8, "completion_tokens": 32, "total_tokens": 40},
	})
}

func handleCompletions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	var req struct {
		Model  string `json:"model"`
		Prompt any    `json:"prompt"`
	}
	_ = json.Unmarshal(body, &req)
	prompt := fmt.Sprint(req.Prompt)
	model := req.Model
	if model == "" {
		model = modelID
	}
	text := fmt.Sprintf("[%s completion] %s → hosted on Cloud with Baks", modelID, truncate(strings.TrimSpace(prompt), 120))
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"id":      fmt.Sprintf("cmpl-%d", time.Now().UnixNano()),
		"object":  "text_completion",
		"created": time.Now().Unix(),
		"model":   model,
		"choices": []map[string]any{
			{"text": text, "index": 0, "finish_reason": "stop"},
		},
	})
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
