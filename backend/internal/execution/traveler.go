package execution

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"mes/backend/internal/model"
)

type TravelerService struct {
	db *gorm.DB
}

func NewTravelerService(db *gorm.DB) *TravelerService {
	return &TravelerService{db: db}
}

func (s *TravelerService) ListRuns(ctx context.Context) ([]model.ProductionRun, error) {
	var list []model.ProductionRun
	err := s.db.WithContext(ctx).Preload("ProductionOrder.Product").Preload("Machine").Preload("Mold").Order("start_time DESC").Limit(50).Find(&list).Error
	return list, err
}

func (s *TravelerService) GetDigitalTraveler(ctx context.Context, runID string) (map[string]any, error) {
	var run model.ProductionRun
	err := s.db.WithContext(ctx).
		Preload("ProductionOrder.Product").
		Preload("Machine").
		Preload("Mold").
		Where("id = ?", runID).
		First(&run).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	var steps []model.OrderOperationStep
	_ = s.db.WithContext(ctx).Where("production_order_id = ?", run.ProductionOrderID).Order("sequence ASC").Find(&steps).Error

	var checks []model.QualityCheck
	_ = s.db.WithContext(ctx).Preload("Samples").Where("run_id = ?", runID).Order("checked_at ASC").Find(&checks).Error

	var materials []model.RunMaterialConsumption
	_ = s.db.WithContext(ctx).Preload("MaterialLot.Material").Where("run_id = ?", runID).Find(&materials).Error

	var packages []model.PackagingUnit
	_ = s.db.WithContext(ctx).Where("run_id = ?", runID).Find(&packages).Error

	return map[string]any{
		"run":            run,
		"operationSteps": steps,
		"qualityChecks":  checks,
		"materials":      materials,
		"packagingUnits": packages,
		"generatedAt":    time.Now().UTC().Format(time.RFC3339),
	}, nil
}

func (s *TravelerService) SignoffTraveler(ctx context.Context, runID, inspector, notes string) (map[string]any, error) {
	var run model.ProductionRun
	if err := s.db.WithContext(ctx).Where("id = ?", runID).First(&run).Error; err != nil {
		return nil, ErrNotFound
	}
	return map[string]any{
		"runId":     runID,
		"signedBy":  inspector,
		"notes":     notes,
		"signedAt":  time.Now().UTC().Format(time.RFC3339),
		"status":    "SIGNED_OFF",
	}, nil
}

func (s *TravelerService) GetCertificateOfConformance(ctx context.Context, runID string) (map[string]any, error) {
	trav, err := s.GetDigitalTraveler(ctx, runID)
	if err != nil {
		return nil, err
	}
	trav["documentType"] = "CERTIFICATE_OF_CONFORMANCE"
	trav["isoStandard"] = "ISO 9001:2015 / IATF 16949"
	return trav, nil
}
