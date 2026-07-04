package service

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/models"
	"github.com/dujiao-next/internal/repository"

	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type supplierStockTestEnv struct {
	db           *gorm.DB
	svc          *SupplierStockService
	supplierRepo repository.SupplierRepository
	cardRepo     repository.CardSecretRepository
	eventRepo    repository.StockEventRepository
}

func setupSupplierStockServiceTest(t *testing.T, enabled bool) supplierStockTestEnv {
	t.Helper()
	dsn := fmt.Sprintf("file:supplier_stock_service_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&models.Category{},
		&models.Product{},
		&models.ProductSKU{},
		&models.Supplier{},
		&models.SupplierProductPermission{},
		&models.CardSecret{},
		&models.CardSecretBatch{},
		&models.StockEvent{},
		&models.SupplierDailyReset{},
	); err != nil {
		t.Fatalf("auto migrate supplier stock tables: %v", err)
	}
	category := models.Category{
		Slug:     "supplier-stock-category",
		NameJSON: models.JSON{"zh-CN": "supplier stock"},
		IsActive: true,
	}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("seed category: %v", err)
	}
	cfg := &config.Config{
		Features: config.FeatureConfig{
			SupplierPortalEnabled: enabled,
		},
	}
	supplierRepo := repository.NewSupplierRepository(db)
	productRepo := repository.NewProductRepository(db)
	productSKURepo := repository.NewProductSKURepository(db)
	cardRepo := repository.NewCardSecretRepository(db)
	batchRepo := repository.NewCardSecretBatchRepository(db)
	eventRepo := repository.NewStockEventRepository(db)
	resetRepo := repository.NewSupplierDailyResetRepository(db)
	return supplierStockTestEnv{
		db:           db,
		svc:          NewSupplierStockService(cfg, supplierRepo, productRepo, productSKURepo, cardRepo, batchRepo, eventRepo, resetRepo),
		supplierRepo: supplierRepo,
		cardRepo:     cardRepo,
		eventRepo:    eventRepo,
	}
}

func TestSupplierStockAddSingleWritesSupplierFieldsAndEvent(t *testing.T) {
	env := setupSupplierStockServiceTest(t, true)
	supplier := seedStockSupplier(t, env.db, "stock_add_single", models.SupplierStatusActive)
	product := seedStockProduct(t, env.db, "stock-add-single", true)
	grantStockPermission(t, env.supplierRepo, supplier.ID, product.ID, stockPermission{canAdd: true, canViewDetail: true})

	result, err := env.svc.AddStock(SupplierAddStockInput{
		SupplierID: supplier.ID,
		ProductID:  product.ID,
		Secret:     " alpha-one ",
	})
	if err != nil {
		t.Fatalf("add single stock: %v", err)
	}
	if result.Created != 1 || len(result.Cards) != 1 {
		t.Fatalf("created = %d cards=%d, want 1", result.Created, len(result.Cards))
	}
	card := result.Cards[0]
	if card.SupplierID == nil || *card.SupplierID != supplier.ID {
		t.Fatalf("supplier id not written")
	}
	if card.SourceType != models.CardSecretSourceSupplier || card.AddedByType != models.CardSecretActorSupplier {
		t.Fatalf("supplier source/actor not written: source=%q actor=%q", card.SourceType, card.AddedByType)
	}
	if card.CardHash == nil || *card.CardHash == "" {
		t.Fatalf("card hash was not generated")
	}
	if card.BatchID == nil || *card.BatchID == 0 {
		t.Fatalf("supplier card batch id was not written")
	}
	events := listStockEvents(t, env.eventRepo, supplier.ID, models.StockEventTypeImport)
	if len(events) != 1 || events[0].CardSecretID == nil || *events[0].CardSecretID != card.ID {
		t.Fatalf("import stock event not written correctly: %#v", events)
	}
}

func TestSupplierStockAddAppearsInAdminCardSecretInventory(t *testing.T) {
	env := setupSupplierStockServiceTest(t, true)
	supplier := seedStockSupplier(t, env.db, "stock_admin_visible", models.SupplierStatusActive)
	product := seedStockProduct(t, env.db, "stock-admin-visible", true)
	grantStockPermission(t, env.supplierRepo, supplier.ID, product.ID, stockPermission{canAdd: true, canViewDetail: true})

	added := addStockForTest(t, env.svc, supplier.ID, product.ID, "admin-visible-one")
	if added.BatchID == nil {
		t.Fatalf("supplier-created card should have batch_id")
	}

	adminSvc := NewCardSecretService(
		env.cardRepo,
		repository.NewCardSecretBatchRepository(env.db),
		repository.NewProductRepository(env.db),
		repository.NewProductSKURepository(env.db),
	)
	stats, err := adminSvc.GetStats(product.ID, 0)
	if err != nil {
		t.Fatalf("admin stats after supplier stock: %v", err)
	}
	if stats.Total != 1 || stats.Available != 1 {
		t.Fatalf("admin stats total/available = %d/%d, want 1/1", stats.Total, stats.Available)
	}

	batches, total, err := adminSvc.ListBatches(product.ID, 0, 1, 20)
	if err != nil {
		t.Fatalf("admin batches after supplier stock: %v", err)
	}
	if total != 1 || len(batches) != 1 {
		t.Fatalf("admin batches total/len = %d/%d, want 1/1", total, len(batches))
	}
	if batches[0].ID != *added.BatchID || batches[0].AvailableCount != 1 || batches[0].TotalCount != 1 {
		t.Fatalf("supplier batch summary mismatch: %+v card batch=%d", batches[0], *added.BatchID)
	}

	rows, rowTotal, err := adminSvc.ListCardSecrets(ListCardSecretInput{
		ProductID: product.ID,
		BatchID:   *added.BatchID,
		Page:      1,
		PageSize:  20,
	})
	if err != nil {
		t.Fatalf("admin list cards by supplier batch: %v", err)
	}
	if rowTotal != 1 || len(rows) != 1 || rows[0].ID != added.ID {
		t.Fatalf("admin list by batch rows=%+v total=%d, want card %d", rows, rowTotal, added.ID)
	}
}

func TestSupplierStockAddBatchIgnoresBlankLines(t *testing.T) {
	env := setupSupplierStockServiceTest(t, true)
	supplier := seedStockSupplier(t, env.db, "stock_add_batch", models.SupplierStatusActive)
	product := seedStockProduct(t, env.db, "stock-add-batch", true)
	grantStockPermission(t, env.supplierRepo, supplier.ID, product.ID, stockPermission{canAdd: true, canViewDetail: true})

	result, err := env.svc.AddStock(SupplierAddStockInput{
		SupplierID: supplier.ID,
		ProductID:  product.ID,
		Secrets: []string{
			"\n batch-one \n\n batch-two \r\n",
			"batch-three",
		},
	})
	if err != nil {
		t.Fatalf("add batch stock: %v", err)
	}
	if result.Created != 3 {
		t.Fatalf("created = %d, want 3", result.Created)
	}
	if events := listStockEvents(t, env.eventRepo, supplier.ID, models.StockEventTypeImport); len(events) != 3 {
		t.Fatalf("import events = %d, want 3", len(events))
	}
}

func TestSupplierStockRejectsDuplicateExistingHash(t *testing.T) {
	env := setupSupplierStockServiceTest(t, true)
	supplier := seedStockSupplier(t, env.db, "stock_dup_existing", models.SupplierStatusActive)
	product := seedStockProduct(t, env.db, "stock-dup-existing", true)
	grantStockPermission(t, env.supplierRepo, supplier.ID, product.ID, stockPermission{canAdd: true})

	if _, err := env.svc.AddStock(SupplierAddStockInput{SupplierID: supplier.ID, ProductID: product.ID, Secret: "duplicate-one"}); err != nil {
		t.Fatalf("seed duplicate stock: %v", err)
	}
	if _, err := env.svc.AddStock(SupplierAddStockInput{SupplierID: supplier.ID, ProductID: product.ID, Secret: " duplicate-one "}); !errors.Is(err, ErrCardSecretDuplicate) {
		t.Fatalf("duplicate existing err = %v, want ErrCardSecretDuplicate", err)
	}
}

func TestSupplierStockRejectsDuplicateRowsInSameBatch(t *testing.T) {
	env := setupSupplierStockServiceTest(t, true)
	supplier := seedStockSupplier(t, env.db, "stock_dup_batch", models.SupplierStatusActive)
	product := seedStockProduct(t, env.db, "stock-dup-batch", true)
	grantStockPermission(t, env.supplierRepo, supplier.ID, product.ID, stockPermission{canAdd: true})

	_, err := env.svc.AddStock(SupplierAddStockInput{
		SupplierID: supplier.ID,
		ProductID:  product.ID,
		Secrets:    []string{"batch-dup\n batch-dup "},
	})
	if !errors.Is(err, ErrCardSecretDuplicate) {
		t.Fatalf("duplicate batch err = %v, want ErrCardSecretDuplicate", err)
	}
}

func TestSupplierStockAddRequiresAuthorizedProductAndCanAddPermission(t *testing.T) {
	env := setupSupplierStockServiceTest(t, true)
	supplier := seedStockSupplier(t, env.db, "stock_add_auth", models.SupplierStatusActive)
	authorized := seedStockProduct(t, env.db, "stock-add-authorized", true)
	unauthorized := seedStockProduct(t, env.db, "stock-add-unauthorized", true)
	grantStockPermission(t, env.supplierRepo, supplier.ID, authorized.ID, stockPermission{canAdd: false})

	if _, err := env.svc.AddStock(SupplierAddStockInput{SupplierID: supplier.ID, ProductID: unauthorized.ID, Secret: "auth-one"}); !errors.Is(err, ErrSupplierProductNotAuthorized) {
		t.Fatalf("unauthorized product err = %v, want ErrSupplierProductNotAuthorized", err)
	}
	if _, err := env.svc.AddStock(SupplierAddStockInput{SupplierID: supplier.ID, ProductID: authorized.ID, Secret: "auth-two"}); !errors.Is(err, ErrSupplierPermissionDenied) {
		t.Fatalf("can_add=false err = %v, want ErrSupplierPermissionDenied", err)
	}
}

func TestSupplierStockAddRejectsInactiveSupplierAndProduct(t *testing.T) {
	env := setupSupplierStockServiceTest(t, true)
	pending := seedStockSupplier(t, env.db, "stock_pending", models.SupplierStatusPendingReview)
	active := seedStockSupplier(t, env.db, "stock_inactive_product", models.SupplierStatusActive)
	product := seedStockProduct(t, env.db, "stock-inactive-product", false)
	grantStockPermission(t, env.supplierRepo, pending.ID, product.ID, stockPermission{canAdd: true})
	grantStockPermission(t, env.supplierRepo, active.ID, product.ID, stockPermission{canAdd: true})

	if _, err := env.svc.AddStock(SupplierAddStockInput{SupplierID: pending.ID, ProductID: product.ID, Secret: "pending-one"}); !errors.Is(err, ErrSupplierNotActive) {
		t.Fatalf("pending supplier err = %v, want ErrSupplierNotActive", err)
	}
	if _, err := env.svc.AddStock(SupplierAddStockInput{SupplierID: active.ID, ProductID: product.ID, Secret: "inactive-product-one"}); !errors.Is(err, ErrProductNotAvailable) {
		t.Fatalf("inactive product err = %v, want ErrProductNotAvailable", err)
	}
}

func TestSupplierStockListIsIsolatedBySupplier(t *testing.T) {
	env := setupSupplierStockServiceTest(t, true)
	product := seedStockProduct(t, env.db, "stock-list-isolated", true)
	supplierA := seedStockSupplier(t, env.db, "stock_list_a", models.SupplierStatusActive)
	supplierB := seedStockSupplier(t, env.db, "stock_list_b", models.SupplierStatusActive)
	grantStockPermission(t, env.supplierRepo, supplierA.ID, product.ID, stockPermission{canAdd: true, canViewDetail: true})
	grantStockPermission(t, env.supplierRepo, supplierB.ID, product.ID, stockPermission{canAdd: true, canViewDetail: true})

	cardA := addStockForTest(t, env.svc, supplierA.ID, product.ID, "list-a-one")
	cardB := addStockForTest(t, env.svc, supplierB.ID, product.ID, "list-b-one")

	items, total, _, err := env.svc.ListSupplierCards(SupplierCardListInput{
		SupplierID:    supplierA.ID,
		ProductID:     product.ID,
		Page:          1,
		PageSize:      20,
		RequireDetail: true,
	})
	if err != nil {
		t.Fatalf("list supplier A stock: %v", err)
	}
	if total != 1 || len(items) != 1 || items[0].ID != cardA.ID {
		t.Fatalf("supplier A list = %#v total=%d, want only card A %d", items, total, cardA.ID)
	}
	if items[0].ID == cardB.ID {
		t.Fatalf("supplier A saw supplier B stock")
	}
}

func TestSupplierStockDeleteOnlyOwnAvailableCards(t *testing.T) {
	env := setupSupplierStockServiceTest(t, true)
	product := seedStockProduct(t, env.db, "stock-delete-own", true)
	supplierA := seedStockSupplier(t, env.db, "stock_delete_a", models.SupplierStatusActive)
	supplierB := seedStockSupplier(t, env.db, "stock_delete_b", models.SupplierStatusActive)
	grantStockPermission(t, env.supplierRepo, supplierA.ID, product.ID, stockPermission{canAdd: true, canDelete: true, canViewDetail: true})
	grantStockPermission(t, env.supplierRepo, supplierB.ID, product.ID, stockPermission{canAdd: true, canDelete: true, canViewDetail: true})
	cardA := addStockForTest(t, env.svc, supplierA.ID, product.ID, "delete-a-one")
	cardB := addStockForTest(t, env.svc, supplierB.ID, product.ID, "delete-b-one")

	if err := env.svc.DeleteSupplierCard(SupplierDeleteCardInput{SupplierID: supplierA.ID, CardID: cardB.ID}); !errors.Is(err, ErrCardSecretForbidden) && !errors.Is(err, ErrCardSecretDeleteNotAllowed) {
		t.Fatalf("delete another supplier card err = %v, want forbidden/delete not allowed", err)
	}
	if err := env.svc.DeleteSupplierCard(SupplierDeleteCardInput{SupplierID: supplierA.ID, CardID: cardA.ID}); err != nil {
		t.Fatalf("delete own available card: %v", err)
	}
	if card, err := env.cardRepo.GetByID(cardA.ID); err != nil {
		t.Fatalf("get deleted card: %v", err)
	} else if card != nil {
		t.Fatalf("deleted card should be soft-deleted from normal reads")
	}
	if events := listStockEvents(t, env.eventRepo, supplierA.ID, models.StockEventTypeDelete); len(events) != 1 {
		t.Fatalf("delete events = %d, want 1", len(events))
	}
}

func TestSupplierStockDeleteUpdatesAdminCardSecretInventory(t *testing.T) {
	env := setupSupplierStockServiceTest(t, true)
	product := seedStockProduct(t, env.db, "stock-delete-admin-visible", true)
	supplier := seedStockSupplier(t, env.db, "stock_delete_admin_visible", models.SupplierStatusActive)
	grantStockPermission(t, env.supplierRepo, supplier.ID, product.ID, stockPermission{canAdd: true, canDelete: true, canViewDetail: true})
	added := addStockForTest(t, env.svc, supplier.ID, product.ID, "delete-admin-visible-one")
	if added.BatchID == nil {
		t.Fatalf("supplier-created card should have batch_id")
	}

	adminSvc := NewCardSecretService(
		env.cardRepo,
		repository.NewCardSecretBatchRepository(env.db),
		repository.NewProductRepository(env.db),
		repository.NewProductSKURepository(env.db),
	)
	if err := env.svc.DeleteSupplierCard(SupplierDeleteCardInput{SupplierID: supplier.ID, CardID: added.ID}); err != nil {
		t.Fatalf("delete supplier card: %v", err)
	}

	stats, err := adminSvc.GetStats(product.ID, 0)
	if err != nil {
		t.Fatalf("admin stats after supplier delete: %v", err)
	}
	if stats.Total != 0 || stats.Available != 0 {
		t.Fatalf("admin stats after delete total/available = %d/%d, want 0/0", stats.Total, stats.Available)
	}
	batches, total, err := adminSvc.ListBatches(product.ID, 0, 1, 20)
	if err != nil {
		t.Fatalf("admin batches after supplier delete: %v", err)
	}
	if total != 1 || len(batches) != 1 {
		t.Fatalf("admin batches total/len after delete = %d/%d, want 1/1", total, len(batches))
	}
	if batches[0].AvailableCount != 0 || batches[0].TotalCount != 0 {
		t.Fatalf("batch counts after delete = total %d available %d, want 0/0", batches[0].TotalCount, batches[0].AvailableCount)
	}
}

func TestSupplierStockDeleteRejectsUsedReservedAndAfterSaleCards(t *testing.T) {
	env := setupSupplierStockServiceTest(t, true)
	product := seedStockProduct(t, env.db, "stock-delete-status", true)
	supplier := seedStockSupplier(t, env.db, "stock_delete_status", models.SupplierStatusActive)
	grantStockPermission(t, env.supplierRepo, supplier.ID, product.ID, stockPermission{canAdd: true, canDelete: true})

	used := addStockForTest(t, env.svc, supplier.ID, product.ID, "delete-used-one")
	reserved := addStockForTest(t, env.svc, supplier.ID, product.ID, "delete-reserved-one")
	afterSale := addStockForTest(t, env.svc, supplier.ID, product.ID, "delete-after-sale-one")
	if err := env.db.Model(&models.CardSecret{}).Where("id = ?", used.ID).Update("status", models.CardSecretStatusUsed).Error; err != nil {
		t.Fatalf("mark used card: %v", err)
	}
	if err := env.db.Model(&models.CardSecret{}).Where("id = ?", reserved.ID).Update("status", models.CardSecretStatusReserved).Error; err != nil {
		t.Fatalf("mark reserved card: %v", err)
	}
	if err := env.db.Model(&models.CardSecret{}).Where("id = ?", afterSale.ID).Update("after_sale_status", models.CardSecretAfterSaleStatusReported).Error; err != nil {
		t.Fatalf("mark after-sale card: %v", err)
	}
	for _, card := range []models.CardSecret{used, reserved, afterSale} {
		if err := env.svc.DeleteSupplierCard(SupplierDeleteCardInput{SupplierID: supplier.ID, CardID: card.ID}); !errors.Is(err, ErrCardSecretDeleteNotAllowed) {
			t.Fatalf("delete non-deletable card %d err = %v, want ErrCardSecretDeleteNotAllowed", card.ID, err)
		}
	}
}

func TestSupplierStockDailyResetAndTodayStats(t *testing.T) {
	env := setupSupplierStockServiceTest(t, true)
	supplier := seedStockSupplier(t, env.db, "stock_daily_reset", models.SupplierStatusActive)
	product := seedStockProduct(t, env.db, "stock-daily-reset", true)
	grantStockPermission(t, env.supplierRepo, supplier.ID, product.ID, stockPermission{canAdd: true, canDelete: true, canViewDetail: true})

	first := addStockForTest(t, env.svc, supplier.ID, product.ID, "daily-reset-one")
	if summary := stockSummaryForTest(t, env.svc, supplier.ID, product.ID); summary.TodayAdded != 1 {
		t.Fatalf("today added before reset = %d, want 1", summary.TodayAdded)
	}
	if _, err := env.svc.ResetSupplierDailyStats(SupplierDailyResetInput{SupplierID: supplier.ID, Confirm: false}); !errors.Is(err, ErrSupplierDailyResetConfirmRequired) {
		t.Fatalf("reset without confirm err = %v, want ErrSupplierDailyResetConfirmRequired", err)
	}
	if _, err := env.svc.ResetSupplierDailyStats(SupplierDailyResetInput{SupplierID: supplier.ID, Confirm: true, Remark: "reset"}); err != nil {
		t.Fatalf("daily reset: %v", err)
	}
	if summary := stockSummaryForTest(t, env.svc, supplier.ID, product.ID); summary.TodayAdded != 0 || summary.TodayDeleted != 0 {
		t.Fatalf("today stats after reset = added %d deleted %d, want 0/0", summary.TodayAdded, summary.TodayDeleted)
	}
	second := addStockForTest(t, env.svc, supplier.ID, product.ID, "daily-reset-two")
	if err := env.svc.DeleteSupplierCard(SupplierDeleteCardInput{SupplierID: supplier.ID, CardID: second.ID}); err != nil {
		t.Fatalf("delete second card after reset: %v", err)
	}
	summary := stockSummaryForTest(t, env.svc, supplier.ID, product.ID)
	if summary.TodayAdded != 1 || summary.TodayDeleted != 1 {
		t.Fatalf("today stats after add/delete = added %d deleted %d, want 1/1", summary.TodayAdded, summary.TodayDeleted)
	}
	if summary.CumulativeAdded != 2 || summary.MyAvailable != 1 {
		t.Fatalf("summary cumulative=%d available=%d, want 2/1", summary.CumulativeAdded, summary.MyAvailable)
	}
	if err := env.svc.DeleteSupplierCard(SupplierDeleteCardInput{SupplierID: supplier.ID, CardID: first.ID}); err != nil {
		t.Fatalf("delete first card: %v", err)
	}
}

func TestSupplierStockFeatureDisabledBlocksServiceMethods(t *testing.T) {
	env := setupSupplierStockServiceTest(t, false)
	if _, err := env.svc.AddStock(SupplierAddStockInput{SupplierID: 1, ProductID: 1, Secret: "blocked-one"}); !errors.Is(err, ErrSupplierFeatureDisabled) {
		t.Fatalf("disabled add err = %v, want ErrSupplierFeatureDisabled", err)
	}
	if _, _, _, err := env.svc.ListSupplierCards(SupplierCardListInput{SupplierID: 1, ProductID: 1}); !errors.Is(err, ErrSupplierFeatureDisabled) {
		t.Fatalf("disabled list err = %v, want ErrSupplierFeatureDisabled", err)
	}
	if err := env.svc.DeleteSupplierCard(SupplierDeleteCardInput{SupplierID: 1, CardID: 1}); !errors.Is(err, ErrSupplierFeatureDisabled) {
		t.Fatalf("disabled delete err = %v, want ErrSupplierFeatureDisabled", err)
	}
	if _, err := env.svc.GetSupplierStockSummary(SupplierStockSummaryInput{SupplierID: 1, ProductID: 1}); !errors.Is(err, ErrSupplierFeatureDisabled) {
		t.Fatalf("disabled summary err = %v, want ErrSupplierFeatureDisabled", err)
	}
	if _, err := env.svc.ResetSupplierDailyStats(SupplierDailyResetInput{SupplierID: 1, Confirm: true}); !errors.Is(err, ErrSupplierFeatureDisabled) {
		t.Fatalf("disabled reset err = %v, want ErrSupplierFeatureDisabled", err)
	}
}

func TestSupplierStockSQLiteMigrationIncludesPhase2CTables(t *testing.T) {
	env := setupSupplierStockServiceTest(t, true)
	migrator := env.db.Migrator()
	for _, table := range []interface{}{
		&models.CardSecret{},
		&models.StockEvent{},
		&models.SupplierDailyReset{},
	} {
		if !migrator.HasTable(table) {
			t.Fatalf("expected migrated table for %T", table)
		}
	}
	for _, column := range []string{"supplier_id", "source_type", "card_hash", "after_sale_status"} {
		if !migrator.HasColumn(&models.CardSecret{}, column) {
			t.Fatalf("expected card_secrets column %s", column)
		}
	}
}

type stockPermission struct {
	canAdd          bool
	canDelete       bool
	canViewDetail   bool
	canViewFullCard bool
	canViewTotal    bool
}

func grantStockPermission(t *testing.T, repo repository.SupplierRepository, supplierID, productID uint, p stockPermission) {
	t.Helper()
	if err := repo.UpsertProductPermission(&models.SupplierProductPermission{
		SupplierID:            supplierID,
		ProductID:             productID,
		GrantedBy:             1,
		CanViewTotalStock:     p.canViewTotal,
		CanAddStock:           p.canAdd,
		CanDeleteOwnStock:     p.canDelete,
		CanViewOwnStockDetail: p.canViewDetail,
		CanViewFullCard:       p.canViewFullCard,
	}); err != nil {
		t.Fatalf("grant stock permission supplier=%d product=%d: %v", supplierID, productID, err)
	}
}

func seedStockSupplier(t *testing.T, db *gorm.DB, username, status string) *models.Supplier {
	t.Helper()
	supplier := &models.Supplier{
		Username:     username,
		Email:        username + "@example.com",
		Phone:        stockSupplierPhone(username),
		PasswordHash: "hash",
		DisplayName:  username,
		Status:       status,
	}
	if err := db.Create(supplier).Error; err != nil {
		t.Fatalf("seed supplier %s: %v", username, err)
	}
	return supplier
}

func seedStockProduct(t *testing.T, db *gorm.DB, slug string, active bool) *models.Product {
	t.Helper()
	product := &models.Product{
		CategoryID:       1,
		Slug:             slug,
		TitleJSON:        models.JSON{"zh-CN": slug},
		PriceAmount:      models.NewMoneyFromDecimal(decimal.NewFromInt(88)),
		PurchaseType:     constants.ProductPurchaseMember,
		FulfillmentType:  constants.FulfillmentTypeAuto,
		StockDisplayMode: "exact",
		IsActive:         active,
	}
	if err := db.Create(product).Error; err != nil {
		t.Fatalf("seed product %s: %v", slug, err)
	}
	sku := &models.ProductSKU{
		ProductID:      product.ID,
		SKUCode:        slug + "-default",
		SpecValuesJSON: models.JSON{"name": "default"},
		PriceAmount:    models.NewMoneyFromDecimal(decimal.NewFromInt(88)),
		IsActive:       true,
	}
	if err := db.Create(sku).Error; err != nil {
		t.Fatalf("seed sku %s: %v", slug, err)
	}
	return product
}

func addStockForTest(t *testing.T, svc *SupplierStockService, supplierID, productID uint, secret string) models.CardSecret {
	t.Helper()
	result, err := svc.AddStock(SupplierAddStockInput{
		SupplierID: supplierID,
		ProductID:  productID,
		Secret:     secret,
	})
	if err != nil {
		t.Fatalf("add stock %s: %v", secret, err)
	}
	if len(result.Cards) != 1 {
		t.Fatalf("added cards = %d, want 1", len(result.Cards))
	}
	return result.Cards[0]
}

func listStockEvents(t *testing.T, repo repository.StockEventRepository, supplierID uint, eventType string) []models.StockEvent {
	t.Helper()
	events, _, err := repo.List(repository.StockEventListFilter{
		SupplierID: supplierID,
		EventType:  eventType,
		Page:       1,
		PageSize:   100,
	})
	if err != nil {
		t.Fatalf("list stock events: %v", err)
	}
	return events
}

func stockSummaryForTest(t *testing.T, svc *SupplierStockService, supplierID, productID uint) *SupplierStockSummary {
	t.Helper()
	summary, err := svc.GetSupplierStockSummary(SupplierStockSummaryInput{
		SupplierID: supplierID,
		ProductID:  productID,
	})
	if err != nil {
		t.Fatalf("get stock summary: %v", err)
	}
	return summary
}

func stockSupplierPhone(seed string) string {
	var sum int
	for _, r := range seed {
		sum = (sum*41 + int(r)) % 100000000
	}
	return "135" + fmt.Sprintf("%08d", sum)
}
