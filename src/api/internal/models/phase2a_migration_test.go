package models

import (
	"fmt"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestPhase2AModelsMigrateIdempotentlyOnSQLite(t *testing.T) {
	dsn := fmt.Sprintf("file:phase2a_models_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}

	for i := 0; i < 2; i++ {
		if err := db.AutoMigrate(
			&Supplier{},
			&SupplierProductPermission{},
			&SupplierDailyReset{},
			&AfterSaleTicket{},
			&AfterSaleMessage{},
			&AfterSaleStatusHistory{},
			&StockEvent{},
			&InAppNotification{},
			&CardSecret{},
			&CardSecretBatch{},
		); err != nil {
			t.Fatalf("phase 2A auto migrate pass %d: %v", i+1, err)
		}
	}

	for _, table := range []string{
		"suppliers",
		"supplier_product_permissions",
		"supplier_daily_resets",
		"after_sale_tickets",
		"after_sale_messages",
		"after_sale_status_histories",
		"stock_events",
		"in_app_notifications",
	} {
		if !db.Migrator().HasTable(table) {
			t.Fatalf("expected table %s", table)
		}
	}

	for _, column := range []string{
		"supplier_id",
		"source_type",
		"card_hash",
		"problem_status",
		"after_sale_status",
		"replaced_by_card_id",
		"replacement_for_card_id",
	} {
		if !db.Migrator().HasColumn(&CardSecret{}, column) {
			t.Fatalf("expected card_secrets.%s", column)
		}
	}
}
