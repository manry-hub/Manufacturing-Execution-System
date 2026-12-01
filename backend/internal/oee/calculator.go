package oee

import "math"

// CalculationInput mirrors NestJS OeeCalculationInput.
type CalculationInput struct {
	PlannedProductionTimeSeconds float64 `json:"plannedProductionTimeSeconds"`
	OperatingTimeSeconds         float64 `json:"operatingTimeSeconds"`
	IdealCycleTimeSeconds        float64 `json:"idealCycleTimeSeconds"`
	TotalPartsProduced           float64 `json:"totalPartsProduced"`
	GoodPartsCount               float64 `json:"goodPartsCount"`
}

// Breakdown mirrors NestJS OeeMetricsResult.breakdown.
type Breakdown struct {
	PlannedProductionTimeSeconds float64 `json:"plannedProductionTimeSeconds"`
	OperatingTimeSeconds         float64 `json:"operatingTimeSeconds"`
	IdealCycleTimeSeconds        float64 `json:"idealCycleTimeSeconds"`
	TotalPartsProduced           float64 `json:"totalPartsProduced"`
	GoodPartsCount               float64 `json:"goodPartsCount"`
	ScrapPartsCount              float64 `json:"scrapPartsCount"`
}

// MetricsResult mirrors NestJS OeeMetricsResult.
type MetricsResult struct {
	Availability         float64   `json:"availability"`
	Performance          float64   `json:"performance"`
	Quality              float64   `json:"quality"`
	OEE                  float64   `json:"oee"`
	SpeedOverPerformance bool      `json:"speedOverPerformance"`
	IsValid              bool      `json:"isValid"`
	Breakdown            Breakdown `json:"breakdown"`
}

func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
}

// Calculate computes ISO 22400-2 OEE metrics for a single machine or production run.
func Calculate(input CalculationInput) MetricsResult {
	availability := 0.0
	if input.PlannedProductionTimeSeconds > 0 {
		availability = math.Min(1.0, math.Max(0, input.OperatingTimeSeconds/input.PlannedProductionTimeSeconds))
	}

	performance := 0.0
	if input.OperatingTimeSeconds > 0 && input.IdealCycleTimeSeconds > 0 {
		performance = (input.IdealCycleTimeSeconds * input.TotalPartsProduced) / input.OperatingTimeSeconds
	}
	speedOver := performance > 1.0

	quality := 1.0
	if input.TotalPartsProduced > 0 {
		quality = math.Min(1.0, math.Max(0, input.GoodPartsCount/input.TotalPartsProduced))
	}

	effectivePerf := math.Min(1.0, performance)
	oee := round4(availability * effectivePerf * quality)
	scrap := math.Max(0, input.TotalPartsProduced-input.GoodPartsCount)

	return MetricsResult{
		Availability:         round4(availability),
		Performance:          round4(performance),
		Quality:              round4(quality),
		OEE:                  oee,
		SpeedOverPerformance: speedOver,
		IsValid:              input.PlannedProductionTimeSeconds > 0,
		Breakdown: Breakdown{
			PlannedProductionTimeSeconds: input.PlannedProductionTimeSeconds,
			OperatingTimeSeconds:         input.OperatingTimeSeconds,
			IdealCycleTimeSeconds:        input.IdealCycleTimeSeconds,
			TotalPartsProduced:           input.TotalPartsProduced,
			GoodPartsCount:               input.GoodPartsCount,
			ScrapPartsCount:              scrap,
		},
	}
}

// Aggregate computes ISO 22400-2 weighted OEE across multiple machines/runs.
func Aggregate(inputs []CalculationInput) MetricsResult {
	if len(inputs) == 0 {
		return MetricsResult{
			Quality: 1.0,
		}
	}

	var totalPPT, totalOp, totalTheoretical, totalProd, totalGood float64
	for _, inp := range inputs {
		totalPPT += inp.PlannedProductionTimeSeconds
		totalOp += inp.OperatingTimeSeconds
		totalTheoretical += inp.IdealCycleTimeSeconds * inp.TotalPartsProduced
		totalProd += inp.TotalPartsProduced
		totalGood += inp.GoodPartsCount
	}

	availability := 0.0
	if totalPPT > 0 {
		availability = math.Min(1.0, totalOp/totalPPT)
	}
	performance := 0.0
	if totalOp > 0 {
		performance = totalTheoretical / totalOp
	}
	quality := 1.0
	if totalProd > 0 {
		quality = math.Min(1.0, totalGood/totalProd)
	}

	effectivePerf := math.Min(1.0, performance)
	oee := round4(availability * effectivePerf * quality)

	return MetricsResult{
		Availability:         round4(availability),
		Performance:          round4(performance),
		Quality:              round4(quality),
		OEE:                  oee,
		SpeedOverPerformance: performance > 1.0,
		IsValid:              totalPPT > 0,
		Breakdown: Breakdown{
			PlannedProductionTimeSeconds: totalPPT,
			OperatingTimeSeconds:         totalOp,
			IdealCycleTimeSeconds:        inputs[0].IdealCycleTimeSeconds,
			TotalPartsProduced:           totalProd,
			GoodPartsCount:               totalGood,
			ScrapPartsCount:              math.Max(0, totalProd-totalGood),
		},
	}
}
