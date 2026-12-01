package execution

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"mes/backend/internal/model"
	"mes/backend/internal/ws"
)

type MaintenanceService struct {
	db  *gorm.DB
	hub *ws.Hub
}

func NewMaintenanceService(db *gorm.DB, hub *ws.Hub) *MaintenanceService {
	return &MaintenanceService{db: db, hub: hub}
}

func (s *MaintenanceService) CreateSchedule(ctx context.Context, moldID, pmLevel string, intervalShots int64) (*model.MoldPmSchedule, error) {
	sch := &model.MoldPmSchedule{
		ID:            uuid.NewString(),
		MoldID:        moldID,
		PmLevel:       pmLevel,
		IntervalShots: intervalShots,
		IsActive:      true,
	}
	if err := s.db.WithContext(ctx).Create(sch).Error; err != nil {
		return nil, err
	}
	return sch, nil
}

func (s *MaintenanceService) GetSchedulesByMold(ctx context.Context, moldID string) ([]model.MoldPmSchedule, error) {
	var list []model.MoldPmSchedule
	err := s.db.WithContext(ctx).Where("mold_id = ?", moldID).Find(&list).Error
	return list, err
}

func (s *MaintenanceService) CreateWorkOrder(ctx context.Context, moldID, toolingID, machineID *string, workType string) (*model.MaintenanceWorkOrder, error) {
	wo := &model.MaintenanceWorkOrder{
		ID:          uuid.NewString(),
		OrderNumber: fmt.Sprintf("WO-PM-%s-%04d", time.Now().UTC().Format("20060102"), time.Now().Unix()%10000),
		MoldID:      moldID,
		ToolingID:   toolingID,
		MachineID:   machineID,
		WorkType:    workType,
		Status:      "OPEN",
		CreatedAt:   time.Now().UTC(),
	}
	if err := s.db.WithContext(ctx).Create(wo).Error; err != nil {
		return nil, err
	}
	if s.hub != nil {
		s.hub.BroadcastToRooms([]string{"module:maintenance", "plant:all"}, "maintenance:work_order_created", map[string]any{"workOrder": wo, "moldId": moldID})
	}
	return wo, nil
}

func (s *MaintenanceService) ListWorkOrders(ctx context.Context, moldID, machineID, status, workType string) ([]model.MaintenanceWorkOrder, error) {
	q := s.db.WithContext(ctx).Order("created_at DESC")
	if moldID != "" {
		q = q.Where("mold_id = ?", moldID)
	}
	if machineID != "" {
		q = q.Where("machine_id = ?", machineID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if workType != "" {
		q = q.Where("work_type = ?", workType)
	}
	var list []model.MaintenanceWorkOrder
	err := q.Find(&list).Error
	return list, err
}

func (s *MaintenanceService) GetWorkOrder(ctx context.Context, id string) (*model.MaintenanceWorkOrder, error) {
	var wo model.MaintenanceWorkOrder
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&wo).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &wo, err
}

func (s *MaintenanceService) UpdateWorkOrderStatus(ctx context.Context, id, status string) (*model.MaintenanceWorkOrder, error) {
	updates := map[string]any{"status": status}
	if status == "COMPLETED" {
		now := time.Now().UTC()
		updates["completed_at"] = &now
	}
	res := s.db.WithContext(ctx).Model(&model.MaintenanceWorkOrder{}).Where("id = ?", id).Updates(updates)
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	wo, err := s.GetWorkOrder(ctx, id)
	if err == nil && s.hub != nil {
		s.hub.BroadcastToRooms([]string{"module:maintenance", "plant:all"}, "maintenance:work_order_updated", map[string]any{
			"workOrder":   wo,
			"moldId":      wo.MoldID,
			"isCompleted": status == "COMPLETED",
		})
	}
	return wo, err
}
