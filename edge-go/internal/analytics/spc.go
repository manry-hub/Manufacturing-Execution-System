package analytics

import (
	"context"
	"encoding/json"
	"math"
	"time"

	"gorm.io/gorm"
	"mes/edge-go/internal/model"
)

type SpcFactor struct {
	A2 float64
	D3 float64
	D4 float64
	D2 float64
}

var SpcFactors = map[int]SpcFactor{
	2:  {A2: 1.88, D3: 0, D4: 3.267, D2: 1.128},
	3:  {A2: 1.023, D3: 0, D4: 2.574, D2: 1.693},
	4:  {A2: 0.729, D3: 0, D4: 2.282, D2: 2.059},
	5:  {A2: 0.577, D3: 0, D4: 2.114, D2: 2.326},
	6:  {A2: 0.483, D3: 0, D4: 2.004, D2: 2.534},
	7:  {A2: 0.419, D3: 0.076, D4: 1.924, D2: 2.704},
	8:  {A2: 0.373, D3: 0.136, D4: 1.864, D2: 2.847},
	9:  {A2: 0.337, D3: 0.184, D4: 1.816, D2: 2.97},
	10: {A2: 0.308, D3: 0.223, D4: 1.777, D2: 3.078},
}

type ParameterSpec struct {
	Name   string
	Unit   string
	Target float64
	USL    float64
	LSL    float64
}

var ParameterSpecs = map[string]ParameterSpec{
	"CUSHION_POSITION":   {Name: "Cushion Position", Unit: "mm", Target: 12.0, USL: 13.5, LSL: 10.5},
	"INJECTION_PRESSURE": {Name: "Peak Injection Pressure", Unit: "bar", Target: 145.0, USL: 165.0, LSL: 125.0},
	"CYCLE_TIME":         {Name: "Cycle Time", Unit: "s", Target: 22.0, USL: 24.5, LSL: 19.5},
	"BARREL_TEMP_Z1":     {Name: "Barrel Temp Zone 1 (Feed)", Unit: "°C", Target: 205.0, USL: 215.0, LSL: 195.0},
	"BARREL_TEMP_Z2":     {Name: "Barrel Temp Zone 2 (Compression)", Unit: "°C", Target: 215.0, USL: 225.0, LSL: 205.0},
	"BARREL_TEMP_Z3":     {Name: "Barrel Temp Zone 3 (Metering)", Unit: "°C", Target: 225.0, USL: 235.0, LSL: 215.0},
	"BARREL_TEMP_Z4":     {Name: "Barrel Temp Zone 4 (Nozzle)", Unit: "°C", Target: 230.0, USL: 240.0, LSL: 220.0},
	"QC_DIMENSION":       {Name: "Critical Width Dimension", Unit: "mm", Target: 50.0, USL: 50.5, LSL: 49.5},
}

type SpcSubgroup struct {
	SubgroupIndex int       `json:"subgroupIndex"`
	Timestamp     string    `json:"timestamp"`
	Values        []float64 `json:"values"`
	Mean          float64   `json:"mean"`
	Range         float64   `json:"range"`
}

type NelsonViolation struct {
	SubgroupIndex int    `json:"subgroupIndex"`
	Rule          string `json:"rule"`
	Description   string `json:"description"`
	Severity      string `json:"severity"`
}

type SpcResponse struct {
	MachineCode   string            `json:"machineCode"`
	Parameter     string            `json:"parameter"`
	ParameterName string            `json:"parameterName"`
	Unit          string            `json:"unit"`
	SubgroupSize  int               `json:"subgroupSize"`
	Subgroups     []SpcSubgroup     `json:"subgroups"`
	ControlLimits map[string]any    `json:"controlLimits"`
	Capability    map[string]any    `json:"capability"`
	Violations    []NelsonViolation `json:"violations"`
}

type SpcService struct {
	db *gorm.DB
}

func NewSpcService(db *gorm.DB) *SpcService {
	return &SpcService{db: db}
}

func (s *SpcService) CalculateSpc(ctx context.Context, machineCode, parameter string, subgroupSize int) (SpcResponse, error) {
	if parameter == "" {
		parameter = "CYCLE_TIME"
	}
	if subgroupSize < 2 || subgroupSize > 10 {
		subgroupSize = 5
	}
	spec, ok := ParameterSpecs[parameter]
	if !ok {
		spec = ParameterSpecs["CYCLE_TIME"]
	}

	var values []float64
	if s.db != nil {
		var logs []model.MachineEventLog
		q := s.db.WithContext(ctx).Order("source_timestamp DESC").Limit(subgroupSize * 20)
		if machineCode != "" {
			var m model.Machine
			if err := s.db.WithContext(ctx).Where("code = ? OR id = ?", machineCode, machineCode).First(&m).Error; err == nil {
				q = q.Where("machine_id = ?", m.ID)
			}
		}
		if err := q.Find(&logs).Error; err == nil {
			for i := len(logs) - 1; i >= 0; i-- {
				if logs[i].RawPayload == nil {
					continue
				}
				var ev model.NormalizedMachineEvent
				if err := json.Unmarshal([]byte(*logs[i].RawPayload), &ev); err != nil || ev.Metrics == nil {
					continue
				}
				if v, ok := extractMetric(ev.Metrics, parameter); ok {
					values = append(values, v)
				}
			}
		}
	}

	return ComputeSpcFromValues(machineCode, parameter, spec, subgroupSize, values), nil
}

// ComputeSpcFromValues is pure, deterministic, and unit-tested independently of SQL Server.
func ComputeSpcFromValues(machineCode, parameter string, spec ParameterSpec, subgroupSize int, values []float64) SpcResponse {
	if subgroupSize < 2 || subgroupSize > 10 {
		subgroupSize = 5
	}
	factor := SpcFactors[subgroupSize]

	var subgroups []SpcSubgroup
	for i := 0; i+subgroupSize <= len(values); i += subgroupSize {
		chunk := values[i : i+subgroupSize]
		sum, minV, maxV := 0.0, chunk[0], chunk[0]
		for _, v := range chunk {
			sum += v
			if v < minV {
				minV = v
			}
			if v > maxV {
				maxV = v
			}
		}
		mean := round3(sum / float64(subgroupSize))
		rng := round3(maxV - minV)
		subgroups = append(subgroups, SpcSubgroup{
			SubgroupIndex: len(subgroups) + 1,
			Timestamp:     time.Now().UTC().Format(time.RFC3339),
			Values:        chunk,
			Mean:          mean,
			Range:         rng,
		})
	}

	var xBarBar, rBar, uclX, lclX, uclR, lclR, sigma, cp, cpk float64
	if len(subgroups) > 0 {
		var sumMean, sumRange float64
		for _, sg := range subgroups {
			sumMean += sg.Mean
			sumRange += sg.Range
		}
		xBarBar = round3(sumMean / float64(len(subgroups)))
		rBar = round3(sumRange / float64(len(subgroups)))
		uclX = round3(xBarBar + factor.A2*rBar)
		lclX = round3(xBarBar - factor.A2*rBar)
		uclR = round3(factor.D4 * rBar)
		lclR = round3(factor.D3 * rBar)
		sigma = rBar / factor.D2
		if sigma > 0 {
			cp = round3((spec.USL - spec.LSL) / (6 * sigma))
			cpu := (spec.USL - xBarBar) / (3 * sigma)
			cpl := (xBarBar - spec.LSL) / (3 * sigma)
			cpk = round3(math.Min(cpu, cpl))
		}
	}

	violations := detectNelsonRules(subgroups, xBarBar, uclX, lclX)

	return SpcResponse{
		MachineCode:   machineCode,
		Parameter:     parameter,
		ParameterName: spec.Name,
		Unit:          spec.Unit,
		SubgroupSize:  subgroupSize,
		Subgroups:     subgroups,
		ControlLimits: map[string]any{
			"xBarBar": xBarBar,
			"rBar":    rBar,
			"uclX":    uclX,
			"lclX":    lclX,
			"uclR":    uclR,
			"lclR":    lclR,
			"usl":     spec.USL,
			"lsl":     spec.LSL,
			"target":  spec.Target,
		},
		Capability: map[string]any{
			"cp":    cp,
			"cpk":   cpk,
			"sigma": round3(sigma),
		},
		Violations: violations,
	}
}

func detectNelsonRules(subgroups []SpcSubgroup, cl, ucl, lcl float64) []NelsonViolation {
	violations := make([]NelsonViolation, 0)
	if len(subgroups) == 0 {
		return violations
	}

	aboveRun, belowRun := 0, 0
	for i, sg := range subgroups {
		if sg.Mean > ucl || sg.Mean < lcl {
			violations = append(violations, NelsonViolation{
				SubgroupIndex: sg.SubgroupIndex,
				Rule:          "RULE_1_BEYOND_3SIGMA",
				Description:   "Subgroup mean outside 3-sigma control limits",
				Severity:      "CRITICAL",
			})
		}
		if sg.Mean > cl {
			aboveRun++
			belowRun = 0
		} else if sg.Mean < cl {
			belowRun++
			aboveRun = 0
		} else {
			aboveRun, belowRun = 0, 0
		}
		if aboveRun >= 9 || belowRun >= 9 {
			violations = append(violations, NelsonViolation{
				SubgroupIndex: sg.SubgroupIndex,
				Rule:          "RULE_2_NINE_ON_SAME_SIDE",
				Description:   "9 consecutive points on the same side of centerline",
				Severity:      "WARNING",
			})
		}
		if i >= 5 {
			inc, dec := true, true
			for k := i - 4; k <= i; k++ {
				if subgroups[k].Mean <= subgroups[k-1].Mean {
					inc = false
				}
				if subgroups[k].Mean >= subgroups[k-1].Mean {
					dec = false
				}
			}
			if inc || dec {
				violations = append(violations, NelsonViolation{
					SubgroupIndex: sg.SubgroupIndex,
					Rule:          "RULE_3_SIX_TRENDING",
					Description:   "6 consecutive points steadily increasing or decreasing",
					Severity:      "WARNING",
				})
			}
		}
	}
	return violations
}

func extractMetric(m *model.EventMetrics, param string) (float64, bool) {
	switch param {
	case "CUSHION_POSITION":
		if m.CushionPositionMm != nil {
			return *m.CushionPositionMm, true
		}
	case "INJECTION_PRESSURE":
		if m.PeakInjectionPressureBar != nil {
			return *m.PeakInjectionPressureBar, true
		}
	case "CYCLE_TIME":
		if m.CycleTimeSeconds != nil {
			return *m.CycleTimeSeconds, true
		}
	case "BARREL_TEMP_Z1":
		if len(m.BarrelTemperatures) > 0 {
			return m.BarrelTemperatures[0], true
		}
	case "BARREL_TEMP_Z2":
		if len(m.BarrelTemperatures) > 1 {
			return m.BarrelTemperatures[1], true
		}
	case "BARREL_TEMP_Z3":
		if len(m.BarrelTemperatures) > 2 {
			return m.BarrelTemperatures[2], true
		}
	case "BARREL_TEMP_Z4":
		if len(m.BarrelTemperatures) > 3 {
			return m.BarrelTemperatures[3], true
		}
	}
	return 0, false
}

func round3(v float64) float64 {
	return math.Round(v*1000) / 1000
}
