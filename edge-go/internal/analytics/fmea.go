package analytics

import (
	"context"
	"encoding/json"
	"math"
	"sort"
	"time"

	"gorm.io/gorm"
	"mes/edge-go/internal/model"
)

type FmeaItem struct {
	FailureMode string  `json:"failureMode"`
	Category    string  `json:"category"`
	Occurrence  int     `json:"occurrence"`
	Severity    int     `json:"severity"`
	Detection   int     `json:"detection"`
	RPN         int     `json:"rpn"`
	RiskLevel   string  `json:"riskLevel"`
	MttrMinutes float64 `json:"mttrMinutes"`
}

type FmeaService struct {
	db *gorm.DB
}

func NewFmeaService(db *gorm.DB) *FmeaService {
	return &FmeaService{db: db}
}

func (s *FmeaService) GetFmeaAnalysis(ctx context.Context, machineCode string, days int) (map[string]any, error) {
	if days <= 0 {
		days = 30
	}
	since := time.Now().UTC().AddDate(0, 0, -days)

	var tickets []model.AndonTicket
	if s.db != nil {
		q := s.db.WithContext(ctx).Where("report_time >= ?", since)
		if machineCode != "" {
			var m model.Machine
			if err := s.db.WithContext(ctx).Where("code = ? OR id = ?", machineCode, machineCode).First(&m).Error; err == nil {
				q = q.Where("machine_id = ?", m.ID)
			}
		}
		_ = q.Find(&tickets).Error
	}

	items := ComputeFmeaFromTickets(tickets)
	return map[string]any{
		"machineCode": machineCode,
		"windowDays":  days,
		"totalEvents": len(tickets),
		"items":       items,
	}, nil
}

func ComputeFmeaFromTickets(tickets []model.AndonTicket) []FmeaItem {
	type agg struct {
		category string
		count    int
		maxSev   int
		mttrSum  float64
		mttrCnt  int
	}
	grouped := make(map[string]*agg)
	for _, t := range tickets {
		key := t.Category
		if t.ConfirmedRootCause != nil && *t.ConfirmedRootCause != "" {
			key = *t.ConfirmedRootCause
		}
		a, ok := grouped[key]
		if !ok {
			a = &agg{category: t.Category}
			grouped[key] = a
		}
		a.count++
		sev := mapCategorySeverityScore(t.Category)
		if sev > a.maxSev {
			a.maxSev = sev
		}
		if t.ResolutionTime != nil {
			a.mttrSum += t.ResolutionTime.Sub(t.ReportTime).Minutes()
			a.mttrCnt++
		}
	}

	items := make([]FmeaItem, 0, len(grouped))
	for mode, a := range grouped {
		occ := int(math.Min(10, math.Max(1, float64(a.count))))
		det := 4
		if a.category == "QUALITY" {
			det = 6
		}
		rpn := a.maxSev * occ * det
		risk := "LOW"
		if rpn >= 200 {
			risk = "CRITICAL"
		} else if rpn >= 100 {
			risk = "HIGH"
		} else if rpn >= 50 {
			risk = "MEDIUM"
		}
		mttr := 0.0
		if a.mttrCnt > 0 {
			mttr = math.Round((a.mttrSum/float64(a.mttrCnt))*10) / 10
		}
		items = append(items, FmeaItem{
			FailureMode: mode,
			Category:    a.category,
			Occurrence:  occ,
			Severity:    a.maxSev,
			Detection:   det,
			RPN:         rpn,
			RiskLevel:   risk,
			MttrMinutes: mttr,
		})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].RPN > items[j].RPN })
	return items
}

func (s *FmeaService) GetCycleTimeDistribution(ctx context.Context, machineCode string, binCount int) (map[string]any, error) {
	if binCount <= 0 {
		binCount = 10
	}
	var values []float64
	if s.db != nil {
		var logs []model.MachineEventLog
		q := s.db.WithContext(ctx).Where("event_type = ?", model.EventCycleCompleted).Order("source_timestamp DESC").Limit(500)
		if machineCode != "" {
			var m model.Machine
			if err := s.db.WithContext(ctx).Where("code = ? OR id = ?", machineCode, machineCode).First(&m).Error; err == nil {
				q = q.Where("machine_id = ?", m.ID)
			}
		}
		if err := q.Find(&logs).Error; err == nil {
			for _, l := range logs {
				if l.RawPayload == nil {
					continue
				}
				var ev model.NormalizedMachineEvent
				if err := json.Unmarshal([]byte(*l.RawPayload), &ev); err == nil && ev.Metrics != nil && ev.Metrics.CycleTimeSeconds != nil {
					values = append(values, *ev.Metrics.CycleTimeSeconds)
				}
			}
		}
	}

	return ComputeHistogram(machineCode, values, binCount), nil
}

func ComputeHistogram(machineCode string, values []float64, binCount int) map[string]any {
	if len(values) == 0 {
		return map[string]any{
			"machineCode": machineCode,
			"sampleCount": 0,
			"bins":        []any{},
		}
	}
	minV, maxV, sum := values[0], values[0], 0.0
	for _, v := range values {
		sum += v
		if v < minV {
			minV = v
		}
		if v > maxV {
			maxV = v
		}
	}
	span := maxV - minV
	if span == 0 {
		span = 1.0
	}
	width := span / float64(binCount)
	counts := make([]int, binCount)
	for _, v := range values {
		idx := int((v - minV) / width)
		if idx >= binCount {
			idx = binCount - 1
		}
		counts[idx]++
	}

	bins := make([]map[string]any, binCount)
	for i := 0; i < binCount; i++ {
		lo := minV + float64(i)*width
		hi := lo + width
		bins[i] = map[string]any{
			"rangeStart": math.Round(lo*100) / 100,
			"rangeEnd":   math.Round(hi*100) / 100,
			"count":      counts[i],
		}
	}

	return map[string]any{
		"machineCode": machineCode,
		"sampleCount": len(values),
		"mean":        math.Round((sum/float64(len(values)))*100) / 100,
		"min":         minV,
		"max":         maxV,
		"bins":        bins,
	}
}

func mapCategorySeverityScore(cat string) int {
	switch cat {
	case "MAINTENANCE", "SAFETY":
		return 9
	case "QUALITY":
		return 7
	case "MATERIAL":
		return 5
	default:
		return 4
	}
}
