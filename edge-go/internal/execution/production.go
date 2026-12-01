package execution

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"mes/edge-go/internal/model"
	"mes/edge-go/internal/ws"
)

var ErrNotFound = errors.New("record not found")

// ProductionOrderRow maps full production_orders columns for execution & scheduling.
type ProductionOrderRow struct {
	ID                string         `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	OrderNumber       string         `gorm:"column:order_number;type:varchar(50)" json:"orderNumber"`
	ProductID         string         `gorm:"column:product_id;type:varchar(36)" json:"productId"`
	TargetQuantity    int            `gorm:"column:target_quantity" json:"targetQuantity"`
	PackedQuantity    int            `gorm:"column:packed_quantity" json:"packedQuantity"`
	Status            string         `gorm:"column:status;type:varchar(30)" json:"status"`
	PlannedStartTime  time.Time      `gorm:"column:planned_start_time" json:"plannedStartTime"`
	PlannedEndTime    *time.Time     `gorm:"column:planned_end_time" json:"plannedEndTime"`
	ActualStartTime   *time.Time     `gorm:"column:actual_start_time" json:"actualStartTime"`
	ActualEndTime     *time.Time     `gorm:"column:actual_end_time" json:"actualEndTime"`
	AssignedMachineID *string        `gorm:"column:assigned_machine_id;type:varchar(36)" json:"assignedMachineId"`
	AssignedMoldID    *string        `gorm:"column:assigned_mold_id;type:varchar(36)" json:"assignedMoldId"`
	Priority          int            `gorm:"column:priority" json:"priority"`
	SequenceOrder     int            `gorm:"column:sequence_order" json:"sequenceOrder"`
	SchedulingNotes   *string        `gorm:"column:scheduling_notes" json:"schedulingNotes"`
	CreatedAt         time.Time      `gorm:"column:created_at" json:"createdAt"`
	Product           *model.Product `gorm:"foreignKey:ProductID;references:ID" json:"product,omitempty"`
}

func (ProductionOrderRow) TableName() string { return "production_orders" }

type ProductionService struct {
	db  *gorm.DB
	hub *ws.Hub
}

func NewProductionService(db *gorm.DB, hub *ws.Hub) *ProductionService {
	return &ProductionService{db: db, hub: hub}
}

func (s *ProductionService) CreateOrder(ctx context.Context, orderNumber, productID string, targetQty int, plannedStart time.Time) (*ProductionOrderRow, error) {
	if orderNumber == "" {
		orderNumber = fmt.Sprintf("WO-%s-%04d", time.Now().UTC().Format("20060102"), time.Now().Unix()%10000)
	}
	o := &ProductionOrderRow{
		ID:               uuid.NewString(),
		OrderNumber:      orderNumber,
		ProductID:        productID,
		TargetQuantity:   targetQty,
		Status:           "DRAFT",
		PlannedStartTime: plannedStart,
		Priority:         3,
		CreatedAt:        time.Now().UTC(),
	}
	if err := s.db.WithContext(ctx).Create(o).Error; err != nil {
		return nil, err
	}
	return o, nil
}

func (s *ProductionService) ListOrders(ctx context.Context, status, productID string) ([]ProductionOrderRow, error) {
	q := s.db.WithContext(ctx).Preload("Product").Order("created_at DESC")
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if productID != "" {
		q = q.Where("product_id = ?", productID)
	}
	var list []ProductionOrderRow
	err := q.Find(&list).Error
	return list, err
}

func (s *ProductionService) GetOrder(ctx context.Context, id string) (*ProductionOrderRow, error) {
	var o ProductionOrderRow
	err := s.db.WithContext(ctx).Preload("Product").Where("id = ?", id).First(&o).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &o, err
}

func (s *ProductionService) SetOrderStatus(ctx context.Context, id, status string) (*ProductionOrderRow, error) {
	res := s.db.WithContext(ctx).Model(&ProductionOrderRow{}).Where("id = ?", id).Update("status", status)
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return s.GetOrder(ctx, id)
}

func (s *ProductionService) ListOrderSteps(ctx context.Context, orderID string) ([]model.OrderOperationStep, error) {
	var list []model.OrderOperationStep
	err := s.db.WithContext(ctx).Where("production_order_id = ?", orderID).Order("sequence ASC").Find(&list).Error
	return list, err
}

func (s *ProductionService) UpdateStepProgress(ctx context.Context, orderID, stepID string, updates map[string]any) (*model.OrderOperationStep, error) {
	var step model.OrderOperationStep
	if err := s.db.WithContext(ctx).Where("id = ? AND production_order_id = ?", stepID, orderID).First(&step).Error; err != nil {
		return nil, ErrNotFound
	}
	if err := s.db.WithContext(ctx).Model(&step).Updates(updates).Error; err != nil {
		return nil, err
	}
	return &step, nil
}

func (s *ProductionService) ListOrderUnits(ctx context.Context, orderID string) ([]model.SerializedUnit, error) {
	var list []model.SerializedUnit
	err := s.db.WithContext(ctx).Preload("Components").Where("production_order_id = ?", orderID).Find(&list).Error
	return list, err
}

func (s *ProductionService) GetUnitGenealogy(ctx context.Context, serial string) (*model.SerializedUnit, error) {
	var u model.SerializedUnit
	err := s.db.WithContext(ctx).Preload("Components").Where("serial_number = ? OR id = ?", serial, serial).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &u, err
}

func (s *ProductionService) StartRun(ctx context.Context, orderID, machineID string, moldID, toolingID *string) (*model.ProductionRun, error) {
	r := &model.ProductionRun{
		ID:                uuid.NewString(),
		ProductionOrderID: orderID,
		MachineID:         machineID,
		MoldID:            moldID,
		ToolingID:         toolingID,
		Status:            "SETUP",
		StartTime:         time.Now().UTC(),
	}
	if err := s.db.WithContext(ctx).Create(r).Error; err != nil {
		return nil, err
	}
	if s.hub != nil {
		s.hub.BroadcastToRooms([]string{"module:production", "plant:all"}, "production:run_started", r)
	}
	return r, nil
}

func (s *ProductionService) ListRuns(ctx context.Context, machineID, status, orderID string) ([]model.ProductionRun, error) {
	q := s.db.WithContext(ctx).Preload("ProductionOrder.Product").Preload("Machine").Preload("Mold").Order("start_time DESC")
	if machineID != "" {
		q = q.Where("machine_id = ?", machineID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if orderID != "" {
		q = q.Where("production_order_id = ?", orderID)
	}
	var list []model.ProductionRun
	err := q.Find(&list).Error
	return list, err
}

func (s *ProductionService) GetActiveRunByMachine(ctx context.Context, machineID string) (*model.ProductionRun, error) {
	var r model.ProductionRun
	err := s.db.WithContext(ctx).Preload("ProductionOrder.Product").Where("machine_id = ? AND status IN ?", machineID, []string{"SETUP", "ACTIVE", "PAUSED"}).First(&r).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &r, err
}

func (s *ProductionService) GetRun(ctx context.Context, id string) (*model.ProductionRun, error) {
	var r model.ProductionRun
	err := s.db.WithContext(ctx).Preload("ProductionOrder.Product").Preload("Machine").Preload("Mold").Where("id = ?", id).First(&r).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &r, err
}

func (s *ProductionService) TransitionRun(ctx context.Context, id, newStatus, wsEvent string) (*model.ProductionRun, error) {
	updates := map[string]any{"status": newStatus}
	if newStatus == "COMPLETED" {
		now := time.Now().UTC()
		updates["end_time"] = &now
	}
	res := s.db.WithContext(ctx).Model(&model.ProductionRun{}).Where("id = ?", id).Updates(updates)
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	r, err := s.GetRun(ctx, id)
	if err == nil && s.hub != nil && wsEvent != "" {
		s.hub.BroadcastToRooms([]string{"module:production", "plant:all"}, wsEvent, map[string]any{"runId": r.ID, "run": r})
	}
	return r, err
}

func (s *ProductionService) RecordScrap(ctx context.Context, id string, qty int) (*model.ProductionRun, error) {
	res := s.db.WithContext(ctx).Model(&model.ProductionRun{}).Where("id = ?", id).
		UpdateColumn("reject_quantity", gorm.Expr("reject_quantity + ?", qty))
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return s.GetRun(ctx, id)
}
