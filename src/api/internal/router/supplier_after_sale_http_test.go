package router

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dujiao-next/internal/cardhash"
	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/constants"
	supplierhandlers "github.com/dujiao-next/internal/http/handlers/supplier"
	"github.com/dujiao-next/internal/http/response"
	"github.com/dujiao-next/internal/models"
	"github.com/dujiao-next/internal/provider"
	"github.com/dujiao-next/internal/repository"
	"github.com/dujiao-next/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/golang-jwt/jwt/v5"
	"github.com/shopspring/decimal"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type phase4JHTTPEnv struct {
	db             *gorm.DB
	router         *gin.Engine
	cfg            *config.Config
	supplierRepo   repository.SupplierRepository
	adminRepo      repository.AdminRepository
	userRepo       repository.UserRepository
	suppliers      map[string]*models.Supplier
	admin          *models.Admin
	user           *models.User
	activeTicket   *models.AfterSaleTicket
	noHandleTicket *models.AfterSaleTicket
	activeSecret   string
	loginSecret    string
}

func setupPhase4JHTTPEnv(t *testing.T) *phase4JHTTPEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)
	dsn := fmt.Sprintf("file:phase4j_supplier_http_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&models.Admin{},
		&models.User{},
		&models.Category{},
		&models.Product{},
		&models.ProductSKU{},
		&models.Supplier{},
		&models.SupplierProductPermission{},
		&models.Order{},
		&models.OrderItem{},
		&models.Fulfillment{},
		&models.CardSecret{},
		&models.StockEvent{},
		&models.SupplierDailyReset{},
		&models.AfterSaleTicket{},
		&models.AfterSaleMessage{},
		&models.AfterSaleStatusHistory{},
		&models.AfterSaleAttachment{},
		&models.InAppNotification{},
	); err != nil {
		t.Fatalf("auto migrate phase4j http tables: %v", err)
	}

	cfg := &config.Config{
		JWT:         config.JWTConfig{SecretKey: "phase4j-admin-jwt-secret", ExpireHours: 1},
		UserJWT:     config.JWTConfig{SecretKey: "phase4j-user-jwt-secret", ExpireHours: 1},
		SupplierJWT: config.JWTConfig{SecretKey: "phase4j-supplier-jwt-secret", ExpireHours: 1},
		Features: config.FeatureConfig{
			SupplierPortalEnabled:       true,
			SupplierRegistrationEnabled: false,
			AfterSaleEnabled:            true,
		},
	}
	adminRepo := repository.NewAdminRepository(db)
	userRepo := repository.NewUserRepository(db)
	supplierRepo := repository.NewSupplierRepository(db)
	productRepo := repository.NewProductRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	cardRepo := repository.NewCardSecretRepository(db)
	stockRepo := repository.NewStockEventRepository(db)
	afterRepo := repository.NewAfterSaleRepository(db)
	notificationRepo := repository.NewInAppNotificationRepository(db)

	container := &provider.Container{
		Config:                cfg,
		AdminRepo:             adminRepo,
		UserRepo:              userRepo,
		SupplierRepo:          supplierRepo,
		ProductRepo:           productRepo,
		OrderRepo:             orderRepo,
		CardSecretRepo:        cardRepo,
		StockEventRepo:        stockRepo,
		AfterSaleRepo:         afterRepo,
		InAppNotificationRepo: notificationRepo,
	}
	container.SupplierService = service.NewSupplierService(cfg, supplierRepo, productRepo)
	container.AfterSaleService = service.NewAfterSaleService(cfg, afterRepo, orderRepo, cardRepo, stockRepo, notificationRepo, adminRepo, supplierRepo)

	handler := supplierhandlers.New(container)
	r := gin.New()
	afterSaleGate := AfterSaleFeatureGateMiddleware(cfg)
	supplierAPI := r.Group("/api/v1/supplier")
	supplierAPI.Use(SupplierFeatureGateMiddleware(cfg))
	{
		supplierAPI.POST("/auth/login", handler.Login)
		authed := supplierAPI.Group("")
		authed.Use(SupplierJWTAuthMiddleware(cfg.SupplierJWT.SecretKey, supplierRepo))
		{
			authed.GET("/me", handler.Me)
			authed.GET("/after-sales", afterSaleGate, handler.ListAfterSales)
			authed.GET("/after-sales/:id", afterSaleGate, handler.GetAfterSale)
			authed.POST("/after-sales/:id/messages", afterSaleGate, handler.AddAfterSaleMessage)
			authed.POST("/after-sales/:id/mark-resolved", afterSaleGate, handler.MarkAfterSaleResolved)
		}
	}
	adminAPI := r.Group("/api/v1/admin")
	adminAPI.Use(JWTAuthMiddleware(cfg.JWT.SecretKey, adminRepo))
	adminAPI.GET("/after-sales", afterSaleGate, func(c *gin.Context) {
		response.Success(c, gin.H{"ok": true})
	})

	env := &phase4JHTTPEnv{
		db:           db,
		router:       r,
		cfg:          cfg,
		supplierRepo: supplierRepo,
		adminRepo:    adminRepo,
		userRepo:     userRepo,
		suppliers:    map[string]*models.Supplier{},
		activeSecret: "phase4j-card-secret-alpha-0001",
		loginSecret:  "Phase4J_supplier_login_18320!",
	}
	phase4JSeedAuthActors(t, env)
	phase4JSeedAfterSaleData(t, env)
	return env
}

func TestPhase4JSupplierAuthHTTPMatrix(t *testing.T) {
	env := setupPhase4JHTTPEnv(t)

	activeLogin := env.request(t, http.MethodPost, "/api/v1/supplier/auth/login", "", map[string]any{
		"login":    env.suppliers["active"].Username,
		"password": env.loginSecret,
	})
	activeLogin.expectStatus(t, response.CodeOK)
	if token := activeLogin.dataString("token"); token == "" {
		t.Fatalf("active supplier login did not return a token")
	}

	for _, name := range []string{"pending", "rejected", "disabled"} {
		res := env.request(t, http.MethodPost, "/api/v1/supplier/auth/login", "", map[string]any{
			"login":    env.suppliers[name].Username,
			"password": env.loginSecret,
		})
		res.expectStatus(t, response.CodeForbidden)
	}

	activeToken := env.signSupplierToken(t, env.suppliers["active"])
	env.request(t, http.MethodGet, "/api/v1/supplier/me", activeToken, nil).expectStatus(t, response.CodeOK)
	for _, name := range []string{"pending", "rejected", "disabled"} {
		env.request(t, http.MethodGet, "/api/v1/supplier/me", env.signSupplierToken(t, env.suppliers[name]), nil).expectStatus(t, response.CodeUnauthorized)
	}
	env.request(t, http.MethodGet, "/api/v1/supplier/me", "malformed-token", nil).expectStatus(t, response.CodeUnauthorized)
	env.request(t, http.MethodGet, "/api/v1/supplier/me", env.signAdminToken(t), nil).expectStatus(t, response.CodeUnauthorized)
	env.request(t, http.MethodGet, "/api/v1/supplier/me", env.signUserToken(t), nil).expectStatus(t, response.CodeUnauthorized)
	env.request(t, http.MethodGet, "/api/v1/admin/after-sales", activeToken, nil).expectStatus(t, response.CodeUnauthorized)
	env.request(t, http.MethodGet, "/api/v1/admin/after-sales", env.signUserToken(t), nil).expectStatus(t, response.CodeUnauthorized)

	active := env.suppliers["active"]
	now := time.Now()
	active.Status = models.SupplierStatusDisabled
	active.TokenVersion++
	active.TokenInvalidBefore = &now
	active.UpdatedAt = now
	if err := env.supplierRepo.Update(active); err != nil {
		t.Fatalf("disable active supplier: %v", err)
	}
	env.request(t, http.MethodGet, "/api/v1/supplier/me", activeToken, nil).expectStatus(t, response.CodeUnauthorized)
}

func TestPhase4JSupplierAfterSaleHTTPMatrix(t *testing.T) {
	env := setupPhase4JHTTPEnv(t)
	activeToken := env.signSupplierToken(t, env.suppliers["active"])
	otherToken := env.signSupplierToken(t, env.suppliers["other"])
	noHandleToken := env.signSupplierToken(t, env.suppliers["no_handle"])

	env.request(t, http.MethodGet, "/api/v1/supplier/after-sales?page=1&page_size=20", activeToken, nil).expectStatus(t, response.CodeOK)
	detail := env.request(t, http.MethodGet, fmt.Sprintf("/api/v1/supplier/after-sales/%d", env.activeTicket.ID), activeToken, nil)
	detail.expectStatus(t, response.CodeOK)
	if strings.Contains(detail.body, env.activeSecret) || strings.Contains(detail.body, "phase4j-user@example.test") || strings.Contains(detail.body, "phase4j-contact@example.test") {
		t.Fatalf("supplier after-sale detail leaked card secret or contact data")
	}
	if !strings.Contains(detail.body, `"secret_masked":true`) {
		t.Fatalf("supplier after-sale detail did not mark card secret as masked")
	}

	env.request(t, http.MethodPost, fmt.Sprintf("/api/v1/supplier/after-sales/%d/messages", env.activeTicket.ID), activeToken, map[string]any{
		"content": "supplier checked the card",
	}).expectStatus(t, response.CodeOK)
	marked := env.request(t, http.MethodPost, fmt.Sprintf("/api/v1/supplier/after-sales/%d/mark-resolved", env.activeTicket.ID), activeToken, map[string]any{
		"content": "supplier submitted a resolution",
	})
	marked.expectStatus(t, response.CodeOK)
	if !strings.Contains(marked.body, models.AfterSaleStatusSupplierResolved) {
		t.Fatalf("supplier mark-resolved response did not include supplier_resolved status")
	}

	env.request(t, http.MethodGet, fmt.Sprintf("/api/v1/supplier/after-sales/%d", env.activeTicket.ID), otherToken, nil).expectStatus(t, response.CodeForbidden)
	for _, name := range []string{"pending", "rejected", "disabled"} {
		env.request(t, http.MethodGet, "/api/v1/supplier/after-sales", env.signSupplierToken(t, env.suppliers[name]), nil).expectStatus(t, response.CodeUnauthorized)
		env.request(t, http.MethodPost, fmt.Sprintf("/api/v1/supplier/after-sales/%d/messages", env.activeTicket.ID), env.signSupplierToken(t, env.suppliers[name]), map[string]any{
			"content": "blocked",
		}).expectStatus(t, response.CodeUnauthorized)
		env.request(t, http.MethodPost, fmt.Sprintf("/api/v1/supplier/after-sales/%d/mark-resolved", env.activeTicket.ID), env.signSupplierToken(t, env.suppliers[name]), map[string]any{
			"content": "blocked",
		}).expectStatus(t, response.CodeUnauthorized)
	}
	env.request(t, http.MethodGet, "/api/v1/supplier/after-sales", "", nil).expectStatus(t, response.CodeUnauthorized)

	noHandleDetail := env.request(t, http.MethodGet, fmt.Sprintf("/api/v1/supplier/after-sales/%d", env.noHandleTicket.ID), noHandleToken, nil)
	noHandleDetail.expectStatus(t, response.CodeOK)
	if !strings.Contains(noHandleDetail.body, "missing_after_sale_permission") {
		t.Fatalf("no-handle supplier detail should expose a disabled handling reason")
	}
	env.request(t, http.MethodPost, fmt.Sprintf("/api/v1/supplier/after-sales/%d/messages", env.noHandleTicket.ID), noHandleToken, map[string]any{
		"content": "should not be accepted",
	}).expectStatus(t, response.CodeForbidden)
	env.request(t, http.MethodPost, fmt.Sprintf("/api/v1/supplier/after-sales/%d/mark-resolved", env.noHandleTicket.ID), noHandleToken, map[string]any{
		"content": "should not be accepted",
	}).expectStatus(t, response.CodeForbidden)

	env.cfg.Features.AfterSaleEnabled = false
	env.request(t, http.MethodGet, "/api/v1/supplier/after-sales", activeToken, nil).expectStatus(t, response.CodeForbidden)
	env.cfg.Features.AfterSaleEnabled = true
	env.cfg.Features.SupplierPortalEnabled = false
	env.request(t, http.MethodGet, "/api/v1/supplier/me", activeToken, nil).expectStatus(t, response.CodeForbidden)
}

type phase4JHTTPResult struct {
	status int
	body   string
	resp   map[string]any
}

func (env *phase4JHTTPEnv) request(t *testing.T, method, path, token string, body any) phase4JHTTPResult {
	t.Helper()
	var reqBody *bytes.Reader
	if body == nil {
		reqBody = bytes.NewReader(nil)
	} else {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		reqBody = bytes.NewReader(payload)
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, reqBody)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	env.router.ServeHTTP(w, req)
	var decoded map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &decoded); err != nil {
		t.Fatalf("unmarshal response for %s %s: %v body=%s", method, path, err, w.Body.String())
	}
	return phase4JHTTPResult{status: w.Code, body: w.Body.String(), resp: decoded}
}

func (r phase4JHTTPResult) expectStatus(t *testing.T, want int) {
	t.Helper()
	if r.status != http.StatusOK {
		t.Fatalf("http status = %d, want 200 body=%s", r.status, r.body)
	}
	got, ok := r.resp["status_code"].(float64)
	if !ok {
		t.Fatalf("response missing status_code: %s", r.body)
	}
	if int(got) != want {
		t.Fatalf("status_code = %d, want %d body=%s", int(got), want, r.body)
	}
}

func (r phase4JHTTPResult) dataString(key string) string {
	data, ok := r.resp["data"].(map[string]any)
	if !ok {
		return ""
	}
	value, _ := data[key].(string)
	return value
}

func phase4JSeedAuthActors(t *testing.T, env *phase4JHTTPEnv) {
	t.Helper()
	now := time.Now()
	env.admin = &models.Admin{
		Username:     "phase4j_admin",
		PasswordHash: "hash",
		IsSuper:      true,
		CreatedAt:    now,
	}
	if err := env.db.Create(env.admin).Error; err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	env.user = &models.User{
		Email:           "phase4j-user@example.test",
		PasswordHash:    "hash",
		Status:          constants.UserStatusActive,
		EmailVerifiedAt: &now,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := env.db.Create(env.user).Error; err != nil {
		t.Fatalf("seed user: %v", err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(env.loginSecret), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash supplier password: %v", err)
	}
	for name, status := range map[string]string{
		"active":    models.SupplierStatusActive,
		"pending":   models.SupplierStatusPendingReview,
		"rejected":  models.SupplierStatusRejected,
		"disabled":  models.SupplierStatusDisabled,
		"other":     models.SupplierStatusActive,
		"no_handle": models.SupplierStatusActive,
	} {
		supplier := &models.Supplier{
			Username:     "phase4j_" + name,
			Email:        "phase4j-" + name + "@example.test",
			Phone:        phase4JPhone(name),
			PasswordHash: string(hash),
			DisplayName:  "phase4j " + name,
			Status:       status,
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		if err := env.supplierRepo.Create(supplier); err != nil {
			t.Fatalf("seed supplier %s: %v", name, err)
		}
		env.suppliers[name] = supplier
	}
}

func phase4JSeedAfterSaleData(t *testing.T, env *phase4JHTTPEnv) {
	t.Helper()
	now := time.Now()
	category := &models.Category{
		Slug:      "phase4j-after-sale",
		NameJSON:  models.JSON{"zh-CN": "phase4j"},
		IsActive:  true,
		CreatedAt: now,
	}
	if err := env.db.Create(category).Error; err != nil {
		t.Fatalf("seed category: %v", err)
	}
	price := models.NewMoneyFromDecimal(decimal.NewFromInt(10))
	product := &models.Product{
		CategoryID:       category.ID,
		Slug:             "phase4j-after-sale-product",
		TitleJSON:        models.JSON{"zh-CN": "phase4j product"},
		PriceAmount:      price,
		FulfillmentType:  "auto",
		StockDisplayMode: "exact",
		IsActive:         true,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := env.db.Create(product).Error; err != nil {
		t.Fatalf("seed product: %v", err)
	}
	sku := &models.ProductSKU{
		ProductID:      product.ID,
		SKUCode:        "DEFAULT",
		SpecValuesJSON: models.JSON{},
		PriceAmount:    price,
		IsActive:       true,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := env.db.Create(sku).Error; err != nil {
		t.Fatalf("seed sku: %v", err)
	}
	for name, canHandle := range map[string]bool{"active": true, "no_handle": false} {
		permission := &models.SupplierProductPermission{
			SupplierID:            env.suppliers[name].ID,
			ProductID:             product.ID,
			CanViewTotalStock:     true,
			CanAddStock:           true,
			CanDeleteOwnStock:     true,
			CanViewOwnStockDetail: true,
			CanHandleAfterSale:    canHandle,
			CanViewFullCard:       false,
			GrantedBy:             env.admin.ID,
			CreatedAt:             now,
			UpdatedAt:             now,
		}
		if err := env.supplierRepo.UpsertProductPermission(permission); err != nil {
			t.Fatalf("grant supplier permission %s: %v", name, err)
		}
	}
	env.activeTicket = phase4JCreateAssignedTicket(t, env, product.ID, sku.ID, env.suppliers["active"].ID, "PHASE4J-AS-001", env.activeSecret, "AS-PHASE4J-001")
	env.noHandleTicket = phase4JCreateAssignedTicket(t, env, product.ID, sku.ID, env.suppliers["no_handle"].ID, "PHASE4J-AS-002", "phase4j-card-secret-beta-0002", "AS-PHASE4J-002")
}

func phase4JCreateAssignedTicket(t *testing.T, env *phase4JHTTPEnv, productID, skuID, supplierID uint, orderNo, cardSecret, ticketNo string) *models.AfterSaleTicket {
	t.Helper()
	now := time.Now()
	price := models.NewMoneyFromDecimal(decimal.NewFromInt(10))
	order := &models.Order{
		OrderNo:        orderNo,
		UserID:         env.user.ID,
		Status:         constants.OrderStatusDelivered,
		Currency:       "USD",
		OriginalAmount: price,
		TotalAmount:    price,
		PaidAt:         &now,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := env.db.Create(order).Error; err != nil {
		t.Fatalf("seed order: %v", err)
	}
	item := &models.OrderItem{
		OrderID:            order.ID,
		ProductID:          productID,
		SKUID:              skuID,
		TitleJSON:          models.JSON{"zh-CN": "phase4j product"},
		UnitPrice:          price,
		OriginalUnitPrice:  price,
		TotalPrice:         price,
		OriginalTotalPrice: price,
		Quantity:           1,
		FulfillmentType:    "auto",
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	if err := env.db.Create(item).Error; err != nil {
		t.Fatalf("seed order item: %v", err)
	}
	hash, ok := cardhash.Generate(cardSecret)
	if !ok {
		t.Fatalf("generate card hash")
	}
	card := &models.CardSecret{
		ProductID:       productID,
		SKUID:           skuID,
		Secret:          cardSecret,
		CardHash:        &hash,
		SupplierID:      &supplierID,
		SourceType:      models.CardSecretSourceSupplier,
		AddedByType:     models.CardSecretActorSupplier,
		AddedByID:       &supplierID,
		Status:          models.CardSecretStatusUsed,
		ProblemStatus:   models.CardSecretProblemStatusReported,
		AfterSaleStatus: models.CardSecretAfterSaleStatusReported,
		OrderID:         &order.ID,
		UsedAt:          &now,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := env.db.Create(card).Error; err != nil {
		t.Fatalf("seed card: %v", err)
	}
	ticket := &models.AfterSaleTicket{
		TicketNo:          ticketNo,
		ReporterType:      service.AfterSaleActorUser,
		UserID:            &env.user.ID,
		OrderID:           order.ID,
		OrderItemID:       item.ID,
		ProductID:         productID,
		SKUID:             skuID,
		CardSecretID:      &card.ID,
		CardHash:          hash,
		SupplierID:        &supplierID,
		Status:            models.AfterSaleStatusWaitingSupplier,
		Reason:            "invalid_card",
		Description:       "phase4j test ticket",
		DesiredResolution: "replace",
		ContactJSON:       models.JSON{"email": "phase4j-contact@example.test"},
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if err := env.db.Create(ticket).Error; err != nil {
		t.Fatalf("seed ticket: %v", err)
	}
	return ticket
}

func (env *phase4JHTTPEnv) signSupplierToken(t *testing.T, supplier *models.Supplier) string {
	t.Helper()
	now := time.Now()
	return phase4JSignClaims(t, env.cfg.SupplierJWT.SecretKey, service.SupplierJWTClaims{
		SupplierID:   supplier.ID,
		Username:     supplier.Username,
		TokenVersion: supplier.TokenVersion,
		Typ:          service.TokenTypAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	})
}

func (env *phase4JHTTPEnv) signAdminToken(t *testing.T) string {
	t.Helper()
	now := time.Now()
	return phase4JSignClaims(t, env.cfg.JWT.SecretKey, service.JWTClaims{
		AdminID:      env.admin.ID,
		Username:     env.admin.Username,
		TokenVersion: env.admin.TokenVersion,
		Typ:          service.TokenTypAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	})
}

func (env *phase4JHTTPEnv) signUserToken(t *testing.T) string {
	t.Helper()
	now := time.Now()
	return phase4JSignClaims(t, env.cfg.UserJWT.SecretKey, service.UserJWTClaims{
		UserID:       env.user.ID,
		Email:        env.user.Email,
		TokenVersion: env.user.TokenVersion,
		Typ:          service.TokenTypAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	})
}

func phase4JSignClaims(t *testing.T, secret string, claims jwt.Claims) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return signed
}

func phase4JPhone(seed string) string {
	var sum int
	for _, r := range seed {
		sum = (sum*37 + int(r)) % 100000000
	}
	return "138" + fmt.Sprintf("%08d", sum)
}
