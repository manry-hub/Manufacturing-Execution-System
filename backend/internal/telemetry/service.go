package telemetry

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"mes/backend/internal/model"
)

var ErrMachineNotFound = errors.New("machine not found")

// Repository abstracts SQL Server persistence for testability and transaction safety.
type Repository interface {
	FindMachineByIdentifier(ctx context.Context, identifier string) (*model.Machine, error)
	GetMachineWithSnapshot(ctx context.Context, machineID string) (*model.Machine, error)
	EventExists(ctx context.Context, eventID string) (bool, error)
	FindCurrentState(ctx context.Context, machineID string) (*model.MachineCurrentState, error)
	FindDowntimeReasonByCode(ctx context.Context, code string) (*model.DowntimeReason, error)
	CommitTelemetry(
		ctx context.Context,
		segment *model.MachineTimeSegment,
		state *model.MachineCurrentState,
		eventLog *model.MachineEventLog,
	) error
}

// GormRepository implements Repository using GORM + SQL Server.
type GormRepository struct {
	db *gorm.DB
}

// NewGormRepository creates a GORM-backed telemetry repository.
func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) FindMachineByIdentifier(ctx context.Context, identifier string) (*model.Machine, error) {
	var m model.Machine
	err := r.db.WithContext(ctx).Where("id = ? OR code = ?", identifier, identifier).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrMachineNotFound
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *GormRepository) GetMachineWithSnapshot(ctx context.Context, machineID string) (*model.Machine, error) {
	var m model.Machine
	err := r.db.WithContext(ctx).
		Preload("Area").
		Preload("CurrentState").
		Preload("EventLogs", func(tx *gorm.DB) *gorm.DB {
			return tx.Order("source_timestamp DESC").Limit(10)
		}).
		Where("id = ?", machineID).
		First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrMachineNotFound
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *GormRepository) EventExists(ctx context.Context, eventID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.MachineEventLog{}).Where("event_id = ?", eventID).Count(&count).Error
	return count > 0, err
}

func (r *GormRepository) FindCurrentState(ctx context.Context, machineID string) (*model.MachineCurrentState, error) {
	var st model.MachineCurrentState
	err := r.db.WithContext(ctx).Where("machine_id = ?", machineID).First(&st).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &st, nil
}

func (r *GormRepository) FindDowntimeReasonByCode(ctx context.Context, code string) (*model.DowntimeReason, error) {
	var dr model.DowntimeReason
	err := r.db.WithContext(ctx).Where("code = ?", code).First(&dr).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &dr, nil
}

func (r *GormRepository) CommitTelemetry(
	ctx context.Context,
	segment *model.MachineTimeSegment,
	state *model.MachineCurrentState,
	eventLog *model.MachineEventLog,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if segment != nil {
			if err := tx.Create(segment).Error; err != nil {
				return err
			}
		}
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "machine_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"normalized_status", "raw_status", "current_cycle_time", "last_event_timestamp", "connection_status", "updated_at"}),
		}).Create(state).Error; err != nil {
			return err
		}
		return tx.Create(eventLog).Error
	})
}

// Broadcaster pushes telemetry events directly to native WebSocket clients.
type Broadcaster interface {
	BroadcastTelemetry(event model.NormalizedMachineEvent, internalMachineID string)
}

// FaultHandler handles automated fault side-effects (e.g. Andon ticket creation).
type FaultHandler interface {
	OnFaultEvent(ctx context.Context, event model.NormalizedMachineEvent, machineID string)
}

// IngestionService mirrors NestJS TelemetryIngestionService with thread-safe caches.
type IngestionService struct {
	repo         Repository
	bridge       *Bridge
	broadcaster  Broadcaster
	faultHandler FaultHandler

	mu                    sync.RWMutex
	machineCodeToID       map[string]string
	machineIDToCode       map[string]string
	machineStateStartTime map[string]time.Time
}

// NewIngestionService constructs a TelemetryIngestionService.
func NewIngestionService(repo Repository, bridge *Bridge) *IngestionService {
	return &IngestionService{
		repo:                  repo,
		bridge:                bridge,
		machineCodeToID:       make(map[string]string),
		machineIDToCode:       make(map[string]string),
		machineStateStartTime: make(map[string]time.Time),
	}
}

// SetBroadcaster attaches a native WebSocket broadcaster for direct push without HTTP bridge overhead.
func (s *IngestionService) SetBroadcaster(b Broadcaster) {
	s.broadcaster = b
}

// SetFaultHandler attaches an automated fault handler (e.g. AndonService).
func (s *IngestionService) SetFaultHandler(fh FaultHandler) {
	s.faultHandler = fh
}

// ResolveMachineID resolves machine code or UUID to internal machine ID and code.
func (s *IngestionService) ResolveMachineID(ctx context.Context, identifier string) (string, string, error) {
	s.mu.RLock()
	if id, ok := s.machineCodeToID[identifier]; ok {
		s.mu.RUnlock()
		return id, identifier, nil
	}
	if code, ok := s.machineIDToCode[identifier]; ok {
		s.mu.RUnlock()
		return identifier, code, nil
	}
	s.mu.RUnlock()

	m, err := s.repo.FindMachineByIdentifier(ctx, identifier)
	if err != nil {
		return "", "", fmt.Errorf("machine identifier %q: %w", identifier, err)
	}

	s.mu.Lock()
	s.machineCodeToID[m.Code] = m.ID
	s.machineIDToCode[m.ID] = m.Code
	s.mu.Unlock()

	return m.ID, m.Code, nil
}

// MapStatusToTimeCategory maps normalized status to OEE time segment category.
func MapStatusToTimeCategory(status string) string {
	switch status {
	case model.StatusRunning:
		return "OPERATING"
	case model.StatusSetup:
		return "CHANGEOVER"
	case model.StatusFault:
		return "UNPLANNED_DOWNTIME"
	case model.StatusStopped:
		return "PLANNED_DOWNTIME"
	default:
		return "UNALLOCATED"
	}
}

// IngestEvent processes a single normalized machine event with idempotency, state projection, and time-segment slicing.
func (s *IngestionService) IngestEvent(ctx context.Context, event model.NormalizedMachineEvent) (model.IngestionResult, error) {
	machineID, machineCode, err := s.ResolveMachineID(ctx, event.MachineID)
	if err != nil {
		return model.IngestionResult{}, err
	}

	exists, err := s.repo.EventExists(ctx, event.EventID)
	if err != nil {
		return model.IngestionResult{}, err
	}
	if exists {
		return model.IngestionResult{
			Status:           "DUPLICATE_DROPPED",
			EventID:          event.EventID,
			MachineID:        machineID,
			MachineCode:      machineCode,
			NormalizedStatus: event.NormalizedStatus,
		}, nil
	}

	sourceTS, err := parseTimestamp(event.SourceTimestamp)
	if err != nil {
		sourceTS = time.Now().UTC()
	}
	receivedTS := time.Now().UTC()
	if event.ReceivedTimestamp != nil {
		if parsed, pErr := parseTimestamp(*event.ReceivedTimestamp); pErr == nil {
			receivedTS = parsed
		}
	}

	currentState, err := s.repo.FindCurrentState(ctx, machineID)
	if err != nil {
		return model.IngestionResult{}, err
	}

	var segment *model.MachineTimeSegment
	isTransition := currentState != nil && currentState.NormalizedStatus != event.NormalizedStatus

	s.mu.Lock()
	stateStart, hasStart := s.machineStateStartTime[machineID]
	if isTransition && currentState != nil {
		if !hasStart {
			stateStart = currentState.LastEventTimestamp
		}
		duration := int(math.Max(0, math.Round(sourceTS.Sub(stateStart).Seconds())))
		if duration > 0 {
			var reasonID *string
			if currentState.NormalizedStatus == model.StatusFault && event.Fault != nil && event.Fault.FaultCode != "" {
				s.mu.Unlock()
				reason, rErr := s.repo.FindDowntimeReasonByCode(ctx, event.Fault.FaultCode)
				s.mu.Lock()
				if rErr == nil && reason != nil {
					reasonID = &reason.ID
				}
			}
			segment = &model.MachineTimeSegment{
				MachineID:        machineID,
				Category:         MapStatusToTimeCategory(currentState.NormalizedStatus),
				StartTime:        stateStart,
				EndTime:          sourceTS,
				DurationSeconds:  duration,
				DowntimeReasonID: reasonID,
			}
		}
		s.machineStateStartTime[machineID] = sourceTS
	} else if !hasStart {
		s.machineStateStartTime[machineID] = sourceTS
	}
	s.mu.Unlock()

	var cycleTime *float64
	if event.Metrics != nil && event.Metrics.CycleTimeSeconds != nil {
		cycleTime = event.Metrics.CycleTimeSeconds
	} else if currentState != nil {
		cycleTime = currentState.CurrentCycleTime
	}

	rawStatus := event.RawStatus
	if rawStatus == nil && currentState != nil {
		rawStatus = currentState.RawStatus
	}

	connStatus := "ONLINE"
	if event.EventType == model.EventSourceConnectionChange {
		if event.NormalizedStatus == model.StatusDisconnected {
			connStatus = "OFFLINE"
		}
	} else if currentState != nil && currentState.ConnectionStatus != "" {
		connStatus = currentState.ConnectionStatus
	}

	nextState := &model.MachineCurrentState{
		MachineID:          machineID,
		NormalizedStatus:   event.NormalizedStatus,
		RawStatus:          rawStatus,
		CurrentCycleTime:   cycleTime,
		LastEventTimestamp: sourceTS,
		ConnectionStatus:   connStatus,
		UpdatedAt:          time.Now().UTC(),
	}

	var cycleCounter *int64
	if event.Metrics != nil && event.Metrics.CycleCounter != nil {
		cycleCounter = event.Metrics.CycleCounter
	}
	var faultCode *string
	if event.Fault != nil && event.Fault.FaultCode != "" {
		faultCode = &event.Fault.FaultCode
	}
	isSimulated := true
	if event.IsSimulated != nil {
		isSimulated = *event.IsSimulated
	}
	rawJSONBytes, _ := json.Marshal(event)
	rawJSON := string(rawJSONBytes)

	eventLog := &model.MachineEventLog{
		EventID:           event.EventID,
		MachineID:         machineID,
		EventType:         event.EventType,
		NormalizedStatus:  event.NormalizedStatus,
		SourceTimestamp:   sourceTS,
		ReceivedTimestamp: receivedTS,
		CycleCounter:      cycleCounter,
		FaultCode:         faultCode,
		RawPayload:        &rawJSON,
		IsSimulated:       isSimulated,
	}

	if err := s.repo.CommitTelemetry(ctx, segment, nextState, eventLog); err != nil {
		return model.IngestionResult{}, err
	}

	if s.broadcaster != nil {
		s.broadcaster.BroadcastTelemetry(event, machineID)
	} else if s.bridge != nil {
		s.bridge.Enqueue(model.BroadcastPayload{
			Event:             event,
			InternalMachineID: machineID,
		})
	}
	if s.faultHandler != nil && event.EventType == model.EventFaultStarted {
		s.faultHandler.OnFaultEvent(ctx, event, machineID)
	}

	return model.IngestionResult{
		Status:           "PROCESSED",
		EventID:          event.EventID,
		MachineID:        machineID,
		MachineCode:      machineCode,
		NormalizedStatus: event.NormalizedStatus,
	}, nil
}

// IngestBatch ingests a slice of normalized machine events sequentially in order.
func (s *IngestionService) IngestBatch(ctx context.Context, events []model.NormalizedMachineEvent) ([]model.IngestionResult, error) {
	results := make([]model.IngestionResult, 0, len(events))
	for _, ev := range events {
		res, err := s.IngestEvent(ctx, ev)
		if err != nil {
			return results, err
		}
		results = append(results, res)
	}
	return results, nil
}

// GetMachineSnapshot returns the current machine state and latest 10 events.
func (s *IngestionService) GetMachineSnapshot(ctx context.Context, identifier string) (*model.MachineSnapshot, error) {
	machineID, _, err := s.ResolveMachineID(ctx, identifier)
	if err != nil {
		return nil, err
	}
	m, err := s.repo.GetMachineWithSnapshot(ctx, machineID)
	if err != nil {
		return nil, err
	}

	var area model.AreaSummary
	if m.Area != nil {
		area = model.AreaSummary{
			ID:   m.Area.ID,
			Code: m.Area.Code,
			Name: m.Area.Name,
		}
	}

	var cur *model.CurrentStateSummary
	if m.CurrentState != nil {
		cur = &model.CurrentStateSummary{
			NormalizedStatus:   m.CurrentState.NormalizedStatus,
			RawStatus:          m.CurrentState.RawStatus,
			CurrentCycleTime:   m.CurrentState.CurrentCycleTime,
			LastEventTimestamp: m.CurrentState.LastEventTimestamp,
			ConnectionStatus:   m.CurrentState.ConnectionStatus,
		}
	}

	return &model.MachineSnapshot{
		ID:              m.ID,
		Code:            m.Code,
		Name:            m.Name,
		ClampingTonnage: m.ClampingTonnage,
		IsVirtual:       m.IsVirtual,
		Area:            area,
		CurrentState:    cur,
		RecentEvents:    m.EventLogs,
	}, nil
}

func parseTimestamp(raw string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339Nano, raw); err == nil {
		return t.UTC(), nil
	}
	return time.Parse(time.RFC3339, raw)
}
