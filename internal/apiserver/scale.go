package apiserver

import (
	"encoding/json"
	"net/http"
)

func (s *Server) registerScaleRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/apps/{id}/scale", s.handleScaleApp)
}

func (s *Server) handleScaleApp(w http.ResponseWriter, r *http.Request) {
	checked, _ := s.resolveAppForAuth(w, r, r.PathValue("id"))
	if checked == nil {
		return
	}
	var body struct {
		Replicas int    `json:"replicas"`
		Service  string `json:"service"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	d, app, err := s.Store.ScaleApp(checked.ID, body.Replicas, body.Service)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "app not found" {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{
		"deploy": d,
		"app":    s.publicApp(app),
		"note":   "Scale job queued. Agent will start/stop replica containers and update Caddy upstreams.",
	})
}
