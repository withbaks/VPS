package apiserver

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/cloudwithbaks/baks/internal/store"
)

func (s *Server) registerPreviewRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/policy", s.handleGetPolicy)
	mux.HandleFunc("PUT /v1/policy", s.handlePutPolicy)
	mux.HandleFunc("GET /v1/previews", s.handleListPreviews)
	mux.HandleFunc("POST /v1/previews", s.handleCreatePreview)
	mux.HandleFunc("DELETE /v1/previews/{id}", s.handleDestroyPreview)
	mux.HandleFunc("POST /v1/previews/{id}/destroy", s.handleDestroyPreview)
}

func (s *Server) handleGetPolicy(w http.ResponseWriter, r *http.Request) {
	_, _ = s.Store.ExpireDuePreviews()
	p, err := s.Store.GetDeployPolicy()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"policy":  p,
		"defaults": store.DefaultDeployPolicy(),
		"note":    "Production branches auto-deploy in place. Pull requests get ephemeral preview URLs (pr-N-<app>).",
	})
}

func (s *Server) handlePutPolicy(w http.ResponseWriter, r *http.Request) {
	var req store.DeployPolicy
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	p, err := s.Store.SetDeployPolicy(req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"policy": p})
}

func (s *Server) handleListPreviews(w http.ResponseWriter, r *http.Request) {
	auth := s.requireTeam(w, r)
	if auth == nil {
		return
	}
	_, _ = s.Store.ExpireDuePreviews()
	apps, err := s.Store.ListPreviewApps()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	out := make([]*store.App, 0, len(apps))
	for i := range apps {
		if !s.canAccessApp(auth, &apps[i]) {
			continue
		}
		out = append(out, s.publicApp(&apps[i]))
	}
	p, _ := s.Store.GetDeployPolicy()
	writeJSON(w, http.StatusOK, map[string]any{
		"previews": out,
		"policy":   p,
		"team":     auth.Team.Slug,
		"hint":     "Tear down with DELETE /v1/previews/{id} or baks preview destroy",
	})
}

func (s *Server) handleCreatePreview(w http.ResponseWriter, r *http.Request) {
	auth := s.requireTeam(w, r)
	if auth == nil {
		return
	}
	ct := r.Header.Get("Content-Type")
	var (
		parentName string
		previewKey string
		ref        string
		port       = 8080
		healthPath = "/health"
		env        = map[string]string{}
		artifactID string
		fromGit    bool
		gitRepo    string
		gitBranch  string
		services   []store.AppService
	)

	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(64 << 20); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid multipart: " + err.Error()})
			return
		}
		parentName = firstNonEmpty(r.FormValue("appName"), r.FormValue("parent"), r.FormValue("name"))
		previewKey = firstNonEmpty(r.FormValue("previewKey"), r.FormValue("pr"), r.FormValue("key"))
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
			Parent     string             `json:"parent"`
			Name       string             `json:"name"`
			PreviewKey string             `json:"previewKey"`
			PR         any                `json:"pr"`
			Key        string             `json:"key"`
			Ref        string             `json:"ref"`
			Port       int                `json:"port"`
			HealthPath string             `json:"healthPath"`
			Env        map[string]string  `json:"env"`
			Services   []store.AppService `json:"services"`
			Source     string             `json:"source"`
			Repo       string             `json:"repo"`
			Branch     string             `json:"branch"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
			return
		}
		parentName = firstNonEmpty(req.AppName, req.Parent, req.Name)
		previewKey = firstNonEmpty(req.PreviewKey, req.Key, stringifyAny(req.PR))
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
		services = req.Services
		source := strings.ToLower(strings.TrimSpace(req.Source))
		if source == "github" || source == "git" || req.Repo != "" {
			fromGit = true
			gitRepo = req.Repo
			gitBranch = req.Branch
		}
	}

	if parentName == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "parent app name required"})
		return
	}
	if previewKey == "" {
		previewKey = fmt.Sprintf("manual-%d", time.Now().UTC().Unix()%100000)
	}

	d, preview, err := s.queuePreviewDeploy(parentName, previewKey, ref, env, port, healthPath, services, artifactID, fromGit, gitRepo, gitBranch, auth.Team.ID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{
		"deploy":  d,
		"preview": s.publicApp(preview),
		"url":     s.AppURL(preview.Slug),
		"note":    "Preview does not replace production " + parentName,
	})
}

func (s *Server) handleDestroyPreview(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	app, _ := s.resolveAppForAuth(w, r, id)
	if app == nil {
		return
	}
	if app.Kind != "preview" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "not a preview app — refuse to destroy production via this endpoint"})
		return
	}
	d, app, err := s.Store.QueueDestroy(app.ID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{
		"deploy":  d,
		"preview": s.publicApp(app),
		"message": "Teardown queued",
	})
}

func (s *Server) queuePreviewDeploy(
	parentName, previewKey, ref string,
	env map[string]string, port int, healthPath string,
	services []store.AppService, artifactID string,
	fromGit bool, gitRepo, gitBranch string,
	teamID string,
) (*store.Deploy, *store.App, error) {
	policy, err := s.Store.GetDeployPolicy()
	if err != nil {
		return nil, nil, err
	}
	if teamID == "" {
		teamID = store.DefaultTeamID
	}
	parentSlug := slugify(parentName)
	parent, ok := s.Store.GetAppBySlug(parentSlug)
	if !ok || parent == nil {
		// Create a lightweight production parent shell so previews have something to hang off.
		parent, err = s.Store.CreateOrUpdateApp(parentName, parentSlug, port, healthPath, map[string]string{}, teamID, services)
		if err != nil {
			return nil, nil, err
		}
		if fromGit && gitRepo != "" {
			if gitBranch == "" {
				gitBranch = "main"
			}
			secret := randomHex(16)
			parent, err = s.Store.LinkAppRepo(parent.ID, gitRepo, gitBranch, secret, "")
			if err != nil {
				return nil, nil, err
			}
		}
	}
	if parent.Kind == "preview" {
		return nil, nil, fmt.Errorf("parent %s is itself a preview", parent.Slug)
	}

	if ref == "" {
		ref = "preview"
	}
	env = s.mergeAddonEnv(parent.ID, env)

	preview, err := s.Store.EnsurePreviewApp(parent, previewKey, ref, port, healthPath, env, services, policy.PreviewTTLHours)
	if err != nil {
		return nil, nil, err
	}
	preview.Env = s.mergeAddonEnv(parent.ID, preview.Env)

	if fromGit || (artifactID == "" && parent.GitHubRepo != "") {
		repo := parent.GitHubRepo
		if gitRepo != "" {
			repo = gitRepo
		}
		if repo == "" {
			return nil, nil, fmt.Errorf("preview git deploy needs a linked parent repo or --repo")
		}
		artifactID = "git:" + repo + "@" + ref
		preview.GitHubRepo = repo
	}
	if artifactID == "" {
		return nil, nil, fmt.Errorf("preview needs source (multipart upload or git)")
	}

	d, err := s.Store.CreateDeploy(preview, ref, artifactID, "deploy")
	if err != nil {
		return nil, nil, err
	}
	return d, preview, nil
}

func (s *Server) policyStatusPayload() map[string]any {
	p, err := s.Store.GetDeployPolicy()
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	previews, _ := s.Store.ListPreviewApps()
	return map[string]any{
		"productionBranches":     p.ProductionBranches,
		"previewPullRequests":    p.PreviewPullRequests,
		"previewNonProdBranches": p.PreviewNonProdBranches,
		"previewTTLHours":        p.PreviewTTLHours,
		"activePreviews":         len(previews),
		"note":                   "main→prod, PRs→preview by default",
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func stringifyAny(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case float64:
		return strconv.FormatInt(int64(t), 10)
	case json.Number:
		return t.String()
	default:
		return fmt.Sprintf("%v", t)
	}
}
