package andon

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"mes/backend/internal/model"
	"mes/backend/internal/ws"
)

var (
	ErrTicketNotFound   = errors.New("andon ticket not found")
	ErrInvalidTransition = errors.New("invalid andon ticket state transition")
)

type CreateTicketRequest struct {
	MachineID string `json:"machineId" binding:"required"`
	Category  string `json:"category" binding:"required"`
	RootCause string `json:"confirmedRootCause,omitempty"`
}

type ResolveTicketRequest struct {
	ConfirmedRootCause string `json:"confirmedRootCause" binding:"required"`
	CorrectiveAction   string `json:"correctiveAction,omitempty"`
}

type Repository interface {
	FindAll(ctx context.Context, machineID, status, category string) ([]model.AndonTicket, error)
	FindByID(ctx context.Context, id string) (*model.AndonTicket, error)
	FindOpenByMachine(ctx context.Context, machineID string) (*model.AndonTicket, error)
	ResolveMachineID(ctx context.Context, identifier string) (string, error)
	FindDefaultUserID(ctx context.Context) (string, error)
	CountTickets(ctx context.Context) (int64, error)
	Create(ctx context.Context, ticket *model.AndonTicket) error
	Save(ctx context.Context, ticket *model.AndonTicket) error
}

type GormRepository struct {
	db *gorm.DB
}

func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) FindAll(ctx context.Context, machineID, status, category string) ([]model.AndonTicket, error) {
	q := r.db.WithContext(ctx).Preload("Machine").Order("report_time DESC")
	if machineID != "" {
		q = q.Where("machine_id = ?", machineID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if category != "" {
		q = q.Where("category = ?", category)
	}
	var list []model.AndonTicket
	err := q.Find(&list).Error
	return list, err
}

func (r *GormRepository) FindByID(ctx context.Context, id string) (*model.AndonTicket, error) {
	var t model.AndonTicket
	err := r.db.WithContext(ctx).Preload("Machine").Where("id = ?", id).First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrTicketNotFound
	}
	return &t, err
}

func (r *GormRepository) FindOpenByMachine(ctx context.Context, machineID string) (*model.AndonTicket, error) {
	var t model.AndonTicket
	err := r.db.WithContext(ctx).Where("machine_id = ? AND status IN ?", machineID, []string{"OPEN", "ACKNOWLEDGED"}).First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &t, err
}

func (r *GormRepository) ResolveMachineID(ctx context.Context, identifier string) (string, error) {
	var m model.Machine
	err := r.db.WithContext(ctx).Where("id = ? OR code = ?", identifier, identifier).First(&m).Error
	if err != nil {
		return "", err
	}
	return m.ID, nil
}

func (r *GormRepository) FindDefaultUserID(ctx context.Context) (string, error) {
	var id string
	err := r.db.WithContext(ctx).Table("users").Select("id").Limit(1).Scan(&id).Error
	return id, err
}

func (r *GormRepository) CountTickets(ctx context.Context) (int64, error) {
	var cnt int64
	err := r.db.WithContext(ctx).Model(&model.AndonTicket{}).Count(&cnt).Error
	return cnt, err
}

func (r *GormRepository) Create(ctx context.Context, ticket *model.AndonTicket) error {
	return r.db.WithContext(ctx).Create(ticket).Error
}

func (r *GormRepository) Save(ctx context.Context, ticket *model.AndonTicket) error {
	return r.db.WithContext(ctx).Save(ticket).Error
}

type Service struct {
	repo Repository
	hub  *ws.Hub
}

func NewService(repo Repository, hub *ws.Hub) *Service {
	return &Service{repo: repo, hub: hub}
}

func (s *Service) FindAll(ctx context.Context, machineID, status, category string) ([]model.AndonTicket, error) {
	return s.repo.FindAll(ctx, machineID, status, category)
}

func (s *Service) FindOne(ctx context.Context, id string) (*model.AndonTicket, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *Service) CreateTicket(ctx context.Context, req CreateTicketRequest, userID string) (*model.AndonTicket, error) {
	machineID, err := s.repo.ResolveMachineID(ctx, req.MachineID)
	if err != nil {
		return nil, err
	}
	cnt, _ := s.repo.CountTickets(ctx)
	ticketNum := fmt.Sprintf("ANDON-%s-%04d", time.Now().UTC().Format("20060102"), cnt+1)

	var rootCause *string
	if req.RootCause != "" {
		rootCause = &req.RootCause
	}

	t := &model.AndonTicket{
		ID:                 uuid.NewString(),
		TicketNumber:       ticketNum,
		MachineID:          machineID,
		Category:           req.Category,
		Status:             "OPEN",
		ReportedByID:       userID,
		ReportTime:         time.Now().UTC(),
		ConfirmedRootCause: rootCause,
	}
	if err := s.repo.Create(ctx, t); err != nil {
		return nil, err
	}
	if s.hub != nil {
		s.hub.BroadcastToRooms([]string{"plant:all", "module:andon", "machine:" + machineID}, "andon:ticket_created", t)
	}
	return t, nil
}

func (s *Service) AcknowledgeTicket(ctx context.Context, id, userID string) (*model.AndonTicket, error) {
	t, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if t.Status != "OPEN" {
		return nil, fmt.Errorf("%w: cannot acknowledge ticket in status %s", ErrInvalidTransition, t.Status)
	}
	now := time.Now().UTC()
	t.Status = "ACKNOWLEDGED"
	t.AssignedToID = &userID
	t.ResponseTime = &now
	if err := s.repo.Save(ctx, t); err != nil {
		return nil, err
	}
	if s.hub != nil {
		s.hub.BroadcastToRooms([]string{"plant:all", "module:andon", "machine:" + t.MachineID}, "andon:ticket_updated", t)
	}
	return t, nil
}

func (s *Service) ResolveTicket(ctx context.Context, id string, req ResolveTicketRequest) (*model.AndonTicket, error) {
	t, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if t.Status == "RESOLVED" {
		return nil, fmt.Errorf("%w: ticket already resolved", ErrInvalidTransition)
	}
	now := time.Now().UTC()
	t.Status = "RESOLVED"
	t.ResolutionTime = &now
	t.ConfirmedRootCause = &req.ConfirmedRootCause
	if req.CorrectiveAction != "" {
		t.CorrectiveAction = &req.CorrectiveAction
	}
	if err := s.repo.Save(ctx, t); err != nil {
		return nil, err
	}
	if s.hub != nil {
		s.hub.BroadcastToRooms([]string{"plant:all", "module:andon", "machine:" + t.MachineID}, "andon:ticket_resolved", t)
	}
	return t, nil
}

// OnFaultEvent implements telemetry.FaultHandler to auto-create Andon tickets on FAULT_STARTED.
func (s *Service) OnFaultEvent(ctx context.Context, event model.NormalizedMachineEvent, machineID string) {
	if event.EventType != model.EventFaultStarted {
		return
	}
	existing, err := s.repo.FindOpenByMachine(ctx, machineID)
	if err != nil || existing != nil {
		return
	}
	userID, _ := s.repo.FindDefaultUserID(ctx)
	if userID == "" {
		userID = "system"
	}
	cnt, _ := s.repo.CountTickets(ctx)
	ticketNum := fmt.Sprintf("ANDON-%s-%04d", time.Now().UTC().Format("20060102"), cnt+1)

	var cause string
	if event.Fault != nil {
		cause = event.Fault.FaultCode
		if event.Fault.FaultDescription != nil && *event.Fault.FaultDescription != "" {
			cause = *event.Fault.FaultDescription
		}
	}
	var causePtr *string
	if cause != "" {
		causePtr = &cause
	}

	t := &model.AndonTicket{
		ID:                 uuid.NewString(),
		TicketNumber:       ticketNum,
		MachineID:          machineID,
		Category:           "MAINTENANCE",
		Status:             "OPEN",
		ReportedByID:       userID,
		ReportTime:         time.Now().UTC(),
		ConfirmedRootCause: causePtr,
	}
	if err := s.repo.Create(ctx, t); err == nil && s.hub != nil {
		s.hub.BroadcastToRooms([]string{"plant:all", "module:andon", "machine:" + machineID}, "andon:ticket_created", t)
	}
}

func (s *Service) GetParetoAnalytics(ctx context.Context) ([]map[string]any, error) {
	tickets, err := s.repo.FindAll(ctx, "", "", "")
	if err != nil {
		return nil, err
	}
	counts := make(map[string]int)
	for _, t := range tickets {
		key := t.Category
		if t.ConfirmedRootCause != nil && *t.ConfirmedRootCause != "" {
			key = *t.ConfirmedRootCause
		}
		counts[key]++
	}
	type kv struct {
		K string
		V int
	}
	var list []kv
	for k, v := range counts {
		list = append(list, kv{k, v})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].V > list[j].V })

	out := make([]map[string]any, 0, len(list))
	for _, item := range list {
		out = append(out, map[string]any{"category": item.K, "count": item.V})
	}
	return out, nil
}

func (s *Service) GetMttrAnalytics(ctx context.Context) (map[string]any, error) {
	tickets, err := s.repo.FindAll(ctx, "", "RESOLVED", "")
	if err != nil {
		return nil, err
	}
	var totalResp, totalRes float64
	var respCnt, resCnt int
	for _, t := range tickets {
		if t.ResponseTime != nil {
			totalResp += t.ResponseTime.Sub(t.ReportTime).Minutes()
			respCnt++
		}
		if t.ResolutionTime != nil {
			totalRes += t.ResolutionTime.Sub(t.ReportTime).Minutes()
			resCnt++
		}
	}
	mtta := 0.0
	if respCnt > 0 {
		mtta = math.Round((totalResp/float64(respCnt))*10) / 10
	}
	mttr := 0.0
	if resCnt > 0 {
		mttr = math.Round((totalRes/float64(resCnt))*10) / 10
	}
	return map[string]any{
		"resolvedCount": len(tickets),
		"mttaMinutes":   mtta,
		"mttrMinutes":   mttr,
	}, nil
}
