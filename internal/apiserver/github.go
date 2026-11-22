package apiserver

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	gh "github.com/cloudwithbaks/baks/internal/github"
	"github.com/cloudwithbaks/baks/internal/store"
)

type GitHubConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	PublicURL    string // control plane public URL for webhook hints
	FixtureSrc   string
	DataDir      string
	DashboardURL string
}

func (s *Server) githubStatusPayloadForUser(userID string) map[string]any {
	var conn *store.GitHubConnection
	ok := false
	if userID != "" {
		conn, ok = s.Store.GetGitHubConnectionForUser(userID)
	}
	oauthReady := s.GitHub.ClientID != "" && s.GitHub.ClientSecret != ""
	mode := "disconnected"
	login := ""
	avatar := ""
	connected := false
	tokenSet := false
	var connectedAt any
	if ok && conn != nil {
		mode = conn.Mode
		login = conn.Login
		avatar = conn.AvatarURL
		connected = true
		tokenSet = conn.TokenSet
		connectedAt = conn.ConnectedAt
	}
	note := "Connect your GitHub account with OAuth, a personal access token, or local fixture (dev) mode."
	if !oauthReady {
		note = "OAuth not configured (set BAKS_GITHUB_CLIENT_ID + BAKS_GITHUB_CLIENT_SECRET). Use PAT paste or Connect fixture (dev)."
	}
	if connected && mode == "dev" {
		note = "Dev mode uses a local bare git repo built from examples/hello — no GitHub credentials required."
	}
	return map[string]any{
		"connected":       connected,
		"mode":            mode,
		"login":           login,
		"avatarUrl":       avatar,
		"tokenSet":        tokenSet,
		"connectedAt":     connectedAt,
		"oauthConfigured": oauthReady,
		"webhookURL":      strings.TrimRight(s.GitHub.PublicURL, "/") + "/v1/webhooks/github",
		"fixtureRepo":     gh.FixtureFullName,
		"note":            note,
	}
}

func (s *Server) githubStatusPayload(r *http.Request) map[string]any {
	userID := ""
	if a := authFrom(r); a != nil && a.User != nil {
		userID = a.User.ID
	}
	return s.githubStatusPayloadForUser(userID)
}

func (s *Server) handleGitHubStatus(w http.ResponseWriter, r *http.Request) {
	auth := s.requireAuth(w, r)
	if auth == nil {
		return
	}
	writeJSON(w, http.StatusOK, s.githubStatusPayloadForUser(auth.User.ID))
}

func (s *Server) handleGitHubConnect(w http.ResponseWriter, r *http.Request) {
	auth := s.requireAuth(w, r)
	if auth == nil {
		return
	}
	var req struct {
		Mode  string `json:"mode"`  // pat | dev
		Token string `json:"token"` // required for pat
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode == "" {
		if req.Token != "" {
			mode = "pat"
		} else {
			mode = "dev"
		}
	}

	switch mode {
	case "dev":
		bare, err := gh.EnsureFixtureRepo(s.GitHub.DataDir, s.GitHub.FixtureSrc)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "fixture repo: " + err.Error()})
			return
		}
		conn, err := s.Store.UpsertGitHubConnectionForUser(auth.User.ID, "dev", "dev", "fixture:"+bare, "")
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"connection": publicConnection(conn),
			"repos":      gh.FixtureRepos(bare),
			"note":       "Connected in fixture (dev) mode. Link an app to " + gh.FixtureFullName + ".",
		})
	case "pat":
		token := strings.TrimSpace(req.Token)
		if token == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "token required for PAT connect"})
			return
		}
		user, err := gh.NewClient(token).GetUser()
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "GitHub token rejected: " + err.Error()})
			return
		}
		conn, err := s.Store.UpsertGitHubConnectionForUser(auth.User.ID, "pat", user.Login, token, user.AvatarURL)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"connection": publicConnection(conn),
			"note":       "Connected via personal access token as @" + user.Login,
		})
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "mode must be pat or dev (use POST /v1/github/oauth/start for OAuth)"})
	}
}

func (s *Server) handleGitHubDisconnect(w http.ResponseWriter, r *http.Request) {
	auth := s.requireAuth(w, r)
	if auth == nil {
		return
	}
	if err := s.Store.ClearGitHubConnectionForUser(auth.User.ID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"disconnected": true})
}

func (s *Server) handleGitHubRepos(w http.ResponseWriter, r *http.Request) {
	auth := s.requireAuth(w, r)
	if auth == nil {
		return
	}
	conn, ok := s.Store.GetGitHubConnectionForUser(auth.User.ID)
	if !ok || conn == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "GitHub not connected — connect your account first"})
		return
	}
	if conn.Mode == "dev" {
		bare := strings.TrimPrefix(conn.Token, "fixture:")
		if bare == "" || bare == conn.Token {
			var err error
			bare, err = gh.EnsureFixtureRepo(s.GitHub.DataDir, s.GitHub.FixtureSrc)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"repos": gh.FixtureRepos(bare), "mode": "dev"})
		return
	}
	repos, err := gh.NewClient(conn.Token).ListRepos()
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"repos": repos, "mode": conn.Mode})
}

// handleGitHubOAuthStart creates a pending OAuth state bound to the logged-in user
// and returns the GitHub authorize URL (JSON). GET redirects for backwards compat
// only when a pending state cookie exists — prefer POST from the dashboard.
func (s *Server) handleGitHubOAuthStart(w http.ResponseWriter, r *http.Request) {
	if s.GitHub.ClientID == "" || s.GitHub.ClientSecret == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "OAuth not configured",
			"hint":  "Set BAKS_GITHUB_CLIENT_ID and BAKS_GITHUB_CLIENT_SECRET, or use PAT / fixture (dev) connect",
		})
		return
	}

	auth := s.requireAuth(w, r)
	if auth == nil {
		return
	}

	state := randomHex(16)
	if err := s.Store.CreateGitHubOAuthPending(state, auth.User.ID, 10*time.Minute); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	redirect := s.GitHub.RedirectURL
	if redirect == "" {
		redirect = strings.TrimRight(s.GitHub.PublicURL, "/") + "/v1/github/oauth/callback"
	}
	q := url.Values{}
	q.Set("client_id", s.GitHub.ClientID)
	q.Set("redirect_uri", redirect)
	q.Set("scope", "repo read:user")
	q.Set("state", state)
	authorizeURL := "https://github.com/login/oauth/authorize?" + q.Encode()

	if r.Method == http.MethodGet {
		http.Redirect(w, r, authorizeURL, http.StatusFound)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"authorizeUrl": authorizeURL, "state": state})
}

func (s *Server) handleGitHubOAuthCallback(w http.ResponseWriter, r *http.Request) {
	if errParam := r.URL.Query().Get("error"); errParam != "" {
		http.Redirect(w, r, s.dashboardRedirect("github_error="+url.QueryEscape(errParam)), http.StatusFound)
		return
	}
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")
	userID, ok := s.Store.TakeGitHubOAuthPending(state)
	if !ok || userID == "" {
		http.Redirect(w, r, s.dashboardRedirect("github_error=invalid_state"), http.StatusFound)
		return
	}
	redirect := s.GitHub.RedirectURL
	if redirect == "" {
		redirect = strings.TrimRight(s.GitHub.PublicURL, "/") + "/v1/github/oauth/callback"
	}
	token, err := gh.ExchangeCode(s.GitHub.ClientID, s.GitHub.ClientSecret, code, redirect)
	if err != nil {
		http.Redirect(w, r, s.dashboardRedirect("github_error="+url.QueryEscape(err.Error())), http.StatusFound)
		return
	}
	user, err := gh.NewClient(token).GetUser()
	if err != nil {
		http.Redirect(w, r, s.dashboardRedirect("github_error="+url.QueryEscape(err.Error())), http.StatusFound)
		return
	}
	if _, err := s.Store.UpsertGitHubConnectionForUser(userID, "oauth", user.Login, token, user.AvatarURL); err != nil {
		http.Redirect(w, r, s.dashboardRedirect("github_error=store_failed"), http.StatusFound)
		return
	}
	http.Redirect(w, r, s.dashboardRedirect("github=connected"), http.StatusFound)
}

func (s *Server) dashboardRedirect(query string) string {
	base := s.GitHub.DashboardURL
	if base == "" {
		base = "http://127.0.0.1:43121"
	}
	if strings.Contains(base, "?") {
		return base + "&" + query
	}
	return base + "?" + query
}

func (s *Server) handleLinkRepo(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Repo          string `json:"repo"`
		Branch        string `json:"branch"`
		WebhookSecret string `json:"webhookSecret"`
		AppName       string `json:"appName"`
		Port          int    `json:"port"`
		HealthPath    string `json:"healthPath"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	if req.Repo == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "repo required (owner/name)"})
		return
	}
	if _, _, err := gh.ParseRepoFullName(req.Repo); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if req.Branch == "" {
		req.Branch = "main"
	}
	if req.WebhookSecret == "" {
		req.WebhookSecret = os.Getenv("BAKS_GITHUB_WEBHOOK_SECRET")
	}
	if req.WebhookSecret == "" {
		req.WebhookSecret = randomHex(16)
	}

	auth := s.requireTeam(w, r)
	if auth == nil {
		return
	}
	id := r.PathValue("id")
	app, ok := s.resolveApp(id)
	if ok && !s.canAccessApp(auth, app) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "app not found"})
		return
	}
	if !ok {
		name := req.AppName
		if name == "" {
			name = id
		}
		port := req.Port
		if port <= 0 {
			port = 8080
		}
		health := req.HealthPath
		if health == "" {
			health = "/health"
		}
		var err error
		app, err = s.Store.CreateOrUpdateApp(name, slugify(name), port, health, map[string]string{}, auth.Team.ID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
	}

	app, err := s.Store.LinkAppRepo(app.ID, req.Repo, req.Branch, req.WebhookSecret, auth.User.ID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"app":           app,
		"webhookURL":    strings.TrimRight(s.GitHub.PublicURL, "/") + "/v1/webhooks/github",
		"webhookSecret": req.WebhookSecret,
		"note":          "Repo linked. Store webhookSecret for GitHub; it is not shown again via list APIs. Deploy with ./bin/baks deploy --name " + app.Slug + " (no --dir), or push to trigger the webhook.",
	})
}

func (s *Server) handleUnlinkRepo(w http.ResponseWriter, r *http.Request) {
	checked, _ := s.resolveAppForAuth(w, r, r.PathValue("id"))
	if checked == nil {
		return
	}
	app, err := s.Store.UnlinkAppRepo(checked.ID)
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

func (s *Server) handleDeployFromRepo(w http.ResponseWriter, r *http.Request) {
	auth := s.requireTeam(w, r)
	if auth == nil {
		return
	}
	app, _ := s.resolveAppForAuth(w, r, r.PathValue("id"))
	if app == nil {
		return
	}
	var req struct {
		Ref        string            `json:"ref"`
		Env        map[string]string `json:"env"`
		Port       int               `json:"port"`
		HealthPath string            `json:"healthPath"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	d, app, err := s.queueGitDeploy(app, req.Ref, req.Env, req.Port, req.HealthPath, "", auth.User.ID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"deploy": d, "app": app})
}

func (s *Server) queueGitDeploy(app *store.App, ref string, env map[string]string, port int, healthPath, strategy, fallbackUserID string) (*store.Deploy, *store.App, error) {
	if app.GitHubRepo == "" {
		return nil, nil, fmt.Errorf("app is not linked to a GitHub repo — POST /v1/apps/%s/repo first", app.Slug)
	}
	conn, ok := s.Store.ResolveGitHubConnectionForApp(app, fallbackUserID)
	if !ok || conn == nil {
		return nil, nil, fmt.Errorf("GitHub not connected — the user who linked this repo (or you) must connect GitHub")
	}
	if ref == "" {
		ref = app.GitHubBranch
	}
	if ref == "" {
		ref = "main"
	}
	if port <= 0 {
		port = app.Port
	}
	if healthPath == "" {
		healthPath = app.HealthPath
	}
	if env == nil {
		env = app.Env
	}
	env = s.mergeAddonEnv(app.ID, env)
	teamID := app.TeamID
	if teamID == "" {
		teamID = store.DefaultTeamID
	}
	updated, err := s.Store.CreateOrUpdateApp(app.Name, app.Slug, port, healthPath, env, teamID, app.Services)
	if err != nil {
		return nil, nil, err
	}
	updated.GitHubRepo = app.GitHubRepo
	updated.GitHubBranch = app.GitHubBranch
	updated.GitHubLinkedBy = app.GitHubLinkedBy
	if updated.GitHubLinkedBy == "" && fallbackUserID != "" {
		updated.GitHubLinkedBy = fallbackUserID
		_, _ = s.Store.LinkAppRepo(updated.ID, updated.GitHubRepo, updated.GitHubBranch, app.GitHubWebhookSecret, fallbackUserID)
	}
	updated.Env = s.mergeAddonEnv(updated.ID, updated.Env)
	if len(app.Services) > 0 {
		updated.Services = app.Services
	}
	updated.Replicas = app.Replicas
	artifactID := "git:" + app.GitHubRepo + "@" + ref
	d, err := s.Store.CreateDeployWithStrategy(updated, ref, artifactID, "deploy", strategy)
	if err != nil {
		return nil, nil, err
	}
	return d, updated, nil
}

func (s *Server) handleGitHubWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "could not read body"})
		return
	}
	event := r.Header.Get("X-GitHub-Event")
	if event == "ping" {
		writeJSON(w, http.StatusOK, map[string]string{"ok": "pong"})
		return
	}
	if event == "pull_request" {
		s.handleGitHubPullRequestWebhook(w, r, body)
		return
	}
	if event != "" && event != "push" {
		writeJSON(w, http.StatusOK, map[string]string{"ignored": event})
		return
	}

	push, err := gh.ParsePushEvent(body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if push.Deleted {
		writeJSON(w, http.StatusOK, map[string]string{"ignored": "deleted ref"})
		return
	}
	branch := push.Branch()
	if branch == "" {
		writeJSON(w, http.StatusOK, map[string]string{"ignored": "not a branch push"})
		return
	}

	policy, _ := s.Store.GetDeployPolicy()
	isProd := policy.IsProductionBranch(branch)

	devMode := s.Store.AnyDevGitHubConnection()

	if isProd {
		apps, err := s.Store.ListAppsByGitHubRepo(push.Repository.FullName, branch)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if len(apps) == 0 {
			all, _ := s.Store.ListAppsByGitHubRepoAnyBranch(push.Repository.FullName)
			for _, a := range all {
				if a.GitHubBranch == "" || strings.EqualFold(a.GitHubBranch, branch) || policy.IsProductionBranch(a.GitHubBranch) {
					apps = append(apps, a)
				}
			}
		}
		if len(apps) == 0 {
			writeJSON(w, http.StatusOK, map[string]any{
				"matched": 0,
				"repo":    push.Repository.FullName,
				"branch":  branch,
				"target":  "production",
				"note":    "No apps linked to this repo/branch",
			})
			return
		}
		var deploys []any
		for i := range apps {
			app := apps[i]
			if !devMode {
				secret := webhookSecretForApp(&app)
				if err := gh.VerifySignature(secret, body, r.Header.Get("X-Hub-Signature-256")); err != nil {
					writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
					return
				}
			}
			ref := push.CommitSHA()
			if ref == "" {
				ref = branch
			}
			d, _, err := s.queueGitDeploy(&app, ref, nil, 0, "", "", app.GitHubLinkedBy)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			deploys = append(deploys, d)
		}
		writeJSON(w, http.StatusAccepted, map[string]any{
			"matched": len(apps),
			"deploys": deploys,
			"repo":    push.Repository.FullName,
			"branch":  branch,
			"target":  "production",
		})
		return
	}

	if !policy.PreviewNonProdBranches {
		writeJSON(w, http.StatusOK, map[string]any{
			"matched": 0,
			"repo":    push.Repository.FullName,
			"branch":  branch,
			"target":  "ignored",
			"note":    "Non-production push ignored (enable previewNonProductionBranches or open a PR)",
		})
		return
	}

	parents, err := s.Store.ListAppsByGitHubRepoAnyBranch(push.Repository.FullName)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if len(parents) == 0 {
		writeJSON(w, http.StatusOK, map[string]any{
			"matched": 0,
			"repo":    push.Repository.FullName,
			"branch":  branch,
			"target":  "preview",
			"note":    "No production apps linked to this repo",
		})
		return
	}

	ref := push.CommitSHA()
	if ref == "" {
		ref = branch
	}
	var deploys []any
	var previews []any
	for i := range parents {
		parent := parents[i]
		if !devMode {
			if err := gh.VerifySignature(webhookSecretForApp(&parent), body, r.Header.Get("X-Hub-Signature-256")); err != nil {
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
				return
			}
		}
		d, prev, err := s.queuePreviewDeploy(parent.Slug, "branch-"+branch, ref, nil, parent.Port, parent.HealthPath, parent.Services, "", true, parent.GitHubRepo, branch, parent.TeamID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		deploys = append(deploys, d)
		previews = append(previews, s.publicApp(prev))
	}
	writeJSON(w, http.StatusAccepted, map[string]any{
		"matched":  len(parents),
		"deploys":  deploys,
		"previews": previews,
		"repo":     push.Repository.FullName,
		"branch":   branch,
		"target":   "preview",
	})
}

func (s *Server) handleGitHubPullRequestWebhook(w http.ResponseWriter, r *http.Request, body []byte) {
	pr, err := gh.ParsePullRequestEvent(body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	policy, _ := s.Store.GetDeployPolicy()
	if !policy.PreviewPullRequests {
		writeJSON(w, http.StatusOK, map[string]any{
			"ignored": "previewPullRequests disabled",
			"action":  pr.Action,
			"number":  pr.Number,
		})
		return
	}

	parents, err := s.Store.ListAppsByGitHubRepoAnyBranch(pr.Repository.FullName)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if len(parents) == 0 {
		writeJSON(w, http.StatusOK, map[string]any{
			"matched": 0,
			"repo":    pr.Repository.FullName,
			"pr":      pr.Number,
			"note":    "No production apps linked to this repo",
		})
		return
	}

	key := pr.PreviewKey()
	if key == "" {
		writeJSON(w, http.StatusOK, map[string]string{"ignored": "missing PR number"})
		return
	}

	devMode := s.Store.AnyDevGitHubConnection()
	if !devMode {
		for i := range parents {
			if err := gh.VerifySignature(webhookSecretForApp(&parents[i]), body, r.Header.Get("X-Hub-Signature-256")); err != nil {
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
				return
			}
			break
		}
	}

	if pr.IsCloseAction() {
		var destroyed []any
		for i := range parents {
			parent := parents[i]
			prev, ok := s.Store.FindPreview(parent.ID, key)
			if !ok || prev == nil {
				slug := store.PreviewSlug(key, parent.Slug)
				prev, ok = s.Store.GetAppBySlug(slug)
			}
			if !ok || prev == nil || prev.Kind != "preview" {
				continue
			}
			d, app, err := s.Store.QueueDestroy(prev.ID)
			if err != nil {
				continue
			}
			destroyed = append(destroyed, map[string]any{"deploy": d, "preview": s.publicApp(app)})
		}
		writeJSON(w, http.StatusAccepted, map[string]any{
			"action":    "closed",
			"pr":        pr.Number,
			"destroyed": destroyed,
			"repo":      pr.Repository.FullName,
		})
		return
	}

	if !pr.IsSyncAction() {
		writeJSON(w, http.StatusOK, map[string]any{"ignored": pr.Action, "pr": pr.Number})
		return
	}

	ref := pr.HeadSHA()
	if ref == "" {
		ref = pr.PullRequest.Head.Ref
	}
	var deploys []any
	var previews []any
	for i := range parents {
		parent := parents[i]
		d, prev, err := s.queuePreviewDeploy(parent.Slug, key, ref, nil, parent.Port, parent.HealthPath, parent.Services, "", true, parent.GitHubRepo, pr.PullRequest.Head.Ref, parent.TeamID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		deploys = append(deploys, d)
		previews = append(previews, s.publicApp(prev))
	}
	writeJSON(w, http.StatusAccepted, map[string]any{
		"action":   pr.Action,
		"pr":       pr.Number,
		"matched":  len(parents),
		"deploys":  deploys,
		"previews": previews,
		"repo":     pr.Repository.FullName,
		"target":   "preview",
		"urls": func() []string {
			var u []string
			for _, p := range previews {
				if a, ok := p.(*store.App); ok {
					u = append(u, s.AppURL(a.Slug))
				}
			}
			return u
		}(),
	})
}

// gitSourceForDeploy resolves clone instructions for the agent (token-bearing URL).
func (s *Server) gitSourceForDeploy(d *store.Deploy) (map[string]any, error) {
	if d == nil || !strings.HasPrefix(d.ArtifactID, "git:") {
		return nil, nil
	}
	spec := strings.TrimPrefix(d.ArtifactID, "git:")
	repo := d.Commit
	ref := d.Commit
	if at := strings.LastIndex(spec, "@"); at >= 0 {
		repo = spec[:at]
		ref = spec[at+1:]
	} else {
		repo = spec
	}

	var app *store.App
	if d.AppID != "" {
		if a, ok := s.Store.GetApp(d.AppID); ok {
			app = a
		}
	}
	conn, ok := s.Store.ResolveGitHubConnectionForApp(app, "")
	if !ok || conn == nil {
		return nil, fmt.Errorf("GitHub not connected for this app — reconnect GitHub and redeploy")
	}

	out := map[string]any{
		"repo": repo,
		"ref":  ref,
	}
	if conn.Mode == "dev" {
		bare := strings.TrimPrefix(conn.Token, "fixture:")
		if bare == "" || bare == conn.Token {
			var err error
			bare, err = gh.EnsureFixtureRepo(s.GitHub.DataDir, s.GitHub.FixtureSrc)
			if err != nil {
				return nil, err
			}
		}
		if !strings.EqualFold(repo, gh.FixtureFullName) {
			return nil, fmt.Errorf("dev mode only serves %s (got %s)", gh.FixtureFullName, repo)
		}
		out["cloneURL"] = "file://" + bare
		out["fixture"] = true
		return out, nil
	}

	cloneURL := "https://github.com/" + repo + ".git"
	out["cloneURL"] = gh.AuthenticatedCloneURL(cloneURL, conn.Token)
	return out, nil
}

func publicConnection(c *store.GitHubConnection) map[string]any {
	if c == nil {
		return nil
	}
	return map[string]any{
		"mode":        c.Mode,
		"login":       c.Login,
		"avatarUrl":   c.AvatarURL,
		"connected":   c.Connected,
		"connectedAt": c.ConnectedAt,
		"tokenSet":    c.TokenSet,
	}
}

func webhookSecretForApp(app *store.App) string {
	if app != nil {
		if s := strings.TrimSpace(app.GitHubWebhookSecret); s != "" {
			return s
		}
	}
	return strings.TrimSpace(os.Getenv("BAKS_GITHUB_WEBHOOK_SECRET"))
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}
