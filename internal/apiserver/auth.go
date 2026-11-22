package apiserver

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/cloudwithbaks/baks/internal/store"
)

type ctxKey int

const authCtxKey ctxKey = 1

type RequestAuth struct {
	User     *store.User
	Team     *store.Team
	Role     string
	TokenID  string
	Explicit bool // true when Authorization header was provided
	Agent    bool // true when authenticated via BAKS_AGENT_TOKEN
}

var softAuthWarnOnce sync.Once

func (s *Server) authRequired() bool {
	// Auth is always required. Soft mode is no longer supported.
	v := strings.ToLower(strings.TrimSpace(os.Getenv("BAKS_AUTH_REQUIRED")))
	if v == "0" || v == "false" || v == "no" {
		softAuthWarnOnce.Do(func() {
			log.Printf("warning: BAKS_AUTH_REQUIRED=%s is ignored; authentication is always required", v)
		})
	}
	return true
}

func allowDevLogin() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("BAKS_ALLOW_DEV_LOGIN")))
	return v == "1" || v == "true" || v == "yes"
}

func isLoopbackRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil {
		host = strings.TrimSpace(r.RemoteAddr)
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func canUseDevLogin(r *http.Request) bool {
	return allowDevLogin() || isLoopbackRequest(r)
}

func agentTokenConfigured() string {
	return strings.TrimSpace(os.Getenv("BAKS_AGENT_TOKEN"))
}

func isAgentPath(path string) bool {
	return strings.HasPrefix(path, "/v1/agent/")
}

func validAgentToken(raw string) bool {
	want := agentTokenConfigured()
	if want == "" || raw == "" {
		return false
	}
	if len(want) != len(raw) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(want), []byte(raw)) == 1
}

func authFrom(r *http.Request) *RequestAuth {
	v, _ := r.Context().Value(authCtxKey).(*RequestAuth)
	return v
}

func withAuth(r *http.Request, a *RequestAuth) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), authCtxKey, a))
}

func isPublicPath(path string) bool {
	switch {
	case path == "/health":
		return true
	case path == "/v1/status":
		return true
	case strings.HasPrefix(path, "/v1/webhooks/"):
		return true
	case path == "/v1/github/oauth/callback":
		return true
	case path == "/v1/auth/dev-login" || path == "/v1/auth/token-login":
		return true
	case path == "/v1/auth/login" || path == "/v1/auth/register":
		return true
	default:
		return false
	}
}

func (s *Server) withAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}

		// Agent routes require BAKS_AGENT_TOKEN (fail closed if unset).
		if isAgentPath(r.URL.Path) {
			raw := bearerToken(r)
			if !validAgentToken(raw) {
				msg := "agent authorization required - set BAKS_AGENT_TOKEN (baks init)"
				if agentTokenConfigured() == "" {
					msg = "agent authorization required - BAKS_AGENT_TOKEN is not configured on the API (re-run baks init)"
				}
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": msg})
				return
			}
			next.ServeHTTP(w, withAuth(r, &RequestAuth{Agent: true, Explicit: true}))
			return
		}

		// Artifact downloads are fetched by the agent during deploy.
		if strings.HasPrefix(r.URL.Path, "/v1/artifacts/") {
			raw := bearerToken(r)
			if validAgentToken(raw) {
				next.ServeHTTP(w, withAuth(r, &RequestAuth{Agent: true, Explicit: true}))
				return
			}
		}

		auth, err := s.resolveAuth(r)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
			return
		}
		if auth == nil {
			if isPublicPath(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "authorization required - use Authorization: Bearer <token> (baks login)",
			})
			return
		}
		next.ServeHTTP(w, withAuth(r, auth))
	})
}

func (s *Server) resolveAuth(r *http.Request) (*RequestAuth, error) {
	raw := bearerToken(r)
	if raw == "" {
		return nil, nil
	}
	principal, err := s.Store.LookupAPIToken(raw)
	if err != nil {
		return nil, err
	}
	teamHint := strings.TrimSpace(r.Header.Get("X-Baks-Team"))
	if teamHint == "" {
		teamHint = strings.TrimSpace(r.URL.Query().Get("team"))
	}
	var team *store.Team
	var role string
	if teamHint != "" {
		t, ok := s.Store.GetTeam(teamHint)
		if !ok {
			return nil, errUnauthorized("unknown team")
		}
		role, ok = s.Store.Membership(t.ID, principal.User.ID)
		if !ok {
			return nil, errUnauthorized("not a member of that team")
		}
		team = t
	} else {
		teams, err := s.Store.ListTeamsForUser(principal.User.ID)
		if err != nil {
			return nil, err
		}
		if len(teams) == 0 {
			t, err := s.Store.EnsurePersonalTeam(principal.User)
			if err != nil {
				return nil, err
			}
			team = t
			role = store.RoleOwner
		} else {
			team = &teams[0]
			role = teams[0].Role
			// Prefer personal/default team when present.
			for i := range teams {
				if teams[i].Slug == store.DefaultTeamSlug || teams[i].ID == store.DefaultTeamID {
					team = &teams[i]
					role = teams[i].Role
					break
				}
			}
		}
	}
	tokenID := ""
	if principal.Token != nil {
		tokenID = principal.Token.ID
	}
	return &RequestAuth{
		User:     principal.User,
		Team:     team,
		Role:     role,
		TokenID:  tokenID,
		Explicit: true,
	}, nil
}

type authError string

func (e authError) Error() string { return string(e) }

func errUnauthorized(msg string) error { return authError(msg) }

func bearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if h == "" {
		return ""
	}
	parts := strings.SplitN(h, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return strings.TrimSpace(h)
	}
	return strings.TrimSpace(parts[1])
}

func (s *Server) requireAuth(w http.ResponseWriter, r *http.Request) *RequestAuth {
	a := authFrom(r)
	if a == nil || a.User == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return nil
	}
	return a
}

func (s *Server) requireTeam(w http.ResponseWriter, r *http.Request) *RequestAuth {
	a := s.requireAuth(w, r)
	if a == nil {
		return nil
	}
	if a.Team == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "no team selected"})
		return nil
	}
	return a
}

func (s *Server) requireOwner(w http.ResponseWriter, r *http.Request) *RequestAuth {
	a := s.requireTeam(w, r)
	if a == nil {
		return nil
	}
	if a.Role != store.RoleOwner {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "owner role required"})
		return nil
	}
	return a
}

func (s *Server) canAccessApp(a *RequestAuth, app *store.App) bool {
	if a == nil || app == nil || a.Team == nil {
		return false
	}
	if app.TeamID == "" {
		return a.Team.ID == store.DefaultTeamID || a.Team.Slug == store.DefaultTeamSlug
	}
	return app.TeamID == a.Team.ID
}

func (s *Server) canAccessAddon(a *RequestAuth, addon *store.Addon) bool {
	if a == nil || addon == nil || a.Team == nil {
		return false
	}
	if addon.TeamID == "" {
		return a.Team.ID == store.DefaultTeamID || a.Team.Slug == store.DefaultTeamSlug
	}
	return addon.TeamID == a.Team.ID
}

func (s *Server) registerAuthRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/auth/dev-login", s.handleDevLogin)
	mux.HandleFunc("POST /v1/auth/login", s.handlePasswordLogin)
	mux.HandleFunc("POST /v1/auth/register", s.handleRegister)
	mux.HandleFunc("POST /v1/auth/change-password", s.handleChangePassword)
	mux.HandleFunc("PATCH /v1/auth/me", s.handleUpdateProfile)
	mux.HandleFunc("POST /v1/auth/token-login", s.handleTokenLogin)
	mux.HandleFunc("GET /v1/auth/me", s.handleAuthMe)
	mux.HandleFunc("POST /v1/auth/tokens", s.handleCreateToken)
	mux.HandleFunc("GET /v1/auth/tokens", s.handleListTokens)
	mux.HandleFunc("DELETE /v1/auth/tokens/{id}", s.handleRevokeToken)
}

func (s *Server) issueSession(w http.ResponseWriter, u *store.User, tokenName string) {
	team, err := s.Store.EnsurePersonalTeam(u)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	tok, err := s.Store.CreateAPIToken(u.ID, tokenName)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	teams, _ := s.Store.ListTeamsForUser(u.ID)
	fresh, ok := s.Store.GetUser(u.ID)
	if ok {
		u = fresh
	}
	u.PasswordHash = ""
	writeJSON(w, http.StatusOK, map[string]any{
		"user":               u,
		"token":              tok.Token,
		"tokenId":            tok.ID,
		"team":               team,
		"teams":              teams,
		"mustChangePassword": u.MustChangePassword,
		"note":               "Store the token. Use Authorization: Bearer <token> and X-Baks-Team: " + team.Slug,
	})
}

func (s *Server) handlePasswordLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	u, err := s.Store.AuthenticateUser(req.Email, req.Password)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
		return
	}
	s.issueSession(w, u, "login")
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Name     string `json:"name"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	u, err := s.Store.RegisterUser(req.Email, req.Name, req.Password)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.issueSession(w, u, "register")
}

func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	a := s.requireAuth(w, r)
	if a == nil {
		return
	}
	var req struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
		Name            string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	if err := s.Store.ChangePassword(a.User.ID, req.CurrentPassword, req.NewPassword); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	var user *store.User
	if strings.TrimSpace(req.Name) != "" {
		updated, err := s.Store.UpdateUserProfile(a.User.ID, req.Name)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		user = updated
	} else {
		user, _ = s.Store.GetUser(a.User.ID)
	}
	if user != nil {
		user.PasswordHash = ""
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"user":               user,
		"mustChangePassword": false,
		"note":               "Password updated.",
	})
}

func (s *Server) handleUpdateProfile(w http.ResponseWriter, r *http.Request) {
	a := s.requireAuth(w, r)
	if a == nil {
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	u, err := s.Store.UpdateUserProfile(a.User.ID, req.Name)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": u})
}

func (s *Server) handleDevLogin(w http.ResponseWriter, r *http.Request) {
	if !canUseDevLogin(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{
			"error": "dev-login blocked - use loopback or set BAKS_ALLOW_DEV_LOGIN=true (not for exposed VPS)",
		})
		return
	}
	var req struct {
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	email := store.NormalizeEmail(req.Email)
	if email == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "email required"})
		return
	}
	u, err := s.Store.EnsureUser(email, req.Name)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.issueSession(w, u, "dev-login")
}

func (s *Server) handleTokenLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	principal, err := s.Store.LookupAPIToken(req.Token)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
		return
	}
	teams, err := s.Store.ListTeamsForUser(principal.User.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	var team *store.Team
	if len(teams) > 0 {
		team = &teams[0]
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"user":  principal.User,
		"token": req.Token,
		"team":  team,
		"teams": teams,
	})
}

func (s *Server) handleAuthMe(w http.ResponseWriter, r *http.Request) {
	a := s.requireAuth(w, r)
	if a == nil {
		return
	}
	teams, err := s.Store.ListTeamsForUser(a.User.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	user := a.User
	if fresh, ok := s.Store.GetUser(a.User.ID); ok {
		fresh.PasswordHash = ""
		user = fresh
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"user":               user,
		"team":               a.Team,
		"role":               a.Role,
		"teams":              teams,
		"explicit":           a.Explicit,
		"authMode":           map[string]any{"required": s.authRequired()},
		"tokenId":            a.TokenID,
		"mustChangePassword": user.MustChangePassword,
	})
}

func (s *Server) handleCreateToken(w http.ResponseWriter, r *http.Request) {
	a := s.requireAuth(w, r)
	if a == nil {
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	tok, err := s.Store.CreateAPIToken(a.User.ID, req.Name)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"token": tok,
		"note":  "Store this token — it will not be shown again.",
	})
}

func (s *Server) handleListTokens(w http.ResponseWriter, r *http.Request) {
	a := s.requireAuth(w, r)
	if a == nil {
		return
	}
	tokens, err := s.Store.ListAPITokens(a.User.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tokens": tokens})
}

func (s *Server) handleRevokeToken(w http.ResponseWriter, r *http.Request) {
	a := s.requireAuth(w, r)
	if a == nil {
		return
	}
	if err := s.Store.RevokeAPIToken(a.User.ID, r.PathValue("id")); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"revoked": true})
}
