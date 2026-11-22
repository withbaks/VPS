package apiserver

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/cloudwithbaks/baks/internal/mail"
	"github.com/cloudwithbaks/baks/internal/store"
)

const Version = "0.14.0"

type Server struct {
	Store      *store.Store
	BaseDomain string
	ProxyPort  int
	HTTPPort   int    // plaintext Caddy port when TLS is on (default proxy+1)
	TLSMode    string // internal | off | acme
	GitHub     GitHubConfig
	Mail       mail.Sender
}

func New(st *store.Store, baseDomain string, proxyPort int, tlsMode string) *Server {
	tlsMode = normalizeTLSMode(tlsMode)
	if tlsMode == "acme" {
		if baseDomain == "" {
			baseDomain = strings.TrimSpace(os.Getenv("BAKS_BASE_DOMAIN"))
		}
	} else if baseDomain == "" {
		baseDomain = "localhost"
	}
	httpPort := 0
	if v := strings.TrimSpace(os.Getenv("BAKS_HTTP_PORT")); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			httpPort = p
		}
	}
	if tlsMode == "acme" {
		if proxyPort == 0 {
			proxyPort = 443
		}
		if httpPort == 0 {
			httpPort = 80
		}
	} else {
		if proxyPort == 0 {
			proxyPort = 43180
		}
		if httpPort == 0 && tlsMode != "off" {
			httpPort = proxyPort + 1
		}
	}
	return &Server{
		Store:      st,
		BaseDomain: baseDomain,
		ProxyPort:  proxyPort,
		HTTPPort:   httpPort,
		TLSMode:    tlsMode,
		Mail:       mail.NewFromEnv(),
	}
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

// AppHTTPURL is the plaintext demo URL juniors can open without a cert warning.
// Empty when TLS is off (AppURL is already HTTP) or HTTP port is disabled.
func (s *Server) AppHTTPURL(slug string) string {
	if s.TLSMode == "off" || s.HTTPPort <= 0 {
		return ""
	}
	if s.HTTPPort == 80 {
		return fmt.Sprintf("http://%s.%s", slug, s.BaseDomain)
	}
	return fmt.Sprintf("http://%s.%s:%d", slug, s.BaseDomain, s.HTTPPort)
}

func (s *Server) tlsNote() string {
	switch s.TLSMode {
	case "off":
		return "TLS disabled - apps served over plain HTTP."
	case "acme":
		email := strings.TrimSpace(os.Getenv("BAKS_ACME_EMAIL"))
		note := "TLS mode=acme - Caddy obtains public Let's Encrypt certs (HTTP-01). Point DNS A/AAAA for *." + s.BaseDomain + " (or each app slug) at this host; open inbound TCP 80 and 443."
		if email == "" {
			note += " Set BAKS_ACME_EMAIL for Let's Encrypt account recovery."
		}
		return note
	default:
		return "TLS mode=internal - Caddy issues certs from its local CA. Trust the agent CA (see BAKS_AGENT_HOME/caddy/data/caddy/pki/authorities/local/root.crt) or use curl -k. This is not public Let's Encrypt."
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("GET /v1/status", s.handleStatus)
	mux.HandleFunc("GET /v1/apps", s.handleListApps)
	mux.HandleFunc("GET /v1/apps/{id}", s.handleGetApp)
	mux.HandleFunc("DELETE /v1/apps/{id}", s.handleDestroyApp)
	mux.HandleFunc("POST /v1/apps/{id}/destroy", s.handleDestroyApp)
	mux.HandleFunc("GET /v1/apps/{id}/logs", s.handleAppLogs)
	mux.HandleFunc("POST /v1/apps/{id}/rollback", s.handleRollback)
	mux.HandleFunc("POST /v1/apps/{id}/domains", s.handleAddDomain)
	mux.HandleFunc("DELETE /v1/apps/{id}/domains/{hostname}", s.handleRemoveDomain)
	mux.HandleFunc("POST /v1/apps/{id}/repo", s.handleLinkRepo)
	mux.HandleFunc("DELETE /v1/apps/{id}/repo", s.handleUnlinkRepo)
	mux.HandleFunc("POST /v1/apps/{id}/deploy", s.handleDeployFromRepo)
	mux.HandleFunc("GET /v1/deploys", s.handleListDeploys)
	mux.HandleFunc("GET /v1/deploys/{id}", s.handleGetDeploy)
	mux.HandleFunc("POST /v1/deploys", s.handleCreateDeploy)
	mux.HandleFunc("POST /v1/deploys/example", s.handleDeployExample)
	mux.HandleFunc("GET /v1/artifacts/{id}", s.handleGetArtifact)
	mux.HandleFunc("GET /v1/github/status", s.handleGitHubStatus)
	mux.HandleFunc("POST /v1/github/connect", s.handleGitHubConnect)
	mux.HandleFunc("DELETE /v1/github/connect", s.handleGitHubDisconnect)
	mux.HandleFunc("GET /v1/github/repos", s.handleGitHubRepos)
	mux.HandleFunc("GET /v1/github/oauth/start", s.handleGitHubOAuthStart)
	mux.HandleFunc("POST /v1/github/oauth/start", s.handleGitHubOAuthStart)
	mux.HandleFunc("GET /v1/github/oauth/callback", s.handleGitHubOAuthCallback)
	mux.HandleFunc("POST /v1/webhooks/github", s.handleGitHubWebhook)
	mux.HandleFunc("POST /v1/agent/heartbeat", s.handleAgentHeartbeat)
	mux.HandleFunc("GET /v1/agent/jobs/next", s.handleNextJob)
	mux.HandleFunc("POST /v1/agent/deploys/{id}/events", s.handleDeployEvent)
	mux.HandleFunc("GET /v1/agent/apps", s.handleAgentListApps)
	mux.HandleFunc("GET /v1/agent/apps/{id}", s.handleAgentGetApp)
	s.registerAuthRoutes(mux)
	s.registerTeamRoutes(mux)
	s.registerAddonRoutes(mux)
	s.registerModelRoutes(mux)
	s.registerSecretRoutes(mux)
	s.registerMetricRoutes(mux)
	s.registerPreviewRoutes(mux)
	s.registerScaleRoutes(mux)
	return withCORS(s.withAuthMiddleware(mux))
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
	payload := map[string]any{
		"product":           "Cloud with Baks",
		"cli":               "baks",
		"phase":             "teams",
		"controlPlane":      "ok",
		"store":             "postgres",
		"agent":             agentState,
		"agentInfo":         agent,
		"proxyPort":         s.ProxyPort,
		"httpPort":          s.HTTPPort,
		"baseDomain":        s.BaseDomain,
		"tlsMode":           s.TLSMode,
		"tlsNote":           s.tlsNote(),
		"exampleAppURL":     s.AppURL("hello"),
		"exampleAppHTTPURL": s.AppHTTPURL("hello"),
		"github":            s.githubStatusPayload(r),
		"addons":            s.addonsStatusPayload(),
		"models":            s.modelsStatusPayload(),
		"secrets":           s.secretsStatusPayload(),
		"metrics":           s.Store.MetricsStatusPayload(),
		"previews":          s.policyStatusPayload(),
		"scaling":           s.Store.ScalingStatusPayload(),
		"rollouts":          s.Store.RolloutsStatusPayload(),
		"teams":             s.Store.TeamsStatusPayload(),
		"auth": map[string]any{
			"required":     s.authRequired(),
			"defaultToken": store.DefaultAPIToken,
			"note":         "Pass Authorization: Bearer <token>. Soft mode maps unauthenticated local calls to dev@localhost / personal. Dashboard requires an explicit Sign in.",
		},
		"message": msg,
	}
	if a := authFrom(r); a != nil && a.User != nil {
		payload["currentUser"] = a.User
		payload["currentTeam"] = a.Team
		payload["currentRole"] = a.Role
	}
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) addonsStatusPayload() map[string]any {
	addons, err := s.Store.ListAddons()
	if err != nil {
		return map[string]any{"count": 0, "error": err.Error()}
	}
	byType := map[string]int{}
	running := 0
	for _, a := range addons {
		byType[a.Type]++
		if a.Status == store.AddonStatusRunning {
			running++
		}
	}
	return map[string]any{
		"count":   len(addons),
		"running": running,
		"byType":  byType,
		"note":    "Managed Postgres/Redis/model sidecars on baks-net; attach to apps to inject DATABASE_URL / REDIS_URL / MODEL_URL.",
	}
}

func (s *Server) secretsStatusPayload() map[string]any {
	box := s.Store.SecretBox()
	if box == nil {
		return map[string]any{"configured": false, "note": "Secrets encryption not initialized"}
	}
	return map[string]any{
		"configured": true,
		"cipher":     "AES-256-GCM",
		"keySource":  box.Source,
		"note":       "App secrets encrypted at rest; injected only at deploy/restart. List masks values; reveal is audited.",
	}
}

func (s *Server) publicApp(app *store.App) *store.App {
	if app == nil {
		return nil
	}
	out := *app
	out.Env = s.Store.StripSecretKeys(app.ID, app.Env)
	out.PreviousEnv = s.Store.StripSecretKeys(app.ID, app.PreviousEnv)
	if out.Slug != "" {
		if out.URL == "" {
			out.URL = s.AppURL(out.Slug)
		}
		if httpURL := s.AppHTTPURL(out.Slug); httpURL != "" {
			out.HTTPURL = httpURL
		}
	}
	if len(out.Services) > 0 {
		svcs := make([]store.AppService, len(out.Services))
		copy(svcs, out.Services)
		for i := range svcs {
			if !svcs[i].Public {
				continue
			}
			routeSlug := out.Slug
			if svcs[i].Name != "" && !svcs[i].Primary {
				routeSlug = out.Slug + "-" + svcs[i].Name
			}
			if svcs[i].URL == "" {
				svcs[i].URL = s.AppURL(routeSlug)
			}
			if httpURL := s.AppHTTPURL(routeSlug); httpURL != "" {
				svcs[i].HTTPURL = httpURL
			}
		}
		out.Services = svcs
	}
	return &out
}

func (s *Server) publicDeploy(d store.Deploy) store.Deploy {
	slug := ""
	if app, ok := s.Store.GetApp(d.AppID); ok && app != nil {
		slug = app.Slug
	}
	if slug == "" && d.AppName != "" {
		slug = slugify(d.AppName)
	}
	if slug == "" {
		return d
	}
	if d.URL == "" {
		d.URL = s.AppURL(slug)
	}
	if httpURL := s.AppHTTPURL(slug); httpURL != "" {
		d.HTTPURL = httpURL
	}
	return d
}

func (s *Server) handleListApps(w http.ResponseWriter, r *http.Request) {
	auth := s.requireTeam(w, r)
	if auth == nil {
		return
	}
	_, _ = s.Store.ExpireDuePreviews()
	includePreviews := r.URL.Query().Get("previews") == "1" || r.URL.Query().Get("previews") == "true"
	apps, err := s.Store.ListAppsByTeam(auth.Team.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	out := make([]*store.App, 0, len(apps))
	for i := range apps {
		a := &apps[i]
		if a.Status == "destroyed" {
			continue
		}
		if !includePreviews && a.Kind == "preview" {
			continue
		}
		out = append(out, s.publicApp(a))
	}
	writeJSON(w, http.StatusOK, map[string]any{"apps": out, "teamId": auth.Team.ID, "team": auth.Team.Slug})
}

// handleAgentListApps returns all apps for VPS reconciliation (agent token required).
func (s *Server) handleAgentListApps(w http.ResponseWriter, r *http.Request) {
	_, _ = s.Store.ExpireDuePreviews()
	includePreviews := r.URL.Query().Get("previews") == "1" || r.URL.Query().Get("previews") == "true"
	apps, err := s.Store.ListApps()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	out := make([]*store.App, 0, len(apps))
	for i := range apps {
		a := &apps[i]
		if a.Status == "destroyed" {
			continue
		}
		if !includePreviews && a.Kind == "preview" {
			continue
		}
		out = append(out, s.publicApp(a))
	}
	writeJSON(w, http.StatusOK, map[string]any{"apps": out})
}

func (s *Server) handleAgentGetApp(w http.ResponseWriter, r *http.Request) {
	app, ok := s.resolveApp(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "app not found"})
		return
	}
	writeJSON(w, http.StatusOK, s.publicApp(app))
}

func (s *Server) resolveApp(id string) (*store.App, bool) {
	if app, ok := s.Store.GetApp(id); ok {
		return app, true
	}
	return s.Store.GetAppBySlug(id)
}

func (s *Server) resolveAppForAuth(w http.ResponseWriter, r *http.Request, id string) (*store.App, *RequestAuth) {
	auth := s.requireTeam(w, r)
	if auth == nil {
		return nil, nil
	}
	app, ok := s.resolveApp(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "app not found"})
		return nil, nil
	}
	if !s.canAccessApp(auth, app) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "app not found"})
		return nil, nil
	}
	return app, auth
}

func (s *Server) handleGetApp(w http.ResponseWriter, r *http.Request) {
	app, _ := s.resolveAppForAuth(w, r, r.PathValue("id"))
	if app == nil {
		return
	}
	writeJSON(w, http.StatusOK, s.publicApp(app))
}

func (s *Server) handleDestroyApp(w http.ResponseWriter, r *http.Request) {
	app, _ := s.resolveAppForAuth(w, r, r.PathValue("id"))
	if app == nil {
		return
	}
	d, app, err := s.Store.QueueDestroy(app.ID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{
		"deploy":  d,
		"app":     s.publicApp(app),
		"message": "Teardown queued. Containers and routes will be removed.",
	})
}

func (s *Server) handleAppLogs(w http.ResponseWriter, r *http.Request) {
	app, _ := s.resolveAppForAuth(w, r, r.PathValue("id"))
	if app == nil {
		return
	}
	container := app.Container
	serviceName := r.URL.Query().Get("service")
	if serviceName != "" && len(app.Services) > 0 {
		found := false
		for _, svc := range app.Services {
			if svc.Name == serviceName {
				container = svc.Container
				found = true
				break
			}
		}
		if !found {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "service not found on app"})
			return
		}
	}
	if container == "" {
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
	q.Set("container", container)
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
	app, _ := s.resolveAppForAuth(w, r, r.PathValue("id"))
	if app == nil {
		return
	}
	d, app, err := s.Store.CreateRollback(app.ID)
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
	checked, _ := s.resolveAppForAuth(w, r, r.PathValue("id"))
	if checked == nil {
		return
	}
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
	app, err := s.Store.AddCustomDomain(checked.ID, hostname)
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
	checked, _ := s.resolveAppForAuth(w, r, r.PathValue("id"))
	if checked == nil {
		return
	}
	app, err := s.Store.RemoveCustomDomain(checked.ID, r.PathValue("hostname"))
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
	auth := s.requireTeam(w, r)
	if auth == nil {
		return
	}
	deploys, err := s.Store.ListDeploys()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	apps, _ := s.Store.ListAppsByTeam(auth.Team.ID)
	allowed := map[string]bool{}
	for _, a := range apps {
		allowed[a.ID] = true
	}
	filtered := make([]store.Deploy, 0, len(deploys))
	for _, d := range deploys {
		if allowed[d.AppID] {
			filtered = append(filtered, s.publicDeploy(d))
		}
	}
	hint := ""
	if len(filtered) == 0 {
		hint = "No deploys yet. Run `baks deploy` from a project with a Dockerfile."
	}
	writeJSON(w, http.StatusOK, map[string]any{"deploys": filtered, "hint": hint, "team": auth.Team.Slug})
}

func (s *Server) handleGetDeploy(w http.ResponseWriter, r *http.Request) {
	auth := s.requireTeam(w, r)
	if auth == nil {
		return
	}
	d, ok := s.Store.GetDeploy(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "deploy not found"})
		return
	}
	if app, ok := s.Store.GetApp(d.AppID); ok {
		if !s.canAccessApp(auth, app) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "deploy not found"})
			return
		}
	}
	writeJSON(w, http.StatusOK, s.publicDeploy(*d))
}

func (s *Server) handleCreateDeploy(w http.ResponseWriter, r *http.Request) {
	auth := s.requireTeam(w, r)
	if auth == nil {
		return
	}
	ct := r.Header.Get("Content-Type")
	var (
		appName    string
		ref        string
		port       = 8080
		healthPath = "/health"
		env        = map[string]string{}
		artifactID string
		fromGit    bool
		gitRepo    string
		gitBranch  string
		preview    bool
		previewKey string
		strategy   string
	)

	var services []store.AppService

	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(64 << 20); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid multipart: " + err.Error()})
			return
		}
		appName = r.FormValue("appName")
		ref = r.FormValue("ref")
		strategy = r.FormValue("strategy")
		preview = r.FormValue("preview") == "1" || strings.EqualFold(r.FormValue("preview"), "true")
		previewKey = firstNonEmpty(r.FormValue("previewKey"), r.FormValue("pr"), r.FormValue("key"))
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
		if v := r.FormValue("services"); v != "" {
			_ = json.Unmarshal([]byte(v), &services)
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
			AppName    string             `json:"appName"`
			Ref        string             `json:"ref"`
			Port       int                `json:"port"`
			HealthPath string             `json:"healthPath"`
			Env        map[string]string  `json:"env"`
			Services   []store.AppService `json:"services"`
			SourcePath string             `json:"sourcePath"`
			Source     string             `json:"source"` // "github" | ""
			Repo       string             `json:"repo"`
			Branch     string             `json:"branch"`
			Preview    bool               `json:"preview"`
			PreviewKey string             `json:"previewKey"`
			PR         any                `json:"pr"`
			Strategy   string             `json:"strategy"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
			return
		}
		appName = req.AppName
		ref = req.Ref
		strategy = req.Strategy
		preview = req.Preview
		previewKey = firstNonEmpty(req.PreviewKey, stringifyAny(req.PR))
		if req.Port > 0 {
			port = req.Port
		}
		if req.HealthPath != "" {
			healthPath = req.HealthPath
		}
		if req.Env != nil {
			env = req.Env
		}
		services = req.Services
		source := strings.ToLower(strings.TrimSpace(req.Source))
		if source == "github" || source == "git" || req.Repo != "" {
			fromGit = true
			gitRepo = req.Repo
			gitBranch = req.Branch
		} else if req.SourcePath != "" {
			artifactID = "path:" + req.SourcePath
		} else {
			// Allow deploy-from-linked-repo when app already exists.
			fromGit = true
		}
	}
	if strategy != "" {
		if store.NormalizeStrategy(strategy) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "strategy must be rolling or recreate"})
			return
		}
		strategy = store.NormalizeStrategy(strategy)
	}
	if primary := store.PrimaryService(services); primary != nil {
		if primary.Port > 0 {
			port = primary.Port
		}
		if primary.HealthPath != "" {
			healthPath = primary.HealthPath
		}
	}

	if appName == "" {
		appName = "untitled-app"
	}

	if preview {
		if previewKey == "" {
			previewKey = fmt.Sprintf("manual-%d", time.Now().UTC().Unix()%100000)
		}
		d, prev, err := s.queuePreviewDeploy(appName, previewKey, ref, env, port, healthPath, services, artifactID, fromGit, gitRepo, gitBranch, auth.Team.ID)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]any{
			"id":      d.ID,
			"status":  d.Status,
			"message": d.Message,
			"kind":    d.Kind,
			"url":     s.AppURL(prev.Slug),
			"preview": s.publicApp(prev),
			"deploy":  d,
		})
		return
	}

	slug := slugify(appName)

	if fromGit {
		app, ok := s.Store.GetAppBySlug(slug)
		if ok && app != nil && !s.canAccessApp(auth, app) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "app belongs to another team"})
			return
		}
		if !ok {
			// Create + optional link
			var err error
			app, err = s.Store.CreateOrUpdateApp(appName, slug, port, healthPath, env, auth.Team.ID)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			if gitRepo != "" {
				if gitBranch == "" {
					gitBranch = "main"
				}
				secret := os.Getenv("BAKS_GITHUB_WEBHOOK_SECRET")
				if secret == "" {
					secret = randomHex(16)
				}
				app, err = s.Store.LinkAppRepo(app.ID, gitRepo, gitBranch, secret, auth.User.ID)
				if err != nil {
					writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
					return
				}
			}
		} else if gitRepo != "" {
			if gitBranch == "" {
				gitBranch = app.GitHubBranch
				if gitBranch == "" {
					gitBranch = "main"
				}
			}
			secret := app.GitHubWebhookSecret
			if secret == "" {
				secret = os.Getenv("BAKS_GITHUB_WEBHOOK_SECRET")
			}
			if secret == "" {
				secret = randomHex(16)
			}
			var err error
			app, err = s.Store.LinkAppRepo(app.ID, gitRepo, gitBranch, secret, auth.User.ID)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
		}
		if app.GitHubRepo == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": "app has no linked repo — pass JSON repo/source=github, or upload multipart source / sourcePath",
			})
			return
		}
		d, _, err := s.queueGitDeploy(app, ref, env, port, healthPath, strategy, auth.User.ID)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusAccepted, d)
		return
	}

	if ref == "" {
		ref = "local"
	}
	if existing, ok := s.Store.GetAppBySlug(slug); ok && existing != nil {
		if !s.canAccessApp(auth, existing) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "app belongs to another team"})
			return
		}
	}
	app, err := s.Store.CreateOrUpdateApp(appName, slug, port, healthPath, env, auth.Team.ID, services)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	app.Env = s.mergeAddonEnv(app.ID, app.Env)
	if len(services) > 0 {
		app.Services = services
	}
	d, err := s.Store.CreateDeployWithStrategy(app, ref, artifactID, "deploy", strategy)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusAccepted, d)
}

func (s *Server) handleGetArtifact(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if strings.HasPrefix(id, "path:") || strings.HasPrefix(id, "git:") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "path/git artifacts are materialized on the agent host"})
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
	_, _ = s.Store.ExpireDuePreviews()
	job, err := s.Store.ClaimNextJob()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if job == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	// Decrypt secrets into the agent payload only — never persist plaintext in deploys.env.
	runtimeEnv := s.mergeRuntimeEnv(job.AppID, job.Env)
	appSlug := slugify(job.AppName)
	if app, ok := s.Store.GetApp(job.AppID); ok && app != nil && app.Slug != "" {
		appSlug = app.Slug
		// Prefer parent secrets for preview apps.
		secretAppID := app.ID
		if app.Kind == "preview" && app.ParentAppID != "" {
			secretAppID = app.ParentAppID
		}
		runtimeEnv = s.mergeRuntimeEnv(secretAppID, job.Env)
	}
	replicas := store.EffectiveReplicas(job.Replicas)
	scaleService := job.ScaleService
	previousImage := ""
	if n, svc, ok := store.ParseScaleCommit(job.Commit); ok {
		replicas = store.EffectiveReplicas(n)
		if svc != "" {
			scaleService = svc
		}
	}
	if app, ok := s.Store.GetApp(job.AppID); ok && app != nil {
		previousImage = app.PreviousImage
		if job.Kind != "scale" {
			replicas = store.EffectiveReplicas(app.Replicas)
		} else if replicas < 1 {
			replicas = store.EffectiveReplicas(app.Replicas)
		}
		if scaleService == "" && job.Kind == "scale" && len(app.Services) > 0 {
			if primary := store.PrimaryService(app.Services); primary != nil {
				scaleService = primary.Name
			}
		}
		if len(job.Services) > 0 {
			job.Services = store.MergeServiceReplicas(app.Services, job.Services)
		}
		// For rolling abort, the "previous" image is whatever is currently live
		// before this deploy completes (apps.image). Rollback jobs already target
		// PreviousImage as job.Image — pass the current image so abort can restore.
		if job.Kind == "deploy" || job.Kind == "restart" {
			previousImage = app.Image
		} else if job.Kind == "rollback" {
			previousImage = app.Image // current (pre-rollback) image for abort restore
		}
	}
	strategy := store.ResolveStrategy(job.Strategy, replicas, job.Kind)
	payload := map[string]any{
		"id":            job.ID,
		"appId":         job.AppID,
		"appName":       job.AppName,
		"appSlug":       appSlug,
		"status":        job.Status,
		"kind":          job.Kind,
		"commit":        job.Commit,
		"message":       job.Message,
		"artifactId":    job.ArtifactID,
		"image":         job.Image,
		"port":          job.Port,
		"healthPath":    job.HealthPath,
		"env":           runtimeEnv,
		"services":      job.Services,
		"replicas":      replicas,
		"scaleService":  scaleService,
		"strategy":      strategy,
		"previousImage": previousImage,
	}
	if git, err := s.gitSourceForDeploy(job); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "git source: " + err.Error()})
		return
	} else if git != nil {
		payload["git"] = git
	}
	writeJSON(w, http.StatusOK, payload)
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

func corsAllowedOrigins() []string {
	var out []string
	if v := strings.TrimSpace(os.Getenv("BAKS_CORS_ORIGINS")); v != "" {
		for _, p := range strings.Split(v, ",") {
			p = strings.TrimSpace(p)
			if p != "" {
				out = append(out, p)
			}
		}
	}
	if dash := strings.TrimSpace(os.Getenv("BAKS_DASHBOARD_URL")); dash != "" {
		out = append(out, strings.TrimRight(dash, "/"))
	}
	if len(out) == 0 {
		out = []string{"http://127.0.0.1:43121", "http://localhost:43121"}
	}
	return out
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := strings.TrimSpace(r.Header.Get("Origin"))
		allowed := corsAllowedOrigins()
		matched := ""
		for _, a := range allowed {
			if origin != "" && strings.EqualFold(origin, a) {
				matched = origin
				break
			}
		}
		if matched != "" {
			w.Header().Set("Access-Control-Allow-Origin", matched)
			w.Header().Set("Vary", "Origin")
		} else if origin == "" {
			// Non-browser clients (CLI/agent): no CORS header needed.
		} else if len(allowed) > 0 {
			// Unmatched Origin: omit Allow-Origin so the browser blocks the call.
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, PUT, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Baks-Team")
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
