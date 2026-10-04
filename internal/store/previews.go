package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var previewKeySafe = regexp.MustCompile(`[^a-z0-9-]+`)

// PreviewSlug builds ephemeral host slug: pr-12-hello, branch-feat-x-hello.
func PreviewSlug(previewKey, parentSlug string) string {
	key := NormalizePreviewKey(previewKey)
	parent := strings.Trim(strings.ToLower(parentSlug), "-")
	if key == "" {
		key = "preview"
	}
	if parent == "" {
		parent = "app"
	}
	slug := key + "-" + parent
	if len(slug) > 48 {
		slug = slug[:48]
		slug = strings.Trim(slug, "-")
	}
	return slug
}

// NormalizePreviewKey turns "PR #12" / "feat/x" into pr-12 / branch-feat-x.
func NormalizePreviewKey(raw string) string {
	raw = strings.TrimSpace(strings.ToLower(raw))
	raw = strings.ReplaceAll(raw, "/", "-")
	raw = strings.ReplaceAll(raw, "_", "-")
	raw = previewKeySafe.ReplaceAllString(raw, "-")
	raw = strings.Trim(raw, "-")
	for strings.Contains(raw, "--") {
		raw = strings.ReplaceAll(raw, "--", "-")
	}
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "pr-") || strings.HasPrefix(raw, "branch-") {
		return raw
	}
	// Numeric → pr-N
	if matched, _ := regexp.MatchString(`^\d+$`, raw); matched {
		return "pr-" + raw
	}
	if strings.HasPrefix(raw, "pr") {
		rest := strings.TrimPrefix(raw, "pr")
		rest = strings.Trim(rest, "-")
		if matched, _ := regexp.MatchString(`^\d+$`, rest); matched {
			return "pr-" + rest
		}
	}
	return "branch-" + raw
}

// EnsurePreviewApp creates or refreshes an ephemeral preview app under a production parent.
func (s *Store) EnsurePreviewApp(parent *App, previewKey, ref string, port int, healthPath string, env map[string]string, services []AppService, ttlHours int) (*App, error) {
	if parent == nil {
		return nil, fmt.Errorf("parent app required")
	}
	if parent.Kind == "preview" {
		return nil, fmt.Errorf("cannot create a preview of a preview")
	}
	key := NormalizePreviewKey(previewKey)
	if key == "" {
		return nil, fmt.Errorf("preview key required (e.g. pr-12 or feat-branch)")
	}
	if ttlHours <= 0 {
		ttlHours = 72
	}
	if port <= 0 {
		port = parent.Port
	}
	if healthPath == "" {
		healthPath = parent.HealthPath
	}
	if healthPath == "" {
		healthPath = "/health"
	}
	if env == nil {
		env = map[string]string{}
	}
	if len(services) == 0 {
		services = cloneServices(parent.Services)
	}

	slug := PreviewSlug(key, parent.Slug)
	expires := time.Now().UTC().Add(time.Duration(ttlHours) * time.Hour)
	now := time.Now().UTC()

	existing, ok := s.GetAppBySlug(slug)
	if ok && existing != nil && existing.Status != "destroyed" {
		_, err := s.db.Exec(`
UPDATE apps SET
  name = $1, port = $2, health_path = $3, kind = 'preview',
  parent_app_id = $4, preview_key = $5, preview_ref = $6, expires_at = $7,
  github_repo = $8, github_branch = $9, updated_at = $10,
  status = CASE WHEN status = 'destroyed' THEN 'pending' ELSE status END
WHERE id = $11
`, slug, port, healthPath, parent.ID, key, ref, expires, parent.GitHubRepo, parent.GitHubBranch, now, existing.ID)
		if err != nil {
			return nil, err
		}
		out := cloneApp(existing)
		out.Name = slug
		out.Port = port
		out.HealthPath = healthPath
		out.Kind = "preview"
		out.ParentAppID = parent.ID
		out.ParentSlug = parent.Slug
		out.PreviewKey = key
		out.PreviewRef = ref
		out.ExpiresAt = &expires
		out.GitHubRepo = parent.GitHubRepo
		out.GitHubBranch = parent.GitHubBranch
		out.Env = env
		out.Services = cloneServices(services)
		out.UpdatedAt = now
		return out, nil
	}

	envJSON, err := json.Marshal(env)
	if err != nil {
		return nil, err
	}
	svcJSON, err := json.Marshal(services)
	if err != nil {
		return nil, err
	}
	if svcJSON == nil {
		svcJSON = []byte("[]")
	}

	teamID := parent.TeamID
	if teamID == "" {
		teamID = DefaultTeamID
	}
	id := fmt.Sprintf("app_%d", now.UnixNano())
	_, err = s.db.Exec(`
INSERT INTO apps (
  id, name, slug, status, kind, team_id, url, port, host_port, health_path,
  env, previous_env, image, previous_image, container, services, custom_domains,
  github_repo, github_branch, github_webhook_secret,
  parent_app_id, preview_key, preview_ref, expires_at, created_at, updated_at
) VALUES (
  $1,$2,$3,'pending','preview',$4,'',$5,0,$6,
  $7::jsonb,'{}'::jsonb,'','','',$8::jsonb,'[]'::jsonb,
  $9,$10,'',
  $11,$12,$13,$14,$15,$15
)
ON CONFLICT (slug) DO UPDATE SET
  name = EXCLUDED.name,
  port = EXCLUDED.port,
  health_path = EXCLUDED.health_path,
  kind = 'preview',
  team_id = EXCLUDED.team_id,
  parent_app_id = EXCLUDED.parent_app_id,
  preview_key = EXCLUDED.preview_key,
  preview_ref = EXCLUDED.preview_ref,
  expires_at = EXCLUDED.expires_at,
  github_repo = EXCLUDED.github_repo,
  github_branch = EXCLUDED.github_branch,
  status = 'pending',
  updated_at = EXCLUDED.updated_at
`, id, slug, slug, teamID, port, healthPath, string(envJSON), string(svcJSON),
		parent.GitHubRepo, parent.GitHubBranch, parent.ID, key, ref, expires, now)
	if err != nil {
		return nil, err
	}
	app, ok := s.GetAppBySlug(slug)
	if !ok || app == nil {
		return nil, fmt.Errorf("preview app missing after insert")
	}
	app.Env = env
	app.Services = cloneServices(services)
	app.ParentSlug = parent.Slug
	return app, nil
}

func (s *Store) ListPreviewApps() ([]App, error) {
	apps, err := s.ListApps()
	if err != nil {
		return nil, err
	}
	parents := map[string]string{}
	for _, a := range apps {
		if a.Kind != "preview" {
			parents[a.ID] = a.Slug
		}
	}
	var out []App
	for _, a := range apps {
		if a.Kind != "preview" {
			continue
		}
		if a.Status == "destroyed" {
			continue
		}
		if a.ParentSlug == "" && a.ParentAppID != "" {
			a.ParentSlug = parents[a.ParentAppID]
		}
		out = append(out, a)
	}
	return out, nil
}

func (s *Store) ListProductionApps() ([]App, error) {
	apps, err := s.ListApps()
	if err != nil {
		return nil, err
	}
	var out []App
	for _, a := range apps {
		if a.Kind == "preview" || a.Status == "destroyed" {
			continue
		}
		out = append(out, a)
	}
	return out, nil
}

func (s *Store) FindPreview(parentID, previewKey string) (*App, bool) {
	key := NormalizePreviewKey(previewKey)
	apps, err := s.ListPreviewApps()
	if err != nil {
		return nil, false
	}
	for i := range apps {
		a := &apps[i]
		if a.ParentAppID == parentID && a.PreviewKey == key {
			return cloneApp(a), true
		}
	}
	return nil, false
}

// QueueDestroy marks the app destroying and enqueues an agent teardown job.
func (s *Store) QueueDestroy(appIDOrSlug string) (*Deploy, *App, error) {
	app, ok := s.GetApp(appIDOrSlug)
	if !ok {
		app, ok = s.GetAppBySlug(appIDOrSlug)
	}
	if !ok || app == nil {
		return nil, nil, fmt.Errorf("app not found")
	}
	if app.Status == "destroyed" {
		return nil, app, fmt.Errorf("app already destroyed")
	}
	now := time.Now().UTC()
	_, err := s.db.Exec(`UPDATE apps SET status = 'destroying', updated_at = $1 WHERE id = $2`, now, app.ID)
	if err != nil {
		return nil, nil, err
	}
	app.Status = "destroying"
	app.UpdatedAt = now

	// Prefer slug so the agent tears down the right containers/routes.
	d, err := s.CreateDeploy(app, "destroy", "", "destroy")
	if err != nil {
		return nil, nil, err
	}
	d.AppName = app.Slug
	_, _ = s.db.Exec(`UPDATE deploys SET app_name = $1 WHERE id = $2`, app.Slug, d.ID)
	return d, app, nil
}

// MarkDestroyed finalizes teardown in the control plane.
func (s *Store) MarkDestroyed(appID string) error {
	now := time.Now().UTC()
	_, err := s.db.Exec(`
UPDATE apps SET
  status = 'destroyed', url = '', container = '', host_port = 0,
  image = '', services = '[]'::jsonb, updated_at = $1
WHERE id = $2
`, now, appID)
	return err
}

// ExpireDuePreviews queues destroy jobs for previews past expires_at.
func (s *Store) ExpireDuePreviews() (int, error) {
	rows, err := s.db.Query(`
SELECT id FROM apps
WHERE kind = 'preview'
  AND status NOT IN ('destroyed', 'destroying')
  AND expires_at IS NOT NULL
  AND expires_at < $1
`, time.Now().UTC())
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return 0, err
		}
		ids = append(ids, id)
	}
	n := 0
	for _, id := range ids {
		if _, _, err := s.QueueDestroy(id); err != nil {
			continue
		}
		n++
	}
	return n, nil
}

// ListAppsByGitHubRepoAnyBranch returns production apps linked to a repo (any branch).
func (s *Store) ListAppsByGitHubRepoAnyBranch(repo string) ([]App, error) {
	repo = strings.TrimSpace(strings.ToLower(repo))
	apps, err := s.ListProductionApps()
	if err != nil {
		return nil, err
	}
	var out []App
	for _, a := range apps {
		if strings.EqualFold(a.GitHubRepo, repo) {
			out = append(out, a)
		}
	}
	return out, nil
}

// PatchAppPreviewMeta updates preview_ref / expires without a full recreate.
func (s *Store) PatchAppPreviewMeta(appID, ref string, expires *time.Time) error {
	_, err := s.db.Exec(`
UPDATE apps SET preview_ref = COALESCE(NULLIF($1,''), preview_ref),
                  expires_at = COALESCE($2, expires_at),
                  updated_at = $3
WHERE id = $4
`, ref, expires, time.Now().UTC(), appID)
	if err == sql.ErrNoRows {
		return fmt.Errorf("app not found")
	}
	return err
}
