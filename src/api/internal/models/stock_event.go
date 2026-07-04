package models

import "time"

const (
	StockEventTypeImport      = "import"
	StockEventTypeDelete      = "delete"
	StockEventTypeReserve     = "reserve"
	StockEventTypeRelease     = "release"
	StockEventTypeUse         = "use"
	StockEventTypeMarkProblem = "mark_problem"
	StockEventTypeReplace     = "replace"
	StockEventTypeDailyReset  = "daily_reset"
)

// StockEvent is an immutable audit record. DetailJSON must never contain a raw
// card secret.
type StockEvent struct {
	ID           uint      `gorm:"primarykey" json:"id"`
	SupplierID   *uint     `gorm:"index" json:"supplier_id,omitempty"`
	ProductID    uint      `gorm:"index;not null" json:"product_id"`
	SKUID        uint      `gorm:"column:sku_id;index;not null;default:0" json:"sku_id"`
	CardSecretID *uint     `gorm:"index" json:"card_secret_id,omitempty"`
	BatchID      *uint     `gorm:"index" json:"batch_id,omitempty"`
	EventType    string    `gorm:"type:varchar(40);index;not null" json:"event_type"`
	Quantity     int       `gorm:"not null;default:0" json:"quantity"`
	ActorType    string    `gorm:"type:varchar(32);index;not null" json:"actor_type"`
	ActorID      uint      `gorm:"index;not null;default:0" json:"actor_id"`
	RequestID    string    `gorm:"type:varchar(64);index;not null;default:''" json:"request_id"`
	DetailJSON   JSON      `gorm:"type:json" json:"detail"`
	CreatedAt    time.Time `gorm:"index" json:"created_at"`
}

func (StockEvent) TableName() string {
	return "stock_events"
}

// SupplierDailyReset stores the supplier's acknowledged daily stock snapshot.
type SupplierDailyReset struct {
	ID             uint       `gorm:"primarykey" json:"id"`
	SupplierID     uint       `gorm:"uniqueIndex:idx_supplier_daily_reset;not null" json:"supplier_id"`
	ResetDate      string     `gorm:"type:varchar(10);uniqueIndex:idx_supplier_daily_reset;not null" json:"reset_date"`
	ResetAt        *time.Time `gorm:"index" json:"reset_at,omitempty"`
	OperatorID     *uint      `gorm:"index" json:"operator_id,omitempty"`
	Remark         string     `gorm:"type:text;not null;default:''" json:"remark"`
	AvailableCount int64      `gorm:"not null;default:0" json:"available_count"`
	ImportedCount  int64      `gorm:"not null;default:0" json:"imported_count"`
	UsedCount      int64      `gorm:"not null;default:0" json:"used_count"`
	ProblemCount   int64      `gorm:"not null;default:0" json:"problem_count"`
	SnapshotJSON   JSON       `gorm:"type:json" json:"snapshot"`
	CreatedAt      time.Time  `gorm:"index" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"index" json:"updated_at"`
}

func (SupplierDailyReset) TableName() string {
	return "supplier_daily_resets"
}
