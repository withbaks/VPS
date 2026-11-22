package store

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

const (
	RoleOwner  = "owner"
	RoleMember = "member"

	DefaultUserID    = "usr_default"
	DefaultUserEmail = "dev@localhost"
	DefaultUserName  = "Local Dev"
	DefaultTeamID    = "team_personal"
	DefaultTeamSlug  = "personal"
	DefaultTeamName  = "Personal"
	// Well-known local token so demos and CLI work without a bootstrap dance.
	DefaultAPIToken = "baks_dev_token_local_default"
)

func teamSchemaStatements() []string {
	return []string{
		`CREATE TABLE IF NOT EXISTS users (
  id TEXT PRIMARY KEY,
  email TEXT UNIQUE NOT NULL,
  name TEXT NOT NULL DEFAULT '',
  github_login TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL
)`,
		`CREATE TABLE IF NOT EXISTS teams (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  slug TEXT UNIQUE NOT NULL,
  created_at TIMESTAMPTZ NOT NULL
)`,
		`CREATE TABLE IF NOT EXISTS team_members (
  team_id TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
  user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  role TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (team_id, user_id)
)`,
		`CREATE INDEX IF NOT EXISTS team_members_user_idx ON team_members (user_id)`,
		`CREATE TABLE IF NOT EXISTS api_tokens (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  name TEXT NOT NULL DEFAULT '',
  token_hash TEXT UNIQUE NOT NULL,
  token_prefix TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  last_used_at TIMESTAMPTZ
)`,
		`CREATE INDEX IF NOT EXISTS api_tokens_user_idx ON api_tokens (user_id)`,
		`ALTER TABLE apps ADD COLUMN IF NOT EXISTS team_id TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE addons ADD COLUMN IF NOT EXISTS team_id TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE teams ADD COLUMN IF NOT EXISTS role_permissions JSONB NOT NULL DEFAULT '{}'`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS password_hash TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS must_change_password BOOLEAN NOT NULL DEFAULT FALSE`,
		`CREATE INDEX IF NOT EXISTS apps_team_id_idx ON apps (team_id)`,
		`CREATE INDEX IF NOT EXISTS addons_team_id_idx ON addons (team_id)`,
	}
}

func init() {
	schemaStatements = append(schemaStatements, teamSchemaStatements()...)
}

type User struct {
	ID                 string    `json:"id"`
	Email              string    `json:"email"`
	Name               string    `json:"name"`
	GitHubLogin        string    `json:"githubLogin,omitempty"`
	CreatedAt          time.Time `json:"createdAt"`
	MustChangePassword bool      `json:"mustChangePassword,omitempty"`
	HasPassword        bool      `json:"hasPassword,omitempty"`
	PasswordHash       string    `json:"-"`
}

type Team struct {
	ID               string              `json:"id"`
	Name             string              `json:"name"`
	Slug             string              `json:"slug"`
	CreatedAt        time.Time           `json:"createdAt"`
	Role             string              `json:"role,omitempty"` // populated when listed for a user
	RolePermissions  map[string][]string `json:"rolePermissions,omitempty"`
}

type TeamMember struct {
	TeamID    string    `json:"teamId"`
	UserID    string    `json:"userId"`
	Role      string    `json:"role"`
	Email     string    `json:"email,omitempty"`
	Name      string    `json:"name,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type APIToken struct {
	ID         string     `json:"id"`
	UserID     string     `json:"userId"`
	Name       string     `json:"name"`
	Prefix     string     `json:"prefix"`
	Token      string     `json:"token,omitempty"` // only on create
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt,omitempty"`
}

type AuthPrincipal struct {
	User  *User
	Token *APIToken
}

func HashAPIToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (s *Store) EnsureDefaultTenancy() error {
	now := time.Now().UTC()

	_, err := s.db.Exec(`
INSERT INTO users (id, email, name, github_login, created_at)
VALUES ($1, $2, $3, '', $4)
ON CONFLICT (email) DO NOTHING
`, DefaultUserID, DefaultUserEmail, DefaultUserName, now)
	if err != nil {
		return fmt.Errorf("seed user: %w", err)
	}

	_, err = s.db.Exec(`
INSERT INTO teams (id, name, slug, created_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (slug) DO NOTHING
`, DefaultTeamID, DefaultTeamName, DefaultTeamSlug, now)
	if err != nil {
		return fmt.Errorf("seed team: %w", err)
	}

	_, err = s.db.Exec(`
INSERT INTO team_members (team_id, user_id, role, created_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (team_id, user_id) DO NOTHING
`, DefaultTeamID, DefaultUserID, RoleOwner, now)
	if err != nil {
		return fmt.Errorf("seed membership: %w", err)
	}

	// Ensure default user id exists even if email conflicted with a different id.
	var userID string
	if err := s.db.QueryRow(`SELECT id FROM users WHERE email = $1`, DefaultUserEmail).Scan(&userID); err != nil {
		return fmt.Errorf("lookup default user: %w", err)
	}
	var teamID string
	if err := s.db.QueryRow(`SELECT id FROM teams WHERE slug = $1`, DefaultTeamSlug).Scan(&teamID); err != nil {
		return fmt.Errorf("lookup default team: %w", err)
	}

	hash := HashAPIToken(DefaultAPIToken)
	prefix := DefaultAPIToken
	if len(prefix) > 18 {
		prefix = prefix[:18]
	}
	_, err = s.db.Exec(`
INSERT INTO api_tokens (id, user_id, name, token_hash, token_prefix, created_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (token_hash) DO NOTHING
`, "tok_default", userID, "local-default", hash, prefix, now)
	if err != nil {
		return fmt.Errorf("seed api token: %w", err)
	}

	if _, err := s.db.Exec(`UPDATE apps SET team_id = $1 WHERE team_id = '' OR team_id IS NULL`, teamID); err != nil {
		return fmt.Errorf("migrate apps team_id: %w", err)
	}
	if _, err := s.db.Exec(`UPDATE addons SET team_id = $1 WHERE team_id = '' OR team_id IS NULL`, teamID); err != nil {
		return fmt.Errorf("migrate addons team_id: %w", err)
	}

	// Local default account gets a known password if none is set yet.
	var pw string
	_ = s.db.QueryRow(`SELECT COALESCE(password_hash, '') FROM users WHERE id = $1`, userID).Scan(&pw)
	if pw == "" {
		if err := s.SetUserPassword(userID, "baks-local-dev", false); err != nil {
			return fmt.Errorf("seed default password: %w", err)
		}
	}
	return nil
}

func (s *Store) GetUser(id string) (*User, bool) {
	var u User
	err := s.db.QueryRow(`
SELECT id, email, name, github_login, created_at,
       COALESCE(password_hash, ''), COALESCE(must_change_password, FALSE)
FROM users WHERE id = $1
`, id).Scan(&u.ID, &u.Email, &u.Name, &u.GitHubLogin, &u.CreatedAt, &u.PasswordHash, &u.MustChangePassword)
	if err != nil {
		return nil, false
	}
	u.HasPassword = u.PasswordHash != ""
	return &u, true
}

func (s *Store) GetUserByEmail(email string) (*User, bool) {
	email = NormalizeEmail(email)
	var u User
	err := s.db.QueryRow(`
SELECT id, email, name, github_login, created_at,
       COALESCE(password_hash, ''), COALESCE(must_change_password, FALSE)
FROM users WHERE email = $1
`, email).Scan(&u.ID, &u.Email, &u.Name, &u.GitHubLogin, &u.CreatedAt, &u.PasswordHash, &u.MustChangePassword)
	if err != nil {
		return nil, false
	}
	u.HasPassword = u.PasswordHash != ""
	return &u, true
}

func (s *Store) EnsureUser(email, name string) (*User, error) {
	email = NormalizeEmail(email)
	if email == "" {
		return nil, fmt.Errorf("email required")
	}
	if u, ok := s.GetUserByEmail(email); ok {
		if name != "" && u.Name == "" {
			_, _ = s.db.Exec(`UPDATE users SET name = $1 WHERE id = $2`, strings.TrimSpace(name), u.ID)
			u.Name = strings.TrimSpace(name)
		}
		return u, nil
	}
	now := time.Now().UTC()
	if strings.TrimSpace(name) == "" {
		name = strings.Split(email, "@")[0]
	}
	u := &User{
		ID:        fmt.Sprintf("usr_%d", now.UnixNano()),
		Email:     email,
		Name:      strings.TrimSpace(name),
		CreatedAt: now,
	}
	_, err := s.db.Exec(`
INSERT INTO users (id, email, name, github_login, created_at, password_hash, must_change_password)
VALUES ($1,$2,$3,'',$4,'',FALSE)
`, u.ID, u.Email, u.Name, u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (s *Store) RegisterUser(email, name, password string) (*User, error) {
	email = NormalizeEmail(email)
	if email == "" {
		return nil, fmt.Errorf("email required")
	}
	if _, ok := s.GetUserByEmail(email); ok {
		return nil, fmt.Errorf("an account with that email already exists")
	}
	hash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	if strings.TrimSpace(name) == "" {
		name = strings.Split(email, "@")[0]
	}
	u := &User{
		ID:          fmt.Sprintf("usr_%d", now.UnixNano()),
		Email:       email,
		Name:        strings.TrimSpace(name),
		CreatedAt:   now,
		HasPassword: true,
	}
	_, err = s.db.Exec(`
INSERT INTO users (id, email, name, github_login, created_at, password_hash, must_change_password)
VALUES ($1,$2,$3,'',$4,$5,FALSE)
`, u.ID, u.Email, u.Name, u.CreatedAt, hash)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (s *Store) AuthenticateUser(email, password string) (*User, error) {
	u, ok := s.GetUserByEmail(email)
	if !ok {
		return nil, fmt.Errorf("invalid email or password")
	}
	if !CheckPassword(u.PasswordHash, password) {
		return nil, fmt.Errorf("invalid email or password")
	}
	u.PasswordHash = ""
	return u, nil
}

func (s *Store) SetUserPassword(userID, password string, mustChange bool) error {
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	res, err := s.db.Exec(`
UPDATE users SET password_hash = $1, must_change_password = $2 WHERE id = $3
`, hash, mustChange, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("user not found")
	}
	return nil
}

func (s *Store) UpdateUserProfile(userID, name string) (*User, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("name required")
	}
	res, err := s.db.Exec(`UPDATE users SET name = $1 WHERE id = $2`, name, userID)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, fmt.Errorf("user not found")
	}
	u, ok := s.GetUser(userID)
	if !ok {
		return nil, fmt.Errorf("user not found")
	}
	u.PasswordHash = ""
	return u, nil
}

func (s *Store) ChangePassword(userID, currentPassword, newPassword string) error {
	u, ok := s.GetUser(userID)
	if !ok {
		return fmt.Errorf("user not found")
	}
	if u.PasswordHash != "" && !u.MustChangePassword {
		if !CheckPassword(u.PasswordHash, currentPassword) {
			return fmt.Errorf("current password is incorrect")
		}
	}
	return s.SetUserPassword(userID, newPassword, false)
}

// InviteOrAddMember ensures the user exists, sets a temporary password when
// needed, and adds them to the team. tempPassword is only returned when freshly set.
func (s *Store) InviteOrAddMember(teamID, email, role string) (*TeamMember, string, bool, error) {
	role = NormalizeRole(role)
	email = NormalizeEmail(email)
	if email == "" {
		return nil, "", false, fmt.Errorf("email required")
	}

	existing, existed := s.GetUserByEmail(email)
	u, err := s.EnsureUser(email, "")
	if err != nil {
		return nil, "", false, err
	}

	tempPassword := ""
	createdCreds := false
	if !existed || existing == nil || existing.PasswordHash == "" {
		temp, err := GenerateTempPassword()
		if err != nil {
			return nil, "", false, err
		}
		if err := s.SetUserPassword(u.ID, temp, true); err != nil {
			return nil, "", false, err
		}
		tempPassword = temp
		createdCreds = true
		u.MustChangePassword = true
		u.HasPassword = true
	}

	now := time.Now().UTC()
	_, err = s.db.Exec(`
INSERT INTO team_members (team_id, user_id, role, created_at)
VALUES ($1,$2,$3,$4)
ON CONFLICT (team_id, user_id) DO UPDATE SET role = EXCLUDED.role
`, teamID, u.ID, role, now)
	if err != nil {
		return nil, "", false, err
	}

	fresh, ok := s.GetUser(u.ID)
	if ok {
		u = fresh
	}
	return &TeamMember{
		TeamID:    teamID,
		UserID:    u.ID,
		Role:      role,
		Email:     u.Email,
		Name:      u.Name,
		CreatedAt: now,
	}, tempPassword, createdCreds, nil
}

func (s *Store) GetTeam(idOrSlug string) (*Team, bool) {
	var t Team
	var raw []byte
	err := s.db.QueryRow(`
SELECT id, name, slug, created_at, COALESCE(role_permissions, '{}'::jsonb)
FROM teams WHERE id = $1 OR slug = $1
`, idOrSlug).Scan(&t.ID, &t.Name, &t.Slug, &t.CreatedAt, &raw)
	if err != nil {
		return nil, false
	}
	parsed, _ := ParseRolePermissionsJSON(raw)
	t.RolePermissions = MergeRolePermissions(parsed)
	return &t, true
}

func (s *Store) SetTeamRolePermissions(teamID string, matrix map[string][]string) (*Team, error) {
	raw, err := MarshalRolePermissions(matrix)
	if err != nil {
		return nil, err
	}
	res, err := s.db.Exec(`UPDATE teams SET role_permissions = $1::jsonb WHERE id = $2`, string(raw), teamID)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, fmt.Errorf("team not found")
	}
	t, ok := s.GetTeam(teamID)
	if !ok {
		return nil, fmt.Errorf("team not found")
	}
	return t, nil
}

func (s *Store) RenameTeam(teamIDOrSlug, name string) (*Team, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("team name required")
	}
	t, ok := s.GetTeam(teamIDOrSlug)
	if !ok {
		return nil, fmt.Errorf("team not found")
	}
	_, err := s.db.Exec(`UPDATE teams SET name = $1 WHERE id = $2`, name, t.ID)
	if err != nil {
		return nil, err
	}
	t.Name = name
	return t, nil
}

func (s *Store) UpdateMemberRole(teamID, userID, role string) (*TeamMember, error) {
	role = NormalizeRole(role)
	var current string
	err := s.db.QueryRow(
		`SELECT role FROM team_members WHERE team_id = $1 AND user_id = $2`,
		teamID, userID,
	).Scan(&current)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("member not found")
	}
	if err != nil {
		return nil, err
	}
	if current == RoleOwner && role != RoleOwner {
		var owners int
		if err := s.db.QueryRow(
			`SELECT COUNT(*) FROM team_members WHERE team_id = $1 AND role = $2`,
			teamID, RoleOwner,
		).Scan(&owners); err != nil {
			return nil, err
		}
		if owners <= 1 {
			return nil, fmt.Errorf("cannot demote the last owner")
		}
	}
	_, err = s.db.Exec(
		`UPDATE team_members SET role = $1 WHERE team_id = $2 AND user_id = $3`,
		role, teamID, userID,
	)
	if err != nil {
		return nil, err
	}
	var m TeamMember
	err = s.db.QueryRow(`
SELECT m.team_id, m.user_id, m.role, u.email, u.name, m.created_at
FROM team_members m
JOIN users u ON u.id = m.user_id
WHERE m.team_id = $1 AND m.user_id = $2
`, teamID, userID).Scan(&m.TeamID, &m.UserID, &m.Role, &m.Email, &m.Name, &m.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (s *Store) CreateTeam(name, ownerUserID string) (*Team, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("team name required")
	}
	if ownerUserID == "" {
		return nil, fmt.Errorf("owner required")
	}
	slug := slugifyName(name)
	if slug == "" {
		slug = "team"
	}
	base := slug
	for i := 0; i < 20; i++ {
		candidate := base
		if i > 0 {
			candidate = fmt.Sprintf("%s-%d", base, i+1)
		}
		var exists string
		err := s.db.QueryRow(`SELECT id FROM teams WHERE slug = $1`, candidate).Scan(&exists)
		if err == sql.ErrNoRows {
			slug = candidate
			break
		}
		if err != nil {
			return nil, err
		}
		if i == 19 {
			return nil, fmt.Errorf("could not allocate team slug")
		}
	}
	now := time.Now().UTC()
	t := &Team{
		ID:        fmt.Sprintf("team_%d", now.UnixNano()),
		Name:      name,
		Slug:      slug,
		CreatedAt: now,
		Role:      RoleOwner,
	}
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`
INSERT INTO teams (id, name, slug, created_at) VALUES ($1,$2,$3,$4)
`, t.ID, t.Name, t.Slug, t.CreatedAt); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(`
INSERT INTO team_members (team_id, user_id, role, created_at) VALUES ($1,$2,$3,$4)
`, t.ID, ownerUserID, RoleOwner, now); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Store) EnsurePersonalTeam(user *User) (*Team, error) {
	if user == nil {
		return nil, fmt.Errorf("user required")
	}
	teams, err := s.ListTeamsForUser(user.ID)
	if err != nil {
		return nil, err
	}
	for i := range teams {
		if teams[i].Slug == DefaultTeamSlug && user.Email == DefaultUserEmail {
			return &teams[i], nil
		}
		if teams[i].Role == RoleOwner {
			return &teams[i], nil
		}
	}
	label := user.Name
	if label == "" {
		label = strings.Split(user.Email, "@")[0]
	}
	return s.CreateTeam(label+"'s team", user.ID)
}

func (s *Store) ListTeamsForUser(userID string) ([]Team, error) {
	rows, err := s.db.Query(`
SELECT t.id, t.name, t.slug, t.created_at, m.role
FROM teams t
JOIN team_members m ON m.team_id = t.id
WHERE m.user_id = $1
ORDER BY t.name ASC
`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Team
	for rows.Next() {
		var t Team
		if err := rows.Scan(&t.ID, &t.Name, &t.Slug, &t.CreatedAt, &t.Role); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) Membership(teamID, userID string) (role string, ok bool) {
	err := s.db.QueryRow(`
SELECT role FROM team_members WHERE team_id = $1 AND user_id = $2
`, teamID, userID).Scan(&role)
	if err != nil {
		return "", false
	}
	return role, true
}

func (s *Store) ListTeamMembers(teamID string) ([]TeamMember, error) {
	rows, err := s.db.Query(`
SELECT m.team_id, m.user_id, m.role, u.email, u.name, m.created_at
FROM team_members m
JOIN users u ON u.id = m.user_id
WHERE m.team_id = $1
ORDER BY m.role ASC, u.email ASC
`, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TeamMember
	for rows.Next() {
		var m TeamMember
		if err := rows.Scan(&m.TeamID, &m.UserID, &m.Role, &m.Email, &m.Name, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) AddTeamMember(teamID, email, role string) (*TeamMember, error) {
	m, _, _, err := s.InviteOrAddMember(teamID, email, role)
	return m, err
}

func (s *Store) RemoveTeamMember(teamID, userID string) error {
	var role string
	err := s.db.QueryRow(`SELECT role FROM team_members WHERE team_id = $1 AND user_id = $2`, teamID, userID).Scan(&role)
	if err == sql.ErrNoRows {
		return fmt.Errorf("member not found")
	}
	if err != nil {
		return err
	}
	if role == RoleOwner {
		var owners int
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM team_members WHERE team_id = $1 AND role = $2`, teamID, RoleOwner).Scan(&owners); err != nil {
			return err
		}
		if owners <= 1 {
			return fmt.Errorf("cannot remove the last owner")
		}
	}
	_, err = s.db.Exec(`DELETE FROM team_members WHERE team_id = $1 AND user_id = $2`, teamID, userID)
	return err
}

func (s *Store) CreateAPIToken(userID, name string) (*APIToken, error) {
	if userID == "" {
		return nil, fmt.Errorf("user required")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = "cli"
	}
	raw, err := randomToken("baks")
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	tok := &APIToken{
		ID:        fmt.Sprintf("tok_%d", now.UnixNano()),
		UserID:    userID,
		Name:      name,
		Prefix:    raw[:min(18, len(raw))],
		Token:     raw,
		CreatedAt: now,
	}
	_, err = s.db.Exec(`
INSERT INTO api_tokens (id, user_id, name, token_hash, token_prefix, created_at)
VALUES ($1,$2,$3,$4,$5,$6)
`, tok.ID, tok.UserID, tok.Name, HashAPIToken(raw), tok.Prefix, tok.CreatedAt)
	if err != nil {
		return nil, err
	}
	return tok, nil
}

func (s *Store) LookupAPIToken(raw string) (*AuthPrincipal, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("token required")
	}
	hash := HashAPIToken(raw)
	var tok APIToken
	var last sql.NullTime
	err := s.db.QueryRow(`
SELECT id, user_id, name, token_prefix, created_at, last_used_at
FROM api_tokens WHERE token_hash = $1
`, hash).Scan(&tok.ID, &tok.UserID, &tok.Name, &tok.Prefix, &tok.CreatedAt, &last)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("invalid token")
	}
	if err != nil {
		return nil, err
	}
	if last.Valid {
		t := last.Time.UTC()
		tok.LastUsedAt = &t
	}
	u, ok := s.GetUser(tok.UserID)
	if !ok {
		return nil, fmt.Errorf("token user missing")
	}
	u.PasswordHash = ""
	_, _ = s.db.Exec(`UPDATE api_tokens SET last_used_at = $1 WHERE id = $2`, time.Now().UTC(), tok.ID)
	return &AuthPrincipal{User: u, Token: &tok}, nil
}

func (s *Store) ListAPITokens(userID string) ([]APIToken, error) {
	rows, err := s.db.Query(`
SELECT id, user_id, name, token_prefix, created_at, last_used_at
FROM api_tokens WHERE user_id = $1
ORDER BY created_at DESC
`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []APIToken
	for rows.Next() {
		var tok APIToken
		var last sql.NullTime
		if err := rows.Scan(&tok.ID, &tok.UserID, &tok.Name, &tok.Prefix, &tok.CreatedAt, &last); err != nil {
			return nil, err
		}
		if last.Valid {
			t := last.Time.UTC()
			tok.LastUsedAt = &t
		}
		out = append(out, tok)
	}
	return out, rows.Err()
}

func (s *Store) RevokeAPIToken(userID, tokenID string) error {
	res, err := s.db.Exec(`DELETE FROM api_tokens WHERE id = $1 AND user_id = $2`, tokenID, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("token not found")
	}
	return nil
}

func (s *Store) ListAppsByTeam(teamID string) ([]App, error) {
	if teamID == "" {
		return s.ListApps()
	}
	rows, err := s.db.Query(`SELECT `+appCols+` FROM apps WHERE team_id = $1 ORDER BY updated_at DESC`, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return s.collectApps(rows)
}

func (s *Store) ListAddonsByTeam(teamID string) ([]Addon, error) {
	if teamID == "" {
		return s.ListAddons()
	}
	rows, err := s.db.Query(`
SELECT `+addonCols+`
FROM addons
WHERE status <> $1 AND team_id = $2
ORDER BY created_at DESC
`, AddonStatusDestroyed, teamID)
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

func (s *Store) TeamsStatusPayload() map[string]any {
	var users, teams, memberships int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&users)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM teams`).Scan(&teams)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM team_members`).Scan(&memberships)
	return map[string]any{
		"users":        users,
		"teams":        teams,
		"memberships":  memberships,
		"defaultTeam":  DefaultTeamSlug,
		"defaultEmail": DefaultUserEmail,
		"note":         "Multi-tenant teams with owner/member roles. Apps and addons are scoped to a team. Use Authorization: Bearer <token> and X-Baks-Team.",
	}
}

func randomToken(prefix string) (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return prefix + "_" + hex.EncodeToString(b), nil
}
