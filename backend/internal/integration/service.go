package integration

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"mes/backend/internal/execution"
	"mes/backend/internal/model"
)

var ErrNotFound = errors.New("integration record not found")

type RecipeMaster struct {
	ID                   string    `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	RecipeCode           string    `gorm:"column:recipe_code;type:varchar(100);uniqueIndex" json:"recipeCode"`
	ProductID            string    `gorm:"column:product_id;type:varchar(36)" json:"productId"`
	MoldID               string    `gorm:"column:mold_id;type:varchar(36)" json:"moldId"`
	Revision             string    `gorm:"column:revision;type:varchar(30)" json:"revision"`
	Status               string    `gorm:"column:status;type:varchar(30)" json:"status"`
	BarrelTempZones      string    `gorm:"column:barrel_temp_zones;type:nvarchar(500)" json:"barrelTempZones"`
	TempTolerance        float64   `gorm:"column:temp_tolerance;type:decimal(4,1)" json:"tempTolerance"`
	InjectionPressureBar float64   `gorm:"column:injection_pressure_bar;type:decimal(8,2)" json:"injectionPressureBar"`
	HoldingPressureBar   float64   `gorm:"column:holding_pressure_bar;type:decimal(8,2)" json:"holdingPressureBar"`
	HoldingTimeSec       float64   `gorm:"column:holding_time_sec;type:decimal(6,2)" json:"holdingTimeSec"`
	CoolingTimeSec       float64   `gorm:"column:cooling_time_sec;type:decimal(6,2)" json:"coolingTimeSec"`
	CushionLimitMm       float64   `gorm:"column:cushion_limit_mm;type:decimal(6,2)" json:"cushionLimitMm"`
	CushionToleranceMm   float64   `gorm:"column:cushion_tolerance_mm;type:decimal(4,2)" json:"cushionToleranceMm"`
	ClampingTonnage      int       `gorm:"column:clamping_tonnage" json:"clampingTonnage"`
	ResinGrade           string    `gorm:"column:resin_grade;type:varchar(100)" json:"resinGrade"`
	MasterbatchGrade     *string   `gorm:"column:masterbatch_grade;type:varchar(100)" json:"masterbatchGrade"`
	MasterbatchRatio     *float64  `gorm:"column:masterbatch_ratio;type:decimal(5,2)" json:"masterbatchRatio"`
	RegrindAllowedPct    float64   `gorm:"column:regrind_allowed_pct;type:decimal(5,2)" json:"regrindAllowedPct"`
	CadInstructionURL    *string   `gorm:"column:cad_instruction_url;type:varchar(500)" json:"cadInstructionUrl"`
	PlmApprovedAt        time.Time `gorm:"column:plm_approved_at" json:"plmApprovedAt"`
	CreatedAt            time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt            time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
}

func (RecipeMaster) TableName() string { return "recipe_masters" }

type WebhookConfig struct {
	ID          string    `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	SystemName  string    `gorm:"column:system_name;type:varchar(50);uniqueIndex" json:"systemName"`
	TargetURL   string    `gorm:"column:target_url;type:varchar(500)" json:"targetUrl"`
	SecretToken string    `gorm:"column:secret_token;type:varchar(255)" json:"secretToken"`
	IsActive    bool      `gorm:"column:is_active" json:"isActive"`
	Events      string    `gorm:"column:events;type:varchar(500)" json:"events"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
}

func (WebhookConfig) TableName() string { return "integration_webhook_configs" }

type Service struct {
	db     *gorm.DB
	client *http.Client
}

func NewService(db *gorm.DB) *Service {
	return &Service{
		db:     db,
		client: &http.Client{Timeout: 5 * time.Second},
	}
}

// SignWebhookPayload computes the HMAC-SHA256 hex signature for outbound webhooks.
func SignWebhookPayload(secret string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

func (s *Service) IngestErpWorkOrder(ctx context.Context, orderNumber, productID string, targetQty int, plannedStart time.Time) (*execution.ProductionOrderRow, error) {
	if orderNumber == "" {
		orderNumber = fmt.Sprintf("ERP-WO-%d", time.Now().Unix())
	}
	o := &execution.ProductionOrderRow{
		ID:               uuid.NewString(),
		OrderNumber:      orderNumber,
		ProductID:        productID,
		TargetQuantity:   targetQty,
		Status:           "PLANNED",
		PlannedStartTime: plannedStart,
		Priority:         2,
		CreatedAt:        time.Now().UTC(),
	}
	if err := s.db.WithContext(ctx).Create(o).Error; err != nil {
		return nil, err
	}
	return o, nil
}

func (s *Service) ListErpOrders(ctx context.Context) ([]execution.ProductionOrderRow, error) {
	var list []execution.ProductionOrderRow
	err := s.db.WithContext(ctx).Preload("Product").Order("created_at DESC").Limit(100).Find(&list).Error
	return list, err
}

func (s *Service) UpdateOrderByRef(ctx context.Context, ref string, updates map[string]any) (*execution.ProductionOrderRow, error) {
	var o execution.ProductionOrderRow
	if err := s.db.WithContext(ctx).Where("external_order_ref = ? OR erp_work_order_ref = ? OR order_number = ?", ref, ref, ref).First(&o).Error; err != nil {
		return nil, ErrNotFound
	}
	if err := s.db.WithContext(ctx).Model(&o).Updates(updates).Error; err != nil {
		return nil, err
	}
	return &o, nil
}

func (s *Service) CancelOrderByRef(ctx context.Context, ref string) (*execution.ProductionOrderRow, error) {
	return s.UpdateOrderByRef(ctx, ref, map[string]any{"status": "CANCELLED"})
}

func (s *Service) GetPlantCapabilities(ctx context.Context) (map[string]any, error) {
	var machines []model.Machine
	var molds []model.Mold
	var changeovers []model.MoldChangeover
	_ = s.db.WithContext(ctx).Find(&machines).Error
	_ = s.db.WithContext(ctx).Find(&molds).Error
	_ = s.db.WithContext(ctx).Find(&changeovers).Error
	return map[string]any{
		"machines":    machines,
		"molds":       molds,
		"changeovers": changeovers,
	}, nil
}

func (s *Service) GetWebhookConfig(ctx context.Context) (*WebhookConfig, error) {
	var cfg WebhookConfig
	err := s.db.WithContext(ctx).Where("system_name = ?", "PPSS").First(&cfg).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &WebhookConfig{SystemName: "PPSS", IsActive: false}, nil
	}
	return &cfg, err
}

func (s *Service) UpsertWebhookConfig(ctx context.Context, targetURL, secretToken, events string, isActive bool) (*WebhookConfig, error) {
	if events == "" {
		events = "order.scheduled,order.released,run.started,run.progress,run.completed,machine.down"
	}
	cfg := &WebhookConfig{
		ID:          uuid.NewString(),
		SystemName:  "PPSS",
		TargetURL:   targetURL,
		SecretToken: secretToken,
		IsActive:    isActive,
		Events:      events,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
	err := s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "system_name"}},
		DoUpdates: clause.AssignmentColumns([]string{"target_url", "secret_token", "is_active", "events", "updated_at"}),
	}).Create(cfg).Error
	return cfg, err
}

func (s *Service) DispatchWebhook(ctx context.Context, event string, data any) bool {
	cfg, err := s.GetWebhookConfig(ctx)
	if err != nil || !cfg.IsActive || cfg.TargetURL == "" {
		return false
	}
	body, err := json.Marshal(map[string]any{
		"event":     event,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"data":      data,
	})
	if err != nil {
		return false
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.TargetURL, bytes.NewReader(body))
	if err != nil {
		return false
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-MES-Signature", SignWebhookPayload(cfg.SecretToken, body))
	resp, err := s.client.Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}

func (s *Service) ListRecipes(ctx context.Context) ([]RecipeMaster, error) {
	var list []RecipeMaster
	err := s.db.WithContext(ctx).Order("created_at DESC").Find(&list).Error
	return list, err
}

func (s *Service) SyncRecipe(ctx context.Context, rec RecipeMaster) (*RecipeMaster, error) {
	if rec.ID == "" {
		rec.ID = uuid.NewString()
	}
	if rec.Revision == "" {
		rec.Revision = "REV-A"
	}
	if rec.Status == "" {
		rec.Status = "APPROVED"
	}
	rec.PlmApprovedAt = time.Now().UTC()
	rec.UpdatedAt = time.Now().UTC()

	err := s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "recipe_code"}},
		DoUpdates: clause.AssignmentColumns([]string{"barrel_temp_zones", "injection_pressure_bar", "holding_pressure_bar", "holding_time_sec", "cooling_time_sec", "cushion_limit_mm", "clamping_tonnage", "status", "updated_at"}),
	}).Create(&rec).Error
	return &rec, err
}

func (s *Service) GetRecipe(ctx context.Context, productID, moldID string) (*RecipeMaster, error) {
	var r RecipeMaster
	err := s.db.WithContext(ctx).Where("product_id = ? AND mold_id = ? AND status = ?", productID, moldID, "APPROVED").Order("plm_approved_at DESC").First(&r).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &r, err
}

func (s *Service) ProcessQmsQcRelease(ctx context.Context, runID, disposition, inspector, notes string) (map[string]any, error) {
	if disposition == "" {
		disposition = "RELEASED"
	}
	newStatus := "SETUP"
	if disposition == "RELEASED" {
		newStatus = "ACTIVE"
	}
	res := s.db.WithContext(ctx).Model(&model.ProductionRun{}).Where("id = ?", runID).Update("status", newStatus)
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return map[string]any{
		"runId":       runID,
		"disposition": disposition,
		"runStatus":   newStatus,
		"inspector":   inspector,
		"notes":       notes,
	}, nil
}

func (s *Service) ListServiceAccounts(ctx context.Context) ([]model.ServiceAccount, error) {
	var list []model.ServiceAccount
	err := s.db.WithContext(ctx).Order("name ASC").Find(&list).Error
	return list, err
}
