package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var schemaStatements = []string{
	`CREATE TABLE IF NOT EXISTS apps (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  slug TEXT UNIQUE NOT NULL,
  status TEXT NOT NULL,
  url TEXT NOT NULL DEFAULT '',
  port INT NOT NULL,
  host_port INT NOT NULL DEFAULT 0,
  health_path TEXT NOT NULL,
  env JSONB NOT NULL DEFAULT '{}',
  previous_env JSONB NOT NULL DEFAULT '{}',
  image TEXT NOT NULL DEFAULT '',
  previous_image TEXT NOT NULL DEFAULT '',
  container TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
)`,
	`ALTER TABLE apps ADD COLUMN IF NOT EXISTS previous_env JSONB NOT NULL DEFAULT '{}'`,
	`ALTER TABLE apps ADD COLUMN IF NOT EXISTS custom_domains JSONB NOT NULL DEFAULT '[]'`,
	`CREATE TABLE IF NOT EXISTS deploys (
  id TEXT PRIMARY KEY,
  app_id TEXT NOT NULL REFERENCES apps(id),
  app_name TEXT NOT NULL,
  status TEXT NOT NULL,
  kind TEXT NOT NULL DEFAULT 'deploy',
  commit_ref TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL,
  message TEXT NOT NULL DEFAULT '',
  url TEXT NOT NULL DEFAULT '',
  image TEXT NOT NULL DEFAULT '',
  artifact_id TEXT NOT NULL DEFAULT '',
  port INT NOT NULL,
  health_path TEXT NOT NULL,
  env JSONB NOT NULL DEFAULT '{}'
)`,
	`CREATE INDEX IF NOT EXISTS deploys_status_created_idx ON deploys (status, created_at)`,
	`CREATE TABLE IF NOT EXISTS artifacts (
  id TEXT PRIMARY KEY,
  filename TEXT NOT NULL,
  path TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL
)`,
	`CREATE TABLE IF NOT EXISTS agents (
  id TEXT PRIMARY KEY,
  hostname TEXT NOT NULL,
  version TEXT NOT NULL,
  listen_url TEXT NOT NULL DEFAULT '',
  last_seen TIMESTAMPTZ NOT NULL
)`,
	`CREATE TABLE IF NOT EXISTS meta (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
)`,
}

type Store struct {
	db      *sql.DB
	dataDir string
}

func Open(databaseURL, dataDir string) (*Store, error) {
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL / BAKS_DATABASE_URL is required")
	}
	if dataDir == "" {
		dataDir = filepath.Join(os.TempDir(), "baks-api")
	}
	if err := os.MkdirAll(filepath.Join(dataDir, "artifacts"), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("postgres ping: %w", err)
	}
	for i, stmt := range schemaStatements {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("migrate step %d: %w", i, err)
		}
	}
	s := &Store{db: db, dataDir: dataDir}
	if err := s.ensureNextPort(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) ensureNextPort() error {
	_, err := s.db.Exec(`INSERT INTO meta(key, value) VALUES ('next_port', '43200') ON CONFLICT (key) DO NOTHING`)
	return err
}

func (s *Store) UpsertAgent(id, hostname, version, listenURL string) (AgentInfo, error) {
	now := time.Now().UTC()
	_, err := s.db.Exec(`
INSERT INTO agents (id, hostname, version, listen_url, last_seen)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (id) DO UPDATE SET
  hostname = EXCLUDED.hostname,
  version = EXCLUDED.version,
  listen_url = EXCLUDED.listen_url,
  last_seen = EXCLUDED.last_seen
`, id, hostname, version, listenURL, now)
	if err != nil {
		return AgentInfo{}, err
	}
	return AgentInfo{
		ID:        id,
		Hostname:  hostname,
		Version:   version,
		ListenURL: listenURL,
		LastSeen:  now,
		Connected: true,
	}, nil
}

func (s *Store) AgentStatus() (AgentInfo, bool) {
	var info AgentInfo
	err := s.db.QueryRow(`
SELECT id, hostname, version, listen_url, last_seen
FROM agents
ORDER BY last_seen DESC
LIMIT 1
`).Scan(&info.ID, &info.Hostname, &info.Version, &info.ListenURL, &info.LastSeen)
	if err != nil {
		return AgentInfo{Connected: false}, false
	}
	info.Connected = time.Since(info.LastSeen) < 15*time.Second
	return info, info.Connected
}

func (s *Store) PutArtifact(id, filename string, data []byte) error {
	path := filepath.Join(s.dataDir, "artifacts", id+".tar.gz")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return err
	}
	_, err := s.db.Exec(`
INSERT INTO artifacts (id, filename, path, created_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (id) DO UPDATE SET filename = EXCLUDED.filename, path = EXCLUDED.path
`, id, filename, path, time.Now().UTC())
	return err
}

func (s *Store) GetArtifact(id string) (*Artifact, bool) {
	var a Artifact
	err := s.db.QueryRow(`SELECT id, filename, path FROM artifacts WHERE id = $1`, id).
		Scan(&a.ID, &a.Filename, &a.Path)
	if err != nil {
		return nil, false
	}
	data, err := os.ReadFile(a.Path)
	if err != nil {
		return nil, false
	}
	a.Bytes = data
	return &a, true
}

func (s *Store) CreateOrUpdateApp(name, slug string, port int, healthPath string, env map[string]string) (*App, error) {
	now := time.Now().UTC()
	if env == nil {
		env = map[string]string{}
	}
	envJSON, err := json.Marshal(env)
	if err != nil {
		return nil, err
	}

	var existing App
	err = s.scanApp(s.db.QueryRow(`SELECT `+appCols+` FROM apps WHERE slug = $1`, slug), &existing)
	if err == nil {
		// Keep current env/image until a deploy succeeds; the queued deploy carries desired env.
		_, err = s.db.Exec(`
UPDATE apps SET name = $1, port = $2, health_path = $3, updated_at = $4
WHERE id = $5
`, name, port, healthPath, now, existing.ID)
		if err != nil {
			return nil, err
		}
		existing.Name = name
		existing.Port = port
		existing.HealthPath = healthPath
		existing.UpdatedAt = now
		// Return a copy with the *desired* env for CreateDeploy, without persisting it yet.
		out := cloneApp(&existing)
		out.Env = env
		out.Port = port
		out.HealthPath = healthPath
		return out, nil
	}
	if err != sql.ErrNoRows {
		return nil, err
	}

	id := fmt.Sprintf("app_%d", now.UnixNano())
	_, err = s.db.Exec(`
INSERT INTO apps (id, name, slug, status, url, port, host_port, health_path, env, previous_env, image, previous_image, container, custom_domains, created_at, updated_at)
VALUES ($1,$2,$3,'pending','',$4,0,$5,$6::jsonb,'{}'::jsonb,'','','','[]'::jsonb,$7,$7)
`, id, name, slug, port, healthPath, string(envJSON), now)
	if err != nil {
		return nil, err
	}
	return &App{
		ID:         id,
		Name:       name,
		Slug:       slug,
		Status:     "pending",
		Port:       port,
		HealthPath: healthPath,
		Env:        env,
		CreatedAt:  now,
		UpdatedAt:  now,
	}, nil
}

func (s *Store) CreateDeploy(app *App, commit, artifactID, kind string) (*Deploy, error) {
	if kind == "" {
		kind = "deploy"
	}
	now := time.Now().UTC()
	d := &Deploy{
		ID:         fmt.Sprintf("dep_%d", now.UnixNano()),
		AppID:      app.ID,
		AppName:    app.Name,
		Status:     "queued",
		Kind:       kind,
		Commit:     commit,
		CreatedAt:  now,
		UpdatedAt:  now,
		Message:    "Queued — waiting for VPS agent",
		ArtifactID: artifactID,
		Port:       app.Port,
		HealthPath: app.HealthPath,
		Env:        app.Env,
		Image:      app.Image,
	}
	if kind == "rollback" {
		d.Image = app.PreviousImage
		if len(app.PreviousEnv) > 0 {
			d.Env = app.PreviousEnv
		}
		d.Message = "Queued rollback — restoring previous image"
		d.Commit = "rollback"
	}
	envJSON, err := json.Marshal(d.Env)
	if err != nil {
		return nil, err
	}
	_, err = s.db.Exec(`
INSERT INTO deploys (id, app_id, app_name, status, kind, commit_ref, created_at, updated_at, message, url, image, artifact_id, port, health_path, env)
VALUES ($1,$2,$3,$4,$5,$6,$7,$7,$8,'',$9,$10,$11,$12,$13::jsonb)
`, d.ID, d.AppID, d.AppName, d.Status, d.Kind, d.Commit, now, d.Message, d.Image, d.ArtifactID, d.Port, d.HealthPath, string(envJSON))
	if err != nil {
		return nil, err
	}
	_, err = s.db.Exec(`UPDATE apps SET status = 'deploying', updated_at = $1 WHERE id = $2`, now, app.ID)
	if err != nil {
		return nil, err
	}
	return cloneDeploy(d), nil
}

func (s *Store) CreateRollback(appIDOrSlug string) (*Deploy, *App, error) {
	app, ok := s.GetApp(appIDOrSlug)
	if !ok {
		app, ok = s.GetAppBySlug(appIDOrSlug)
	}
	if !ok || app == nil {
		return nil, nil, fmt.Errorf("app not found")
	}
	if app.PreviousImage == "" {
		return nil, nil, fmt.Errorf("no previous image to roll back to")
	}
	d, err := s.CreateDeploy(app, "rollback", "", "rollback")
	if err != nil {
		return nil, nil, err
	}
	return d, app, nil
}

func (s *Store) ClaimNextJob() (*Deploy, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var id string
	err = tx.QueryRow(`
SELECT id FROM deploys
WHERE status = 'queued'
ORDER BY created_at ASC
LIMIT 1
FOR UPDATE SKIP LOCKED
`).Scan(&id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	_, err = tx.Exec(`
UPDATE deploys
SET status = 'building', message = 'Agent claimed job', updated_at = $1
WHERE id = $2
`, now, id)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	d, ok := s.GetDeploy(id)
	if !ok {
		return nil, fmt.Errorf("claimed deploy missing")
	}
	return d, nil
}

func (s *Store) UpdateDeploy(id string, upd DeployUpdate) (*Deploy, *App, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var d Deploy
	var envRaw []byte
	err = tx.QueryRow(`
SELECT id, app_id, app_name, status, kind, commit_ref, created_at, updated_at, message, url, image, artifact_id, port, health_path, env
FROM deploys WHERE id = $1 FOR UPDATE
`, id).Scan(
		&d.ID, &d.AppID, &d.AppName, &d.Status, &d.Kind, &d.Commit, &d.CreatedAt, &d.UpdatedAt,
		&d.Message, &d.URL, &d.Image, &d.ArtifactID, &d.Port, &d.HealthPath, &envRaw,
	)
	if err == sql.ErrNoRows {
		return nil, nil, fmt.Errorf("deploy not found")
	}
	if err != nil {
		return nil, nil, err
	}
	_ = json.Unmarshal(envRaw, &d.Env)

	now := time.Now().UTC()
	if upd.Status != "" {
		d.Status = upd.Status
	}
	if upd.Message != "" {
		d.Message = upd.Message
	}
	if upd.URL != "" {
		d.URL = upd.URL
	}
	if upd.Image != "" {
		d.Image = upd.Image
	}
	d.UpdatedAt = now

	_, err = tx.Exec(`
UPDATE deploys SET status=$1, message=$2, url=$3, image=$4, updated_at=$5 WHERE id=$6
`, d.Status, d.Message, d.URL, d.Image, now, d.ID)
	if err != nil {
		return nil, nil, err
	}

	var app App
	err = s.scanApp(tx.QueryRow(`SELECT `+appCols+` FROM apps WHERE id = $1 FOR UPDATE`, d.AppID), &app)
	if err != nil {
		return nil, nil, err
	}

	switch d.Status {
	case "running":
		prevImage := app.Image
		prevEnv := app.Env
		newImage := d.Image
		if newImage == "" {
			newImage = app.Image
		}
		newEnv := d.Env
		if newEnv == nil {
			newEnv = app.Env
		}
		if d.Kind == "rollback" {
			// Swap current and previous so a later rollback can undo.
			app.PreviousImage = prevImage
			app.PreviousEnv = prevEnv
			app.Image = newImage
			app.Env = newEnv
		} else if newImage != "" && prevImage != "" && newImage != prevImage {
			app.PreviousImage = prevImage
			app.PreviousEnv = prevEnv
			app.Image = newImage
			app.Env = newEnv
		} else if newImage != "" {
			app.Image = newImage
			app.Env = newEnv
		}
		app.Status = "running"
		app.URL = d.URL
		if upd.Container != "" {
			app.Container = upd.Container
		}
		if upd.HostPort > 0 {
			app.HostPort = upd.HostPort
		}
	case "failed":
		app.Status = "failed"
	case "building", "starting":
		app.Status = "deploying"
	}
	app.UpdatedAt = now

	envJSON, err := json.Marshal(app.Env)
	if err != nil {
		return nil, nil, err
	}
	prevEnvJSON, err := json.Marshal(app.PreviousEnv)
	if err != nil {
		return nil, nil, err
	}
	_, err = tx.Exec(`
UPDATE apps SET status=$1, url=$2, image=$3, previous_image=$4, container=$5, host_port=$6, env=$7::jsonb, previous_env=$8::jsonb, updated_at=$9
WHERE id=$10
`, app.Status, app.URL, app.Image, app.PreviousImage, app.Container, app.HostPort, string(envJSON), string(prevEnvJSON), now, app.ID)
	if err != nil {
		return nil, nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	return cloneDeploy(&d), cloneApp(&app), nil
}

const appCols = `id, name, slug, status, url, port, host_port, health_path, env, previous_env, image, previous_image, container, custom_domains, created_at, updated_at`

func (s *Store) scanApp(row *sql.Row, app *App) error {
	var envRaw, prevEnvRaw, domainsRaw []byte
	err := row.Scan(
		&app.ID, &app.Name, &app.Slug, &app.Status, &app.URL, &app.Port, &app.HostPort, &app.HealthPath,
		&envRaw, &prevEnvRaw, &app.Image, &app.PreviousImage, &app.Container, &domainsRaw, &app.CreatedAt, &app.UpdatedAt,
	)
	if err != nil {
		return err
	}
	app.Env = map[string]string{}
	app.PreviousEnv = map[string]string{}
	app.CustomDomains = nil
	if len(envRaw) > 0 {
		_ = json.Unmarshal(envRaw, &app.Env)
	}
	if len(prevEnvRaw) > 0 {
		_ = json.Unmarshal(prevEnvRaw, &app.PreviousEnv)
	}
	if len(domainsRaw) > 0 {
		_ = json.Unmarshal(domainsRaw, &app.CustomDomains)
	}
	return nil
}

func (s *Store) ListApps() ([]App, error) {
	rows, err := s.db.Query(`SELECT ` + appCols + ` FROM apps ORDER BY updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []App
	for rows.Next() {
		var app App
		var envRaw, prevEnvRaw, domainsRaw []byte
		if err := rows.Scan(
			&app.ID, &app.Name, &app.Slug, &app.Status, &app.URL, &app.Port, &app.HostPort, &app.HealthPath,
			&envRaw, &prevEnvRaw, &app.Image, &app.PreviousImage, &app.Container, &domainsRaw, &app.CreatedAt, &app.UpdatedAt,
		); err != nil {
			return nil, err
		}
		app.Env = map[string]string{}
		app.PreviousEnv = map[string]string{}
		app.CustomDomains = nil
		_ = json.Unmarshal(envRaw, &app.Env)
		_ = json.Unmarshal(prevEnvRaw, &app.PreviousEnv)
		_ = json.Unmarshal(domainsRaw, &app.CustomDomains)
		out = append(out, *cloneApp(&app))
	}
	return out, rows.Err()
}

func (s *Store) AddCustomDomain(appIDOrSlug, hostname string) (*App, error) {
	hostname = strings.ToLower(strings.TrimSpace(hostname))
	if hostname == "" {
		return nil, fmt.Errorf("hostname required")
	}
	app, ok := s.GetApp(appIDOrSlug)
	if !ok {
		app, ok = s.GetAppBySlug(appIDOrSlug)
	}
	if !ok || app == nil {
		return nil, fmt.Errorf("app not found")
	}
	for _, d := range app.CustomDomains {
		if d == hostname {
			return app, nil
		}
	}
	app.CustomDomains = append(app.CustomDomains, hostname)
	raw, err := json.Marshal(app.CustomDomains)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	_, err = s.db.Exec(`UPDATE apps SET custom_domains = $1::jsonb, updated_at = $2 WHERE id = $3`, string(raw), now, app.ID)
	if err != nil {
		return nil, err
	}
	app.UpdatedAt = now
	return cloneApp(app), nil
}

func (s *Store) RemoveCustomDomain(appIDOrSlug, hostname string) (*App, error) {
	hostname = strings.ToLower(strings.TrimSpace(hostname))
	app, ok := s.GetApp(appIDOrSlug)
	if !ok {
		app, ok = s.GetAppBySlug(appIDOrSlug)
	}
	if !ok || app == nil {
		return nil, fmt.Errorf("app not found")
	}
	filtered := make([]string, 0, len(app.CustomDomains))
	for _, d := range app.CustomDomains {
		if d != hostname {
			filtered = append(filtered, d)
		}
	}
	app.CustomDomains = filtered
	raw, err := json.Marshal(app.CustomDomains)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	_, err = s.db.Exec(`UPDATE apps SET custom_domains = $1::jsonb, updated_at = $2 WHERE id = $3`, string(raw), now, app.ID)
	if err != nil {
		return nil, err
	}
	app.UpdatedAt = now
	return cloneApp(app), nil
}

func (s *Store) GetApp(id string) (*App, bool) {
	var app App
	err := s.scanApp(s.db.QueryRow(`SELECT `+appCols+` FROM apps WHERE id = $1`, id), &app)
	if err != nil {
		return nil, false
	}
	return cloneApp(&app), true
}

func (s *Store) GetAppBySlug(slug string) (*App, bool) {
	var app App
	err := s.scanApp(s.db.QueryRow(`SELECT `+appCols+` FROM apps WHERE slug = $1`, slug), &app)
	if err != nil {
		return nil, false
	}
	return cloneApp(&app), true
}

func (s *Store) ListDeploys() ([]Deploy, error) {
	rows, err := s.db.Query(`
SELECT id, app_id, app_name, status, kind, commit_ref, created_at, updated_at, message, url, image, artifact_id, port, health_path, env
FROM deploys ORDER BY created_at DESC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Deploy
	for rows.Next() {
		var d Deploy
		var envRaw []byte
		if err := rows.Scan(
			&d.ID, &d.AppID, &d.AppName, &d.Status, &d.Kind, &d.Commit, &d.CreatedAt, &d.UpdatedAt,
			&d.Message, &d.URL, &d.Image, &d.ArtifactID, &d.Port, &d.HealthPath, &envRaw,
		); err != nil {
			return nil, err
		}
		d.Env = map[string]string{}
		_ = json.Unmarshal(envRaw, &d.Env)
		out = append(out, *cloneDeploy(&d))
	}
	return out, rows.Err()
}

func (s *Store) GetDeploy(id string) (*Deploy, bool) {
	var d Deploy
	var envRaw []byte
	err := s.db.QueryRow(`
SELECT id, app_id, app_name, status, kind, commit_ref, created_at, updated_at, message, url, image, artifact_id, port, health_path, env
FROM deploys WHERE id = $1
`, id).Scan(
		&d.ID, &d.AppID, &d.AppName, &d.Status, &d.Kind, &d.Commit, &d.CreatedAt, &d.UpdatedAt,
		&d.Message, &d.URL, &d.Image, &d.ArtifactID, &d.Port, &d.HealthPath, &envRaw,
	)
	if err != nil {
		return nil, false
	}
	d.Env = map[string]string{}
	_ = json.Unmarshal(envRaw, &d.Env)
	return cloneDeploy(&d), true
}

func (s *Store) AllocateHostPort() (int, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var raw string
	if err := tx.QueryRow(`SELECT value FROM meta WHERE key = 'next_port' FOR UPDATE`).Scan(&raw); err != nil {
		return 0, err
	}
	var p int
	if _, err := fmt.Sscanf(raw, "%d", &p); err != nil {
		p = 43200
	}
	next := p + 1
	if _, err := tx.Exec(`UPDATE meta SET value = $1 WHERE key = 'next_port'`, fmt.Sprintf("%d", next)); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return p, nil
}

func cloneApp(a *App) *App {
	if a == nil {
		return nil
	}
	cp := *a
	if a.Env != nil {
		cp.Env = make(map[string]string, len(a.Env))
		for k, v := range a.Env {
			cp.Env[k] = v
		}
	}
	if a.PreviousEnv != nil {
		cp.PreviousEnv = make(map[string]string, len(a.PreviousEnv))
		for k, v := range a.PreviousEnv {
			cp.PreviousEnv[k] = v
		}
	}
	if a.CustomDomains != nil {
		cp.CustomDomains = append([]string(nil), a.CustomDomains...)
	}
	return &cp
}

func cloneDeploy(d *Deploy) *Deploy {
	if d == nil {
		return nil
	}
	cp := *d
	if d.Env != nil {
		cp.Env = make(map[string]string, len(d.Env))
		for k, v := range d.Env {
			cp.Env[k] = v
		}
	}
	return &cp
}

// SortDeploysByCreated is a helper for tests / memory parity.
func SortDeploysByCreated(deploys []Deploy) {
	sort.Slice(deploys, func(i, j int) bool {
		return deploys[i].CreatedAt.After(deploys[j].CreatedAt)
	})
}
