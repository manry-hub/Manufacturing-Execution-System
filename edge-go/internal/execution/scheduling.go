package execution

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"mes/edge-go/internal/model"
	"mes/edge-go/internal/ws"
)

type SchedulingService struct {
	db  *gorm.DB
	hub *ws.Hub
}

func NewSchedulingService(db *gorm.DB, hub *ws.Hub) *SchedulingService {
	return &SchedulingService{db: db, hub: hub}
}

func (s *SchedulingService) GetTimeline(ctx context.Context, machineID string) ([]ProductionOrderRow, error) {
	q := s.db.WithContext(ctx).Preload("Product").Where("assigned_machine_id IS NOT NULL").Order("planned_start_time ASC")
	if machineID != "" {
		q = q.Where("assigned_machine_id = ?", machineID)
	}
	var list []ProductionOrderRow
	err := q.Find(&list).Error
	return list, err
}

func (s *SchedulingService) GetBacklog(ctx context.Context) ([]ProductionOrderRow, error) {
	var list []ProductionOrderRow
	err := s.db.WithContext(ctx).Preload("Product").Where("assigned_machine_id IS NULL AND status IN ?", []string{"DRAFT", "PLANNED"}).Order("priority ASC, created_at ASC").Find(&list).Error
	return list, err
}

func (s *SchedulingService) ScheduleOrder(ctx context.Context, orderID, machineID string, moldID *string, start, end time.Time) (*ProductionOrderRow, error) {
	res := s.db.WithContext(ctx).Model(&ProductionOrderRow{}).Where("id = ?", orderID).Updates(map[string]any{
		"assigned_machine_id": machineID,
		"assigned_mold_id":    moldID,
		"planned_start_time":  start,
		"planned_end_time":    &end,
		"status":              "SCHEDULED",
	})
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	var o ProductionOrderRow
	_ = s.db.WithContext(ctx).Preload("Product").Where("id = ?", orderID).First(&o).Error
	if s.hub != nil {
		s.hub.BroadcastToRooms([]string{"module:scheduling", "plant:all"}, "scheduling:order_scheduled", map[string]any{"orderId": orderID, "order": o})
	}
	return &o, nil
}

func (s *SchedulingService) UnscheduleOrder(ctx context.Context, orderID string) (*ProductionOrderRow, error) {
	res := s.db.WithContext(ctx).Model(&ProductionOrderRow{}).Where("id = ?", orderID).Updates(map[string]any{
		"assigned_machine_id": nil,
		"planned_end_time":    nil,
		"status":              "DRAFT",
	})
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	var o ProductionOrderRow
	_ = s.db.WithContext(ctx).Where("id = ?", orderID).First(&o).Error
	if s.hub != nil {
		s.hub.BroadcastToRooms([]string{"module:scheduling", "plant:all"}, "scheduling:order_unscheduled", map[string]any{"orderId": orderID})
	}
	return &o, nil
}

func (s *SchedulingService) ReleaseOrder(ctx context.Context, orderID string) (*ProductionOrderRow, error) {
	res := s.db.WithContext(ctx).Model(&ProductionOrderRow{}).Where("id = ?", orderID).Update("status", "RELEASED")
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	var o ProductionOrderRow
	_ = s.db.WithContext(ctx).Where("id = ?", orderID).First(&o).Error
	if s.hub != nil {
		s.hub.BroadcastToRooms([]string{"module:scheduling", "plant:all"}, "scheduling:timeline_updated", map[string]any{"orderId": orderID})
	}
	return &o, nil
}

func (s *SchedulingService) ListChangeovers(ctx context.Context) ([]model.MoldChangeover, error) {
	var list []model.MoldChangeover
	err := s.db.WithContext(ctx).Find(&list).Error
	return list, err
}

func (s *SchedulingService) UpsertChangeover(ctx context.Context, fromMoldID, toMoldID string, setupMin, purgeMin int) (*model.MoldChangeover, error) {
	if fromMoldID == "" || toMoldID == "" {
		return nil, errors.New("fromMoldId and toMoldId are required")
	}
	co := &model.MoldChangeover{
		ID:           uuid.NewString(),
		FromMoldID:   fromMoldID,
		ToMoldID:     toMoldID,
		SetupMinutes: setupMin,
		PurgeMinutes: purgeMin,
	}
	err := s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "from_mold_id"}, {Name: "to_mold_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"setup_minutes", "purge_minutes"}),
	}).Create(co).Error
	if err != nil {
		return nil, err
	}
	if s.hub != nil {
		s.hub.BroadcastToRooms([]string{"module:scheduling", "plant:all"}, "scheduling:changeover_updated", co)
	}
	return co, nil
}
