package oee_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"mes/backend/internal/oee"
)

func TestOeeCalculator_ISO22400Parity(t *testing.T) {
	// 1. Standard calculation
	res := oee.Calculate(oee.CalculationInput{
		PlannedProductionTimeSeconds: 28800,
		OperatingTimeSeconds:         25200,
		IdealCycleTimeSeconds:        20.0,
		TotalPartsProduced:           1200,
		GoodPartsCount:               1176,
	})
	assert.Equal(t, 0.875, res.Availability)
	assert.Equal(t, 0.9524, res.Performance)
	assert.Equal(t, 0.98, res.Quality)
	assert.Equal(t, 0.8167, res.OEE)
	assert.False(t, res.SpeedOverPerformance)
	assert.True(t, res.IsValid)
	assert.Equal(t, 24.0, res.Breakdown.ScrapPartsCount)

	// 2. Division by zero safety
	zero := oee.Calculate(oee.CalculationInput{IdealCycleTimeSeconds: 20.0})
	assert.Equal(t, 0.0, zero.Availability)
	assert.Equal(t, 0.0, zero.Performance)
	assert.Equal(t, 1.0, zero.Quality)
	assert.Equal(t, 0.0, zero.OEE)
	assert.False(t, zero.IsValid)

	// 3. Speed over performance
	fast := oee.Calculate(oee.CalculationInput{
		PlannedProductionTimeSeconds: 10000,
		OperatingTimeSeconds:         10000,
		IdealCycleTimeSeconds:        20.0,
		TotalPartsProduced:           600,
		GoodPartsCount:               600,
	})
	assert.Equal(t, 1.2, fast.Performance)
	assert.True(t, fast.SpeedOverPerformance)
	assert.Equal(t, 1.0, fast.OEE)

	// 4. Weighted multi-machine aggregation
	m1 := oee.CalculationInput{28800, 26000, 10.0, 2500, 2450}
	m2 := oee.CalculationInput{28800, 10000, 30.0, 300, 280}
	agg := oee.Aggregate([]oee.CalculationInput{m1, m2})
	assert.Equal(t, 0.625, agg.Availability)
	assert.NotEqual(t, (oee.Calculate(m1).OEE+oee.Calculate(m2).OEE)/2, agg.OEE)
}
