package models

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type supplierCardSecretBatchBackfillGroup struct {
	SupplierID uint  `gorm:"column:supplier_id"`
	ProductID  uint  `gorm:"column:product_id"`
	SKUID      uint  `gorm:"column:sku_id"`
	Total      int64 `gorm:"column:total"`
}

// ensureSupplierCardSecretBatchMigration makes supplier-added inventory visible in
// the shared admin card-secret batch/list pages without touching deleted rows.
func ensureSupplierCardSecretBatchMigration() error {
	if DB == nil {
		return errors.New("database is not initialized")
	}

	var marker Setting
	if err := DB.First(&marker, "key = ?", supplierCardSecretBatchMigrationKey).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
	} else if migrationDone(marker.ValueJSON) {
		return nil
	}

	var groups []supplierCardSecretBatchBackfillGroup
	if err := DB.Model(&CardSecret{}).
		Select("supplier_id, product_id, sku_id, COUNT(*) AS total").
		Where("source_type = ? AND supplier_id IS NOT NULL AND batch_id IS NULL", CardSecretSourceSupplier).
		Group("supplier_id, product_id, sku_id").
		Order("product_id asc, sku_id asc, supplier_id asc").
		Scan(&groups).Error; err != nil {
		return err
	}

	return DB.Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC()
		for idx, group := range groups {
			if group.SupplierID == 0 || group.ProductID == 0 || group.SKUID == 0 || group.Total <= 0 {
				continue
			}
			supplierID := group.SupplierID
			batch := &CardSecretBatch{
				ProductID:  group.ProductID,
				SKUID:      group.SKUID,
				BatchNo:    generateSupplierBackfillBatchNo(group, idx, now),
				Source:     CardSecretSourceSupplier,
				TotalCount: int(group.Total),
				SupplierID: &supplierID,
				Note:       "Backfilled supplier inventory batch",
				CreatedAt:  now,
				UpdatedAt:  now,
			}
			if err := tx.Create(batch).Error; err != nil {
				return err
			}
			if err := tx.Model(&CardSecret{}).
				Where(
					"source_type = ? AND supplier_id = ? AND product_id = ? AND sku_id = ? AND batch_id IS NULL",
					CardSecretSourceSupplier,
					group.SupplierID,
					group.ProductID,
					group.SKUID,
				).
				Updates(map[string]interface{}{
					"batch_id":   batch.ID,
					"updated_at": now,
				}).Error; err != nil {
				return err
			}
		}

		doneMarker := Setting{
			Key: supplierCardSecretBatchMigrationKey,
			ValueJSON: JSON{
				"done":        true,
				"groups":      len(groups),
				"migrated_at": now.Format(time.RFC3339),
			},
		}
		return tx.Save(&doneMarker).Error
	})
}

func generateSupplierBackfillBatchNo(group supplierCardSecretBatchBackfillGroup, index int, now time.Time) string {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	return fmt.Sprintf(
		"SUPPLIER-BACKFILL-%d-%d-%d-%s-%d",
		group.SupplierID,
		group.ProductID,
		group.SKUID,
		now.Format("20060102150405"),
		index+1,
	)
}
