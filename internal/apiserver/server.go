package apiserver

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/cloudwithbaks/baks/internal/store"
)

const Version = "0.4.0-dev"

type Server struct {
	Store      *store.Store
	BaseDomain string
	ProxyPort  int
	TLSMode    string // internal | off | acme
}

func New(st *store.Store, baseDomain string, proxyPort int, tlsMode string) *Server {
	if baseDomain == "" {
		baseDomain = "localhost"
	}
	if proxyPort == 0 {
		proxyPort = 43180
	}
	tlsMode = normalizeTLSMode(tlsMode)
	return &Server{Store: st, BaseDomain: baseDomain, ProxyPort: proxyPort, TLSMode: tlsMode}
}

func normalizeTLSMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "off", "http", "disabled", "none":
		return "off"
	case "acme", "letsencrypt", "le":
		return "acme"
	default:
		return "internal"
	}
}

func (s *Server) AppURL(slug string) string {
	scheme := "https"
	if s.TLSMode == "off" {
		scheme = "http"
	}
	if (scheme == "https" && s.ProxyPort == 443) || (scheme == "http" && s.ProxyPort == 80) {
		return fmt.Sprintf("%s://%s.%s", scheme, slug, s.BaseDomain)
	}
	return fmt.Sprintf("%s://%s.%s:%d", scheme, slug, s.BaseDomain, s.ProxyPort)
}

func (s *Server) tlsNote() string {
	switch s.TLSMode {
	case "off":
		return "TLS disabled — apps served over plain HTTP."
	case "acme":
		return "TLS mode=acme — Caddy will attempt public Let's Encrypt. Requires public DNS pointing at this host and inbound HTTP/HTTPS. Not practical on most cloud agent VMs."
	default:
		return "TLS mode=internal — Caddy issues certs from its local CA. Trust the agent CA (see BAKS_AGENT_HOME/caddy/data/caddy/pki/authorities/local/root.crt) or use curl -k. This is not public Let's Encrypt."
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("GET /v1/status", s.handleStatus)
	mux.HandleFunc("GET /v1/apps", s.handleListApps)
	mux.HandleFunc("GET /v1/apps/{id}", s.handleGetApp)
	mux.HandleFunc("GET /v1/apps/{id}/logs", s.handleAppLogs)
	mux.HandleFunc("POST /v1/apps/{id}/rollback", s.handleRollback)
	mux.HandleFunc("POST /v1/apps/{id}/domains", s.handleAddDomain)
	mux.HandleFunc("DELETE /v1/apps/{id}/domains/{hostname}", s.handleRemoveDomain)
	mux.HandleFunc("GET /v1/deploys", s.handleListDeploys)
	mux.HandleFunc("GET /v1/deploys/{id}", s.handleGetDeploy)
	mux.HandleFunc("POST /v1/deploys", s.handleCreateDeploy)
	mux.HandleFunc("GET /v1/artifacts/{id}", s.handleGetArtifact)
	mux.HandleFunc("POST /v1/agent/heartbeat", s.handleAgentHeartbeat)
	mux.HandleFunc("GET /v1/agent/jobs/next", s.handleNextJob)
	mux.HandleFunc("POST /v1/agent/deploys/{id}/events", s.handleDeployEvent)
	return withCORS(mux)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"service": "cloud-with-baks-api",
		"version": Version,
		"store":   "postgres",
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	agent, connected := s.Store.AgentStatus()
	agentState := "not_connected"
	msg := "Control plane is up. Start the VPS agent to ship apps."
	if connected {
		agentState = "connected"
		msg = fmt.Sprintf("Agent %s on %s is connected.", agent.ID, agent.Hostname)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"product":       "Cloud with Baks",
		"cli":           "baks",
		"phase":         "tls-domains",
		"controlPlane":  "ok",
		"store":         "postgres",
		"agent":         agentState,
		"agentInfo":     agent,
		"proxyPort":     s.ProxyPort,
		"baseDomain":    s.BaseDomain,
		"tlsMode":       s.TLSMode,
		"tlsNote":       s.tlsNote(),
		"exampleAppURL": s.AppURL("hello"),
		"message":       msg,
	})
}

func (s *Server) handleListApps(w http.ResponseWriter, r *http.Request) {
	apps, err := s.Store.ListApps()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"apps": apps})
}

func (s *Server) resolveApp(id string) (*store.App, bool) {
	if app, ok := s.Store.GetApp(id); ok {
		return app, true
	}
	return s.Store.GetAppBySlug(id)
}

func (s *Server) handleGetApp(w http.ResponseWriter, r *http.Request) {
	app, ok := s.resolveApp(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "app not found"})
		return
	}
	writeJSON(w, http.StatusOK, app)
}

func (s *Server) handleAppLogs(w http.ResponseWriter, r *http.Request) {
	app, ok := s.resolveApp(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "app not found"})
		return
	}
	if app.Container == "" {
		writeJSON(w, http.StatusOK, map[string]any{
			"appId":     app.ID,
			"container": "",
			"lines":     []string{},
			"hint":      "No container recorded yet. Deploy the app first.",
		})
		return
	}

	agent, connected := s.Store.AgentStatus()
	if !connected || agent.ListenURL == "" {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"error": "agent not connected — start the VPS agent to stream logs",
		})
		return
	}

	tail := r.URL.Query().Get("tail")
	if tail == "" {
		tail = "100"
	}
	follow := r.URL.Query().Get("follow") == "1" || r.URL.Query().Get("follow") == "true"
	q := url.Values{}
	q.Set("container", app.Container)
	q.Set("tail", tail)
	if follow {
		q.Set("follow", "1")
	}
	target := strings.TrimRight(agent.ListenURL, "/") + "/v1/logs?" + q.Encode()

	client := &http.Client{Timeout: 0}
	if !follow {
		client.Timeout = 30 * time.Second
	}
	upstream, err := client.Get(target)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "agent logs unreachable: " + err.Error()})
		return
	}
	defer upstream.Body.Close()

	if upstream.StatusCode >= 300 {
		b, _ := io.ReadAll(upstream.Body)
		writeJSON(w, upstream.StatusCode, map[string]string{"error": strings.TrimSpace(string(b))})
		return
	}

	ct := upstream.Header.Get("Content-Type")
	if ct == "" {
		ct = "text/plain; charset=utf-8"
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)
	buf := make([]byte, 4096)
	for {
		n, readErr := upstream.Body.Read(buf)
		if n > 0 {
			_, _ = w.Write(buf[:n])
			if flusher != nil {
				flusher.Flush()
			}
		}
		if readErr != nil {
			break
		}
	}
}

func (s *Server) handleRollback(w http.ResponseWriter, r *http.Request) {
	d, app, err := s.Store.CreateRollback(r.PathValue("id"))
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "app not found" {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"deploy": d, "app": app})
}

func (s *Server) handleAddDomain(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Hostname string `json:"hostname"`
		Domain   string `json:"domain"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	hostname := req.Hostname
	if hostname == "" {
		hostname = req.Domain
	}
	if hostname == "" || strings.ContainsAny(hostname, " /:") || !strings.Contains(hostname, ".") {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "hostname required (e.g. app.example.com) — no scheme or path",
		})
		return
	}
	app, err := s.Store.AddCustomDomain(r.PathValue("id"), hostname)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "app not found" {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	scheme := "https"
	if s.TLSMode == "off" {
		scheme = "http"
	}
	customURL := fmt.Sprintf("%s://%s", scheme, hostname)
	if !((scheme == "https" && s.ProxyPort == 443) || (scheme == "http" && s.ProxyPort == 80)) {
		customURL = fmt.Sprintf("%s://%s:%d", scheme, hostname, s.ProxyPort)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"app": app,
		"hostname": hostname,
		"url": customURL,
		"note": "Custom domain attached. Agent will add a Caddy route within a few seconds. With tlsMode=internal, certs come from Caddy's local CA (not public Let's Encrypt). Point DNS at this host when using a real domain.",
	})
}

func (s *Server) handleRemoveDomain(w http.ResponseWriter, r *http.Request) {
	app, err := s.Store.RemoveCustomDomain(r.PathValue("id"), r.PathValue("hostname"))
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "app not found" {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"app": app})
}

func (s *Server) handleListDeploys(w http.ResponseWriter, r *http.Request) {
	deploys, err := s.Store.ListDeploys()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	hint := ""
	if len(deploys) == 0 {
		hint = "No deploys yet. Run `baks deploy` from a project with a Dockerfile."
	}
	writeJSON(w, http.StatusOK, map[string]any{"deploys": deploys, "hint": hint})
}

func (s *Server) handleGetDeploy(w http.ResponseWriter, r *http.Request) {
	d, ok := s.Store.GetDeploy(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "deploy not found"})
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (s *Server) handleCreateDeploy(w http.ResponseWriter, r *http.Request) {
	ct := r.Header.Get("Content-Type")
	var (
		appName    string
		ref        string
		port       = 8080
		healthPath = "/health"
		env        = map[string]string{}
		artifactID string
	)

	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(64 << 20); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid multipart: " + err.Error()})
			return
		}
		appName = r.FormValue("appName")
		ref = r.FormValue("ref")
		if v := r.FormValue("port"); v != "" {
			if p, err := strconv.Atoi(v); err == nil {
				port = p
			}
		}
		if v := r.FormValue("healthPath"); v != "" {
			healthPath = v
		}
		if v := r.FormValue("env"); v != "" {
			_ = json.Unmarshal([]byte(v), &env)
		}
		file, hdr, err := r.FormFile("source")
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "source tarball required (field: source)"})
			return
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "could not read source"})
			return
		}
		artifactID = fmt.Sprintf("art_%d", time.Now().UTC().UnixNano())
		name := hdr.Filename
		if name == "" {
			name = "source.tar.gz"
		}
		if err := s.Store.PutArtifact(artifactID, name, data); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "store artifact: " + err.Error()})
			return
		}
	} else {
		var req struct {
			AppName    string            `json:"appName"`
			Ref        string            `json:"ref"`
			Port       int               `json:"port"`
			HealthPath string            `json:"healthPath"`
			Env        map[string]string `json:"env"`
			SourcePath string            `json:"sourcePath"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
			return
		}
		appName = req.AppName
		ref = req.Ref
		if req.Port > 0 {
			port = req.Port
		}
		if req.HealthPath != "" {
			healthPath = req.HealthPath
		}
		if req.Env != nil {
			env = req.Env
		}
		if req.SourcePath == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": "multipart source tarball or JSON sourcePath required",
			})
			return
		}
		artifactID = "path:" + req.SourcePath
	}

	if appName == "" {
		appName = "untitled-app"
	}
	if ref == "" {
		ref = "local"
	}
	slug := slugify(appName)
	app, err := s.Store.CreateOrUpdateApp(appName, slug, port, healthPath, env)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	d, err := s.Store.CreateDeploy(app, ref, artifactID, "deploy")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusAccepted, d)
}

func (s *Server) handleGetArtifact(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if strings.HasPrefix(id, "path:") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "path artifacts are read on the agent host"})
		return
	}
	art, ok := s.Store.GetArtifact(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "artifact not found"})
		return
	}
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", "attachment; filename="+art.Filename)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(art.Bytes)
}

func (s *Server) handleAgentHeartbeat(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID        string `json:"id"`
		Hostname  string `json:"hostname"`
		Version   string `json:"version"`
		ListenURL string `json:"listenUrl"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	if req.ID == "" {
		req.ID = "agent_local"
	}
	info, err := s.Store.UpsertAgent(req.ID, req.Hostname, req.Version, req.ListenURL)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, info)
}

func (s *Server) handleNextJob(w http.ResponseWriter, r *http.Request) {
	job, err := s.Store.ClaimNextJob()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if job == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, http.StatusOK, job)
}

func (s *Server) handleDeployEvent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req store.DeployUpdate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	d, app, err := s.Store.UpdateDeploy(id, req)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deploy": d, "app": app})
}

var slugRe = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = slugRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		s = "app"
	}
	if len(s) > 48 {
		s = s[:48]
	}
	return s
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("writeJSON: %v", err)
	}
}
