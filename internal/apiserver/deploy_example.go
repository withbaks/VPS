package apiserver

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/cloudwithbaks/baks/internal/github"
)

// POST /v1/deploys/example - deploy the bundled examples/hello without a CLI upload.
func (s *Server) handleDeployExample(w http.ResponseWriter, r *http.Request) {
	auth := s.requireTeam(w, r)
	if auth == nil {
		return
	}

	var req struct {
		AppName    string            `json:"appName"`
		Env        map[string]string `json:"env"`
		Port       int               `json:"port"`
		HealthPath string            `json:"healthPath"`
		Ref        string            `json:"ref"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	appName := strings.TrimSpace(req.AppName)
	if appName == "" {
		appName = "hello"
	}
	port := req.Port
	if port <= 0 {
		port = 8080
	}
	healthPath := strings.TrimSpace(req.HealthPath)
	if healthPath == "" {
		healthPath = "/"
	}
	ref := strings.TrimSpace(req.Ref)
	if ref == "" {
		ref = "example-hello"
	}
	env := req.Env
	if env == nil {
		env = map[string]string{}
	}

	src := github.FindHelloExample()
	if src == "" {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "bundled examples/hello not found on this host — set BAKS_EXAMPLE_HELLO or deploy via CLI",
		})
		return
	}

	tarPath, err := packDirTarGz(src)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "pack example: " + err.Error()})
		return
	}
	defer os.Remove(tarPath)

	data, err := os.ReadFile(tarPath)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "read example tarball: " + err.Error()})
		return
	}

	slug := slugify(appName)
	if existing, ok := s.Store.GetAppBySlug(slug); ok && existing != nil {
		if !s.canAccessApp(auth, existing) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "app belongs to another team"})
			return
		}
	}

	artifactID := fmt.Sprintf("art_%d", time.Now().UTC().UnixNano())
	if err := s.Store.PutArtifact(artifactID, "hello-example.tar.gz", data); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "store artifact: " + err.Error()})
		return
	}

	app, err := s.Store.CreateOrUpdateApp(appName, slug, port, healthPath, env, auth.Team.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	app.Env = s.mergeAddonEnv(app.ID, app.Env)

	d, err := s.Store.CreateDeploy(app, ref, artifactID, "deploy")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	url := s.AppURL(app.Slug)
	httpURL := s.AppHTTPURL(app.Slug)
	openURL := httpURL
	if openURL == "" {
		openURL = url
	}
	writeJSON(w, http.StatusAccepted, map[string]any{
		"id":       d.ID,
		"status":   d.Status,
		"message":  d.Message,
		"kind":     d.Kind,
		"url":      url,
		"httpUrl":  httpURL,
		"deploy":   s.publicDeploy(*d),
		"app":      s.publicApp(app),
		"example":  "hello",
		"source":   src,
		"trustTip": "curl -k " + url,
		"tlsNote":  s.tlsNote(),
		"note":     "Deploying bundled examples/hello. Watch deploy status until running, then open " + openURL + " (HTTP) or the HTTPS URL after trusting the local CA.",
	})
}

func packDirTarGz(dir string) (string, error) {
	tmp, err := os.CreateTemp("", "baks-example-*.tar.gz")
	if err != nil {
		return "", err
	}
	path := tmp.Name()
	tmp.Close()

	cmd := exec.Command("tar", "-czf", path,
		"--exclude=.git",
		"--exclude=node_modules",
		"--exclude=.next",
		"--exclude=bin",
		"-C", dir,
		".",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		os.Remove(path)
		return "", fmt.Errorf("tar: %w: %s", err, string(out))
	}
	return path, nil
}
