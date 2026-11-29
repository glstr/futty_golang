package identity

import "testing"

func TestRoleMatrix(t *testing.T) {
	if !RoleAllows(AccessRead, RoleReadonly) || RoleAllows(AccessWrite, RoleReadonly) {
		t.Fatal("readonly can read, not write")
	}
	if !RoleAllows(AccessWrite, RoleMember) || RoleAllows(AccessOwner, RoleMember) {
		t.Fatal("member can write, not owner-only")
	}
	if !RoleAllows(AccessOwner, RoleOwner) {
		t.Fatal("owner")
	}
}
