package execution_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"mes/backend/internal/execution"
	"mes/backend/internal/model"
)

func TestCpkAndZPLFormatting(t *testing.T) {
	stats := execution.ComputeCpkStats([]float64{50.0, 50.1, 49.9, 50.0, 50.05}, 50.5, 49.5)
	assert.Equal(t, 5, stats["sampleCount"])
	assert.Greater(t, stats["cp"], 1.0)
	assert.Greater(t, stats["cpk"], 1.0)

	zpl := execution.FormatCartonZPL(model.PackagingUnit{
		Barcode:   "CTN-20261201-0001",
		PartCount: 24,
		Run: &model.ProductionRun{
			Machine: &model.Machine{Code: "IMM-01"},
			ProductionOrder: &model.ProductionOrder{
				OrderNumber: "WO-1001",
				Product:     &model.Product{Name: "Hydraulic Cylinder Cap"},
			},
		},
	}, 2)
	assert.Contains(t, zpl, "^XA")
	assert.Contains(t, zpl, "CTN-20261201-0001")
	assert.Contains(t, zpl, "^PQ2")
}
