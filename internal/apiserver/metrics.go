package apiserver

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/cloudwithbaks/baks/internal/store"
)

func (s *Server) registerMetricRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/agent/metrics", s.handleAgentMetrics)
	mux.HandleFunc("GET /v1/apps/{id}/metrics", s.handleAppMetrics)
	mux.HandleFunc("GET /v1/metrics", s.handleListAllMetrics)
}

func (s *Server) handleAgentMetrics(w http.ResponseWriter, r *http.Request) {
	var body struct {
		AgentID string               `json:"agentId"`
		Samples []store.MetricSample `json:"samples"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	n, err := s.Store.IngestMetricSamples(body.Samples)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"ingested": n,
		"agentId": body.AgentID,
	})
}

func (s *Server) handleAppMetrics(w http.ResponseWriter, r *http.Request) {
	app, _ := s.resolveAppForAuth(w, r, r.PathValue("id"))
	if app == nil {
		return
	}
	limit := 60
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	series, err := s.Store.ListAppMetrics(app.ID, limit)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "app not found" {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"app":     app.Slug,
		"series":  series,
		"metrics": s.Store.MetricsStatusPayload(),
		"note":    "Basic CPU / memory / restart metrics from the VPS agent (Docker stats).",
	})
}

func (s *Server) handleListAllMetrics(w http.ResponseWriter, r *http.Request) {
	auth := s.requireTeam(w, r)
	if auth == nil {
		return
	}
	apps, err := s.Store.ListAppsByTeam(auth.Team.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	limit := 30
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	type appMetrics struct {
		App    store.App           `json:"app"`
		Series []store.MetricSeries `json:"series"`
	}
	out := make([]appMetrics, 0, len(apps))
	for _, app := range apps {
		series, err := s.Store.ListAppMetrics(app.ID, limit)
		if err != nil {
			continue
		}
		out = append(out, appMetrics{App: app, Series: series})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"apps":    out,
		"metrics": s.Store.MetricsStatusPayload(),
	})
}
