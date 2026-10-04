package apiserver

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
)

func (s *Server) registerSecretRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/apps/{id}/secrets", s.handleListSecrets)
	mux.HandleFunc("POST /v1/apps/{id}/secrets", s.handleSetSecret)
	mux.HandleFunc("PUT /v1/apps/{id}/secrets", s.handleSetSecret)
	mux.HandleFunc("GET /v1/apps/{id}/secrets/{key}", s.handleRevealSecret)
	mux.HandleFunc("DELETE /v1/apps/{id}/secrets/{key}", s.handleUnsetSecret)
}

// mergeRuntimeEnv applies: user env → encrypted secrets → addon URLs (addons win).
func (s *Server) mergeRuntimeEnv(appID string, env map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range env {
		out[k] = v
	}
	secretEnv, err := s.Store.SecretEnvForApp(appID)
	if err == nil {
		for k, v := range secretEnv {
			out[k] = v
		}
	}
	return s.mergeAddonEnv(appID, out)
}

func (s *Server) handleListSecrets(w http.ResponseWriter, r *http.Request) {
	app, _ := s.resolveAppForAuth(w, r, r.PathValue("id"))
	if app == nil {
		return
	}
	secrets, err := s.Store.ListSecrets(app.ID)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "app not found" {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"secrets": secrets,
		"note":    "Values are masked. Use GET …/secrets/{key} to reveal (audited). Plaintext is never stored.",
	})
}

func (s *Server) handleSetSecret(w http.ResponseWriter, r *http.Request) {
	appAuth, auth := s.resolveAppForAuth(w, r, r.PathValue("id"))
	if appAuth == nil {
		return
	}
	_ = auth
	var req struct {
		Key     string `json:"key"`
		Value   string `json:"value"`
		Restart *bool  `json:"restart"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	sec, err := s.Store.SetSecret(appAuth.ID, req.Key, req.Value)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "app not found" {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}

	resp := map[string]any{
		"secret": sec,
		"note":   "Encrypted at rest. Injected into containers on the next deploy/restart.",
	}

	doRestart := true
	if req.Restart != nil {
		doRestart = *req.Restart
	}
	if doRestart && appAuth.Image != "" {
		env := s.mergeAddonEnv(appAuth.ID, appAuth.Env) // secrets merged at job claim
		if d, _, err := s.Store.CreateRestart(appAuth.ID, env); err == nil {
			resp["restart"] = d
			resp["note"] = "Encrypted and stored. Restart queued so the running app picks up " + sec.Key
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleRevealSecret(w http.ResponseWriter, r *http.Request) {
	app, auth := s.resolveAppForAuth(w, r, r.PathValue("id"))
	if app == nil {
		return
	}
	actor := r.Header.Get("X-Baks-Actor")
	if actor == "" && auth != nil && auth.User != nil {
		actor = auth.User.Email
	}
	if actor == "" {
		actor = "api"
	}
	plain, meta, err := s.Store.RevealSecret(app.ID, r.PathValue("key"), actor)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	log.Printf("secret reveal audited app=%s key=%s actor=%s", meta.AppID, meta.Key, actor)
	writeJSON(w, http.StatusOK, map[string]any{
		"appId":     meta.AppID,
		"key":       meta.Key,
		"value":     plain,
		"valueMask": meta.ValueMask,
		"createdAt": meta.CreatedAt,
		"updatedAt": meta.UpdatedAt,
		"note":      "Reveal audited. Prefer injecting the secret into the app container.",
	})
}

func (s *Server) handleUnsetSecret(w http.ResponseWriter, r *http.Request) {
	app, _ := s.resolveAppForAuth(w, r, r.PathValue("id"))
	if app == nil {
		return
	}
	restart := true
	if r.URL.Query().Get("restart") == "false" {
		restart = false
	}
	key := r.PathValue("key")
	if err := s.Store.UnsetSecret(app.ID, key); err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	resp := map[string]any{"unset": true, "key": key}
	if restart && app.Image != "" {
		env := s.mergeAddonEnv(app.ID, app.Env)
		delete(env, key)
		if d, _, err := s.Store.CreateRestart(app.ID, env); err == nil {
			resp["restart"] = d
		}
	}
	writeJSON(w, http.StatusOK, resp)
}
