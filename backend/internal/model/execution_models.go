package model

import "time"

type Material struct {
	ID          string    `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	Code        string    `gorm:"column:code;type:varchar(50);uniqueIndex" json:"code"`
	Name        string    `gorm:"column:name;type:varchar(150)" json:"name"`
	Category    string    `gorm:"column:category;type:varchar(50)" json:"category"`
	DensityGcm3 *float64  `gorm:"column:density_gcm3;type:decimal(6,4)" json:"densityGcm3"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"createdAt"`
}

func (Material) TableName() string { return "materials" }

type MaterialLot struct {
	ID             string     `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	MaterialID     string     `gorm:"column:material_id;type:varchar(36)" json:"materialId"`
	LotNumber      string     `gorm:"column:lot_number;type:varchar(100);uniqueIndex" json:"lotNumber"`
	SupplierLot    *string    `gorm:"column:supplier_lot;type:varchar(100)" json:"supplierLot"`
	InitialQtyKg   float64    `gorm:"column:initial_qty_kg;type:decimal(10,2)" json:"initialQtyKg"`
	RemainingQtyKg float64    `gorm:"column:remaining_qty_kg;type:decimal(10,2)" json:"remainingQtyKg"`
	Status         string     `gorm:"column:status;type:varchar(30)" json:"status"`
	ExpirationDate *time.Time `gorm:"column:expiration_date" json:"expirationDate"`
	ReceivedAt     time.Time  `gorm:"column:received_at" json:"receivedAt"`
	Material       *Material  `gorm:"foreignKey:MaterialID;references:ID" json:"material,omitempty"`
}

func (MaterialLot) TableName() string { return "material_lots" }

type RunMaterialConsumption struct {
	ID            string       `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	RunID         string       `gorm:"column:run_id;type:varchar(36)" json:"runId"`
	MaterialLotID string       `gorm:"column:material_lot_id;type:varchar(36)" json:"materialLotId"`
	LoadedByID    string       `gorm:"column:loaded_by_id;type:varchar(36)" json:"loadedById"`
	QuantityKg    float64      `gorm:"column:quantity_kg;type:decimal(10,2)" json:"quantityKg"`
	LoadedAt      time.Time    `gorm:"column:loaded_at" json:"loadedAt"`
	MaterialLot   *MaterialLot `gorm:"foreignKey:MaterialLotID;references:ID" json:"materialLot,omitempty"`
}

func (RunMaterialConsumption) TableName() string { return "run_material_consumptions" }

type InspectionPlan struct {
	ID        string               `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	ProductID string               `gorm:"column:product_id;type:varchar(36)" json:"productId"`
	Name      string               `gorm:"column:name;type:varchar(150)" json:"name"`
	Version   int                  `gorm:"column:version" json:"version"`
	IsActive  bool                 `gorm:"column:is_active" json:"isActive"`
	CreatedAt time.Time            `gorm:"column:created_at" json:"createdAt"`
	Items     []InspectionPlanItem `gorm:"foreignKey:PlanID;references:ID" json:"items,omitempty"`
}

func (InspectionPlan) TableName() string { return "inspection_plans" }

type InspectionPlanItem struct {
	ID              string   `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	PlanID          string   `gorm:"column:plan_id;type:varchar(36)" json:"planId"`
	Sequence        int      `gorm:"column:sequence" json:"sequence"`
	ParameterName   string   `gorm:"column:parameter_name;type:varchar(100)" json:"parameterName"`
	MeasurementType string   `gorm:"column:measurement_type;type:varchar(30)" json:"measurementType"`
	TargetValue     *float64 `gorm:"column:target_value;type:decimal(10,3)" json:"targetValue"`
	UpperTolerance  *float64 `gorm:"column:upper_tolerance;type:decimal(10,3)" json:"upperTolerance"`
	LowerTolerance  *float64 `gorm:"column:lower_tolerance;type:decimal(10,3)" json:"lowerTolerance"`
	InspectionStage string   `gorm:"column:inspection_stage;type:varchar(30)" json:"inspectionStage"`
}

func (InspectionPlanItem) TableName() string { return "inspection_plan_items" }

type QualityCheck struct {
	ID                   string               `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	RunID                *string              `gorm:"column:run_id;type:varchar(36)" json:"runId"`
	OrderOperationStepID *string              `gorm:"column:order_operation_step_id;type:varchar(36)" json:"orderOperationStepId"`
	SerializedUnitID     *string              `gorm:"column:serialized_unit_id;type:varchar(36)" json:"serializedUnitId"`
	InspectorID          string               `gorm:"column:inspector_id;type:varchar(36)" json:"inspectorId"`
	CheckType            string               `gorm:"column:check_type;type:varchar(30)" json:"checkType"`
	Disposition          string               `gorm:"column:disposition;type:varchar(30)" json:"disposition"`
	Notes                *string              `gorm:"column:notes;type:nvarchar(500)" json:"notes"`
	CheckedAt            time.Time            `gorm:"column:checked_at" json:"checkedAt"`
	Samples              []QualityCheckSample `gorm:"foreignKey:QualityCheckID;references:ID" json:"samples,omitempty"`
}

func (QualityCheck) TableName() string { return "quality_checks" }

type QualityCheckSample struct {
	ID             int64    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	QualityCheckID string   `gorm:"column:quality_check_id;type:varchar(36)" json:"qualityCheckId"`
	PlanItemID     string   `gorm:"column:plan_item_id;type:varchar(36)" json:"planItemId"`
	MeasuredValue  *float64 `gorm:"column:measured_value;type:decimal(10,3)" json:"measuredValue"`
	IsPassed       bool     `gorm:"column:is_passed" json:"isPassed"`
}

func (QualityCheckSample) TableName() string { return "quality_check_samples" }

type MoldPmSchedule struct {
	ID               string `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	MoldID           string `gorm:"column:mold_id;type:varchar(36)" json:"moldId"`
	PmLevel          string `gorm:"column:pm_level;type:varchar(50)" json:"pmLevel"`
	IntervalShots    int64  `gorm:"column:interval_shots" json:"intervalShots"`
	LastServicedShot int64  `gorm:"column:last_serviced_shot" json:"lastServicedShot"`
	IsActive         bool   `gorm:"column:is_active" json:"isActive"`
}

func (MoldPmSchedule) TableName() string { return "mold_pm_schedules" }

type MaintenanceWorkOrder struct {
	ID               string     `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	OrderNumber      string     `gorm:"column:order_number;type:varchar(50);uniqueIndex" json:"orderNumber"`
	MoldID           *string    `gorm:"column:mold_id;type:varchar(36)" json:"moldId"`
	ToolingID        *string    `gorm:"column:tooling_id;type:varchar(36)" json:"toolingId"`
	MachineID        *string    `gorm:"column:machine_id;type:varchar(36)" json:"machineId"`
	WorkType         string     `gorm:"column:work_type;type:varchar(30)" json:"workType"`
	Status           string     `gorm:"column:status;type:varchar(30)" json:"status"`
	AssignedTechID   *string    `gorm:"column:assigned_tech_id;type:varchar(36)" json:"assignedTechId"`
	TriggerShots     *int64     `gorm:"column:trigger_shots" json:"triggerShots"`
	ChecklistPayload *string    `gorm:"column:checklist_payload;type:nvarchar(max)" json:"checklistPayload"`
	CreatedAt        time.Time  `gorm:"column:created_at" json:"createdAt"`
	CompletedAt      *time.Time `gorm:"column:completed_at" json:"completedAt"`
}

func (MaintenanceWorkOrder) TableName() string { return "maintenance_work_orders" }

type PackagingUnit struct {
	ID         string         `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	RunID      string         `gorm:"column:run_id;type:varchar(36)" json:"runId"`
	Barcode    string         `gorm:"column:barcode;type:varchar(100);uniqueIndex" json:"barcode"`
	PartCount  int            `gorm:"column:part_count" json:"partCount"`
	PackagerID string         `gorm:"column:packager_id;type:varchar(36)" json:"packagerId"`
	PalletID   *string        `gorm:"column:pallet_id;type:varchar(50)" json:"palletId"`
	PackedAt   time.Time      `gorm:"column:packed_at" json:"packedAt"`
	Run        *ProductionRun `gorm:"foreignKey:RunID;references:ID" json:"run,omitempty"`
}

func (PackagingUnit) TableName() string { return "packaging_units" }

type OrderOperationStep struct {
	ID                   string     `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	ProductionOrderID    string     `gorm:"column:production_order_id;type:varchar(36)" json:"productionOrderId"`
	Sequence             int        `gorm:"column:sequence" json:"sequence"`
	OperationCode        string     `gorm:"column:operation_code;type:varchar(50)" json:"operationCode"`
	OperationName        string     `gorm:"column:operation_name;type:varchar(100)" json:"operationName"`
	StationType          string     `gorm:"column:station_type;type:varchar(50)" json:"stationType"`
	Status               string     `gorm:"column:status;type:varchar(30)" json:"status"`
	StandardCycleTimeSec *int       `gorm:"column:standard_cycle_time_sec" json:"standardCycleTimeSec"`
	RequiresInspection   bool       `gorm:"column:requires_inspection" json:"requiresInspection"`
	ParametersPayload    *string    `gorm:"column:parameters_payload;type:nvarchar(max)" json:"parametersPayload"`
	AssignedMachineID    *string    `gorm:"column:assigned_machine_id;type:varchar(36)" json:"assignedMachineId"`
	QuantityIn           int        `gorm:"column:quantity_in" json:"quantityIn"`
	QuantityPassed       int        `gorm:"column:quantity_passed" json:"quantityPassed"`
	QuantityScrapped     int        `gorm:"column:quantity_scrapped" json:"quantityScrapped"`
	StartedAt            *time.Time `gorm:"column:started_at" json:"startedAt"`
	CompletedAt          *time.Time `gorm:"column:completed_at" json:"completedAt"`
}

func (OrderOperationStep) TableName() string { return "order_operation_steps" }

type SerializedUnit struct {
	ID                string                   `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	ProductionOrderID string                   `gorm:"column:production_order_id;type:varchar(36)" json:"productionOrderId"`
	SerialNumber      string                   `gorm:"column:serial_number;type:varchar(100);uniqueIndex" json:"serialNumber"`
	ChassisNumber     *string                  `gorm:"column:chassis_number;type:varchar(100)" json:"chassisNumber"`
	CurrentStepSeq    int                      `gorm:"column:current_step_seq" json:"currentStepSeq"`
	Status            string                   `gorm:"column:status;type:varchar(30)" json:"status"`
	CreatedAt         time.Time                `gorm:"column:created_at" json:"createdAt"`
	CompletedAt       *time.Time               `gorm:"column:completed_at" json:"completedAt"`
	Components        []UnitGenealogyComponent `gorm:"foreignKey:UnitID;references:ID" json:"components,omitempty"`
}

func (SerializedUnit) TableName() string { return "serialized_units" }

type UnitGenealogyComponent struct {
	ID            string    `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	UnitID        string    `gorm:"column:unit_id;type:varchar(36)" json:"unitId"`
	ComponentType string    `gorm:"column:component_type;type:varchar(50)" json:"componentType"`
	LotOrSerialNo string    `gorm:"column:lot_or_serial_no;type:varchar(100)" json:"lotOrSerialNo"`
	InstalledBy   *string   `gorm:"column:installed_by;type:varchar(100)" json:"installedBy"`
	InstalledAt   time.Time `gorm:"column:installed_at" json:"installedAt"`
}

func (UnitGenealogyComponent) TableName() string { return "unit_genealogy_components" }

type HydraulicTestRecord struct {
	ID                  string    `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	UnitID              string    `gorm:"column:unit_id;type:varchar(36)" json:"unitId"`
	MachineID           string    `gorm:"column:machine_id;type:varchar(36)" json:"machineId"`
	InspectorID         string    `gorm:"column:inspector_id;type:varchar(36)" json:"inspectorId"`
	TestPressureBar     float64   `gorm:"column:test_pressure_bar;type:decimal(8,2)" json:"testPressureBar"`
	HoldingTimeSeconds  int       `gorm:"column:holding_time_seconds" json:"holdingTimeSeconds"`
	PressureDropBar     float64   `gorm:"column:pressure_drop_bar;type:decimal(8,2)" json:"pressureDropBar"`
	ReliefValveCrackBar *float64  `gorm:"column:relief_valve_crack_bar;type:decimal(8,2)" json:"reliefValveCrackBar"`
	ResultStatus        string    `gorm:"column:result_status;type:varchar(20)" json:"resultStatus"`
	Notes               *string   `gorm:"column:notes;type:varchar(500)" json:"notes"`
	TestedAt            time.Time `gorm:"column:tested_at" json:"testedAt"`
}

func (HydraulicTestRecord) TableName() string { return "hydraulic_test_records" }

type MoldChangeover struct {
	ID           string `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	FromMoldID   string `gorm:"column:from_mold_id;type:varchar(36)" json:"fromMoldId"`
	ToMoldID     string `gorm:"column:to_mold_id;type:varchar(36)" json:"toMoldId"`
	SetupMinutes int    `gorm:"column:setup_minutes" json:"setupMinutes"`
	PurgeMinutes int    `gorm:"column:purge_minutes" json:"purgeMinutes"`
}

func (MoldChangeover) TableName() string { return "mold_changeovers" }
