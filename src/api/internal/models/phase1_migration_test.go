package models

import (
	"fmt"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type legacyCardSecret struct {
	ID         uint `gorm:"primarykey"`
	ProductID  uint
	SKUID      uint `gorm:"column:sku_id"`
	BatchID    *uint
	Secret     string
	Status     string
	OrderID    *uint
	ReservedAt *time.Time
	UsedAt     *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (legacyCardSecret) TableName() string {
	return "card_secrets"
}

type legacyCardSecretBatch struct {
	ID         uint `gorm:"primarykey"`
	ProductID  uint
	SKUID      uint `gorm:"column:sku_id"`
	BatchNo    string
	Source     string
	TotalCount int
	Note       string
	CreatedBy  *uint
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (legacyCardSecretBatch) TableName() string {
	return "card_secret_batches"
}

func TestPhase1ModelsAutoMigrateWithoutChangingLegacyCardSecretState(t *testing.T) {
	dsn := fmt.Sprintf("file:phase1_models_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}

	if err := db.AutoMigrate(&legacyCardSecret{}, &legacyCardSecretBatch{}); err != nil {
		t.Fatalf("migrate legacy card-secret tables: %v", err)
	}
	legacy := &legacyCardSecret{
		ProductID: 1,
		SKUID:     1,
		Secret:    "sensitive-test-value",
		Status:    CardSecretStatusAvailable,
	}
	if err := db.Create(legacy).Error; err != nil {
		t.Fatalf("create legacy card secret: %v", err)
	}

	if err := db.AutoMigrate(
		&Supplier{},
		&SupplierProductPermission{},
		&StockEvent{},
		&SupplierDailyReset{},
		&AfterSaleTicket{},
		&AfterSaleMessage{},
		&AfterSaleStatusHistory{},
		&AfterSaleAttachment{},
		&InAppNotification{},
		&CardSecret{},
		&CardSecretBatch{},
	); err != nil {
		t.Fatalf("phase 1 auto migrate: %v", err)
	}

	var migrated CardSecret
	if err := db.First(&migrated, legacy.ID).Error; err != nil {
		t.Fatalf("reload legacy card secret: %v", err)
	}
	if migrated.Status != CardSecretStatusAvailable {
		t.Fatalf("legacy fulfillment status changed: %s", migrated.Status)
	}
	if migrated.CardHash != nil || migrated.SupplierID != nil || migrated.ReplacedByCardID != nil || migrated.ReplacementForCardID != nil {
		t.Fatal("phase 1 migration must not infer ownership, hash, or replacement")
	}
	if migrated.SourceType != CardSecretSourceAdmin || migrated.AddedByType != CardSecretActorAdmin {
		t.Fatalf("legacy source audit defaults changed: source=%q added_by=%q", migrated.SourceType, migrated.AddedByType)
	}
	if migrated.AddedByID != nil || migrated.DeletedByID != nil || migrated.DeletedByType != "" {
		t.Fatal("phase 1 migration must not infer actor IDs or deletion actor")
	}
	if migrated.AfterSaleStatus != CardSecretAfterSaleStatusNone {
		t.Fatalf("unexpected after-sale status: %s", migrated.AfterSaleStatus)
	}
	if migrated.ProblemStatus != CardSecretProblemStatusNone {
		t.Fatalf("unexpected problem status: %s", migrated.ProblemStatus)
	}
}
