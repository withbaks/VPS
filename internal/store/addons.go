package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	AddonTypePostgres = "postgres"
	AddonTypeRedis    = "redis"
	AddonTypeModel    = "model"

	AddonStatusPending      = "pending"
	AddonStatusProvisioning = "provisioning"
	AddonStatusRunning      = "running"
	AddonStatusFailed       = "failed"
	AddonStatusDestroying   = "destroying"
	AddonStatusDestroyed    = "destroyed"

	// Demo OpenAI-compatible stub image (CPU-friendly; no large weights).
	ModelStubImage = "baks-model-stub:local"
	ModelListenPort = 8080
)

func addonSchemaStatements() []string {
	return []string{
		`CREATE TABLE IF NOT EXISTS addons (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  slug TEXT UNIQUE NOT NULL,
  type TEXT NOT NULL,
  status TEXT NOT NULL,
  container TEXT NOT NULL DEFAULT '',
  host_port INT NOT NULL DEFAULT 0,
  username TEXT NOT NULL DEFAULT '',
  password TEXT NOT NULL DEFAULT '',
  database_name TEXT NOT NULL DEFAULT '',
  image TEXT NOT NULL DEFAULT '',
  message TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
)`,
		`CREATE TABLE IF NOT EXISTS app_addons (
  app_id TEXT NOT NULL REFERENCES apps(id) ON DELETE CASCADE,
  addon_id TEXT NOT NULL REFERENCES addons(id) ON DELETE CASCADE,
  env_key TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (app_id, addon_id)
)`,
		`CREATE INDEX IF NOT EXISTS addons_status_idx ON addons (status)`,
	}
}

func NormalizeAddonType(t string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "postgres", "pg", "postgresql":
		return AddonTypePostgres, nil
	case "redis":
		return AddonTypeRedis, nil
	case "model", "ollama", "llm", "inference", "ai":
		return AddonTypeModel, nil
	default:
		return "", fmt.Errorf("unsupported addon type %q (use postgres, redis, or model)", t)
	}
}

func IsModelType(t string) bool {
	return t == AddonTypeModel
}

func DefaultEnvKey(addonType string) string {
	switch addonType {
	case AddonTypePostgres:
		return "DATABASE_URL"
	case AddonTypeRedis:
		return "REDIS_URL"
	case AddonTypeModel:
		return "MODEL_URL"
	default:
		return "ADDON_URL"
	}
}

// ModelRouteSlug is the Caddy host slug for a public model endpoint.
func ModelRouteSlug(addonSlug string) string {
	return "model-" + addonSlug
}

func (a *Addon) ContainerName() string {
	if a.Container != "" {
		return a.Container
	}
	return "baks-addon-" + a.Slug
}

func (a *Addon) NetworkHostname() string {
	return a.ContainerName()
}

func (a *Addon) ConnectionURL() string {
	host := a.NetworkHostname()
	switch a.Type {
	case AddonTypePostgres:
		user := url.QueryEscape(a.Username)
		pass := url.QueryEscape(a.Password)
		db := a.Database
		if db == "" {
			db = a.Slug
		}
		return fmt.Sprintf("postgres://%s:%s@%s:5432/%s?sslmode=disable", user, pass, host, db)
	case AddonTypeRedis:
		pass := url.QueryEscape(a.Password)
		if a.Password == "" {
			return fmt.Sprintf("redis://%s:6379/0", host)
		}
		return fmt.Sprintf("redis://:%s@%s:6379/0", pass, host)
	case AddonTypeModel:
		return fmt.Sprintf("http://%s:%d", host, ModelListenPort)
	default:
		return ""
	}
}

// HostEndpoint is the loopback URL for local debugging (not injected into apps).
func (a *Addon) HostEndpoint() string {
	if a.HostPort <= 0 {
		return ""
	}
	switch a.Type {
	case AddonTypeModel:
		return fmt.Sprintf("http://127.0.0.1:%d", a.HostPort)
	case AddonTypePostgres:
		return fmt.Sprintf("127.0.0.1:%d", a.HostPort)
	case AddonTypeRedis:
		return fmt.Sprintf("127.0.0.1:%d", a.HostPort)
	default:
		return fmt.Sprintf("127.0.0.1:%d", a.HostPort)
	}
}

func maskSecret(s string) string {
	if s == "" {
		return ""
	}
	if len(s) <= 4 {
		return "****"
	}
	return s[:2] + strings.Repeat("*", min(8, len(s)-2)) + s[len(s)-2:]
}

func (a *Addon) Public() *Addon {
	if a == nil {
		return nil
	}
	out := *a
	out.PasswordSet = a.Password != ""
	out.PasswordMask = maskSecret(a.Password)
	out.Password = ""
	out.EnvKey = DefaultEnvKey(a.Type)
	return &out
}

func (a *Addon) PublicWithURL() map[string]any {
	pub := a.Public()
	m := map[string]any{
		"id":           pub.ID,
		"name":         pub.Name,
		"slug":         pub.Slug,
		"type":         pub.Type,
		"status":       pub.Status,
		"container":    pub.Container,
		"hostPort":     pub.HostPort,
		"username":     pub.Username,
		"passwordSet":  pub.PasswordSet,
		"passwordMask": pub.PasswordMask,
		"database":     pub.Database,
		"image":        pub.Image,
		"message":      pub.Message,
		"envKey":       pub.EnvKey,
		"createdAt":    pub.CreatedAt,
		"updatedAt":    pub.UpdatedAt,
		"urlMasked":    maskURL(a.ConnectionURL()),
	}
	if IsModelType(a.Type) {
		m["endpointInternal"] = a.ConnectionURL()
		m["endpointHost"] = a.HostEndpoint()
		m["routeSlug"] = ModelRouteSlug(a.Slug)
		// Demo stub has no password; keep reveal UX simple.
		m["passwordSet"] = false
		m["passwordMask"] = ""
	}
	return m
}

func maskURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u == nil {
		return "****"
	}
	if u.User != nil {
		user := u.User.Username()
		if _, ok := u.User.Password(); ok {
			u.User = url.UserPassword(user, "********")
		}
	}
	return u.String()
}

func randomPassword(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

const addonCols = `id, name, slug, type, status, container, host_port, username, password, database_name, image, message, created_at, updated_at, team_id`

func (s *Store) CreateAddon(name, addonType, teamID string) (*Addon, error) {
	addonType, err := NormalizeAddonType(addonType)
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = addonType
	}
	if teamID == "" {
		teamID = DefaultTeamID
	}
	slug := slugifyName(name)
	if slug == "" {
		slug = addonType
	}
	// Ensure unique slug
	base := slug
	for i := 0; i < 20; i++ {
		candidate := base
		if i > 0 {
			candidate = fmt.Sprintf("%s-%d", base, i+1)
		}
		var exists string
		err := s.db.QueryRow(`SELECT id FROM addons WHERE slug = $1`, candidate).Scan(&exists)
		if err == sql.ErrNoRows {
			slug = candidate
			break
		}
		if err != nil {
			return nil, err
		}
		if i == 19 {
			return nil, fmt.Errorf("could not allocate unique addon slug")
		}
	}

	pass, err := randomPassword(12)
	if err != nil {
		return nil, err
	}
	hostPort, err := s.AllocateAddonHostPort()
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	a := &Addon{
		ID:        fmt.Sprintf("add_%d", now.UnixNano()),
		Name:      name,
		Slug:      slug,
		Type:      addonType,
		Status:    AddonStatusPending,
		TeamID:    teamID,
		Container: "baks-addon-" + slug,
		HostPort:  hostPort,
		Password:  pass,
		Message:   "Queued — waiting for VPS agent to start sidecar",
		CreatedAt: now,
		UpdatedAt: now,
		EnvKey:    DefaultEnvKey(addonType),
	}
	switch addonType {
	case AddonTypePostgres:
		a.Username = "baks"
		a.Database = strings.ReplaceAll(slug, "-", "_")
		if a.Database == "" {
			a.Database = "app"
		}
		a.Image = "postgres:16-alpine"
	case AddonTypeRedis:
		a.Username = ""
		a.Database = "0"
		a.Image = "redis:7-alpine"
	case AddonTypeModel:
		a.Username = ""
		a.Database = ""
		a.Password = "" // no auth on demo stub
		a.Image = ModelStubImage
		a.Message = "Queued — agent will start the demo OpenAI-compatible model stub on baks-net"
	}

	sealedPass, err := s.sealField(a.Password)
	if err != nil {
		return nil, err
	}
	_, err = s.db.Exec(`
INSERT INTO addons (id, name, slug, type, status, container, host_port, username, password, database_name, image, message, created_at, updated_at, team_id)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$13,$14)
`, a.ID, a.Name, a.Slug, a.Type, a.Status, a.Container, a.HostPort, a.Username, sealedPass, a.Database, a.Image, a.Message, now, a.TeamID)
	if err != nil {
		return nil, err
	}
	a.PasswordSet = a.Password != ""
	a.PasswordMask = maskSecret(a.Password)
	return a, nil
}

func (s *Store) ListAddons() ([]Addon, error) {
	rows, err := s.db.Query(`
SELECT ` + addonCols + `
FROM addons
WHERE status <> $1
ORDER BY created_at DESC
`, AddonStatusDestroyed)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Addon
	for rows.Next() {
		a, err := s.scanAddon(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, rows.Err()
}

func (s *Store) ListAddonsForAgent() ([]Addon, error) {
	rows, err := s.db.Query(`
SELECT ` + addonCols + `
FROM addons
WHERE status IN ($1,$2,$3,$4)
ORDER BY created_at ASC
`, AddonStatusPending, AddonStatusProvisioning, AddonStatusRunning, AddonStatusDestroying)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Addon
	for rows.Next() {
		a, err := s.scanAddon(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, rows.Err()
}

type addonScanner interface {
	Scan(dest ...any) error
}

func (s *Store) scanAddon(row addonScanner) (*Addon, error) {
	var a Addon
	err := row.Scan(
		&a.ID, &a.Name, &a.Slug, &a.Type, &a.Status, &a.Container, &a.HostPort,
		&a.Username, &a.Password, &a.Database, &a.Image, &a.Message, &a.CreatedAt, &a.UpdatedAt, &a.TeamID,
	)
	if err != nil {
		return nil, err
	}
	a.Password = s.openField(a.Password)
	a.PasswordSet = a.Password != ""
	a.PasswordMask = maskSecret(a.Password)
	a.EnvKey = DefaultEnvKey(a.Type)
	return &a, nil
}

func (s *Store) GetAddon(idOrSlug string) (*Addon, bool) {
	a, err := s.scanAddon(s.db.QueryRow(`
SELECT ` + addonCols + `
FROM addons WHERE id = $1 OR slug = $1
`, idOrSlug))
	if err != nil {
		return nil, false
	}
	return a, true
}

func (s *Store) UpdateAddon(id string, upd AddonUpdate) (*Addon, error) {
	a, ok := s.GetAddon(id)
	if !ok {
		return nil, fmt.Errorf("addon not found")
	}
	now := time.Now().UTC()
	if upd.Status != "" {
		a.Status = upd.Status
	}
	if upd.Message != "" {
		a.Message = upd.Message
	}
	if upd.Container != "" {
		a.Container = upd.Container
	}
	if upd.HostPort > 0 {
		a.HostPort = upd.HostPort
	}
	if upd.Image != "" {
		a.Image = upd.Image
	}
	a.UpdatedAt = now
	_, err := s.db.Exec(`
UPDATE addons SET status=$1, message=$2, container=$3, host_port=$4, image=$5, updated_at=$6
WHERE id=$7
`, a.Status, a.Message, a.Container, a.HostPort, a.Image, now, a.ID)
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Store) MarkAddonDestroying(idOrSlug string) (*Addon, error) {
	a, ok := s.GetAddon(idOrSlug)
	if !ok {
		return nil, fmt.Errorf("addon not found")
	}
	if a.Status == AddonStatusDestroyed {
		return a, nil
	}
	now := time.Now().UTC()
	_, err := s.db.Exec(`
UPDATE addons SET status=$1, message=$2, updated_at=$3 WHERE id=$4
`, AddonStatusDestroying, "Destroying sidecar container", now, a.ID)
	if err != nil {
		return nil, err
	}
	// Detach from apps
	_, _ = s.db.Exec(`DELETE FROM app_addons WHERE addon_id = $1`, a.ID)
	a.Status = AddonStatusDestroying
	a.Message = "Destroying sidecar container"
	a.UpdatedAt = now
	return a, nil
}

func (s *Store) AttachAddon(appIDOrSlug, addonIDOrSlug, envKey string) (*AddonAttachment, error) {
	app, ok := s.GetApp(appIDOrSlug)
	if !ok {
		app, ok = s.GetAppBySlug(appIDOrSlug)
	}
	if !ok || app == nil {
		return nil, fmt.Errorf("app not found")
	}
	addon, ok := s.GetAddon(addonIDOrSlug)
	if !ok {
		return nil, fmt.Errorf("addon not found")
	}
	if addon.Status == AddonStatusDestroyed || addon.Status == AddonStatusDestroying {
		return nil, fmt.Errorf("addon is being destroyed")
	}
	if envKey == "" {
		envKey = DefaultEnvKey(addon.Type)
	}
	now := time.Now().UTC()
	_, err := s.db.Exec(`
INSERT INTO app_addons (app_id, addon_id, env_key, created_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (app_id, addon_id) DO UPDATE SET env_key = EXCLUDED.env_key
`, app.ID, addon.ID, envKey, now)
	if err != nil {
		return nil, err
	}
	return &AddonAttachment{
		AppID:     app.ID,
		AddonID:   addon.ID,
		EnvKey:    envKey,
		CreatedAt: now,
		Addon:     addon.Public(),
	}, nil
}

func (s *Store) DetachAddon(appIDOrSlug, addonIDOrSlug string) error {
	app, ok := s.GetApp(appIDOrSlug)
	if !ok {
		app, ok = s.GetAppBySlug(appIDOrSlug)
	}
	if !ok || app == nil {
		return fmt.Errorf("app not found")
	}
	addon, ok := s.GetAddon(addonIDOrSlug)
	if !ok {
		return fmt.Errorf("addon not found")
	}
	_, err := s.db.Exec(`DELETE FROM app_addons WHERE app_id = $1 AND addon_id = $2`, app.ID, addon.ID)
	return err
}

func (s *Store) ListAppAddons(appIDOrSlug string) ([]AddonAttachment, error) {
	app, ok := s.GetApp(appIDOrSlug)
	if !ok {
		app, ok = s.GetAppBySlug(appIDOrSlug)
	}
	if !ok || app == nil {
		return nil, fmt.Errorf("app not found")
	}
	rows, err := s.db.Query(`
SELECT aa.app_id, aa.addon_id, aa.env_key, aa.created_at,
       a.id, a.name, a.slug, a.type, a.status, a.container, a.host_port, a.username, a.password, a.database_name, a.image, a.message, a.created_at, a.updated_at, a.team_id
FROM app_addons aa
JOIN addons a ON a.id = aa.addon_id
WHERE aa.app_id = $1
ORDER BY aa.created_at ASC
`, app.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AddonAttachment
	for rows.Next() {
		var att AddonAttachment
		var a Addon
		if err := rows.Scan(
			&att.AppID, &att.AddonID, &att.EnvKey, &att.CreatedAt,
			&a.ID, &a.Name, &a.Slug, &a.Type, &a.Status, &a.Container, &a.HostPort,
			&a.Username, &a.Password, &a.Database, &a.Image, &a.Message, &a.CreatedAt, &a.UpdatedAt, &a.TeamID,
		); err != nil {
			return nil, err
		}
		a.Password = s.openField(a.Password)
		a.PasswordSet = a.Password != ""
		a.PasswordMask = maskSecret(a.Password)
		a.EnvKey = att.EnvKey
		if a.EnvKey == "" {
			a.EnvKey = DefaultEnvKey(a.Type)
		}
		att.Addon = a.Public()
		out = append(out, att)
	}
	return out, rows.Err()
}

// AddonEnvForApp returns connection env vars for all attached, running (or pending) addons.
func (s *Store) AddonEnvForApp(appIDOrSlug string) (map[string]string, error) {
	atts, err := s.ListAppAddons(appIDOrSlug)
	if err != nil {
		return nil, err
	}
	env := map[string]string{}
	for _, att := range atts {
		full, ok := s.GetAddon(att.AddonID)
		if !ok {
			continue
		}
		if full.Status == AddonStatusDestroyed || full.Status == AddonStatusDestroying || full.Status == AddonStatusFailed {
			continue
		}
		key := att.EnvKey
		if key == "" {
			key = DefaultEnvKey(full.Type)
		}
		env[key] = full.ConnectionURL()
	}
	return env, nil
}

func (s *Store) CreateRestart(appIDOrSlug string, env map[string]string) (*Deploy, *App, error) {
	app, ok := s.GetApp(appIDOrSlug)
	if !ok {
		app, ok = s.GetAppBySlug(appIDOrSlug)
	}
	if !ok || app == nil {
		return nil, nil, fmt.Errorf("app not found")
	}
	if app.Image == "" && (len(app.Services) == 0 || PrimaryService(app.Services) == nil || PrimaryService(app.Services).Image == "") {
		return nil, nil, fmt.Errorf("app has no image yet — deploy first")
	}
	if env == nil {
		env = app.Env
	}
	// Merge into a copy used for the restart job; do not persist env until success.
	work := cloneApp(app)
	work.Env = env
	d, err := s.CreateDeploy(work, "restart", "", "restart")
	if err != nil {
		return nil, nil, err
	}
	// Ensure restart uses current image
	_, _ = s.db.Exec(`UPDATE deploys SET image = $1 WHERE id = $2`, app.Image, d.ID)
	d.Image = app.Image
	return d, app, nil
}

func (s *Store) AllocateAddonHostPort() (int, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var raw string
	if err := tx.QueryRow(`SELECT value FROM meta WHERE key = 'next_addon_port' FOR UPDATE`).Scan(&raw); err != nil {
		return 0, err
	}
	var p int
	if _, err := fmt.Sscanf(raw, "%d", &p); err != nil {
		p = 43350
	}
	next := p + 1
	if _, err := tx.Exec(`UPDATE meta SET value = $1 WHERE key = 'next_addon_port'`, fmt.Sprintf("%d", next)); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return p, nil
}

func slugifyName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	prevDash := false
	for _, r := range name {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if ok {
			b.WriteRune(r)
			prevDash = false
			continue
		}
		if !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
	}
	s := strings.Trim(b.String(), "-")
	if len(s) > 40 {
		s = s[:40]
	}
	return s
}
