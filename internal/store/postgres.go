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

	"github.com/cloudwithbaks/baks/internal/paths"
	"github.com/cloudwithbaks/baks/internal/secretdata"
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
	`ALTER TABLE apps ADD COLUMN IF NOT EXISTS github_repo TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE apps ADD COLUMN IF NOT EXISTS github_branch TEXT NOT NULL DEFAULT 'main'`,
	`ALTER TABLE apps ADD COLUMN IF NOT EXISTS github_webhook_secret TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE apps ADD COLUMN IF NOT EXISTS services JSONB NOT NULL DEFAULT '[]'`,
	`ALTER TABLE apps ADD COLUMN IF NOT EXISTS kind TEXT NOT NULL DEFAULT 'production'`,
	`ALTER TABLE apps ADD COLUMN IF NOT EXISTS parent_app_id TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE apps ADD COLUMN IF NOT EXISTS preview_key TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE apps ADD COLUMN IF NOT EXISTS preview_ref TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE apps ADD COLUMN IF NOT EXISTS expires_at TIMESTAMPTZ`,
	`ALTER TABLE apps ADD COLUMN IF NOT EXISTS replicas INT NOT NULL DEFAULT 1`,
	`ALTER TABLE apps ADD COLUMN IF NOT EXISTS replica_ports JSONB NOT NULL DEFAULT '[]'`,
	`ALTER TABLE apps ADD COLUMN IF NOT EXISTS containers JSONB NOT NULL DEFAULT '[]'`,
	`CREATE INDEX IF NOT EXISTS apps_kind_status_idx ON apps (kind, status)`,
	`CREATE TABLE IF NOT EXISTS github_connection (
  id TEXT PRIMARY KEY,
  mode TEXT NOT NULL,
  login TEXT NOT NULL,
  token TEXT NOT NULL DEFAULT '',
  avatar_url TEXT NOT NULL DEFAULT '',
  connected_at TIMESTAMPTZ NOT NULL
)`,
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
	`ALTER TABLE deploys ADD COLUMN IF NOT EXISTS services JSONB NOT NULL DEFAULT '[]'`,
	`ALTER TABLE deploys ADD COLUMN IF NOT EXISTS strategy TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE deploys ADD COLUMN IF NOT EXISTS replicas_updated INT NOT NULL DEFAULT 0`,
	`ALTER TABLE deploys ADD COLUMN IF NOT EXISTS replicas_total INT NOT NULL DEFAULT 0`,
	`ALTER TABLE deploys ADD COLUMN IF NOT EXISTS step TEXT NOT NULL DEFAULT ''`,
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

func init() {
	schemaStatements = append(schemaStatements, addonSchemaStatements()...)
}

type Store struct {
	db      *sql.DB
	dataDir string
	secrets *secretdata.Box
}

func Open(databaseURL, dataDir string) (*Store, error) {
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL / BAKS_DATABASE_URL is required")
	}
	if dataDir == "" {
		dataDir = paths.DefaultAPIDataDir()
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
	if err := s.EnsureDefaultTenancy(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("tenancy bootstrap: %w", err)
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
	if _, err := s.db.Exec(`INSERT INTO meta(key, value) VALUES ('next_port', '43200') ON CONFLICT (key) DO NOTHING`); err != nil {
		return err
	}
	// Addon host ports live in a separate range so they don't collide with app publish ports.
	_, err := s.db.Exec(`INSERT INTO meta(key, value) VALUES ('next_addon_port', '43350') ON CONFLICT (key) DO NOTHING`)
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

func (s *Store) CreateOrUpdateApp(name, slug string, port int, healthPath string, env map[string]string, teamID string, services ...[]AppService) (*App, error) {
	now := time.Now().UTC()
	if env == nil {
		env = map[string]string{}
	}
	if teamID == "" {
		teamID = DefaultTeamID
	}
	envJSON, err := json.Marshal(env)
	if err != nil {
		return nil, err
	}
	var desiredServices []AppService
	if len(services) > 0 {
		desiredServices = services[0]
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
		if desiredServices != nil {
			out.Services = cloneServices(desiredServices)
		}
		return out, nil
	}
	if err != sql.ErrNoRows {
		return nil, err
	}

	svcJSON, err := json.Marshal(desiredServices)
	if err != nil {
		return nil, err
	}
	if svcJSON == nil {
		svcJSON = []byte("[]")
	}

	id := fmt.Sprintf("app_%d", now.UnixNano())
	_, err = s.db.Exec(`
INSERT INTO apps (id, name, slug, status, kind, team_id, url, port, host_port, health_path, env, previous_env, image, previous_image, container, replicas, services, custom_domains, github_repo, github_branch, github_webhook_secret, created_at, updated_at)
VALUES ($1,$2,$3,'pending','production',$4,'',$5,0,$6,$7::jsonb,'{}'::jsonb,'','','',1,$8::jsonb,'[]'::jsonb,'','main','',$9,$9)
`, id, name, slug, teamID, port, healthPath, string(envJSON), string(svcJSON), now)
	if err != nil {
		return nil, err
	}
	return &App{
		ID:         id,
		Name:       name,
		Slug:       slug,
		Status:     "pending",
		Kind:       "production",
		TeamID:     teamID,
		Port:       port,
		HealthPath: healthPath,
		Env:        env,
		Replicas:   1,
		Services:   cloneServices(desiredServices),
		CreatedAt:  now,
		UpdatedAt:  now,
	}, nil
}

func (s *Store) CreateDeploy(app *App, commit, artifactID, kind string) (*Deploy, error) {
	return s.CreateDeployWithStrategy(app, commit, artifactID, kind, "")
}

func (s *Store) CreateDeployWithStrategy(app *App, commit, artifactID, kind, strategy string) (*Deploy, error) {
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
		Services:   cloneServices(app.Services),
	}
	if kind == "rollback" {
		d.Image = app.PreviousImage
		if len(app.PreviousEnv) > 0 {
			d.Env = app.PreviousEnv
		}
		d.Services = rollbackServices(app.Services)
		if primary := PrimaryService(d.Services); primary != nil && primary.Image != "" {
			d.Image = primary.Image
		}
		d.Message = "Queued rollback — restoring previous image"
		d.Commit = "rollback"
	}
	if kind == "restart" && len(d.Services) > 0 {
		// Restart keeps current service images.
		for i := range d.Services {
			if d.Services[i].Image == "" {
				d.Services[i].Image = app.Image
			}
		}
	}
	d.Replicas = EffectiveReplicas(app.Replicas)
	d.Strategy = ResolveStrategy(strategy, d.Replicas, kind)
	d.ReplicasTotal = d.Replicas
	d.Step = "queued"
	if kind == "scale" {
		d.Message = fmt.Sprintf("Queued scale to %d replica(s)", d.Replicas)
		d.Commit = commit
		if commit == "" {
			d.Commit = fmt.Sprintf("scale:%d", d.Replicas)
		}
	} else if d.Strategy == StrategyRolling && kind != "destroy" {
		d.Message = fmt.Sprintf("Queued %s — rolling deploy (%d replica(s))", kind, d.Replicas)
	} else if kind == "deploy" && d.Strategy == StrategyRecreate && d.Replicas > 1 {
		d.Message = fmt.Sprintf("Queued deploy — recreate (%d replica(s))", d.Replicas)
	}
	if kind == "destroy" {
		d.Message = "Queued destroy — tearing down containers and routes"
		d.Commit = "destroy"
		// Agent keys off AppName → use slug so preview hosts tear down correctly.
		d.AppName = app.Slug
	} else if app.Slug != "" {
		// Prefer slug for routing/container names (critical for preview apps).
		d.AppName = app.Slug
	}
	envJSON, err := json.Marshal(d.Env)
	if err != nil {
		return nil, err
	}
	svcJSON, err := json.Marshal(d.Services)
	if err != nil {
		return nil, err
	}
	if svcJSON == nil {
		svcJSON = []byte("[]")
	}
	_, err = s.db.Exec(`
INSERT INTO deploys (id, app_id, app_name, status, kind, commit_ref, created_at, updated_at, message, url, image, artifact_id, port, health_path, env, services, strategy, replicas_updated, replicas_total, step)
VALUES ($1,$2,$3,$4,$5,$6,$7,$7,$8,'',$9,$10,$11,$12,$13::jsonb,$14::jsonb,$15,$16,$17,$18)
`, d.ID, d.AppID, d.AppName, d.Status, d.Kind, d.Commit, now, d.Message, d.Image, d.ArtifactID, d.Port, d.HealthPath, string(envJSON), string(svcJSON), d.Strategy, d.ReplicasUpdated, d.ReplicasTotal, d.Step)
	if err != nil {
		return nil, err
	}
	appStatus := "deploying"
	if kind == "destroy" {
		appStatus = "destroying"
	} else if kind == "scale" {
		appStatus = "deploying"
	}
	_, err = s.db.Exec(`UPDATE apps SET status = $1, updated_at = $2 WHERE id = $3`, appStatus, now, app.ID)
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
	if app.PreviousImage == "" && !hasPreviousServiceImage(app.Services) {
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
	var envRaw, svcRaw []byte
	err = tx.QueryRow(`
SELECT id, app_id, app_name, status, kind, commit_ref, created_at, updated_at, message, url, image, artifact_id, port, health_path, env, services, strategy, replicas_updated, replicas_total, step
FROM deploys WHERE id = $1 FOR UPDATE
`, id).Scan(
		&d.ID, &d.AppID, &d.AppName, &d.Status, &d.Kind, &d.Commit, &d.CreatedAt, &d.UpdatedAt,
		&d.Message, &d.URL, &d.Image, &d.ArtifactID, &d.Port, &d.HealthPath, &envRaw, &svcRaw,
		&d.Strategy, &d.ReplicasUpdated, &d.ReplicasTotal, &d.Step,
	)
	if err == sql.ErrNoRows {
		return nil, nil, fmt.Errorf("deploy not found")
	}
	if err != nil {
		return nil, nil, err
	}
	_ = json.Unmarshal(envRaw, &d.Env)
	_ = json.Unmarshal(svcRaw, &d.Services)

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
	if len(upd.Services) > 0 {
		d.Services = cloneServices(upd.Services)
	}
	if s := NormalizeStrategy(upd.Strategy); s != "" {
		d.Strategy = s
	}
	if upd.ReplicasUpdated > 0 || upd.ReplicasTotal > 0 || upd.Step != "" {
		if upd.ReplicasUpdated > 0 {
			d.ReplicasUpdated = upd.ReplicasUpdated
		}
		if upd.ReplicasTotal > 0 {
			d.ReplicasTotal = upd.ReplicasTotal
		}
		if upd.Step != "" {
			d.Step = upd.Step
		}
	}
	d.UpdatedAt = now

	depSvcJSON, err := json.Marshal(d.Services)
	if err != nil {
		return nil, nil, err
	}
	if depSvcJSON == nil {
		depSvcJSON = []byte("[]")
	}
	_, err = tx.Exec(`
UPDATE deploys SET status=$1, message=$2, url=$3, image=$4, services=$5::jsonb, strategy=$6, replicas_updated=$7, replicas_total=$8, step=$9, updated_at=$10 WHERE id=$11
`, d.Status, d.Message, d.URL, d.Image, string(depSvcJSON), d.Strategy, d.ReplicasUpdated, d.ReplicasTotal, d.Step, now, d.ID)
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
		// Never persist decrypted secret values into apps.env JSONB.
		newEnv = s.StripSecretKeys(app.ID, newEnv)
		prevEnv = s.StripSecretKeys(app.ID, prevEnv)
		newServices := d.Services
		if len(newServices) == 0 {
			newServices = app.Services
		} else if d.Kind != "rollback" {
			newServices = mergeServicePrevious(app.Services, newServices)
		} else {
			newServices = swapServiceImages(app.Services, newServices)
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
		app.Services = newServices
		app.Status = "running"
		app.URL = d.URL
		if upd.Container != "" {
			app.Container = upd.Container
		}
		if upd.HostPort > 0 {
			app.HostPort = upd.HostPort
		}
		if upd.Replicas > 0 {
			app.Replicas = upd.Replicas
		}
		if upd.ReplicaPorts != nil {
			app.ReplicaPorts = append([]int(nil), upd.ReplicaPorts...)
		}
		if upd.Containers != nil {
			app.Containers = append([]string(nil), upd.Containers...)
		}
		if primary := PrimaryService(app.Services); primary != nil {
			if app.Container == "" {
				app.Container = primary.Container
			}
			if app.HostPort == 0 {
				app.HostPort = primary.HostPort
			}
			if app.Image == "" {
				app.Image = primary.Image
			}
			if app.URL == "" {
				app.URL = primary.URL
			}
			if app.Replicas < 1 {
				app.Replicas = EffectiveReplicas(primary.Replicas)
			}
			if len(app.ReplicaPorts) == 0 && len(primary.ReplicaPorts) > 0 {
				app.ReplicaPorts = append([]int(nil), primary.ReplicaPorts...)
			}
			if len(app.Containers) == 0 && len(primary.Containers) > 0 {
				app.Containers = append([]string(nil), primary.Containers...)
			}
		}
		if app.Replicas < 1 {
			app.Replicas = 1
		}
	case "failed":
		app.Status = "failed"
	case "building", "starting":
		app.Status = "deploying"
	case "destroyed":
		app.Status = "destroyed"
		app.URL = ""
		app.Container = ""
		app.HostPort = 0
		app.Image = ""
		app.Services = nil
		app.Replicas = 1
		app.ReplicaPorts = nil
		app.Containers = nil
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
	appSvcJSON, err := json.Marshal(app.Services)
	if err != nil {
		return nil, nil, err
	}
	if appSvcJSON == nil {
		appSvcJSON = []byte("[]")
	}
	portsJSON, err := json.Marshal(app.ReplicaPorts)
	if err != nil {
		return nil, nil, err
	}
	if portsJSON == nil {
		portsJSON = []byte("[]")
	}
	containersJSON, err := json.Marshal(app.Containers)
	if err != nil {
		return nil, nil, err
	}
	if containersJSON == nil {
		containersJSON = []byte("[]")
	}
	_, err = tx.Exec(`
UPDATE apps SET status=$1, url=$2, image=$3, previous_image=$4, container=$5, host_port=$6, replicas=$7, replica_ports=$8::jsonb, containers=$9::jsonb, env=$10::jsonb, previous_env=$11::jsonb, services=$12::jsonb, updated_at=$13
WHERE id=$14
`, app.Status, app.URL, app.Image, app.PreviousImage, app.Container, app.HostPort, EffectiveReplicas(app.Replicas), string(portsJSON), string(containersJSON), string(envJSON), string(prevEnvJSON), string(appSvcJSON), now, app.ID)
	if err != nil {
		return nil, nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	return cloneDeploy(&d), cloneApp(&app), nil
}

const appCols = `id, name, slug, status, kind, team_id, url, port, host_port, health_path, env, previous_env, image, previous_image, container, replicas, replica_ports, containers, services, custom_domains, github_repo, github_branch, github_webhook_secret, parent_app_id, preview_key, preview_ref, expires_at, created_at, updated_at`

func (s *Store) scanApp(row *sql.Row, app *App) error {
	var envRaw, prevEnvRaw, domainsRaw, svcRaw, portsRaw, containersRaw []byte
	var expires sql.NullTime
	err := row.Scan(
		&app.ID, &app.Name, &app.Slug, &app.Status, &app.Kind, &app.TeamID, &app.URL, &app.Port, &app.HostPort, &app.HealthPath,
		&envRaw, &prevEnvRaw, &app.Image, &app.PreviousImage, &app.Container,
		&app.Replicas, &portsRaw, &containersRaw, &svcRaw, &domainsRaw,
		&app.GitHubRepo, &app.GitHubBranch, &app.GitHubWebhookSecret,
		&app.ParentAppID, &app.PreviewKey, &app.PreviewRef, &expires,
		&app.CreatedAt, &app.UpdatedAt,
	)
	if err != nil {
		return err
	}
	app.Env = map[string]string{}
	app.PreviousEnv = map[string]string{}
	app.CustomDomains = nil
	app.Services = nil
	app.ReplicaPorts = nil
	app.Containers = nil
	if len(envRaw) > 0 {
		_ = json.Unmarshal(envRaw, &app.Env)
	}
	if len(prevEnvRaw) > 0 {
		_ = json.Unmarshal(prevEnvRaw, &app.PreviousEnv)
	}
	if len(domainsRaw) > 0 {
		_ = json.Unmarshal(domainsRaw, &app.CustomDomains)
	}
	if len(svcRaw) > 0 {
		_ = json.Unmarshal(svcRaw, &app.Services)
	}
	if len(portsRaw) > 0 {
		_ = json.Unmarshal(portsRaw, &app.ReplicaPorts)
	}
	if len(containersRaw) > 0 {
		_ = json.Unmarshal(containersRaw, &app.Containers)
	}
	if expires.Valid {
		t := expires.Time.UTC()
		app.ExpiresAt = &t
	}
	if app.Kind == "" {
		app.Kind = "production"
	}
	if app.Replicas < 1 {
		app.Replicas = 1
	}
	app.HasWebhookSecret = app.GitHubWebhookSecret != ""
	return nil
}

func (s *Store) ListApps() ([]App, error) {
	rows, err := s.db.Query(`SELECT ` + appCols + ` FROM apps ORDER BY updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return s.collectApps(rows)
}

type appRows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}

func (s *Store) collectApps(rows appRows) ([]App, error) {
	parents := map[string]string{}
	var raw []App
	for rows.Next() {
		var app App
		var envRaw, prevEnvRaw, domainsRaw, svcRaw, portsRaw, containersRaw []byte
		var expires sql.NullTime
		if err := rows.Scan(
			&app.ID, &app.Name, &app.Slug, &app.Status, &app.Kind, &app.TeamID, &app.URL, &app.Port, &app.HostPort, &app.HealthPath,
			&envRaw, &prevEnvRaw, &app.Image, &app.PreviousImage, &app.Container,
			&app.Replicas, &portsRaw, &containersRaw, &svcRaw, &domainsRaw,
			&app.GitHubRepo, &app.GitHubBranch, &app.GitHubWebhookSecret,
			&app.ParentAppID, &app.PreviewKey, &app.PreviewRef, &expires,
			&app.CreatedAt, &app.UpdatedAt,
		); err != nil {
			return nil, err
		}
		app.Env = map[string]string{}
		app.PreviousEnv = map[string]string{}
		app.CustomDomains = nil
		app.Services = nil
		app.ReplicaPorts = nil
		app.Containers = nil
		_ = json.Unmarshal(envRaw, &app.Env)
		_ = json.Unmarshal(prevEnvRaw, &app.PreviousEnv)
		_ = json.Unmarshal(domainsRaw, &app.CustomDomains)
		_ = json.Unmarshal(svcRaw, &app.Services)
		_ = json.Unmarshal(portsRaw, &app.ReplicaPorts)
		_ = json.Unmarshal(containersRaw, &app.Containers)
		if expires.Valid {
			t := expires.Time.UTC()
			app.ExpiresAt = &t
		}
		if app.Kind == "" {
			app.Kind = "production"
		}
		if app.Replicas < 1 {
			app.Replicas = 1
		}
		app.HasWebhookSecret = app.GitHubWebhookSecret != ""
		if app.Kind != "preview" {
			parents[app.ID] = app.Slug
		}
		raw = append(raw, app)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var out []App
	for i := range raw {
		a := raw[i]
		if a.Kind == "preview" && a.ParentAppID != "" {
			a.ParentSlug = parents[a.ParentAppID]
		}
		out = append(out, *cloneApp(&a))
	}
	return out, nil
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
SELECT id, app_id, app_name, status, kind, commit_ref, created_at, updated_at, message, url, image, artifact_id, port, health_path, env, services, strategy, replicas_updated, replicas_total, step
FROM deploys ORDER BY created_at DESC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Deploy
	for rows.Next() {
		var d Deploy
		var envRaw, svcRaw []byte
		if err := rows.Scan(
			&d.ID, &d.AppID, &d.AppName, &d.Status, &d.Kind, &d.Commit, &d.CreatedAt, &d.UpdatedAt,
			&d.Message, &d.URL, &d.Image, &d.ArtifactID, &d.Port, &d.HealthPath, &envRaw, &svcRaw,
			&d.Strategy, &d.ReplicasUpdated, &d.ReplicasTotal, &d.Step,
		); err != nil {
			return nil, err
		}
		d.Env = map[string]string{}
		_ = json.Unmarshal(envRaw, &d.Env)
		_ = json.Unmarshal(svcRaw, &d.Services)
		out = append(out, *cloneDeploy(&d))
	}
	return out, rows.Err()
}

func (s *Store) GetDeploy(id string) (*Deploy, bool) {
	var d Deploy
	var envRaw, svcRaw []byte
	err := s.db.QueryRow(`
SELECT id, app_id, app_name, status, kind, commit_ref, created_at, updated_at, message, url, image, artifact_id, port, health_path, env, services, strategy, replicas_updated, replicas_total, step
FROM deploys WHERE id = $1
`, id).Scan(
		&d.ID, &d.AppID, &d.AppName, &d.Status, &d.Kind, &d.Commit, &d.CreatedAt, &d.UpdatedAt,
		&d.Message, &d.URL, &d.Image, &d.ArtifactID, &d.Port, &d.HealthPath, &envRaw, &svcRaw,
		&d.Strategy, &d.ReplicasUpdated, &d.ReplicasTotal, &d.Step,
	)
	if err != nil {
		return nil, false
	}
	d.Env = map[string]string{}
	_ = json.Unmarshal(envRaw, &d.Env)
	_ = json.Unmarshal(svcRaw, &d.Services)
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
	if a.ReplicaPorts != nil {
		cp.ReplicaPorts = append([]int(nil), a.ReplicaPorts...)
	}
	if a.Containers != nil {
		cp.Containers = append([]string(nil), a.Containers...)
	}
	cp.Services = cloneServices(a.Services)
	if cp.Replicas < 1 {
		cp.Replicas = 1
	}
	return &cp
}

func cloneServices(in []AppService) []AppService {
	if in == nil {
		return nil
	}
	out := make([]AppService, len(in))
	for i := range in {
		out[i] = in[i]
		if in[i].ReplicaPorts != nil {
			out[i].ReplicaPorts = append([]int(nil), in[i].ReplicaPorts...)
		}
		if in[i].Containers != nil {
			out[i].Containers = append([]string(nil), in[i].Containers...)
		}
		if out[i].Replicas < 1 {
			out[i].Replicas = 1
		}
	}
	return out
}

// PrimaryService returns the primary (or first public, or first) service.
func PrimaryService(svcs []AppService) *AppService {
	if len(svcs) == 0 {
		return nil
	}
	for i := range svcs {
		if svcs[i].Primary {
			return &svcs[i]
		}
	}
	for i := range svcs {
		if svcs[i].Public {
			return &svcs[i]
		}
	}
	return &svcs[0]
}

func hasPreviousServiceImage(svcs []AppService) bool {
	for _, s := range svcs {
		if s.PreviousImage != "" {
			return true
		}
	}
	return false
}

func rollbackServices(svcs []AppService) []AppService {
	out := cloneServices(svcs)
	for i := range out {
		if out[i].PreviousImage != "" {
			out[i].Image = out[i].PreviousImage
		}
	}
	return out
}

// mergeServicePrevious copies PreviousImage from old runtime state when images change.
func mergeServicePrevious(old, next []AppService) []AppService {
	prevByName := map[string]AppService{}
	for _, s := range old {
		prevByName[s.Name] = s
	}
	out := cloneServices(next)
	for i := range out {
		if prev, ok := prevByName[out[i].Name]; ok {
			if prev.Image != "" && out[i].Image != "" && prev.Image != out[i].Image {
				out[i].PreviousImage = prev.Image
			} else if out[i].PreviousImage == "" {
				out[i].PreviousImage = prev.PreviousImage
			}
		}
	}
	return out
}

// swapServiceImages sets PreviousImage to the pre-rollback image for each service.
func swapServiceImages(old, rolled []AppService) []AppService {
	prevByName := map[string]AppService{}
	for _, s := range old {
		prevByName[s.Name] = s
	}
	out := cloneServices(rolled)
	for i := range out {
		if prev, ok := prevByName[out[i].Name]; ok {
			out[i].PreviousImage = prev.Image
		}
	}
	return out
}

func (s *Store) GetGitHubConnection() (*GitHubConnection, bool) {
	var c GitHubConnection
	var token string
	err := s.db.QueryRow(`
SELECT mode, login, token, avatar_url, connected_at
FROM github_connection WHERE id = 'default'
`).Scan(&c.Mode, &c.Login, &token, &c.AvatarURL, &c.ConnectedAt)
	if err != nil {
		return nil, false
	}
	c.Token = s.openField(token)
	c.TokenSet = c.Token != "" || c.Mode == "dev"
	c.Connected = true
	return &c, true
}

func (s *Store) UpsertGitHubConnection(mode, login, token, avatarURL string) (*GitHubConnection, error) {
	now := time.Now().UTC()
	sealed, err := s.sealField(token)
	if err != nil {
		return nil, err
	}
	_, err = s.db.Exec(`
INSERT INTO github_connection (id, mode, login, token, avatar_url, connected_at)
VALUES ('default', $1, $2, $3, $4, $5)
ON CONFLICT (id) DO UPDATE SET
  mode = EXCLUDED.mode,
  login = EXCLUDED.login,
  token = EXCLUDED.token,
  avatar_url = EXCLUDED.avatar_url,
  connected_at = EXCLUDED.connected_at
`, mode, login, sealed, avatarURL, now)
	if err != nil {
		return nil, err
	}
	return &GitHubConnection{
		Mode:        mode,
		Login:       login,
		AvatarURL:   avatarURL,
		Connected:   true,
		ConnectedAt: now,
		TokenSet:    token != "" || mode == "dev",
		Token:       token,
	}, nil
}

func (s *Store) ClearGitHubConnection() error {
	_, err := s.db.Exec(`DELETE FROM github_connection WHERE id = 'default'`)
	return err
}

func (s *Store) LinkAppRepo(appIDOrSlug, repo, branch, webhookSecret string) (*App, error) {
	repo = strings.TrimSpace(repo)
	branch = strings.TrimSpace(branch)
	if repo == "" {
		return nil, fmt.Errorf("githubRepo required")
	}
	if branch == "" {
		branch = "main"
	}
	app, ok := s.GetApp(appIDOrSlug)
	if !ok {
		app, ok = s.GetAppBySlug(appIDOrSlug)
	}
	if !ok || app == nil {
		return nil, fmt.Errorf("app not found")
	}
	now := time.Now().UTC()
	secret := webhookSecret
	if secret == "" {
		secret = app.GitHubWebhookSecret
	}
	_, err := s.db.Exec(`
UPDATE apps SET github_repo = $1, github_branch = $2, github_webhook_secret = $3, updated_at = $4
WHERE id = $5
`, repo, branch, secret, now, app.ID)
	if err != nil {
		return nil, err
	}
	app.GitHubRepo = repo
	app.GitHubBranch = branch
	app.GitHubWebhookSecret = secret
	app.HasWebhookSecret = secret != ""
	app.UpdatedAt = now
	return cloneApp(app), nil
}

func (s *Store) UnlinkAppRepo(appIDOrSlug string) (*App, error) {
	app, ok := s.GetApp(appIDOrSlug)
	if !ok {
		app, ok = s.GetAppBySlug(appIDOrSlug)
	}
	if !ok || app == nil {
		return nil, fmt.Errorf("app not found")
	}
	now := time.Now().UTC()
	_, err := s.db.Exec(`
UPDATE apps SET github_repo = '', github_branch = 'main', github_webhook_secret = '', updated_at = $1
WHERE id = $2
`, now, app.ID)
	if err != nil {
		return nil, err
	}
	app.GitHubRepo = ""
	app.GitHubBranch = "main"
	app.GitHubWebhookSecret = ""
	app.HasWebhookSecret = false
	app.UpdatedAt = now
	return cloneApp(app), nil
}

func (s *Store) ListAppsByGitHubRepo(repo, branch string) ([]App, error) {
	repo = strings.TrimSpace(strings.ToLower(repo))
	branch = strings.TrimSpace(branch)
	apps, err := s.ListProductionApps()
	if err != nil {
		return nil, err
	}
	var out []App
	for _, a := range apps {
		if strings.EqualFold(a.GitHubRepo, repo) && (branch == "" || a.GitHubBranch == branch) {
			out = append(out, a)
		}
	}
	return out, nil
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
	cp.Services = cloneServices(d.Services)
	return &cp
}

// SortDeploysByCreated is a helper for tests / memory parity.
func SortDeploysByCreated(deploys []Deploy) {
	sort.Slice(deploys, func(i, j int) bool {
		return deploys[i].CreatedAt.After(deploys[j].CreatedAt)
	})
}
