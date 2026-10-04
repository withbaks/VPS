package store

import (
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/cloudwithbaks/baks/internal/secretdata"
)

var secretKeyRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func secretSchemaStatements() []string {
	return []string{
		`CREATE TABLE IF NOT EXISTS app_secrets (
  app_id TEXT NOT NULL REFERENCES apps(id) ON DELETE CASCADE,
  key TEXT NOT NULL,
  ciphertext TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (app_id, key)
)`,
		`CREATE TABLE IF NOT EXISTS secret_reveals (
  id BIGSERIAL PRIMARY KEY,
  app_id TEXT NOT NULL,
  key TEXT NOT NULL,
  actor TEXT NOT NULL DEFAULT 'api',
  revealed_at TIMESTAMPTZ NOT NULL
)`,
		`CREATE INDEX IF NOT EXISTS secret_reveals_app_key_idx ON secret_reveals (app_id, key, revealed_at DESC)`,
	}
}

func init() {
	schemaStatements = append(schemaStatements, secretSchemaStatements()...)
}

// AppSecret is a masked view of an encrypted app secret.
type AppSecret struct {
	AppID     string    `json:"appId"`
	Key       string    `json:"key"`
	ValueMask string    `json:"valueMask"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// NormalizeSecretKey validates env-style secret names.
func NormalizeSecretKey(key string) (string, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return "", fmt.Errorf("secret key required")
	}
	if !secretKeyRe.MatchString(key) {
		return "", fmt.Errorf("invalid secret key %q (use A-Z, 0-9, _)", key)
	}
	return key, nil
}

func (s *Store) SetSecretBox(box *secretdata.Box) {
	s.secrets = box
}

func (s *Store) SecretBox() *secretdata.Box {
	return s.secrets
}

func (s *Store) resolveAppRef(appIDOrSlug string) (*App, bool) {
	if app, ok := s.GetApp(appIDOrSlug); ok {
		return app, true
	}
	return s.GetAppBySlug(appIDOrSlug)
}

func (s *Store) SetSecret(appIDOrSlug, key, value string) (*AppSecret, error) {
	if s.secrets == nil {
		return nil, fmt.Errorf("secrets encryption not configured")
	}
	app, ok := s.resolveAppRef(appIDOrSlug)
	if !ok {
		return nil, fmt.Errorf("app not found")
	}
	key, err := NormalizeSecretKey(key)
	if err != nil {
		return nil, err
	}
	if value == "" {
		return nil, fmt.Errorf("secret value required")
	}
	sealed, err := s.secrets.Seal(value)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	_, err = s.db.Exec(`
INSERT INTO app_secrets (app_id, key, ciphertext, created_at, updated_at)
VALUES ($1, $2, $3, $4, $4)
ON CONFLICT (app_id, key) DO UPDATE SET ciphertext = EXCLUDED.ciphertext, updated_at = EXCLUDED.updated_at
`, app.ID, key, sealed, now)
	if err != nil {
		return nil, err
	}
	return &AppSecret{
		AppID:     app.ID,
		Key:       key,
		ValueMask: maskSecret(value),
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func (s *Store) UnsetSecret(appIDOrSlug, key string) error {
	app, ok := s.resolveAppRef(appIDOrSlug)
	if !ok {
		return fmt.Errorf("app not found")
	}
	key, err := NormalizeSecretKey(key)
	if err != nil {
		return err
	}
	res, err := s.db.Exec(`DELETE FROM app_secrets WHERE app_id = $1 AND key = $2`, app.ID, key)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("secret not found")
	}
	return nil
}

func (s *Store) ListSecrets(appIDOrSlug string) ([]AppSecret, error) {
	app, ok := s.resolveAppRef(appIDOrSlug)
	if !ok {
		return nil, fmt.Errorf("app not found")
	}
	rows, err := s.db.Query(`
SELECT app_id, key, ciphertext, created_at, updated_at
FROM app_secrets WHERE app_id = $1 ORDER BY key
`, app.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AppSecret{}
	for rows.Next() {
		var item AppSecret
		var cipher string
		if err := rows.Scan(&item.AppID, &item.Key, &cipher, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		item.ValueMask = "********"
		if s.secrets != nil {
			if plain, err := s.secrets.Open(cipher); err == nil {
				item.ValueMask = maskSecret(plain)
			}
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) RevealSecret(appIDOrSlug, key, actor string) (string, *AppSecret, error) {
	if s.secrets == nil {
		return "", nil, fmt.Errorf("secrets encryption not configured")
	}
	app, ok := s.resolveAppRef(appIDOrSlug)
	if !ok {
		return "", nil, fmt.Errorf("app not found")
	}
	key, err := NormalizeSecretKey(key)
	if err != nil {
		return "", nil, err
	}
	var cipher string
	var created, updated time.Time
	err = s.db.QueryRow(`
SELECT ciphertext, created_at, updated_at FROM app_secrets WHERE app_id = $1 AND key = $2
`, app.ID, key).Scan(&cipher, &created, &updated)
	if err == sql.ErrNoRows {
		return "", nil, fmt.Errorf("secret not found")
	}
	if err != nil {
		return "", nil, err
	}
	plain, err := s.secrets.Open(cipher)
	if err != nil {
		return "", nil, err
	}
	if actor == "" {
		actor = "api"
	}
	_, _ = s.db.Exec(`
INSERT INTO secret_reveals (app_id, key, actor, revealed_at) VALUES ($1, $2, $3, $4)
`, app.ID, key, actor, time.Now().UTC())
	meta := &AppSecret{
		AppID:     app.ID,
		Key:       key,
		ValueMask: maskSecret(plain),
		CreatedAt: created,
		UpdatedAt: updated,
	}
	return plain, meta, nil
}

// SecretEnvForApp decrypts all secrets for an app (runtime injection only).
func (s *Store) SecretEnvForApp(appIDOrSlug string) (map[string]string, error) {
	if s.secrets == nil {
		return map[string]string{}, nil
	}
	app, ok := s.resolveAppRef(appIDOrSlug)
	if !ok {
		return nil, fmt.Errorf("app not found")
	}
	rows, err := s.db.Query(`SELECT key, ciphertext FROM app_secrets WHERE app_id = $1`, app.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	env := map[string]string{}
	for rows.Next() {
		var key, cipher string
		if err := rows.Scan(&key, &cipher); err != nil {
			return nil, err
		}
		plain, err := s.secrets.Open(cipher)
		if err != nil {
			return nil, fmt.Errorf("decrypt secret %s: %w", key, err)
		}
		env[key] = plain
	}
	return env, rows.Err()
}

// CiphertextForApp returns raw ciphertext rows for proof / diagnostics (no decrypt).
func (s *Store) CiphertextForApp(appIDOrSlug string) (map[string]string, error) {
	app, ok := s.resolveAppRef(appIDOrSlug)
	if !ok {
		return nil, fmt.Errorf("app not found")
	}
	rows, err := s.db.Query(`SELECT key, ciphertext FROM app_secrets WHERE app_id = $1 ORDER BY key`, app.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var key, cipher string
		if err := rows.Scan(&key, &cipher); err != nil {
			return nil, err
		}
		out[key] = cipher
	}
	return out, rows.Err()
}

// StripSecretKeys removes keys that are managed as encrypted secrets.
func (s *Store) StripSecretKeys(appID string, env map[string]string) map[string]string {
	if env == nil {
		return map[string]string{}
	}
	out := map[string]string{}
	for k, v := range env {
		out[k] = v
	}
	rows, err := s.db.Query(`SELECT key FROM app_secrets WHERE app_id = $1`, appID)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return out
		}
		delete(out, key)
	}
	return out
}
