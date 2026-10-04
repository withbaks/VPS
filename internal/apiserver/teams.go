package apiserver

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/cloudwithbaks/baks/internal/store"
)

func (s *Server) registerTeamRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/teams", s.handleListTeams)
	mux.HandleFunc("POST /v1/teams", s.handleCreateTeam)
	mux.HandleFunc("GET /v1/teams/{id}", s.handleGetTeam)
	mux.HandleFunc("GET /v1/teams/{id}/members", s.handleListMembers)
	mux.HandleFunc("POST /v1/teams/{id}/members", s.handleAddMember)
	mux.HandleFunc("DELETE /v1/teams/{id}/members/{userId}", s.handleRemoveMember)
}

func (s *Server) handleListTeams(w http.ResponseWriter, r *http.Request) {
	a := s.requireAuth(w, r)
	if a == nil {
		return
	}
	teams, err := s.Store.ListTeamsForUser(a.User.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"teams":   teams,
		"current": a.Team,
		"role":    a.Role,
	})
}

func (s *Server) handleCreateTeam(w http.ResponseWriter, r *http.Request) {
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
	t, err := s.Store.CreateTeam(req.Name, a.User.ID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"team": t})
}

func (s *Server) resolveTeamAccess(w http.ResponseWriter, r *http.Request) (*RequestAuth, *store.Team, string) {
	a := s.requireAuth(w, r)
	if a == nil {
		return nil, nil, ""
	}
	id := r.PathValue("id")
	t, ok := s.Store.GetTeam(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "team not found"})
		return nil, nil, ""
	}
	role, ok := s.Store.Membership(t.ID, a.User.ID)
	if !ok {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "not a member of that team"})
		return nil, nil, ""
	}
	return a, t, role
}

func (s *Server) handleGetTeam(w http.ResponseWriter, r *http.Request) {
	_, t, role := s.resolveTeamAccess(w, r)
	if t == nil {
		return
	}
	t.Role = role
	members, err := s.Store.ListTeamMembers(t.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"team": t, "members": members})
}

func (s *Server) handleListMembers(w http.ResponseWriter, r *http.Request) {
	_, t, _ := s.resolveTeamAccess(w, r)
	if t == nil {
		return
	}
	members, err := s.Store.ListTeamMembers(t.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"members": members})
}

func (s *Server) handleAddMember(w http.ResponseWriter, r *http.Request) {
	a, t, role := s.resolveTeamAccess(w, r)
	if t == nil {
		return
	}
	if role != store.RoleOwner {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "owner role required to invite members"})
		return
	}
	var req struct {
		Email string `json:"email"`
		Role  string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	if store.NormalizeEmail(req.Email) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "email required"})
		return
	}
	// Dev-friendly: ensuring the user exists is the invite.
	m, err := s.Store.AddTeamMember(t.ID, req.Email, req.Role)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"member": m,
		"note":   "Member added. They can baks login --email " + strings.ToLower(strings.TrimSpace(req.Email)) + " and select this team.",
		"by":     a.User.Email,
	})
}

func (s *Server) handleRemoveMember(w http.ResponseWriter, r *http.Request) {
	_, t, role := s.resolveTeamAccess(w, r)
	if t == nil {
		return
	}
	if role != store.RoleOwner {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "owner role required"})
		return
	}
	if err := s.Store.RemoveTeamMember(t.ID, r.PathValue("userId")); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"removed": true})
}
