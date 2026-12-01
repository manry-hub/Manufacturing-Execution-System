package model

import "time"

// ProductionArea maps to the Prisma-managed `production_areas` table.
type ProductionArea struct {
	ID        string    `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	PlantID   string    `gorm:"column:plant_id;type:varchar(36)" json:"plantId"`
	Code      string    `gorm:"column:code;type:varchar(50)" json:"code"`
	Name      string    `gorm:"column:name;type:varchar(150)" json:"name"`
	CreatedAt time.Time `gorm:"column:created_at" json:"createdAt"`
}

func (ProductionArea) TableName() string {
	return "production_areas"
}

// Machine maps to the Prisma-managed `machines` table.
type Machine struct {
	ID              string    `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	AreaID          string    `gorm:"column:area_id;type:varchar(36)" json:"areaId"`
	Code            string    `gorm:"column:code;type:varchar(50);uniqueIndex" json:"code"`
	Name            string    `gorm:"column:name;type:varchar(150)" json:"name"`
	StationType     string    `gorm:"column:station_type;type:varchar(50)" json:"stationType"`
	PlcIPAddress    *string   `gorm:"column:plc_ip_address;type:varchar(50)" json:"plcIpAddress"`
	PlcPort         *int      `gorm:"column:plc_port" json:"plcPort"`
	PlcProtocol     *string   `gorm:"column:plc_protocol;type:varchar(30)" json:"plcProtocol"`
	PlcDeviceID     *string   `gorm:"column:plc_device_id;type:varchar(100)" json:"plcDeviceId"`
	ClampingTonnage *int      `gorm:"column:clamping_tonnage" json:"clampingTonnage"`
	IsVirtual       bool      `gorm:"column:is_virtual" json:"isVirtual"`
	CreatedAt       time.Time `gorm:"column:created_at" json:"createdAt"`

	Area         *ProductionArea      `gorm:"foreignKey:AreaID;references:ID" json:"area,omitempty"`
	CurrentState *MachineCurrentState `gorm:"foreignKey:MachineID;references:ID" json:"currentState,omitempty"`
	EventLogs    []MachineEventLog    `gorm:"foreignKey:MachineID;references:ID" json:"eventLogs,omitempty"`
}

func (Machine) TableName() string {
	return "machines"
}

// MachineCurrentState maps to the Prisma-managed `machine_current_states` table.
type MachineCurrentState struct {
	MachineID          string    `gorm:"column:machine_id;primaryKey;type:varchar(36)" json:"machineId"`
	NormalizedStatus   string    `gorm:"column:normalized_status;type:varchar(30)" json:"normalizedStatus"`
	RawStatus          *string   `gorm:"column:raw_status;type:varchar(100)" json:"rawStatus"`
	ActiveRunID        *string   `gorm:"column:active_run_id;type:varchar(36)" json:"activeRunId"`
	CurrentCycleTime   *float64  `gorm:"column:current_cycle_time;type:decimal(8,2)" json:"currentCycleTime"`
	LastEventTimestamp time.Time `gorm:"column:last_event_timestamp" json:"lastEventTimestamp"`
	ConnectionStatus   string    `gorm:"column:connection_status;type:varchar(30)" json:"connectionStatus"`
	UpdatedAt          time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
}

func (MachineCurrentState) TableName() string {
	return "machine_current_states"
}

// MachineEventLog maps to the Prisma-managed `machine_event_logs` table.
type MachineEventLog struct {
	ID                int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	EventID           string    `gorm:"column:event_id;type:varchar(64);uniqueIndex" json:"eventId"`
	MachineID         string    `gorm:"column:machine_id;type:varchar(36)" json:"machineId"`
	EventType         string    `gorm:"column:event_type;type:varchar(50)" json:"eventType"`
	NormalizedStatus  string    `gorm:"column:normalized_status;type:varchar(30)" json:"normalizedStatus"`
	SourceTimestamp   time.Time `gorm:"column:source_timestamp" json:"sourceTimestamp"`
	ReceivedTimestamp time.Time `gorm:"column:received_timestamp" json:"receivedTimestamp"`
	CycleCounter      *int64    `gorm:"column:cycle_counter" json:"cycleCounter"`
	FaultCode         *string   `gorm:"column:fault_code;type:varchar(50)" json:"faultCode"`
	RawPayload        *string   `gorm:"column:raw_payload;type:nvarchar(max)" json:"rawPayload"`
	IsSimulated       bool      `gorm:"column:is_simulated" json:"isSimulated"`
}

func (MachineEventLog) TableName() string {
	return "machine_event_logs"
}

// DowntimeReason maps to the Prisma-managed `downtime_reasons` table.
type DowntimeReason struct {
	ID          string `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	Code        string `gorm:"column:code;type:varchar(50);uniqueIndex" json:"code"`
	Category    string `gorm:"column:category;type:varchar(50)" json:"category"`
	Description string `gorm:"column:description;type:varchar(200)" json:"description"`
	IsPlanned   bool   `gorm:"column:is_planned" json:"isPlanned"`
}

func (DowntimeReason) TableName() string {
	return "downtime_reasons"
}

// MachineTimeSegment maps to the Prisma-managed `machine_time_segments` table.
type MachineTimeSegment struct {
	ID               int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	MachineID        string    `gorm:"column:machine_id;type:varchar(36)" json:"machineId"`
	Category         string    `gorm:"column:category;type:varchar(30)" json:"category"`
	StartTime        time.Time `gorm:"column:start_time" json:"startTime"`
	EndTime          time.Time `gorm:"column:end_time" json:"endTime"`
	DurationSeconds  int       `gorm:"column:duration_seconds" json:"durationSeconds"`
	DowntimeReasonID *string   `gorm:"column:downtime_reason_id;type:varchar(36)" json:"downtimeReasonId"`
}

func (MachineTimeSegment) TableName() string {
	return "machine_time_segments"
}
