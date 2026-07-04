package models

import (
	"time"

	"gorm.io/gorm"
)

const (
	CardSecretStatusAvailable = "available"
	CardSecretStatusReserved  = "reserved"
	CardSecretStatusUsed      = "used"

	CardSecretSourceAdmin    = "admin"
	CardSecretSourceSupplier = "supplier"

	CardSecretActorAdmin    = "admin"
	CardSecretActorSupplier = "supplier"

	CardSecretProblemStatusNone      = "none"
	CardSecretProblemStatusReported  = "reported"
	CardSecretProblemStatusConfirmed = "confirmed"
	CardSecretProblemStatusRejected  = "rejected"

	CardSecretAfterSaleStatusNone      = "none"
	CardSecretAfterSaleStatusReported  = "reported"
	CardSecretAfterSaleStatusConfirmed = "confirmed"
	CardSecretAfterSaleStatusReplaced  = "replaced"
)

// CardSecret stores inventory used by automatic fulfillment.
type CardSecret struct {
	ID                   uint           `gorm:"primarykey" json:"id"`
	ProductID            uint           `gorm:"not null;index:idx_card_secret_reserve" json:"product_id"`
	SKUID                uint           `gorm:"column:sku_id;not null;default:0;index:idx_card_secret_reserve" json:"sku_id"`
	BatchID              *uint          `gorm:"index" json:"batch_id,omitempty"`
	Secret               string         `gorm:"type:text;not null" json:"secret"`
	CardHash             *string        `gorm:"type:varchar(128);index" json:"-"`
	SupplierID           *uint          `gorm:"index" json:"supplier_id,omitempty"`
	SourceType           string         `gorm:"type:varchar(32);index;not null;default:'admin'" json:"source_type"`
	AddedByType          string         `gorm:"type:varchar(32);index;not null;default:'admin'" json:"added_by_type"`
	AddedByID            *uint          `gorm:"index" json:"added_by_id,omitempty"`
	DeletedByType        string         `gorm:"type:varchar(32);index;not null;default:''" json:"deleted_by_type,omitempty"`
	DeletedByID          *uint          `gorm:"index" json:"deleted_by_id,omitempty"`
	Status               string         `gorm:"not null;index:idx_card_secret_reserve" json:"status"`
	ProblemStatus        string         `gorm:"type:varchar(32);index;not null;default:'none'" json:"problem_status"`
	AfterSaleStatus      string         `gorm:"type:varchar(32);index;not null;default:'none'" json:"after_sale_status"`
	ReplacedByCardID     *uint          `gorm:"index" json:"replaced_by_card_id,omitempty"`
	ReplacementForCardID *uint          `gorm:"index" json:"replacement_for_card_id,omitempty"`
	OrderID              *uint          `gorm:"index" json:"order_id,omitempty"`
	ReservedAt           *time.Time     `gorm:"index" json:"reserved_at"`
	UsedAt               *time.Time     `gorm:"index" json:"used_at"`
	CreatedAt            time.Time      `gorm:"index" json:"created_at"`
	UpdatedAt            time.Time      `gorm:"index" json:"updated_at"`
	DeletedAt            gorm.DeletedAt `gorm:"index" json:"-"`

	Batch *CardSecretBatch `gorm:"foreignKey:BatchID" json:"batch,omitempty"`
}

func (CardSecret) TableName() string {
	return "card_secrets"
}
