package execution

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"mes/edge-go/internal/model"
	"mes/edge-go/internal/ws"
)

type MaterialsService struct {
	db  *gorm.DB
	hub *ws.Hub
}

func NewMaterialsService(db *gorm.DB, hub *ws.Hub) *MaterialsService {
	return &MaterialsService{db: db, hub: hub}
}

func (s *MaterialsService) CreateMaterial(ctx context.Context, code, name, category string, density *float64) (*model.Material, error) {
	m := &model.Material{
		ID:          uuid.NewString(),
		Code:        code,
		Name:        name,
		Category:    category,
		DensityGcm3: density,
		CreatedAt:   time.Now().UTC(),
	}
	if err := s.db.WithContext(ctx).Create(m).Error; err != nil {
		return nil, err
	}
	return m, nil
}

func (s *MaterialsService) ListMaterials(ctx context.Context) ([]model.Material, error) {
	var list []model.Material
	err := s.db.WithContext(ctx).Order("code ASC").Find(&list).Error
	return list, err
}

func (s *MaterialsService) GetMaterial(ctx context.Context, id string) (*model.Material, error) {
	var m model.Material
	err := s.db.WithContext(ctx).Where("id = ? OR code = ?", id, id).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &m, err
}

func (s *MaterialsService) CreateLot(ctx context.Context, materialID, lotNumber string, supplierLot *string, initialQty float64) (*model.MaterialLot, error) {
	lot := &model.MaterialLot{
		ID:             uuid.NewString(),
		MaterialID:     materialID,
		LotNumber:      lotNumber,
		SupplierLot:    supplierLot,
		InitialQtyKg:   initialQty,
		RemainingQtyKg: initialQty,
		Status:         "AVAILABLE",
		ReceivedAt:     time.Now().UTC(),
	}
	if err := s.db.WithContext(ctx).Create(lot).Error; err != nil {
		return nil, err
	}
	return lot, nil
}

func (s *MaterialsService) ListLots(ctx context.Context, materialID, status string) ([]model.MaterialLot, error) {
	q := s.db.WithContext(ctx).Preload("Material").Order("received_at DESC")
	if materialID != "" {
		q = q.Where("material_id = ?", materialID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var list []model.MaterialLot
	err := q.Find(&list).Error
	return list, err
}

func (s *MaterialsService) GetLotByNumber(ctx context.Context, lotNumber string) (*model.MaterialLot, error) {
	var lot model.MaterialLot
	err := s.db.WithContext(ctx).Preload("Material").Where("lot_number = ?", lotNumber).First(&lot).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &lot, err
}

func (s *MaterialsService) LoadHopper(ctx context.Context, runID, lotID, userID string, qtyKg float64) (*model.RunMaterialConsumption, error) {
	var cons *model.RunMaterialConsumption
	var remaining float64
	var lotNumber string
	var machineID string

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var lot model.MaterialLot
		if err := tx.Where("id = ?", lotID).First(&lot).Error; err != nil {
			return err
		}
		if lot.Status != "AVAILABLE" {
			return errors.New("material lot is not AVAILABLE")
		}
		if lot.RemainingQtyKg < qtyKg {
			return errors.New("insufficient remaining quantity in material lot")
		}
		lot.RemainingQtyKg -= qtyKg
		if lot.RemainingQtyKg <= 0 {
			lot.Status = "CONSUMED"
		}
		if err := tx.Save(&lot).Error; err != nil {
			return err
		}
		remaining = lot.RemainingQtyKg
		lotNumber = lot.LotNumber

		var run model.ProductionRun
		if err := tx.Where("id = ?", runID).First(&run).Error; err == nil {
			machineID = run.MachineID
		}

		cons = &model.RunMaterialConsumption{
			ID:            uuid.NewString(),
			RunID:         runID,
			MaterialLotID: lotID,
			LoadedByID:    userID,
			QuantityKg:    qtyKg,
			LoadedAt:      time.Now().UTC(),
		}
		return tx.Create(cons).Error
	})
	if err != nil {
		return nil, err
	}
	if s.hub != nil {
		s.hub.BroadcastToRooms([]string{"module:materials", "plant:all"}, "materials:hopper_loaded", map[string]any{
			"runId":             runID,
			"machineId":         machineID,
			"materialLotId":     lotID,
			"lotNumber":         lotNumber,
			"quantityKg":        qtyKg,
			"remainingLotQtyKg": remaining,
		})
	}
	return cons, nil
}

func (s *MaterialsService) QuarantineLot(ctx context.Context, lotID string) (*model.MaterialLot, error) {
	res := s.db.WithContext(ctx).Model(&model.MaterialLot{}).Where("id = ?", lotID).Update("status", "QUARANTINE")
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	var lot model.MaterialLot
	_ = s.db.WithContext(ctx).Where("id = ?", lotID).First(&lot).Error
	if s.hub != nil {
		s.hub.BroadcastToRooms([]string{"module:materials", "plant:all"}, "materials:lot_quarantined", lot)
	}
	return &lot, nil
}

func (s *MaterialsService) GetRunGenealogy(ctx context.Context, runID string) ([]model.RunMaterialConsumption, error) {
	var list []model.RunMaterialConsumption
	err := s.db.WithContext(ctx).Preload("MaterialLot.Material").Where("run_id = ?", runID).Find(&list).Error
	return list, err
}

func (s *MaterialsService) GetHopperLevels(ctx context.Context) ([]model.RunMaterialConsumption, error) {
	var list []model.RunMaterialConsumption
	err := s.db.WithContext(ctx).Preload("MaterialLot.Material").Order("loaded_at DESC").Limit(50).Find(&list).Error
	return list, err
}
