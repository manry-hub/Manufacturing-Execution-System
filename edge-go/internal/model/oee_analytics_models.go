package model

import "time"

type Product struct {
	ID                string  `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	Code              string  `gorm:"column:code;type:varchar(50)" json:"code"`
	Name              string  `gorm:"column:name;type:varchar(150)" json:"name"`
	StandardCycleTime float64 `gorm:"column:standard_cycle_time;type:decimal(8,2)" json:"standardCycleTime"`
}

func (Product) TableName() string { return "products" }

type Mold struct {
	ID          string `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	Code        string `gorm:"column:code;type:varchar(50)" json:"code"`
	Name        string `gorm:"column:name;type:varchar(150)" json:"name"`
	CavityCount int    `gorm:"column:cavity_count" json:"cavityCount"`
}

func (Mold) TableName() string { return "molds" }

type MoldProductCompatibility struct {
	ID             string  `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	MoldID         string  `gorm:"column:mold_id;type:varchar(36)" json:"moldId"`
	ProductID      string  `gorm:"column:product_id;type:varchar(36)" json:"productId"`
	IdealCycleTime float64 `gorm:"column:ideal_cycle_time;type:decimal(8,2)" json:"idealCycleTime"`
}

func (MoldProductCompatibility) TableName() string { return "mold_product_compatibilities" }

type ProductionOrder struct {
	ID          string   `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	OrderNumber string   `gorm:"column:order_number;type:varchar(50)" json:"orderNumber"`
	ProductID   string   `gorm:"column:product_id;type:varchar(36)" json:"productId"`
	Product     *Product `gorm:"foreignKey:ProductID;references:ID" json:"product,omitempty"`
}

func (ProductionOrder) TableName() string { return "production_orders" }

type ProductionRun struct {
	ID                string           `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	ProductionOrderID string           `gorm:"column:production_order_id;type:varchar(36)" json:"productionOrderId"`
	MachineID         string           `gorm:"column:machine_id;type:varchar(36)" json:"machineId"`
	MoldID            *string          `gorm:"column:mold_id;type:varchar(36)" json:"moldId"`
	StartTime         time.Time        `gorm:"column:start_time" json:"startTime"`
	EndTime           *time.Time       `gorm:"column:end_time" json:"endTime"`
	TotalShots        int              `gorm:"column:total_shots" json:"totalShots"`
	GoodQuantity      int              `gorm:"column:good_quantity" json:"goodQuantity"`
	RejectQuantity    int              `gorm:"column:reject_quantity" json:"rejectQuantity"`
	ProductionOrder   *ProductionOrder `gorm:"foreignKey:ProductionOrderID;references:ID" json:"productionOrder,omitempty"`
	Mold              *Mold            `gorm:"foreignKey:MoldID;references:ID" json:"mold,omitempty"`
	Machine           *Machine         `gorm:"foreignKey:MachineID;references:ID" json:"machine,omitempty"`
}

func (ProductionRun) TableName() string { return "production_runs" }

type OeeResult struct {
	ID                string    `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	MachineID         string    `gorm:"column:machine_id;type:varchar(36)" json:"machineId"`
	RunID             *string   `gorm:"column:run_id;type:varchar(36)" json:"runId"`
	CalculationWindow string    `gorm:"column:calculation_window;type:varchar(20)" json:"calculationWindow"`
	Availability      float64   `gorm:"column:availability;type:decimal(5,4)" json:"availability"`
	Performance       float64   `gorm:"column:performance;type:decimal(5,4)" json:"performance"`
	Quality           float64   `gorm:"column:quality;type:decimal(5,4)" json:"quality"`
	OEE               float64   `gorm:"column:oee;type:decimal(5,4)" json:"oee"`
	Timestamp         time.Time `gorm:"column:timestamp" json:"timestamp"`
}

func (OeeResult) TableName() string { return "oee_results" }

type AndonTicket struct {
	ID          string    `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	MachineID   string    `gorm:"column:machine_id;type:varchar(36)" json:"machineId"`
	ReasonCode  string    `gorm:"column:reason_code;type:varchar(50)" json:"reasonCode"`
	Category    string    `gorm:"column:category;type:varchar(50)" json:"category"`
	Severity    string    `gorm:"column:severity;type:varchar(30)" json:"severity"`
	Status      string    `gorm:"column:status;type:varchar(30)" json:"status"`
	Title       string    `gorm:"column:title;type:varchar(200)" json:"title"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"createdAt"`
	ResolvedAt  *time.Time `gorm:"column:resolved_at" json:"resolvedAt"`
}

func (AndonTicket) TableName() string { return "andon_tickets" }
