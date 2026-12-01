package masterdata

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"mes/backend/internal/model"
)

var ErrNotFound = errors.New("master-data record not found")

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) ListPlants(ctx context.Context) ([]model.Plant, error) {
	var list []model.Plant
	err := s.db.WithContext(ctx).Order("code ASC").Find(&list).Error
	return list, err
}

func (s *Service) GetPlant(ctx context.Context, id string) (*model.Plant, error) {
	var p model.Plant
	err := s.db.WithContext(ctx).Where("id = ? OR code = ?", id, id).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &p, err
}

func (s *Service) CreatePlant(ctx context.Context, code, name, timezone string) (*model.Plant, error) {
	if timezone == "" {
		timezone = "UTC"
	}
	p := &model.Plant{
		ID:        uuid.NewString(),
		Code:      code,
		Name:      name,
		Timezone:  timezone,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	if err := s.db.WithContext(ctx).Create(p).Error; err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) ListAreas(ctx context.Context, plantID string) ([]model.ProductionArea, error) {
	q := s.db.WithContext(ctx).Order("code ASC")
	if plantID != "" {
		q = q.Where("plant_id = ?", plantID)
	}
	var list []model.ProductionArea
	err := q.Find(&list).Error
	return list, err
}

func (s *Service) GetArea(ctx context.Context, id string) (*model.ProductionArea, error) {
	var a model.ProductionArea
	err := s.db.WithContext(ctx).Where("id = ? OR code = ?", id, id).First(&a).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &a, err
}

func (s *Service) ListMachines(ctx context.Context, areaID string) ([]model.Machine, error) {
	q := s.db.WithContext(ctx).Preload("Area").Preload("CurrentState").Order("code ASC")
	if areaID != "" {
		q = q.Where("area_id = ?", areaID)
	}
	var list []model.Machine
	err := q.Find(&list).Error
	return list, err
}

func (s *Service) GetMachine(ctx context.Context, id string) (*model.Machine, error) {
	var m model.Machine
	err := s.db.WithContext(ctx).Preload("Area").Preload("CurrentState").Where("id = ? OR code = ?", id, id).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &m, err
}

func (s *Service) ListProducts(ctx context.Context) ([]model.Product, error) {
	var list []model.Product
	err := s.db.WithContext(ctx).Order("code ASC").Find(&list).Error
	return list, err
}

func (s *Service) GetProduct(ctx context.Context, id string) (*model.Product, error) {
	var p model.Product
	err := s.db.WithContext(ctx).Where("id = ? OR code = ?", id, id).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &p, err
}

func (s *Service) ListMolds(ctx context.Context) ([]model.Mold, error) {
	var list []model.Mold
	err := s.db.WithContext(ctx).Order("code ASC").Find(&list).Error
	return list, err
}

func (s *Service) GetMold(ctx context.Context, id string) (*model.Mold, error) {
	var m model.Mold
	err := s.db.WithContext(ctx).Where("id = ? OR code = ?", id, id).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &m, err
}

func (s *Service) ListToolings(ctx context.Context, toolingType string) ([]model.Tooling, error) {
	q := s.db.WithContext(ctx).Order("code ASC")
	if toolingType != "" {
		q = q.Where("tooling_type = ?", toolingType)
	}
	var list []model.Tooling
	err := q.Find(&list).Error
	return list, err
}

func (s *Service) GetTooling(ctx context.Context, id string) (*model.Tooling, error) {
	var t model.Tooling
	err := s.db.WithContext(ctx).Where("id = ? OR code = ?", id, id).First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &t, err
}
