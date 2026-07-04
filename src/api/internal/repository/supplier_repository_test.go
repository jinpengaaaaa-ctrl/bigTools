package repository

import (
	"fmt"
	"testing"
	"time"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/models"

	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

func setupSupplierRepositoryTest(t *testing.T) (*GormSupplierRepository, *gorm.DB) {
	t.Helper()
	dsn := fmt.Sprintf("file:supplier_repository_%d?mode=memory&cache=shared", time.Now().UnixNano())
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
	); err != nil {
		t.Fatalf("auto migrate supplier repository tables: %v", err)
	}
	category := models.Category{
		Slug:     "supplier-repo-category",
		NameJSON: models.JSON{"zh-CN": "supplier repo"},
		IsActive: true,
	}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("seed category: %v", err)
	}
	return NewSupplierRepository(db), db
}

func TestSupplierRepositoryListAuthorizedProductsIsolated(t *testing.T) {
	repo, db := setupSupplierRepositoryTest(t)
	supplierA := seedRepositorySupplier(t, db, "repo_supplier_a")
	supplierB := seedRepositorySupplier(t, db, "repo_supplier_b")
	productA := seedRepositoryProduct(t, db, "repo-product-a")
	productB := seedRepositoryProduct(t, db, "repo-product-b")

	if err := repo.UpsertProductPermission(&models.SupplierProductPermission{
		SupplierID:        supplierA.ID,
		ProductID:         productA.ID,
		CanViewTotalStock: true,
	}); err != nil {
		t.Fatalf("grant product A to supplier A: %v", err)
	}
	if err := repo.UpsertProductPermission(&models.SupplierProductPermission{
		SupplierID:      supplierB.ID,
		ProductID:       productB.ID,
		CanViewFullCard: true,
	}); err != nil {
		t.Fatalf("grant product B to supplier B: %v", err)
	}

	items, total, err := repo.ListAuthorizedProducts(supplierA.ID, 1, 20)
	if err != nil {
		t.Fatalf("list supplier A authorized products: %v", err)
	}
	if total != 1 || len(items) != 1 || items[0].Product.ID != productA.ID {
		t.Fatalf("supplier A authorized products = %#v total=%d, want only product A", items, total)
	}
	if items[0].Permission.CanViewFullCard {
		t.Fatalf("supplier A should not inherit supplier B full-card permission")
	}
}

func TestSupplierRepositoryUpsertProductPermissionUpdatesFlags(t *testing.T) {
	repo, db := setupSupplierRepositoryTest(t)
	supplier := seedRepositorySupplier(t, db, "repo_supplier_update")
	product := seedRepositoryProduct(t, db, "repo-product-update")

	if err := repo.UpsertProductPermission(&models.SupplierProductPermission{
		SupplierID:        supplier.ID,
		ProductID:         product.ID,
		CanViewTotalStock: true,
	}); err != nil {
		t.Fatalf("initial grant: %v", err)
	}
	if err := repo.UpsertProductPermission(&models.SupplierProductPermission{
		SupplierID:      supplier.ID,
		ProductID:       product.ID,
		CanViewFullCard: true,
	}); err != nil {
		t.Fatalf("update grant: %v", err)
	}
	permission, err := repo.GetProductPermission(supplier.ID, product.ID)
	if err != nil {
		t.Fatalf("get updated permission: %v", err)
	}
	if permission == nil {
		t.Fatalf("permission not found")
	}
	if permission.CanViewTotalStock {
		t.Fatalf("can_view_total_stock should be updated to false")
	}
	if !permission.CanViewFullCard {
		t.Fatalf("can_view_full_card should be updated to true")
	}
}

func seedRepositorySupplier(t *testing.T, db *gorm.DB, username string) *models.Supplier {
	t.Helper()
	supplier := &models.Supplier{
		Username:     username,
		Email:        username + "@example.com",
		Phone:        supplierRepositoryTestPhone(username),
		PasswordHash: "hash",
		DisplayName:  username,
		Status:       models.SupplierStatusActive,
	}
	if err := db.Create(supplier).Error; err != nil {
		t.Fatalf("seed supplier %s: %v", username, err)
	}
	return supplier
}

func seedRepositoryProduct(t *testing.T, db *gorm.DB, slug string) *models.Product {
	t.Helper()
	product := &models.Product{
		CategoryID:       1,
		Slug:             slug,
		TitleJSON:        models.JSON{"zh-CN": slug},
		PriceAmount:      models.NewMoneyFromDecimal(decimal.NewFromInt(10)),
		PurchaseType:     constants.ProductPurchaseMember,
		FulfillmentType:  constants.FulfillmentTypeAuto,
		StockDisplayMode: "exact",
		IsActive:         true,
	}
	if err := db.Create(product).Error; err != nil {
		t.Fatalf("seed product %s: %v", slug, err)
	}
	return product
}

func supplierRepositoryTestPhone(seed string) string {
	var sum int
	for _, r := range seed {
		sum = (sum*37 + int(r)) % 100000000
	}
	return "136" + fmt.Sprintf("%08d", sum)
}
