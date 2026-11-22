package store

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

func githubSchemaStatements() []string {
	return []string{
		`CREATE TABLE IF NOT EXISTS github_connections (
  user_id TEXT PRIMARY KEY,
  mode TEXT NOT NULL,
  login TEXT NOT NULL,
  token TEXT NOT NULL DEFAULT '',
  avatar_url TEXT NOT NULL DEFAULT '',
  connected_at TIMESTAMPTZ NOT NULL
)`,
		`CREATE TABLE IF NOT EXISTS github_oauth_pending (
  state TEXT PRIMARY KEY,
  user_id TEXT NOT NULL,
  expires_at TIMESTAMPTZ NOT NULL
)`,
		`ALTER TABLE apps ADD COLUMN IF NOT EXISTS github_linked_by TEXT NOT NULL DEFAULT ''`,
	}
}

func init() {
	schemaStatements = append(schemaStatements, githubSchemaStatements()...)
}

// MigrateLegacyGitHubConnection copies the old single-operator row onto the
// default user, then drops the legacy table. Safe to call repeatedly.
func (s *Store) MigrateLegacyGitHubConnection() error {
	var exists bool
	err := s.db.QueryRow(`
SELECT EXISTS (
  SELECT 1 FROM information_schema.tables
  WHERE table_schema = 'public' AND table_name = 'github_connection'
)`).Scan(&exists)
	if err != nil || !exists {
		return err
	}

	var mode, login, token, avatar string
	var connectedAt time.Time
	err = s.db.QueryRow(`
SELECT mode, login, token, avatar_url, connected_at
FROM github_connection WHERE id = 'default'
`).Scan(&mode, &login, &token, &avatar, &connectedAt)
	if err == nil {
		_, _ = s.db.Exec(`
INSERT INTO github_connections (user_id, mode, login, token, avatar_url, connected_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (user_id) DO NOTHING
`, DefaultUserID, mode, login, token, avatar, connectedAt)
	} else if err != sql.ErrNoRows {
		return err
	}

	_, err = s.db.Exec(`DROP TABLE IF EXISTS github_connection`)
	return err
}

func (s *Store) GetGitHubConnectionForUser(userID string) (*GitHubConnection, bool) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return nil, false
	}
	var c GitHubConnection
	var token string
	err := s.db.QueryRow(`
SELECT mode, login, token, avatar_url, connected_at
FROM github_connections WHERE user_id = $1
`, userID).Scan(&c.Mode, &c.Login, &token, &c.AvatarURL, &c.ConnectedAt)
	if err != nil {
		return nil, false
	}
	c.UserID = userID
	c.Token = s.openField(token)
	c.TokenSet = c.Token != "" || c.Mode == "dev"
	c.Connected = true
	return &c, true
}

// GetGitHubConnection is a legacy alias for the default user (CLI/tests).
func (s *Store) GetGitHubConnection() (*GitHubConnection, bool) {
	return s.GetGitHubConnectionForUser(DefaultUserID)
}

func (s *Store) UpsertGitHubConnectionForUser(userID, mode, login, token, avatarURL string) (*GitHubConnection, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return nil, fmt.Errorf("user_id required")
	}
	now := time.Now().UTC()
	sealed, err := s.sealField(token)
	if err != nil {
		return nil, err
	}
	_, err = s.db.Exec(`
INSERT INTO github_connections (user_id, mode, login, token, avatar_url, connected_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (user_id) DO UPDATE SET
  mode = EXCLUDED.mode,
  login = EXCLUDED.login,
  token = EXCLUDED.token,
  avatar_url = EXCLUDED.avatar_url,
  connected_at = EXCLUDED.connected_at
`, userID, mode, login, sealed, avatarURL, now)
	if err != nil {
		return nil, err
	}
	return &GitHubConnection{
		UserID:      userID,
		Mode:        mode,
		Login:       login,
		AvatarURL:   avatarURL,
		Connected:   true,
		ConnectedAt: now,
		TokenSet:    token != "" || mode == "dev",
		Token:       token,
	}, nil
}

func (s *Store) UpsertGitHubConnection(mode, login, token, avatarURL string) (*GitHubConnection, error) {
	return s.UpsertGitHubConnectionForUser(DefaultUserID, mode, login, token, avatarURL)
}

func (s *Store) ClearGitHubConnectionForUser(userID string) error {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return fmt.Errorf("user_id required")
	}
	_, err := s.db.Exec(`DELETE FROM github_connections WHERE user_id = $1`, userID)
	return err
}

func (s *Store) ClearGitHubConnection() error {
	return s.ClearGitHubConnectionForUser(DefaultUserID)
}

func (s *Store) CreateGitHubOAuthPending(state, userID string, ttl time.Duration) error {
	state = strings.TrimSpace(state)
	userID = strings.TrimSpace(userID)
	if state == "" || userID == "" {
		return fmt.Errorf("state and user_id required")
	}
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	expires := time.Now().UTC().Add(ttl)
	_, err := s.db.Exec(`
INSERT INTO github_oauth_pending (state, user_id, expires_at)
VALUES ($1, $2, $3)
ON CONFLICT (state) DO UPDATE SET user_id = EXCLUDED.user_id, expires_at = EXCLUDED.expires_at
`, state, userID, expires)
	return err
}

func (s *Store) TakeGitHubOAuthPending(state string) (userID string, ok bool) {
	state = strings.TrimSpace(state)
	if state == "" {
		return "", false
	}
	now := time.Now().UTC()
	err := s.db.QueryRow(`
DELETE FROM github_oauth_pending
WHERE state = $1 AND expires_at > $2
RETURNING user_id
`, state, now).Scan(&userID)
	if err != nil {
		_, _ = s.db.Exec(`DELETE FROM github_oauth_pending WHERE state = $1 OR expires_at <= $2`, state, now)
		return "", false
	}
	return userID, true
}

// ResolveGitHubConnectionForApp prefers the user who linked the repo, then fallbackUserID.
func (s *Store) ResolveGitHubConnectionForApp(app *App, fallbackUserID string) (*GitHubConnection, bool) {
	if app != nil {
		if linked := strings.TrimSpace(app.GitHubLinkedBy); linked != "" {
			if c, ok := s.GetGitHubConnectionForUser(linked); ok {
				return c, true
			}
		}
	}
	if fallback := strings.TrimSpace(fallbackUserID); fallback != "" {
		return s.GetGitHubConnectionForUser(fallback)
	}
	return nil, false
}

// AnyDevGitHubConnection reports whether any stored connection is fixture/dev mode.
func (s *Store) AnyDevGitHubConnection() bool {
	var n int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM github_connections WHERE mode = 'dev'`).Scan(&n)
	return n > 0
}
