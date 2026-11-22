package store

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

const (
	RoleAdmin  = "admin"
	RoleViewer = "viewer"

	PermInviteMembers  = "invite_members"
	PermRemoveMembers  = "remove_members"
	PermChangeRoles    = "change_roles"
	PermManageRoles    = "manage_roles"
	PermDeployApps     = "deploy_apps"
	PermManageSecrets  = "manage_secrets"
	PermManageAddons   = "manage_addons"
	PermManageDomains  = "manage_domains"
	PermViewLogs       = "view_logs"
	PermManageSettings = "manage_settings"
)

type PermissionDef struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Group       string `json:"group"`
}

type RoleDef struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description"`
	BuiltIn     bool   `json:"builtIn"`
	Immutable   bool   `json:"immutable,omitempty"`
}

func PermissionCatalog() []PermissionDef {
	return []PermissionDef{
		{ID: PermInviteMembers, Label: "Invite members", Description: "Add people to the team", Group: "People"},
		{ID: PermRemoveMembers, Label: "Remove members", Description: "Remove people from the team", Group: "People"},
		{ID: PermChangeRoles, Label: "Change member roles", Description: "Assign roles to members", Group: "People"},
		{ID: PermManageRoles, Label: "Configure roles", Description: "Edit the permission matrix", Group: "People"},
		{ID: PermDeployApps, Label: "Deploy apps", Description: "Ship and manage app deploys", Group: "Apps"},
		{ID: PermManageSecrets, Label: "Manage secrets", Description: "Set and reveal encrypted secrets", Group: "Apps"},
		{ID: PermManageAddons, Label: "Manage addons", Description: "Create and attach databases", Group: "Apps"},
		{ID: PermManageDomains, Label: "Manage domains", Description: "Attach custom domains", Group: "Apps"},
		{ID: PermViewLogs, Label: "View logs", Description: "Read container logs and rollouts", Group: "Apps"},
		{ID: PermManageSettings, Label: "Manage team settings", Description: "Rename team and advanced settings", Group: "Team"},
	}
}

func RoleCatalog() []RoleDef {
	return []RoleDef{
		{ID: RoleOwner, Label: "Owner", Description: "Full control. Cannot be restricted.", BuiltIn: true, Immutable: true},
		{ID: RoleAdmin, Label: "Admin", Description: "Manage people and most app operations.", BuiltIn: true},
		{ID: RoleMember, Label: "Member", Description: "Day-to-day deploy and app work.", BuiltIn: true},
		{ID: RoleViewer, Label: "Viewer", Description: "Read-only access to logs and status.", BuiltIn: true},
	}
}

func DefaultRolePermissions() map[string][]string {
	all := make([]string, 0, len(PermissionCatalog()))
	for _, p := range PermissionCatalog() {
		all = append(all, p.ID)
	}
	return map[string][]string{
		RoleOwner:  append([]string(nil), all...),
		RoleAdmin:  withoutPerms(all, PermManageRoles),
		RoleMember: {PermDeployApps, PermManageSecrets, PermManageAddons, PermManageDomains, PermViewLogs},
		RoleViewer: {PermViewLogs},
	}
}

func withoutPerms(all []string, drop ...string) []string {
	deny := map[string]bool{}
	for _, d := range drop {
		deny[d] = true
	}
	out := make([]string, 0, len(all))
	for _, p := range all {
		if !deny[p] {
			out = append(out, p)
		}
	}
	return out
}

func ValidPermission(id string) bool {
	for _, p := range PermissionCatalog() {
		if p.ID == id {
			return true
		}
	}
	return false
}

func NormalizeRole(role string) string {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case RoleOwner:
		return RoleOwner
	case RoleAdmin:
		return RoleAdmin
	case RoleViewer:
		return RoleViewer
	default:
		return RoleMember
	}
}

func MergeRolePermissions(stored map[string][]string) map[string][]string {
	defaults := DefaultRolePermissions()
	out := map[string][]string{}
	for role, perms := range defaults {
		out[role] = append([]string(nil), perms...)
	}
	for role, perms := range stored {
		role = NormalizeRole(role)
		if role == RoleOwner {
			continue
		}
		cleaned := make([]string, 0, len(perms))
		seen := map[string]bool{}
		for _, p := range perms {
			p = strings.TrimSpace(p)
			if !ValidPermission(p) || seen[p] {
				continue
			}
			seen[p] = true
			cleaned = append(cleaned, p)
		}
		sort.Strings(cleaned)
		out[role] = cleaned
	}
	out[RoleOwner] = append([]string(nil), defaults[RoleOwner]...)
	return out
}

func RoleHasPermission(matrix map[string][]string, role, perm string) bool {
	role = NormalizeRole(role)
	if role == RoleOwner {
		return true
	}
	effective := MergeRolePermissions(matrix)
	for _, p := range effective[role] {
		if p == perm {
			return true
		}
	}
	return false
}

func ParseRolePermissionsJSON(raw []byte) (map[string][]string, error) {
	if len(raw) == 0 || string(raw) == "null" || string(raw) == "{}" {
		return map[string][]string{}, nil
	}
	var m map[string][]string
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("invalid role permissions: %w", err)
	}
	return m, nil
}

func MarshalRolePermissions(m map[string][]string) ([]byte, error) {
	clean := map[string][]string{}
	for role, perms := range m {
		role = NormalizeRole(role)
		if role == RoleOwner {
			continue
		}
		cleaned := make([]string, 0, len(perms))
		seen := map[string]bool{}
		for _, p := range perms {
			p = strings.TrimSpace(p)
			if !ValidPermission(p) || seen[p] {
				continue
			}
			seen[p] = true
			cleaned = append(cleaned, p)
		}
		sort.Strings(cleaned)
		clean[role] = cleaned
	}
	return json.Marshal(clean)
}
