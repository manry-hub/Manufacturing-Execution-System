package execution

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"mes/backend/internal/model"
	"mes/backend/internal/ws"
)

type PackagingService struct {
	db  *gorm.DB
	hub *ws.Hub
}

func NewPackagingService(db *gorm.DB, hub *ws.Hub) *PackagingService {
	return &PackagingService{db: db, hub: hub}
}

func (s *PackagingService) CreatePackagingUnit(ctx context.Context, runID, barcode string, partCount int, packagerID string, palletID *string) (*model.PackagingUnit, error) {
	if barcode == "" {
		barcode = fmt.Sprintf("CTN-%s-%04d", time.Now().UTC().Format("20060102"), time.Now().Unix()%10000)
	}
	unit := &model.PackagingUnit{
		ID:         uuid.NewString(),
		RunID:      runID,
		Barcode:    barcode,
		PartCount:  partCount,
		PackagerID: packagerID,
		PalletID:   palletID,
		PackedAt:   time.Now().UTC(),
	}
	if err := s.db.WithContext(ctx).Create(unit).Error; err != nil {
		return nil, err
	}
	if s.hub != nil {
		s.hub.BroadcastToRooms([]string{"module:packaging", "plant:all"}, "packaging:unit_created", map[string]any{
			"runId": runID,
			"unit":  unit,
		})
	}
	return unit, nil
}

func (s *PackagingService) ListUnits(ctx context.Context, runID, palletID string) ([]model.PackagingUnit, error) {
	q := s.db.WithContext(ctx).Order("packed_at DESC")
	if runID != "" {
		q = q.Where("run_id = ?", runID)
	}
	if palletID != "" {
		q = q.Where("pallet_id = ?", palletID)
	}
	var list []model.PackagingUnit
	err := q.Find(&list).Error
	return list, err
}

func (s *PackagingService) ReconcileRun(ctx context.Context, runID string) (map[string]any, error) {
	var run model.ProductionRun
	if err := s.db.WithContext(ctx).Where("id = ?", runID).First(&run).Error; err != nil {
		return nil, ErrNotFound
	}
	var units []model.PackagingUnit
	_ = s.db.WithContext(ctx).Where("run_id = ?", runID).Find(&units).Error
	totalPacked := 0
	for _, u := range units {
		totalPacked += u.PartCount
	}
	res := map[string]any{
		"runId":        runID,
		"goodQuantity": run.GoodQuantity,
		"packedCount":  totalPacked,
		"variance":     run.GoodQuantity - totalPacked,
		"cartonCount":  len(units),
	}
	if s.hub != nil {
		s.hub.BroadcastToRooms([]string{"module:packaging", "plant:all"}, "packaging:reconciled", res)
	}
	return res, nil
}

func (s *PackagingService) GenerateCartonZpl(ctx context.Context, barcode string, copies int) (string, error) {
	var unit model.PackagingUnit
	err := s.db.WithContext(ctx).Preload("Run.ProductionOrder.Product").Preload("Run.Machine").Where("barcode = ?", barcode).First(&unit).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return FormatCartonZPL(unit, copies), nil
}

func FormatCartonZPL(unit model.PackagingUnit, copies int) string {
	if copies <= 0 {
		copies = 1
	}
	orderNo, partName, machineCode := "N/A", "N/A", "N/A"
	if unit.Run != nil {
		if unit.Run.Machine != nil {
			machineCode = unit.Run.Machine.Code
		}
		if unit.Run.ProductionOrder != nil {
			orderNo = unit.Run.ProductionOrder.OrderNumber
			if unit.Run.ProductionOrder.Product != nil {
				partName = unit.Run.ProductionOrder.Product.Name
			}
		}
	}
	return fmt.Sprintf("^XA^FO50,50^ADN,36,20^FDOrder: %s^FS^FO50,100^FDPart: %s^FS^FO50,150^FDQty: %d | Machine: %s^FS^FO50,200^BY3^BCN,100,Y,N,N^FD%s^FS^PQ%d^XZ",
		orderNo, partName, unit.PartCount, machineCode, unit.Barcode, copies)
}

func PingAndPrintRawZPL(ip string, port int, zpl string) error {
	if port <= 0 {
		port = 9100
	}
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", ip, port), 2*time.Second)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	_, err = conn.Write([]byte(zpl))
	return err
}
