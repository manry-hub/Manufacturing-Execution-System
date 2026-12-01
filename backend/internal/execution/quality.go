package execution

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"mes/backend/internal/model"
	"mes/backend/internal/ws"
)

type QualityService struct {
	db  *gorm.DB
	hub *ws.Hub
}

func NewQualityService(db *gorm.DB, hub *ws.Hub) *QualityService {
	return &QualityService{db: db, hub: hub}
}

func (s *QualityService) RecordHydraulicTest(ctx context.Context, unitID, machineID, inspectorID string, pressure, drop float64, holdSec int, relief *float64, status, notes string) (*model.HydraulicTestRecord, error) {
	if status == "" {
		status = "PASSED"
		if drop > 2.0 {
			status = "FAILED"
		}
	}
	var notesPtr *string
	if notes != "" {
		notesPtr = &notes
	}
	rec := &model.HydraulicTestRecord{
		ID:                  uuid.NewString(),
		UnitID:              unitID,
		MachineID:           machineID,
		InspectorID:         inspectorID,
		TestPressureBar:     pressure,
		HoldingTimeSeconds:  holdSec,
		PressureDropBar:     drop,
		ReliefValveCrackBar: relief,
		ResultStatus:        status,
		Notes:               notesPtr,
		TestedAt:            time.Now().UTC(),
	}
	if err := s.db.WithContext(ctx).Create(rec).Error; err != nil {
		return nil, err
	}
	if s.hub != nil {
		s.hub.BroadcastToRooms([]string{"module:quality", "plant:all", "machine:" + machineID}, "quality:hydraulic_test_completed", rec)
	}
	return rec, nil
}

func (s *QualityService) ListHydraulicTests(ctx context.Context, unitID string) ([]model.HydraulicTestRecord, error) {
	q := s.db.WithContext(ctx).Order("tested_at DESC")
	if unitID != "" {
		q = q.Where("unit_id = ?", unitID)
	}
	var list []model.HydraulicTestRecord
	err := q.Find(&list).Error
	return list, err
}

func (s *QualityService) ListPlans(ctx context.Context, productID string) ([]model.InspectionPlan, error) {
	q := s.db.WithContext(ctx).Preload("Items").Order("created_at DESC")
	if productID != "" {
		q = q.Where("product_id = ?", productID)
	}
	var list []model.InspectionPlan
	err := q.Find(&list).Error
	return list, err
}

func (s *QualityService) GetPlan(ctx context.Context, id string) (*model.InspectionPlan, error) {
	var p model.InspectionPlan
	err := s.db.WithContext(ctx).Preload("Items").Where("id = ?", id).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &p, err
}

func (s *QualityService) GetActivePlanForProduct(ctx context.Context, productID string) (*model.InspectionPlan, error) {
	var p model.InspectionPlan
	err := s.db.WithContext(ctx).Preload("Items").Where("product_id = ? AND is_active = ?", productID, true).Order("version DESC").First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &p, err
}

func (s *QualityService) CreatePlan(ctx context.Context, productID, name string, version int, items []model.InspectionPlanItem) (*model.InspectionPlan, error) {
	if version <= 0 {
		version = 1
	}
	planID := uuid.NewString()
	for i := range items {
		items[i].ID = uuid.NewString()
		items[i].PlanID = planID
		if items[i].InspectionStage == "" {
			items[i].InspectionStage = "PATROL"
		}
	}
	p := &model.InspectionPlan{
		ID:        planID,
		ProductID: productID,
		Name:      name,
		Version:   version,
		IsActive:  true,
		CreatedAt: time.Now().UTC(),
		Items:     items,
	}
	if err := s.db.WithContext(ctx).Create(p).Error; err != nil {
		return nil, err
	}
	return p, nil
}

func (s *QualityService) RecordQualityCheck(ctx context.Context, runID, stepID, unitID *string, inspectorID, checkType, disposition, notes string, samples []model.QualityCheckSample) (*model.QualityCheck, error) {
	if disposition == "" {
		disposition = "RELEASED"
	}
	var notesPtr *string
	if notes != "" {
		notesPtr = &notes
	}
	checkID := uuid.NewString()
	for i := range samples {
		samples[i].QualityCheckID = checkID
	}
	qc := &model.QualityCheck{
		ID:                   checkID,
		RunID:                runID,
		OrderOperationStepID: stepID,
		SerializedUnitID:     unitID,
		InspectorID:          inspectorID,
		CheckType:            checkType,
		Disposition:          disposition,
		Notes:                notesPtr,
		CheckedAt:            time.Now().UTC(),
		Samples:              samples,
	}
	if err := s.db.WithContext(ctx).Create(qc).Error; err != nil {
		return nil, err
	}
	if s.hub != nil {
		s.hub.BroadcastToRooms([]string{"module:quality", "plant:all"}, "quality:check_recorded", map[string]any{
			"runId":       runID,
			"check":       qc,
			"disposition": disposition,
		})
		if checkType == "FIRST_PIECE" && runID != nil {
			s.hub.BroadcastToRooms([]string{"module:quality", "plant:all"}, "quality:first_piece_status_changed", map[string]any{
				"runId":    *runID,
				"released": disposition == "RELEASED",
			})
		}
	}
	return qc, nil
}

func (s *QualityService) GetRunChecks(ctx context.Context, runID string) ([]model.QualityCheck, error) {
	var list []model.QualityCheck
	err := s.db.WithContext(ctx).Preload("Samples").Where("run_id = ?", runID).Order("checked_at DESC").Find(&list).Error
	return list, err
}

func (s *QualityService) CheckFirstPieceStatus(ctx context.Context, runID string) (map[string]any, error) {
	var qc model.QualityCheck
	err := s.db.WithContext(ctx).Where("run_id = ? AND check_type = ?", runID, "FIRST_PIECE").Order("checked_at DESC").First(&qc).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return map[string]any{"runId": runID, "isReleased": false, "status": "PENDING"}, nil
	}
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"runId":       runID,
		"isReleased":  qc.Disposition == "RELEASED",
		"disposition": qc.Disposition,
		"checkedAt":   qc.CheckedAt,
	}, nil
}

func (s *QualityService) CalculateCpk(ctx context.Context, runID, planItemID string) (map[string]any, error) {
	var samples []model.QualityCheckSample
	q := s.db.WithContext(ctx).Model(&model.QualityCheckSample{}).Where("measured_value IS NOT NULL")
	if planItemID != "" {
		q = q.Where("plan_item_id = ?", planItemID)
	}
	if runID != "" {
		q = q.Joins("JOIN quality_checks ON quality_checks.id = quality_check_samples.quality_check_id").
			Where("quality_checks.run_id = ?", runID)
	}
	if err := q.Find(&samples).Error; err != nil {
		return nil, err
	}

	var vals []float64
	for _, sm := range samples {
		if sm.MeasuredValue != nil {
			vals = append(vals, *sm.MeasuredValue)
		}
	}
	return ComputeCpkStats(vals, 0, 0), nil
}

// ComputeCpkStats computes mean, stddev, Cp, and Cpk for quality samples.
func ComputeCpkStats(values []float64, usl, lsl float64) map[string]any {
	if len(values) < 2 {
		return map[string]any{"sampleCount": len(values), "cp": 0.0, "cpk": 0.0}
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	mean := sum / float64(len(values))
	sq := 0.0
	for _, v := range values {
		d := v - mean
		sq += d * d
	}
	stdDev := math.Sqrt(sq / float64(len(values)-1))
	cp, cpk := 0.0, 0.0
	if stdDev > 0 && usl > lsl {
		cp = math.Round(((usl-lsl)/(6*stdDev))*1000) / 1000
		cpk = math.Round((math.Min((usl-mean)/(3*stdDev), (mean-lsl)/(3*stdDev)))*1000) / 1000
	}
	return map[string]any{
		"sampleCount": len(values),
		"mean":        math.Round(mean*1000) / 1000,
		"stdDev":      math.Round(stdDev*1000) / 1000,
		"cp":          cp,
		"cpk":         cpk,
	}
}
