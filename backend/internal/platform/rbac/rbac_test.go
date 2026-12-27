package rbac

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRoleLevel(t *testing.T) {
	tests := []struct {
		role Role
		want int
	}{
		{RoleGuardian, 0},
		{RoleTeacher, 1},
		{RoleAdmin, 2},
		{RoleOwner, 3},
		{Role("unknown"), -1},
	}
	for _, tt := range tests {
		t.Run(tt.role.String(), func(t *testing.T) {
			assert.Equal(t, tt.want, tt.role.Level())
		})
	}
}

func TestRoleGte(t *testing.T) {
	tests := []struct {
		role     Role
		required Role
		want     bool
	}{
		// Same role
		{RoleGuardian, RoleGuardian, true},
		{RoleTeacher, RoleTeacher, true},
		{RoleAdmin, RoleAdmin, true},
		{RoleOwner, RoleOwner, true},
		// Higher role can access lower role's endpoints
		{RoleTeacher, RoleGuardian, true},
		{RoleAdmin, RoleGuardian, true},
		{RoleAdmin, RoleTeacher, true},
		{RoleOwner, RoleGuardian, true},
		{RoleOwner, RoleTeacher, true},
		{RoleOwner, RoleAdmin, true},
		// Lower role cannot access higher role's endpoints
		{RoleGuardian, RoleTeacher, false},
		{RoleGuardian, RoleAdmin, false},
		{RoleGuardian, RoleOwner, false},
		{RoleTeacher, RoleAdmin, false},
		{RoleTeacher, RoleOwner, false},
		{RoleAdmin, RoleOwner, false},
		// Unknown role
		{Role("unknown"), RoleGuardian, false},
		{RoleGuardian, Role("unknown"), false},
	}
	for _, tt := range tests {
		t.Run(tt.role.String()+"_gte_"+tt.required.String(), func(t *testing.T) {
			assert.Equal(t, tt.want, tt.role.Gte(tt.required))
		})
	}
}

func TestValidRoles(t *testing.T) {
	roles := ValidRoles()
	require.Len(t, roles, 4)
	assert.Contains(t, roles, RoleGuardian)
	assert.Contains(t, roles, RoleTeacher)
	assert.Contains(t, roles, RoleAdmin)
	assert.Contains(t, roles, RoleOwner)
}

func TestRoleIsValid(t *testing.T) {
	assert.True(t, RoleGuardian.IsValid())
	assert.True(t, RoleTeacher.IsValid())
	assert.True(t, RoleAdmin.IsValid())
	assert.True(t, RoleOwner.IsValid())
	assert.False(t, Role("unknown").IsValid())
	assert.False(t, Role("").IsValid())
}
