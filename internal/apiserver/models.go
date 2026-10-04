package apiserver

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/cloudwithbaks/baks/internal/store"
)

func (s *Server) registerModelRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/models", s.handleListModels)
	mux.HandleFunc("POST /v1/models", s.handleCreateModel)
	mux.HandleFunc("GET /v1/models/{id}", s.handleGetModel)
	mux.HandleFunc("DELETE /v1/models/{id}", s.handleStopModel)
	mux.HandleFunc("GET /v1/apps/{id}/models", s.handleListAppModels)
	mux.HandleFunc("POST /v1/apps/{id}/models", s.handleAttachModel)
	mux.HandleFunc("DELETE /v1/apps/{id}/models/{modelId}", s.handleDetachModel)
}

func (s *Server) modelPublic(a *store.Addon) map[string]any {
	m := a.PublicWithURL()
	m["endpointInternal"] = a.ConnectionURL()
	m["endpointHost"] = a.HostEndpoint()
	m["endpointPublic"] = s.AppURL(store.ModelRouteSlug(a.Slug))
	m["envKey"] = store.DefaultEnvKey(store.AddonTypeModel)
	m["demo"] = true
	m["note"] = "Demo OpenAI-compatible stub (CPU-friendly). Swap image for Ollama/vLLM when you have GPU or want real weights."
	return m
}

func (s *Server) handleListModels(w http.ResponseWriter, r *http.Request) {
	auth := s.requireTeam(w, r)
	if auth == nil {
		return
	}
	addons, err := s.Store.ListAddonsByTeam(auth.Team.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	out := make([]map[string]any, 0)
	for i := range addons {
		if !store.IsModelType(addons[i].Type) {
			continue
		}
		out = append(out, s.modelPublic(&addons[i]))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"models": out,
		"team":   auth.Team.Slug,
		"note":   "Managed OSS model services on the VPS. Attach to inject MODEL_URL into apps.",
	})
}

func (s *Server) handleCreateModel(w http.ResponseWriter, r *http.Request) {
	auth := s.requireTeam(w, r)
	if auth == nil {
		return
	}
	var req struct {
		Name string `json:"name"`
		Type string `json:"type"` // optional; defaults to model
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = "model"
	}
	typ := strings.TrimSpace(req.Type)
	if typ == "" {
		typ = store.AddonTypeModel
	}
	a, err := s.Store.CreateAddon(name, typ, auth.Team.ID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if !store.IsModelType(a.Type) {
		// Should not happen; destroy mis-typed create.
		_, _ = s.Store.MarkAddonDestroying(a.ID)
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "type must resolve to model"})
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{
		"model": s.modelPublic(a),
		"note":  "Agent will build/start the demo model stub on baks-net and publish a public HTTPS route.",
	})
}

func (s *Server) handleGetModel(w http.ResponseWriter, r *http.Request) {
	a, _ := s.resolveAddonForAuth(w, r, r.PathValue("id"))
	if a == nil || !store.IsModelType(a.Type) {
		if a == nil {
			return
		}
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "model not found"})
		return
	}
	writeJSON(w, http.StatusOK, s.modelPublic(a))
}

func (s *Server) handleStopModel(w http.ResponseWriter, r *http.Request) {
	a, _ := s.resolveAddonForAuth(w, r, r.PathValue("id"))
	if a == nil || !store.IsModelType(a.Type) {
		if a == nil {
			return
		}
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "model not found"})
		return
	}
	stopped, err := s.Store.MarkAddonDestroying(a.ID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{
		"model": s.modelPublic(stopped),
		"note":  "Model detached from apps; agent will stop the container and remove the public route.",
	})
}

func (s *Server) handleListAppModels(w http.ResponseWriter, r *http.Request) {
	app, _ := s.resolveAppForAuth(w, r, r.PathValue("id"))
	if app == nil {
		return
	}
	atts, err := s.Store.ListAppAddons(app.ID)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "app not found" {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	items := make([]map[string]any, 0)
	for _, att := range atts {
		full, ok := s.Store.GetAddon(att.AddonID)
		if !ok || !store.IsModelType(full.Type) {
			continue
		}
		items = append(items, map[string]any{
			"appId":     att.AppID,
			"modelId":   att.AddonID,
			"envKey":    att.EnvKey,
			"createdAt": att.CreatedAt,
			"model":     s.modelPublic(full),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"models": items})
}

func (s *Server) handleAttachModel(w http.ResponseWriter, r *http.Request) {
	app, auth := s.resolveAppForAuth(w, r, r.PathValue("id"))
	if app == nil {
		return
	}
	var req struct {
		ModelID string `json:"modelId"`
		Model   string `json:"model"`
		EnvKey  string `json:"envKey"`
		Restart *bool  `json:"restart"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	ref := req.ModelID
	if ref == "" {
		ref = req.Model
	}
	if ref == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "modelId required"})
		return
	}
	addon, ok := s.Store.GetAddon(ref)
	if !ok || !store.IsModelType(addon.Type) || !s.canAccessAddon(auth, addon) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "model not found"})
		return
	}
	envKey := req.EnvKey
	if envKey == "" {
		envKey = store.DefaultEnvKey(store.AddonTypeModel)
	}
	att, err := s.Store.AttachAddon(app.ID, addon.ID, envKey)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	resp := map[string]any{
		"attachment": att,
		"envKey":     att.EnvKey,
		"model":      s.modelPublic(addon),
		"note":       "MODEL_URL will be injected on the next deploy/restart",
	}
	doRestart := true
	if req.Restart != nil {
		doRestart = *req.Restart
	}
	if doRestart && app.Image != "" {
		env := s.mergeAddonEnv(app.ID, app.Env)
		d, _, err := s.Store.CreateRestart(app.ID, env)
		if err == nil {
			resp["restart"] = d
			resp["note"] = "Attached — restart queued so the running app picks up MODEL_URL"
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleDetachModel(w http.ResponseWriter, r *http.Request) {
	app, _ := s.resolveAppForAuth(w, r, r.PathValue("id"))
	if app == nil {
		return
	}
	modelRef := r.PathValue("modelId")
	addon, ok := s.Store.GetAddon(modelRef)
	if !ok || !store.IsModelType(addon.Type) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "model not found"})
		return
	}
	if err := s.Store.DetachAddon(app.ID, addon.ID); err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	resp := map[string]any{"detached": true}
	if app.Image != "" {
		env := s.mergeAddonEnv(app.ID, app.Env)
		delete(env, store.DefaultEnvKey(store.AddonTypeModel))
		if d, _, err := s.Store.CreateRestart(app.ID, env); err == nil {
			resp["restart"] = d
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) modelsStatusPayload() map[string]any {
	addons, err := s.Store.ListAddons()
	if err != nil {
		return map[string]any{"count": 0, "error": err.Error()}
	}
	count := 0
	running := 0
	for _, a := range addons {
		if !store.IsModelType(a.Type) {
			continue
		}
		count++
		if a.Status == store.AddonStatusRunning {
			running++
		}
	}
	return map[string]any{
		"count":   count,
		"running": running,
		"envKey":  "MODEL_URL",
		"demo":    true,
		"note":    "OSS model hosting via Docker sidecars; demo uses a tiny OpenAI-compatible stub (GPU/Ollama optional later).",
	}
}
