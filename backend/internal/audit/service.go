package audit

import (
	"context"
	"encoding/json"
	"time"

	"gorm.io/gorm"
	"mes/backend/internal/model"
)

type Query struct {
	Page       int
	Limit      int
	EntityType string
	EntityID   string
	Action     string
	Actor      string
	Status     string
}

type LogInput struct {
	UserID        *string
	PrincipalType string
	Actor         string
	Action        string
	EntityType    string
	EntityID      string
	Scope         *string
	Status        string
	OldValues     any
	NewValues     any
	IPAddress     *string
	UserAgent     *string
}

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) Log(ctx context.Context, in LogInput) {
	if s.db == nil {
		return
	}
	if in.PrincipalType == "" {
		in.PrincipalType = "HUMAN"
	}
	if in.Actor == "" {
		in.Actor = "system"
	}
	if in.Status == "" {
		in.Status = "SUCCESS"
	}

	var oldStr, newStr *string
	if in.OldValues != nil {
		if b, err := json.Marshal(in.OldValues); err == nil {
			str := string(b)
			oldStr = &str
		}
	}
	if in.NewValues != nil {
		if b, err := json.Marshal(in.NewValues); err == nil {
			str := string(b)
			newStr = &str
		}
	}

	_ = s.db.WithContext(ctx).Create(&model.AuditLog{
		UserID:        in.UserID,
		PrincipalType: in.PrincipalType,
		Actor:         in.Actor,
		Action:        in.Action,
		EntityType:    in.EntityType,
		EntityID:      in.EntityID,
		Scope:         in.Scope,
		Status:        in.Status,
		OldValues:     oldStr,
		NewValues:     newStr,
		IPAddress:     in.IPAddress,
		UserAgent:     in.UserAgent,
		CreatedAt:     time.Now().UTC(),
	}).Error
}

func (s *Service) GetPaginatedLogs(ctx context.Context, q Query) (map[string]any, error) {
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.Limit <= 0 || q.Limit > 100 {
		q.Limit = 25
	}

	tx := s.db.WithContext(ctx).Model(&model.AuditLog{})
	if q.EntityType != "" {
		tx = tx.Where("entity_type = ?", q.EntityType)
	}
	if q.EntityID != "" {
		tx = tx.Where("entity_id = ?", q.EntityID)
	}
	if q.Action != "" {
		tx = tx.Where("action = ?", q.Action)
	}
	if q.Actor != "" {
		tx = tx.Where("actor LIKE ?", "%"+q.Actor+"%")
	}
	if q.Status != "" {
		tx = tx.Where("status = ?", q.Status)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, err
	}

	var data []model.AuditLog
	if err := tx.Order("created_at DESC").Offset((q.Page - 1) * q.Limit).Limit(q.Limit).Find(&data).Error; err != nil {
		return nil, err
	}

	return map[string]any{
		"data":       data,
		"total":      total,
		"page":       q.Page,
		"limit":      q.Limit,
		"totalPages": (total + int64(q.Limit) - 1) / int64(q.Limit),
	}, nil
}

func (s *Service) GetStats(ctx context.Context) (map[string]any, error) {
	var total, success, failed int64
	_ = s.db.WithContext(ctx).Model(&model.AuditLog{}).Count(&total).Error
	_ = s.db.WithContext(ctx).Model(&model.AuditLog{}).Where("status = ?", "SUCCESS").Count(&success).Error
	_ = s.db.WithContext(ctx).Model(&model.AuditLog{}).Where("status != ?", "SUCCESS").Count(&failed).Error
	return map[string]any{
		"totalLogs":    total,
		"successCount": success,
		"failureCount": failed,
	}, nil
}

func (s *Service) GetDistinctEntityTypes(ctx context.Context) ([]string, error) {
	var list []string
	err := s.db.WithContext(ctx).Model(&model.AuditLog{}).Distinct("entity_type").Pluck("entity_type", &list).Error
	return list, err
}

func (s *Service) GetDistinctActions(ctx context.Context) ([]string, error) {
	var list []string
	err := s.db.WithContext(ctx).Model(&model.AuditLog{}).Distinct("action").Pluck("action", &list).Error
	return list, err
}
