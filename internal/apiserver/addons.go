package apiserver

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/cloudwithbaks/baks/internal/store"
)

func (s *Server) registerAddonRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/addons", s.handleListAddons)
	mux.HandleFunc("POST /v1/addons", s.handleCreateAddon)
	mux.HandleFunc("GET /v1/addons/{id}", s.handleGetAddon)
	mux.HandleFunc("GET /v1/addons/{id}/credentials", s.handleAddonCredentials)
	mux.HandleFunc("DELETE /v1/addons/{id}", s.handleDestroyAddon)
	mux.HandleFunc("GET /v1/apps/{id}/addons", s.handleListAppAddons)
	mux.HandleFunc("POST /v1/apps/{id}/addons", s.handleAttachAddon)
	mux.HandleFunc("DELETE /v1/apps/{id}/addons/{addonId}", s.handleDetachAddon)
	mux.HandleFunc("GET /v1/agent/addons", s.handleAgentListAddons)
	mux.HandleFunc("POST /v1/agent/addons/{id}/events", s.handleAddonEvent)
}

func (s *Server) mergeAddonEnv(appID string, env map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range env {
		out[k] = v
	}
	addonEnv, err := s.Store.AddonEnvForApp(appID)
	if err != nil {
		return out
	}
	for k, v := range addonEnv {
		out[k] = v
	}
	return out
}

func (s *Server) handleListAddons(w http.ResponseWriter, r *http.Request) {
	auth := s.requireTeam(w, r)
	if auth == nil {
		return
	}
	addons, err := s.Store.ListAddonsByTeam(auth.Team.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	out := make([]map[string]any, 0, len(addons))
	for i := range addons {
		out = append(out, addons[i].PublicWithURL())
	}
	writeJSON(w, http.StatusOK, map[string]any{"addons": out, "team": auth.Team.Slug})
}

func (s *Server) handleCreateAddon(w http.ResponseWriter, r *http.Request) {
	auth := s.requireTeam(w, r)
	if auth == nil {
		return
	}
	var req struct {
		Name string `json:"name"`
		Type string `json:"type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	if req.Type == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "type required (postgres|redis|model)"})
		return
	}
	a, err := s.Store.CreateAddon(req.Name, req.Type, auth.Team.ID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	note := "Agent will pull the official image and start the sidecar on the baks-net Docker network."
	if store.IsModelType(a.Type) {
		note = "Agent will start the demo OpenAI-compatible model stub and publish a public HTTPS route."
	}
	writeJSON(w, http.StatusAccepted, map[string]any{
		"addon": a.PublicWithURL(),
		"note":  note,
	})
}

func (s *Server) resolveAddonForAuth(w http.ResponseWriter, r *http.Request, id string) (*store.Addon, *RequestAuth) {
	auth := s.requireTeam(w, r)
	if auth == nil {
		return nil, nil
	}
	a, ok := s.Store.GetAddon(id)
	if !ok || !s.canAccessAddon(auth, a) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "addon not found"})
		return nil, nil
	}
	return a, auth
}

func (s *Server) handleGetAddon(w http.ResponseWriter, r *http.Request) {
	a, _ := s.resolveAddonForAuth(w, r, r.PathValue("id"))
	if a == nil {
		return
	}
	writeJSON(w, http.StatusOK, a.PublicWithURL())
}

func (s *Server) handleAddonCredentials(w http.ResponseWriter, r *http.Request) {
	a, _ := s.resolveAddonForAuth(w, r, r.PathValue("id"))
	if a == nil {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":       a.ID,
		"type":     a.Type,
		"username": a.Username,
		"password": a.Password,
		"database": a.Database,
		"envKey":   store.DefaultEnvKey(a.Type),
		"url":      a.ConnectionURL(),
		"hostPort": a.HostPort,
		"note":     "Credentials revealed on demand. Prefer the injected env var inside the app container.",
	})
}

func (s *Server) handleDestroyAddon(w http.ResponseWriter, r *http.Request) {
	checked, _ := s.resolveAddonForAuth(w, r, r.PathValue("id"))
	if checked == nil {
		return
	}
	a, err := s.Store.MarkAddonDestroying(checked.ID)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "addon not found" {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{
		"addon": a.PublicWithURL(),
		"note":  "Addon detached from apps; agent will stop the sidecar.",
	})
}

func (s *Server) handleListAppAddons(w http.ResponseWriter, r *http.Request) {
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
	items := make([]map[string]any, 0, len(atts))
	for _, att := range atts {
		item := map[string]any{
			"appId":     att.AppID,
			"addonId":   att.AddonID,
			"envKey":    att.EnvKey,
			"createdAt": att.CreatedAt,
		}
		if att.Addon != nil {
			if full, ok := s.Store.GetAddon(att.AddonID); ok {
				item["addon"] = full.PublicWithURL()
			} else {
				item["addon"] = att.Addon
			}
		}
		items = append(items, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"addons": items})
}

func (s *Server) handleAttachAddon(w http.ResponseWriter, r *http.Request) {
	app, auth := s.resolveAppForAuth(w, r, r.PathValue("id"))
	if app == nil {
		return
	}
	var req struct {
		AddonID string `json:"addonId"`
		Addon   string `json:"addon"`
		EnvKey  string `json:"envKey"`
		Restart *bool  `json:"restart"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	addonRef := req.AddonID
	if addonRef == "" {
		addonRef = req.Addon
	}
	if addonRef == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "addonId required"})
		return
	}
	addon, ok := s.Store.GetAddon(addonRef)
	if !ok || !s.canAccessAddon(auth, addon) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "addon not found"})
		return
	}
	att, err := s.Store.AttachAddon(app.ID, addon.ID, req.EnvKey)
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
		"note":       "Connection URL will be injected on the next deploy/restart as " + att.EnvKey,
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
			resp["note"] = "Attached — restart queued so the running app picks up " + att.EnvKey
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleDetachAddon(w http.ResponseWriter, r *http.Request) {
	app, _ := s.resolveAppForAuth(w, r, r.PathValue("id"))
	if app == nil {
		return
	}
	if err := s.Store.DetachAddon(app.ID, r.PathValue("addonId")); err != nil {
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
		// Remove the detached key if still present from old env map
		if addon, aok := s.Store.GetAddon(r.PathValue("addonId")); aok {
			delete(env, store.DefaultEnvKey(addon.Type))
		}
		if d, _, err := s.Store.CreateRestart(app.ID, env); err == nil {
			resp["restart"] = d
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleAgentListAddons(w http.ResponseWriter, r *http.Request) {
	addons, err := s.Store.ListAddonsForAgent()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	// Agent needs raw credentials to configure containers.
	out := make([]map[string]any, 0, len(addons))
	for _, a := range addons {
		out = append(out, map[string]any{
			"id":        a.ID,
			"name":      a.Name,
			"slug":      a.Slug,
			"type":      a.Type,
			"status":    a.Status,
			"container": a.ContainerName(),
			"hostPort":  a.HostPort,
			"username":  a.Username,
			"password":  a.Password,
			"database":  a.Database,
			"image":     a.Image,
			"message":   a.Message,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"addons":  out,
		"network": "baks-net",
	})
}

func (s *Server) handleAddonEvent(w http.ResponseWriter, r *http.Request) {
	var req store.AddonUpdate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	a, err := s.Store.UpdateAddon(r.PathValue("id"), req)
	if err != nil {
		status := http.StatusNotFound
		if !strings.Contains(err.Error(), "not found") {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"addon": a.PublicWithURL()})
}
