package models

import (
	"fmt"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestSupplierCardSecretBatchMigrationBackfillsVisibleSupplierStock(t *testing.T) {
	dsn := fmt.Sprintf("file:supplier_batch_migration_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&Setting{}, &CardSecret{}, &CardSecretBatch{}); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}
	previous := DB
	DB = db
	t.Cleanup(func() { DB = previous })

	supplierID := uint(7)
	now := time.Now().UTC().Add(-time.Hour)
	rows := []CardSecret{
		{
			ProductID:       11,
			SKUID:           22,
			Secret:          "VISIBLE-ONE",
			SupplierID:      &supplierID,
			SourceType:      CardSecretSourceSupplier,
			AddedByType:     CardSecretActorSupplier,
			Status:          CardSecretStatusAvailable,
			ProblemStatus:   CardSecretProblemStatusNone,
			AfterSaleStatus: CardSecretAfterSaleStatusNone,
			CreatedAt:       now,
			UpdatedAt:       now,
		},
		{
			ProductID:       11,
			SKUID:           22,
			Secret:          "VISIBLE-TWO",
			SupplierID:      &supplierID,
			SourceType:      CardSecretSourceSupplier,
			AddedByType:     CardSecretActorSupplier,
			Status:          CardSecretStatusAvailable,
			ProblemStatus:   CardSecretProblemStatusNone,
			AfterSaleStatus: CardSecretAfterSaleStatusNone,
			CreatedAt:       now,
			UpdatedAt:       now,
		},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatalf("seed supplier card secrets: %v", err)
	}
	deleted := CardSecret{
		ProductID:       11,
		SKUID:           22,
		Secret:          "DELETED",
		SupplierID:      &supplierID,
		SourceType:      CardSecretSourceSupplier,
		AddedByType:     CardSecretActorSupplier,
		Status:          CardSecretStatusAvailable,
		ProblemStatus:   CardSecretProblemStatusNone,
		AfterSaleStatus: CardSecretAfterSaleStatusNone,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := db.Create(&deleted).Error; err != nil {
		t.Fatalf("seed deleted supplier card secret: %v", err)
	}
	if err := db.Delete(&deleted).Error; err != nil {
		t.Fatalf("soft delete supplier card secret: %v", err)
	}

	if err := ensureSupplierCardSecretBatchMigration(); err != nil {
		t.Fatalf("supplier batch migration: %v", err)
	}
	if err := ensureSupplierCardSecretBatchMigration(); err != nil {
		t.Fatalf("supplier batch migration should be idempotent: %v", err)
	}

	var batches []CardSecretBatch
	if err := db.Find(&batches).Error; err != nil {
		t.Fatalf("list batches: %v", err)
	}
	if len(batches) != 1 {
		t.Fatalf("batch count = %d, want 1", len(batches))
	}
	if batches[0].SupplierID == nil || *batches[0].SupplierID != supplierID || batches[0].Source != CardSecretSourceSupplier {
		t.Fatalf("backfilled batch ownership/source mismatch: %+v", batches[0])
	}
	if batches[0].TotalCount != 2 {
		t.Fatalf("batch total_count = %d, want 2", batches[0].TotalCount)
	}

	var visible []CardSecret
	if err := db.Where("secret IN ?", []string{"VISIBLE-ONE", "VISIBLE-TWO"}).Find(&visible).Error; err != nil {
		t.Fatalf("load visible cards: %v", err)
	}
	for _, row := range visible {
		if row.BatchID == nil || *row.BatchID != batches[0].ID {
			t.Fatalf("visible card %d batch_id = %+v, want %d", row.ID, row.BatchID, batches[0].ID)
		}
	}

	var deletedAfter CardSecret
	if err := db.Unscoped().First(&deletedAfter, deleted.ID).Error; err != nil {
		t.Fatalf("load deleted card: %v", err)
	}
	if deletedAfter.BatchID != nil {
		t.Fatalf("deleted card should not be backfilled, got batch_id %d", *deletedAfter.BatchID)
	}

	var marker Setting
	if err := db.First(&marker, "key = ?", supplierCardSecretBatchMigrationKey).Error; err != nil {
		t.Fatalf("migration marker missing: %v", err)
	}
	if !migrationDone(marker.ValueJSON) {
		t.Fatalf("migration marker not done: %+v", marker.ValueJSON)
	}
}
