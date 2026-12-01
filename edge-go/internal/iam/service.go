package iam

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"mes/edge-go/internal/audit"
	"mes/edge-go/internal/model"
)

var (
	ErrNotFound        = errors.New("iam record not found")
	ErrLastAdminLocked = errors.New("cannot revoke final active System Administrator")
)

type Service struct {
	db    *gorm.DB
	audit *audit.Service
}

func NewService(db *gorm.DB, auditSvc *audit.Service) *Service {
	return &Service{db: db, audit: auditSvc}
}

func (s *Service) GetPermissions(ctx context.Context) ([]model.Permission, error) {
	var list []model.Permission
	err := s.db.WithContext(ctx).Order("module ASC, key ASC").Find(&list).Error
	return list, err
}

func (s *Service) GetRoles(ctx context.Context) ([]model.Role, error) {
	var list []model.Role
	err := s.db.WithContext(ctx).Preload("RolePermissions.Permission").Order("name ASC").Find(&list).Error
	return list, err
}

func (s *Service) GetRole(ctx context.Context, id string) (*model.Role, error) {
	var r model.Role
	err := s.db.WithContext(ctx).Preload("RolePermissions.Permission").Where("id = ?", id).First(&r).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &r, err
}

func (s *Service) GetScopeTree(ctx context.Context, includeInactive bool) ([]model.ScopeNode, error) {
	q := s.db.WithContext(ctx).Order("path ASC")
	if !includeInactive {
		q = q.Where("is_active = ?", true)
	}
	var list []model.ScopeNode
	err := q.Find(&list).Error
	return list, err
}

func (s *Service) GetScopeNode(ctx context.Context, id string) (*model.ScopeNode, error) {
	var n model.ScopeNode
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&n).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &n, err
}

func (s *Service) GetAssignments(ctx context.Context, userID, scopeNodeID string) ([]model.RoleAssignment, error) {
	q := s.db.WithContext(ctx).Preload("User").Preload("Role").Preload("ScopeNode")
	if userID != "" {
		q = q.Where("user_id = ?", userID)
	}
	if scopeNodeID != "" {
		q = q.Where("scope_node_id = ?", scopeNodeID)
	}
	var list []model.RoleAssignment
	err := q.Find(&list).Error
	return list, err
}

func (s *Service) CreateAssignment(ctx context.Context, userID, roleID, scopeNodeID, actorID string) (*model.RoleAssignment, error) {
	a := &model.RoleAssignment{
		ID:          uuid.NewString(),
		UserID:      userID,
		RoleID:      roleID,
		ScopeNodeID: scopeNodeID,
		ValidFrom:   time.Now().UTC(),
		GrantedBy:   actorID,
		CreatedAt:   time.Now().UTC(),
	}
	if err := s.db.WithContext(ctx).Create(a).Error; err != nil {
		return nil, err
	}
	if s.audit != nil {
		s.audit.Log(ctx, audit.LogInput{Actor: actorID, Action: "GRANT_ROLE_ASSIGNMENT", EntityType: "RoleAssignment", EntityID: a.ID})
	}
	return a, nil
}

func (s *Service) RevokeAssignment(ctx context.Context, id, actorID string) error {
	var a model.RoleAssignment
	if err := s.db.WithContext(ctx).Preload("Role").Where("id = ?", id).First(&a).Error; err != nil {
		return ErrNotFound
	}
	if a.Role != nil && a.Role.Name == "System Administrator" {
		var count int64
		_ = s.db.WithContext(ctx).Model(&model.RoleAssignment{}).
			Joins("JOIN roles ON roles.id = role_assignments.role_id").
			Where("roles.name = ? AND (role_assignments.valid_to IS NULL OR role_assignments.valid_to >= ?)", "System Administrator", time.Now().UTC()).
			Count(&count).Error
		if count <= 1 {
			return ErrLastAdminLocked
		}
	}
	if err := s.db.WithContext(ctx).Delete(&a).Error; err != nil {
		return err
	}
	if s.audit != nil {
		s.audit.Log(ctx, audit.LogInput{Actor: actorID, Action: "REVOKE_ROLE_ASSIGNMENT", EntityType: "RoleAssignment", EntityID: id})
	}
	return nil
}

// Can evaluates hierarchical scoped-RBAC permission for a user on a target scope node.
func (s *Service) Can(ctx context.Context, userID, permissionKey, targetNodeID string) (map[string]any, error) {
	var user model.User
	if err := s.db.WithContext(ctx).Where("id = ?", userID).First(&user).Error; err != nil || !user.IsActive {
		return map[string]any{"allowed": false, "reason": "USER_INACTIVE_OR_NOT_FOUND"}, nil
	}

	var target model.ScopeNode
	if err := s.db.WithContext(ctx).Where("id = ?", targetNodeID).First(&target).Error; err != nil || !target.IsActive {
		return map[string]any{"allowed": false, "reason": "TARGET_NODE_INACTIVE_OR_NOT_FOUND"}, nil
	}

	now := time.Now().UTC()
	var assignments []model.RoleAssignment
	if err := s.db.WithContext(ctx).
		Preload("Role.RolePermissions.Permission").
		Preload("ScopeNode").
		Where("user_id = ? AND valid_from <= ? AND (valid_to IS NULL OR valid_to >= ?)", userID, now, now).
		Find(&assignments).Error; err != nil {
		return nil, err
	}

	allowed := EvaluateScopePermission(assignments, permissionKey, target.Path)
	return map[string]any{
		"allowed":    allowed,
		"userId":     userID,
		"permission": permissionKey,
		"nodeId":     targetNodeID,
		"targetPath": target.Path,
	}, nil
}

func (s *Service) GetEffectiveAccess(ctx context.Context, userID, targetNodeID string) (map[string]any, error) {
	var target model.ScopeNode
	if err := s.db.WithContext(ctx).Where("id = ?", targetNodeID).First(&target).Error; err != nil {
		return nil, ErrNotFound
	}
	now := time.Now().UTC()
	var assignments []model.RoleAssignment
	if err := s.db.WithContext(ctx).
		Preload("Role.RolePermissions.Permission").
		Preload("ScopeNode").
		Where("user_id = ? AND valid_from <= ? AND (valid_to IS NULL OR valid_to >= ?)", userID, now, now).
		Find(&assignments).Error; err != nil {
		return nil, err
	}

	perms := CollectEffectivePermissions(assignments, target.Path)
	return map[string]any{
		"userId":      userID,
		"nodeId":      targetNodeID,
		"targetPath":  target.Path,
		"permissions": perms,
	}, nil
}

// IsScopeAncestorOrSelf enforces strict segment-boundary matching (/global/plant-01/ does NOT match /global/plant-010/).
func IsScopeAncestorOrSelf(assignedPath, targetPath string) bool {
	a := strings.TrimSuffix(assignedPath, "/")
	t := strings.TrimSuffix(targetPath, "/")
	if a == "" || t == "" {
		return false
	}
	return t == a || strings.HasPrefix(t, a+"/")
}

func EvaluateScopePermission(assignments []model.RoleAssignment, permissionKey, targetPath string) bool {
	for _, a := range assignments {
		if a.ScopeNode == nil || !a.ScopeNode.IsActive || a.Role == nil {
			continue
		}
		if !IsScopeAncestorOrSelf(a.ScopeNode.Path, targetPath) {
			continue
		}
		for _, rp := range a.Role.RolePermissions {
			if rp.Permission != nil && (rp.Permission.Key == permissionKey || rp.Permission.Code == permissionKey) {
				return true
			}
		}
	}
	return false
}

func CollectEffectivePermissions(assignments []model.RoleAssignment, targetPath string) []string {
	set := make(map[string]struct{})
	for _, a := range assignments {
		if a.ScopeNode == nil || !a.ScopeNode.IsActive || a.Role == nil {
			continue
		}
		if !IsScopeAncestorOrSelf(a.ScopeNode.Path, targetPath) {
			continue
		}
		for _, rp := range a.Role.RolePermissions {
			if rp.Permission != nil {
				set[rp.Permission.Key] = struct{}{}
			}
		}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	return out
}
