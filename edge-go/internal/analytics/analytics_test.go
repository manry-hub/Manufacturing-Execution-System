package analytics_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"mes/edge-go/internal/analytics"
	"mes/edge-go/internal/model"
)

func TestSpcCalculator_LimitsAndNelsonRules(t *testing.T) {
	// 5 subgroups of size 3; last subgroup spikes outside 3-sigma
	values := []float64{
		22.0, 22.1, 21.9,
		22.0, 22.2, 21.8,
		21.9, 22.0, 22.1,
		22.1, 22.0, 21.9,
		29.0, 29.5, 28.5,
	}
	res := analytics.ComputeSpcFromValues("IMM-01", "CYCLE_TIME", analytics.ParameterSpecs["CYCLE_TIME"], 3, values)
	require.Len(t, res.Subgroups, 5)
	assert.NotEmpty(t, res.Violations)
	assert.Equal(t, "RULE_1_BEYOND_3SIGMA", res.Violations[0].Rule)
}

func TestFmeaAndHistogram(t *testing.T) {
	now := time.Now().UTC()
	resolved := now.Add(30 * time.Minute)
	tickets := []model.AndonTicket{
		{ReasonCode: "HYD-LEAK", Category: "MAINTENANCE", Severity: "CRITICAL", CreatedAt: now, ResolvedAt: &resolved},
		{ReasonCode: "HYD-LEAK", Category: "MAINTENANCE", Severity: "CRITICAL", CreatedAt: now, ResolvedAt: &resolved},
	}
	items := analytics.ComputeFmeaFromTickets(tickets)
	require.Len(t, items, 1)
	assert.Equal(t, 72, items[0].RPN) // 9 * 2 * 4 = 72
	assert.Equal(t, "MEDIUM", items[0].RiskLevel)

	hist := analytics.ComputeHistogram("IMM-01", []float64{20.1, 20.5, 21.0, 22.0}, 4)
	assert.Equal(t, 4, hist["sampleCount"])
}
