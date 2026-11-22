package store

import "testing"

func TestMergeRolePermissionsKeepsOwnerFull(t *testing.T) {
	stored := map[string][]string{
		"admin":  {PermInviteMembers, PermViewLogs},
		"member": {PermViewLogs},
		"owner":  {PermViewLogs}, // ignored
	}
	merged := MergeRolePermissions(stored)
	if !RoleHasPermission(merged, RoleOwner, PermManageRoles) {
		t.Fatal("owner must keep manage_roles")
	}
	if RoleHasPermission(merged, RoleAdmin, PermManageRoles) {
		t.Fatal("admin should not have manage_roles when stripped")
	}
	if !RoleHasPermission(merged, RoleAdmin, PermInviteMembers) {
		t.Fatal("admin should keep invite_members from stored matrix")
	}
	if RoleHasPermission(merged, RoleMember, PermDeployApps) {
		t.Fatal("member should only have stored view_logs here")
	}
	if !RoleHasPermission(merged, RoleViewer, PermViewLogs) {
		t.Fatal("viewer defaults should still include view_logs when unset")
	}
}

func TestNormalizeRole(t *testing.T) {
	if NormalizeRole("ADMIN") != RoleAdmin {
		t.Fatal("expected admin")
	}
	if NormalizeRole("weird") != RoleMember {
		t.Fatal("unknown roles fall back to member")
	}
}
