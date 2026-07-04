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
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const supplierTestPassword = "Bt1_supplier!"

func setupSupplierServiceTest(t *testing.T, enabled bool) (*SupplierService, *gorm.DB, *config.Config) {
	t.Helper()
	dsn := fmt.Sprintf("file:supplier_service_%d?mode=memory&cache=shared", time.Now().UnixNano())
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
		t.Fatalf("auto migrate supplier service tables: %v", err)
	}
	category := models.Category{
		Slug:     "supplier-test-category",
		NameJSON: models.JSON{"zh-CN": "supplier test"},
		IsActive: true,
	}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("seed category: %v", err)
	}
	cfg := &config.Config{
		SupplierJWT: config.JWTConfig{
			SecretKey:   "supplier-service-test-secret",
			ExpireHours: 1,
		},
		Features: config.FeatureConfig{
			SupplierPortalEnabled:       enabled,
			SupplierRegistrationEnabled: enabled,
		},
		Security: config.SecurityConfig{
			PasswordPolicy: config.PasswordPolicyConfig{
				MinLength:      8,
				RequireUpper:   true,
				RequireLower:   true,
				RequireNumber:  true,
				RequireSpecial: true,
			},
		},
	}
	svc := NewSupplierService(cfg, repository.NewSupplierRepository(db), repository.NewProductRepository(db))
	return svc, db, cfg
}

func TestSupplierRegisterDefaultsPendingReviewAndEnforcesUniqueness(t *testing.T) {
	svc, _, _ := setupSupplierServiceTest(t, true)

	supplier, err := svc.Register(SupplierRegisterInput{
		Username:    "Supply_A",
		Email:       "Supply_A@example.com",
		Phone:       "13800000000",
		Password:    supplierTestPassword,
		DisplayName: "Supply A",
	})
	if err != nil {
		t.Fatalf("register supplier: %v", err)
	}
	if supplier.Status != models.SupplierStatusPendingReview {
		t.Fatalf("status = %q, want %q", supplier.Status, models.SupplierStatusPendingReview)
	}
	if supplier.Username != "supply_a" {
		t.Fatalf("username normalized to %q", supplier.Username)
	}
	if supplier.Email != "supply_a@example.com" {
		t.Fatalf("email normalized to %q", supplier.Email)
	}
	if supplier.PasswordHash == "" || supplier.PasswordHash == supplierTestPassword {
		t.Fatalf("password hash was not stored safely")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(supplier.PasswordHash), []byte(supplierTestPassword)); err != nil {
		t.Fatalf("stored password hash does not verify: %v", err)
	}

	_, err = svc.Register(SupplierRegisterInput{
		Username: "supply_a",
		Email:    "another@example.com",
		Phone:    "13800000001",
		Password: supplierTestPassword,
	})
	if !errors.Is(err, ErrSupplierUsernameExists) {
		t.Fatalf("duplicate username err = %v, want ErrSupplierUsernameExists", err)
	}
	_, err = svc.Register(SupplierRegisterInput{
		Username: "supply_b",
		Email:    "SUPPLY_A@example.com",
		Phone:    "13800000002",
		Password: supplierTestPassword,
	})
	if !errors.Is(err, ErrSupplierEmailExists) {
		t.Fatalf("duplicate email err = %v, want ErrSupplierEmailExists", err)
	}
	_, err = svc.Register(SupplierRegisterInput{
		Username: "supply_c",
		Email:    "supply_c@example.com",
		Phone:    "13800000000",
		Password: supplierTestPassword,
	})
	if !errors.Is(err, ErrSupplierPhoneExists) {
		t.Fatalf("duplicate phone err = %v, want ErrSupplierPhoneExists", err)
	}
}

func TestSupplierLoginRequiresActiveStatus(t *testing.T) {
	svc, _, _ := setupSupplierServiceTest(t, true)

	pending, err := registerSupplierForTest(svc, "pending_login")
	if err != nil {
		t.Fatalf("register pending supplier: %v", err)
	}
	if _, err := svc.Login(pending.Username, "wrong-password"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("pending wrong-password login err = %v, want ErrInvalidCredentials", err)
	}
	if _, err := svc.Login(pending.Username, supplierTestPassword); !errors.Is(err, ErrSupplierNotActive) {
		t.Fatalf("pending login err = %v, want ErrSupplierNotActive", err)
	} else if status, ok := SupplierNotActiveStatus(err); !ok || status != models.SupplierStatusPendingReview {
		t.Fatalf("pending login status = %q ok=%v, want %q", status, ok, models.SupplierStatusPendingReview)
	}

	active, err := svc.ApproveSupplier(pending.ID, 1)
	if err != nil {
		t.Fatalf("approve supplier: %v", err)
	}
	result, err := svc.Login(active.Email, supplierTestPassword)
	if err != nil {
		t.Fatalf("active supplier login: %v", err)
	}
	if result.Token == "" {
		t.Fatalf("active login returned empty supplier token")
	}
	claims, err := svc.ParseSupplierJWT(result.Token)
	if err != nil {
		t.Fatalf("parse supplier token: %v", err)
	}
	if claims.SupplierID != active.ID || claims.Typ != TokenTypAccess {
		t.Fatalf("claims = %+v, want supplier_id=%d typ=%s", claims, active.ID, TokenTypAccess)
	}

	rejected, err := registerSupplierForTest(svc, "rejected_login")
	if err != nil {
		t.Fatalf("register rejected supplier: %v", err)
	}
	if _, err := svc.RejectSupplier(rejected.ID, 1, "not accepted"); err != nil {
		t.Fatalf("reject supplier: %v", err)
	}
	if _, err := svc.Login(rejected.Username, supplierTestPassword); !errors.Is(err, ErrSupplierNotActive) {
		t.Fatalf("rejected login err = %v, want ErrSupplierNotActive", err)
	} else if status, ok := SupplierNotActiveStatus(err); !ok || status != models.SupplierStatusRejected {
		t.Fatalf("rejected login status = %q ok=%v, want %q", status, ok, models.SupplierStatusRejected)
	}

	disabled, err := registerSupplierForTest(svc, "disabled_login")
	if err != nil {
		t.Fatalf("register disabled supplier: %v", err)
	}
	if _, err := svc.ApproveSupplier(disabled.ID, 1); err != nil {
		t.Fatalf("approve disabled supplier seed: %v", err)
	}
	if _, err := svc.DisableSupplier(disabled.ID); err != nil {
		t.Fatalf("disable supplier: %v", err)
	}
	if _, err := svc.Login(disabled.Username, supplierTestPassword); !errors.Is(err, ErrSupplierNotActive) {
		t.Fatalf("disabled login err = %v, want ErrSupplierNotActive", err)
	} else if status, ok := SupplierNotActiveStatus(err); !ok || status != models.SupplierStatusDisabled {
		t.Fatalf("disabled login status = %q ok=%v, want %q", status, ok, models.SupplierStatusDisabled)
	}
}

func TestSupplierProductAuthorizationIsolation(t *testing.T) {
	svc, db, _ := setupSupplierServiceTest(t, true)
	productA := seedSupplierProduct(t, db, "supplier-product-a")
	productB := seedSupplierProduct(t, db, "supplier-product-b")
	supplierA := registerAndApproveSupplierForTest(t, svc, "supplier_a")
	supplierB := registerAndApproveSupplierForTest(t, svc, "supplier_b")

	if _, err := svc.UpsertProductPermission(SupplierPermissionInput{
		SupplierID:        supplierA.ID,
		ProductID:         productA.ID,
		GrantedBy:         1,
		CanViewTotalStock: true,
		CanAddStock:       true,
	}); err != nil {
		t.Fatalf("grant supplier A product A: %v", err)
	}
	if _, err := svc.UpsertProductPermission(SupplierPermissionInput{
		SupplierID:      supplierB.ID,
		ProductID:       productB.ID,
		GrantedBy:       1,
		CanAddStock:     true,
		CanViewFullCard: true,
	}); err != nil {
		t.Fatalf("grant supplier B product B: %v", err)
	}

	products, total, err := svc.ListSupplierProducts(supplierA.ID, 1, 20)
	if err != nil {
		t.Fatalf("list supplier A products: %v", err)
	}
	if total != 1 || len(products) != 1 || products[0].Product.ID != productA.ID {
		t.Fatalf("supplier A products = %#v total=%d, want only product A", products, total)
	}
	if products[0].Permission.CanViewFullCard {
		t.Fatalf("can_view_full_card should remain false unless explicitly granted")
	}
	if _, err := svc.GetSupplierProduct(supplierA.ID, productB.ID); !errors.Is(err, ErrSupplierPermissionDenied) {
		t.Fatalf("supplier A product B err = %v, want ErrSupplierPermissionDenied", err)
	}
}

func TestSupplierFeatureDisabledBlocksServiceMethods(t *testing.T) {
	svc, _, _ := setupSupplierServiceTest(t, false)

	if _, err := svc.Register(SupplierRegisterInput{
		Username: "blocked_supplier",
		Email:    "blocked@example.com",
		Phone:    "13800000011",
		Password: supplierTestPassword,
	}); !errors.Is(err, ErrSupplierFeatureDisabled) {
		t.Fatalf("disabled register err = %v, want ErrSupplierFeatureDisabled", err)
	}
	if _, err := svc.Login("blocked_supplier", supplierTestPassword); !errors.Is(err, ErrSupplierFeatureDisabled) {
		t.Fatalf("disabled login err = %v, want ErrSupplierFeatureDisabled", err)
	}
	if _, _, err := svc.ListSupplierProducts(1, 1, 20); !errors.Is(err, ErrSupplierFeatureDisabled) {
		t.Fatalf("disabled list products err = %v, want ErrSupplierFeatureDisabled", err)
	}
}

func TestSupplierRegistrationCanCloseWithoutBlockingActiveLogin(t *testing.T) {
	svc, _, cfg := setupSupplierServiceTest(t, true)
	supplier := registerAndApproveSupplierForTest(t, svc, "registration_closed_login")

	cfg.Features.SupplierRegistrationEnabled = false

	if _, err := svc.Register(SupplierRegisterInput{
		Username: "registration_closed_new",
		Email:    "registration_closed_new@example.com",
		Phone:    "13800000012",
		Password: supplierTestPassword,
	}); !errors.Is(err, ErrSupplierRegistrationDisabled) {
		t.Fatalf("registration closed err = %v, want ErrSupplierRegistrationDisabled", err)
	}
	if _, err := svc.Login(supplier.Username, supplierTestPassword); err != nil {
		t.Fatalf("active supplier login should still work when registration is closed: %v", err)
	}
}

func TestSupplierResetPasswordDoesNotStorePlaintext(t *testing.T) {
	svc, _, _ := setupSupplierServiceTest(t, true)
	supplier := registerAndApproveSupplierForTest(t, svc, "reset_supplier")

	generated, err := svc.ResetSupplierPassword(supplier.ID, "")
	if err != nil {
		t.Fatalf("reset supplier password: %v", err)
	}
	if generated == "" || generated == supplierTestPassword {
		t.Fatalf("generated password was not rotated")
	}
	if _, err := svc.Login(supplier.Username, generated); err != nil {
		t.Fatalf("login with generated reset password: %v", err)
	}
	refetched, err := svc.GetSupplier(supplier.ID)
	if err != nil {
		t.Fatalf("get supplier after reset: %v", err)
	}
	if refetched.PasswordHash == generated {
		t.Fatalf("reset password was stored in plaintext")
	}
}

func registerSupplierForTest(svc *SupplierService, username string) (*models.Supplier, error) {
	return svc.Register(SupplierRegisterInput{
		Username: username,
		Email:    username + "@example.com",
		Phone:    supplierServiceTestPhone(username),
		Password: supplierTestPassword,
	})
}

func registerAndApproveSupplierForTest(t *testing.T, svc *SupplierService, username string) *models.Supplier {
	t.Helper()
	supplier, err := registerSupplierForTest(svc, username)
	if err != nil {
		t.Fatalf("register %s: %v", username, err)
	}
	supplier, err = svc.ApproveSupplier(supplier.ID, 1)
	if err != nil {
		t.Fatalf("approve %s: %v", username, err)
	}
	return supplier
}

func supplierServiceTestPhone(seed string) string {
	var sum int
	for _, r := range seed {
		sum = (sum*33 + int(r)) % 100000000
	}
	return "139" + fmt.Sprintf("%08d", sum)
}

func seedSupplierProduct(t *testing.T, db *gorm.DB, slug string) *models.Product {
	t.Helper()
	product := &models.Product{
		CategoryID:       1,
		Slug:             slug,
		TitleJSON:        models.JSON{"zh-CN": slug},
		PriceAmount:      models.NewMoneyFromDecimal(decimal.NewFromInt(99)),
		PurchaseType:     constants.ProductPurchaseMember,
		FulfillmentType:  constants.FulfillmentTypeAuto,
		StockDisplayMode: "exact",
		IsActive:         true,
	}
	if err := db.Create(product).Error; err != nil {
		t.Fatalf("seed product %s: %v", slug, err)
	}
	sku := &models.ProductSKU{
		ProductID:        product.ID,
		SKUCode:          slug + "-default",
		SpecValuesJSON:   models.JSON{"name": "default"},
		PriceAmount:      models.NewMoneyFromDecimal(decimal.NewFromInt(99)),
		ManualStockTotal: 10,
		IsActive:         true,
	}
	if err := db.Create(sku).Error; err != nil {
		t.Fatalf("seed sku %s: %v", slug, err)
	}
	return product
}
