package oee

import (
	"context"
	"errors"
	"math"
	"sync"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"mes/backend/internal/model"
)

var (
	ErrMachineNotFound = errors.New("machine not found")
	ErrRunNotFound     = errors.New("production run not found")
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) CalculateRunOee(ctx context.Context, runID string) (map[string]any, error) {
	var run model.ProductionRun
	err := s.db.WithContext(ctx).
		Preload("ProductionOrder.Product").
		Preload("Mold").
		Preload("Machine").
		Where("id = ?", runID).
		First(&run).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrRunNotFound
	}
	if err != nil {
		return nil, err
	}

	endTime := time.Now().UTC()
	if run.EndTime != nil {
		endTime = *run.EndTime
	}
	ppt := math.Max(1, math.Round(endTime.Sub(run.StartTime).Seconds()))

	var segments []model.MachineTimeSegment
	if err := s.db.WithContext(ctx).
		Where("machine_id = ? AND start_time >= ? AND end_time <= ?", run.MachineID, run.StartTime, endTime).
		Find(&segments).Error; err != nil {
		return nil, err
	}

	var operating float64
	for _, seg := range segments {
		if seg.Category == "OPERATING" {
			operating += float64(seg.DurationSeconds)
		}
	}

	if operating == 0 {
		var cur model.MachineCurrentState
		if err := s.db.WithContext(ctx).Where("machine_id = ?", run.MachineID).First(&cur).Error; err == nil {
			if cur.NormalizedStatus == model.StatusRunning {
				operating = ppt
			}
		}
	}

	idealCycle := 20.0
	if run.ProductionOrder != nil && run.ProductionOrder.Product != nil && run.ProductionOrder.Product.StandardCycleTime > 0 {
		idealCycle = run.ProductionOrder.Product.StandardCycleTime
	}
	if run.MoldID != nil && run.ProductionOrder != nil {
		var compat model.MoldProductCompatibility
		if err := s.db.WithContext(ctx).
			Where("mold_id = ? AND product_id = ?", *run.MoldID, run.ProductionOrder.ProductID).
			First(&compat).Error; err == nil && compat.IdealCycleTime > 0 {
			idealCycle = compat.IdealCycleTime
		}
	}

	cavityCount := 1
	if run.Mold != nil && run.Mold.CavityCount > 0 {
		cavityCount = run.Mold.CavityCount
	}
	// Multi-cavity: totalPartsProduced = totalShots * cavityCount; idealCycleTime per cavity unit = idealCycle / cavityCount
	totalParts := float64(run.TotalShots * cavityCount)
	idealPerUnit := idealCycle / float64(cavityCount)

	metrics := Calculate(CalculationInput{
		PlannedProductionTimeSeconds: ppt,
		OperatingTimeSeconds:         operating,
		IdealCycleTimeSeconds:        idealPerUnit,
		TotalPartsProduced:           totalParts,
		GoodPartsCount:               float64(run.GoodQuantity),
	})

	_ = s.db.WithContext(ctx).Create(&model.OeeResult{
		ID:                uuid.NewString(),
		MachineID:         run.MachineID,
		RunID:             &run.ID,
		CalculationWindow: "RUN",
		Availability:      metrics.Availability,
		Performance:       math.Min(1.0, metrics.Performance),
		Quality:           metrics.Quality,
		OEE:               metrics.OEE,
		Timestamp:         time.Now().UTC(),
	}).Error

	machineCode := ""
	if run.Machine != nil {
		machineCode = run.Machine.Code
	}
	orderNumber := ""
	if run.ProductionOrder != nil {
		orderNumber = run.ProductionOrder.OrderNumber
	}

	return map[string]any{
		"runId":       run.ID,
		"machineCode": machineCode,
		"orderNumber": orderNumber,
		"metrics":     metrics,
	}, nil
}

func (s *Service) CalculateMachineOee(ctx context.Context, identifier, window string) (map[string]any, error) {
	var m model.Machine
	err := s.db.WithContext(ctx).Where("id = ? OR code = ?", identifier, identifier).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrMachineNotFound
	}
	if err != nil {
		return nil, err
	}

	inp, err := s.buildMachineInput(ctx, m.ID, windowHours(window))
	if err != nil {
		return nil, err
	}
	metrics := Calculate(inp)

	return map[string]any{
		"machineId":   m.ID,
		"machineCode": m.Code,
		"machineName": m.Name,
		"window":      window,
		"metrics":     metrics,
	}, nil
}

// CalculatePlantOee computes weighted plant OEE concurrently across all machines using goroutines.
func (s *Service) CalculatePlantOee(ctx context.Context, window string) (map[string]any, error) {
	var machines []model.Machine
	if err := s.db.WithContext(ctx).Find(&machines).Error; err != nil {
		return nil, err
	}

	hours := windowHours(window)
	inputs := make([]CalculationInput, len(machines))
	machineResults := make([]map[string]any, len(machines))

	var wg sync.WaitGroup
	var firstErr error
	var errOnce sync.Once

	for i, mach := range machines {
		wg.Add(1)
		go func(idx int, m model.Machine) {
			defer wg.Done()
			inp, err := s.buildMachineInput(ctx, m.ID, hours)
			if err != nil {
				errOnce.Do(func() { firstErr = err })
				return
			}
			inputs[idx] = inp
			machineResults[idx] = map[string]any{
				"machineId":   m.ID,
				"machineCode": m.Code,
				"machineName": m.Name,
				"metrics":     Calculate(inp),
			}
		}(i, mach)
	}
	wg.Wait()

	if firstErr != nil {
		return nil, firstErr
	}

	return map[string]any{
		"window":   window,
		"plant":    Aggregate(inputs),
		"machines": machineResults,
	}, nil
}

func (s *Service) GetExecutiveAnalytics(ctx context.Context, machineID, areaID, startDate, endDate, window string) (map[string]any, error) {
	q := s.db.WithContext(ctx).Model(&model.Machine{})
	if machineID != "" {
		q = q.Where("id = ? OR code = ?", machineID, machineID)
	}
	if areaID != "" {
		q = q.Where("area_id = ?", areaID)
	}
	var machines []model.Machine
	if err := q.Find(&machines).Error; err != nil {
		return nil, err
	}

	hours := windowHours(window)
	if startDate != "" && endDate != "" {
		if st, err1 := time.Parse(time.RFC3339, startDate); err1 == nil {
			if et, err2 := time.Parse(time.RFC3339, endDate); err2 == nil && et.After(st) {
				hours = et.Sub(st).Hours()
			}
		}
	}

	inputs := make([]CalculationInput, len(machines))
	breakdown := make([]map[string]any, len(machines))
	var wg sync.WaitGroup
	for i, mach := range machines {
		wg.Add(1)
		go func(idx int, m model.Machine) {
			defer wg.Done()
			inp, _ := s.buildMachineInput(ctx, m.ID, hours)
			inputs[idx] = inp
			breakdown[idx] = map[string]any{
				"machineId":   m.ID,
				"machineCode": m.Code,
				"machineName": m.Name,
				"metrics":     Calculate(inp),
			}
		}(i, mach)
	}
	wg.Wait()

	return map[string]any{
		"window":    window,
		"summary":   Aggregate(inputs),
		"machines":  breakdown,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}, nil
}

func (s *Service) buildMachineInput(ctx context.Context, machineID string, hours float64) (CalculationInput, error) {
	since := time.Now().UTC().Add(-time.Duration(hours * float64(time.Hour)))
	var segments []model.MachineTimeSegment
	if err := s.db.WithContext(ctx).
		Where("machine_id = ? AND end_time >= ?", machineID, since).
		Find(&segments).Error; err != nil {
		return CalculationInput{}, err
	}

	var operating, plannedDowntime, unplannedDowntime, changeover float64
	for _, seg := range segments {
		d := float64(seg.DurationSeconds)
		switch seg.Category {
		case "OPERATING":
			operating += d
		case "PLANNED_DOWNTIME":
			plannedDowntime += d
		case "UNPLANNED_DOWNTIME":
			unplannedDowntime += d
		case "CHANGEOVER":
			changeover += d
		}
	}

	// Exclude Non-Scheduled Time from PPT (ISO 22400-2 & SEMI E10)
	ppt := operating + unplannedDowntime + changeover + plannedDowntime
	if ppt == 0 {
		ppt = operating
	}

	var runs []model.ProductionRun
	_ = s.db.WithContext(ctx).
		Preload("Mold").
		Where("machine_id = ? AND start_time >= ?", machineID, since).
		Find(&runs).Error

	var totalParts, goodParts float64
	for _, r := range runs {
		cav := 1
		if r.Mold != nil && r.Mold.CavityCount > 0 {
			cav = r.Mold.CavityCount
		}
		totalParts += float64(r.TotalShots * cav)
		goodParts += float64(r.GoodQuantity)
	}

	return CalculationInput{
		PlannedProductionTimeSeconds: ppt,
		OperatingTimeSeconds:         operating,
		IdealCycleTimeSeconds:        20.0,
		TotalPartsProduced:           totalParts,
		GoodPartsCount:               goodParts,
	}, nil
}

func windowHours(window string) float64 {
	switch window {
	case "DAY":
		return 24
	case "WEEK":
		return 168
	default:
		return 8
	}
}
