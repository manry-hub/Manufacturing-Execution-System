package iam_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"mes/edge-go/internal/iam"
	"mes/edge-go/internal/model"
)

func TestScopeSegmentBoundarySafety(t *testing.T) {
	// /global/plant-01/ must match /global/plant-01/area-a/imm-01, NOT /global/plant-010/
	assert.True(t, iam.IsScopeAncestorOrSelf("/global/plant-01/", "/global/plant-01/"))
	assert.True(t, iam.IsScopeAncestorOrSelf("/global/plant-01/", "/global/plant-01/area-a/imm-01"))
	assert.False(t, iam.IsScopeAncestorOrSelf("/global/plant-01/", "/global/plant-010/"))
	assert.False(t, iam.IsScopeAncestorOrSelf("/global/plant-01/", "/global/plant-010/imm-01"))
}

func TestEvaluateScopePermissionAndUnion(t *testing.T) {
	assignments := []model.RoleAssignment{
		{
			ScopeNode: &model.ScopeNode{Path: "/global/plant-01/", IsActive: true},
			Role: &model.Role{
				Name: "Operator",
				RolePermissions: []model.RolePermission{
					{Permission: &model.Permission{Key: "production.run.execute"}},
				},
			},
		},
		{
			ScopeNode: &model.ScopeNode{Path: "/global/plant-01/area-a/", IsActive: true},
			Role: &model.Role{
				Name: "Supervisor",
				RolePermissions: []model.RolePermission{
					{Permission: &model.Permission{Key: "andon.ticket.resolve"}},
				},
			},
		},
		{
			ScopeNode: &model.ScopeNode{Path: "/global/plant-02/", IsActive: false},
			Role: &model.Role{
				Name: "InactivePlantRole",
				RolePermissions: []model.RolePermission{
					{Permission: &model.Permission{Key: "iam.role.manage"}},
				},
			},
		},
	}

	assert.True(t, iam.EvaluateScopePermission(assignments, "production.run.execute", "/global/plant-01/area-a/imm-01"))
	assert.True(t, iam.EvaluateScopePermission(assignments, "andon.ticket.resolve", "/global/plant-01/area-a/imm-01"))
	assert.False(t, iam.EvaluateScopePermission(assignments, "andon.ticket.resolve", "/global/plant-01/area-b/imm-02"))
	assert.False(t, iam.EvaluateScopePermission(assignments, "iam.role.manage", "/global/plant-02/"))

	eff := iam.CollectEffectivePermissions(assignments, "/global/plant-01/area-a/imm-01")
	assert.ElementsMatch(t, []string{"production.run.execute", "andon.ticket.resolve"}, eff)
}
