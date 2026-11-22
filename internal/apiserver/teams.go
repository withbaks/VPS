package apiserver

import (
	"encoding/json"
	"net/http"

	"github.com/cloudwithbaks/baks/internal/mail"
	"github.com/cloudwithbaks/baks/internal/store"
)

func (s *Server) registerTeamRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/teams", s.handleListTeams)
	mux.HandleFunc("POST /v1/teams", s.handleCreateTeam)
	mux.HandleFunc("GET /v1/teams/{id}", s.handleGetTeam)
	mux.HandleFunc("PATCH /v1/teams/{id}", s.handleRenameTeam)
	mux.HandleFunc("GET /v1/teams/{id}/members", s.handleListMembers)
	mux.HandleFunc("POST /v1/teams/{id}/members", s.handleAddMember)
	mux.HandleFunc("PATCH /v1/teams/{id}/members/{userId}", s.handleUpdateMemberRole)
	mux.HandleFunc("DELETE /v1/teams/{id}/members/{userId}", s.handleRemoveMember)
	mux.HandleFunc("GET /v1/teams/{id}/roles", s.handleGetTeamRoles)
	mux.HandleFunc("PUT /v1/teams/{id}/roles", s.handleUpdateTeamRoles)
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

func (s *Server) requireTeamPerm(w http.ResponseWriter, r *http.Request, perm string) (*RequestAuth, *store.Team, string) {
	a, t, role := s.resolveTeamAccess(w, r)
	if t == nil {
		return nil, nil, ""
	}
	if !store.RoleHasPermission(t.RolePermissions, role, perm) {
		writeJSON(w, http.StatusForbidden, map[string]string{
			"error": "missing permission: " + perm,
		})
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
	writeJSON(w, http.StatusOK, map[string]any{
		"team":    t,
		"members": members,
		"roles":   store.RoleCatalog(),
		"permissions": store.PermissionCatalog(),
	})
}

func (s *Server) handleRenameTeam(w http.ResponseWriter, r *http.Request) {
	a, t, _ := s.requireTeamPerm(w, r, store.PermManageSettings)
	if t == nil {
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	updated, err := s.Store.RenameTeam(t.ID, req.Name)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	updated.Role = a.Role
	writeJSON(w, http.StatusOK, map[string]any{
		"team": updated,
		"by":   a.User.Email,
		"note": "Team name updated. Slug is unchanged.",
	})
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
	a, t, role := s.requireTeamPerm(w, r, store.PermInviteMembers)
	if t == nil {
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
	assign := store.NormalizeRole(req.Role)
	if assign == store.RoleOwner && role != store.RoleOwner {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "only owners can invite owners"})
		return
	}
	m, tempPassword, createdCreds, err := s.Store.InviteOrAddMember(t.ID, req.Email, assign)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	emailSent := false
	mailMode := "none"
	if createdCreds && tempPassword != "" {
		if s.Mail == nil {
			s.Mail = mail.NewFromEnv()
		}
		mailMode = s.Mail.Mode()
		dashboard := ""
		if s.GitHub.DashboardURL != "" {
			dashboard = s.GitHub.DashboardURL
		}
		body := mail.InviteBody(t.Name, m.Email, tempPassword, dashboard)
		if err := s.Mail.Send(mail.Message{
			To:      m.Email,
			Subject: "You're invited to " + t.Name + " on Baks",
			Body:    body,
		}); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": "member added but invite email failed: " + err.Error(),
			})
			return
		}
		emailSent = true
	}

	note := "Member added."
	if createdCreds {
		if mailMode == "log" {
			note = "Member invited. Temporary password was written to the API log (SMTP not configured). They should sign in and change it."
		} else {
			note = "Invite email sent with a temporary password. They should sign in and change it."
		}
	} else {
		note = "Existing member updated. They can sign in with their current password."
	}

	resp := map[string]any{
		"member":         m,
		"note":           note,
		"by":             a.User.Email,
		"emailSent":      emailSent,
		"mailMode":       mailMode,
		"createdPassword": createdCreds,
	}
	// Only echo temp password when mail is log mode (local/dev), never over SMTP.
	if createdCreds && mailMode == "log" {
		resp["tempPassword"] = tempPassword
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (s *Server) handleUpdateMemberRole(w http.ResponseWriter, r *http.Request) {
	a, t, role := s.requireTeamPerm(w, r, store.PermChangeRoles)
	if t == nil {
		return
	}
	targetID := r.PathValue("userId")
	if targetID == a.User.ID {
		writeJSON(w, http.StatusForbidden, map[string]string{
			"error": "you cannot change your own role",
		})
		return
	}
	var req struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	next := store.NormalizeRole(req.Role)
	if next == store.RoleOwner && role != store.RoleOwner {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "only owners can assign the owner role"})
		return
	}
	m, err := s.Store.UpdateMemberRole(t.ID, targetID, next)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"member": m, "by": a.User.Email})
}

func (s *Server) handleRemoveMember(w http.ResponseWriter, r *http.Request) {
	a, t, _ := s.requireTeamPerm(w, r, store.PermRemoveMembers)
	if t == nil {
		return
	}
	targetID := r.PathValue("userId")
	if targetID == a.User.ID {
		writeJSON(w, http.StatusForbidden, map[string]string{
			"error": "you cannot remove yourself from the team",
		})
		return
	}
	if err := s.Store.RemoveTeamMember(t.ID, targetID); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"removed": true})
}

func (s *Server) handleGetTeamRoles(w http.ResponseWriter, r *http.Request) {
	_, t, role := s.resolveTeamAccess(w, r)
	if t == nil {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"roles":           store.RoleCatalog(),
		"permissions":     store.PermissionCatalog(),
		"rolePermissions": t.RolePermissions,
		"myRole":          role,
		"canManageRoles":  store.RoleHasPermission(t.RolePermissions, role, store.PermManageRoles),
		"canChangeRoles":  store.RoleHasPermission(t.RolePermissions, role, store.PermChangeRoles),
		"canInvite":       store.RoleHasPermission(t.RolePermissions, role, store.PermInviteMembers),
		"canRemove":       store.RoleHasPermission(t.RolePermissions, role, store.PermRemoveMembers),
		"canManageSettings": store.RoleHasPermission(t.RolePermissions, role, store.PermManageSettings),
	})
}

func (s *Server) handleUpdateTeamRoles(w http.ResponseWriter, r *http.Request) {
	a, t, _ := s.requireTeamPerm(w, r, store.PermManageRoles)
	if t == nil {
		return
	}
	var req struct {
		RolePermissions map[string][]string `json:"rolePermissions"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	if req.RolePermissions == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "rolePermissions required"})
		return
	}
	updated, err := s.Store.SetTeamRolePermissions(t.ID, req.RolePermissions)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"team":            updated,
		"rolePermissions": updated.RolePermissions,
		"by":              a.User.Email,
		"note":            "Role permissions updated for this team.",
	})
}
