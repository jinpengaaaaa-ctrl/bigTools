package router

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/http/response"
	"github.com/dujiao-next/internal/models"
	"github.com/dujiao-next/internal/repository"
	"github.com/dujiao-next/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

func setupSupplierMiddlewareRepo(t *testing.T) (*gorm.DB, repository.SupplierRepository, repository.AdminRepository) {
	t.Helper()
	dsn := fmt.Sprintf("file:supplier_middleware_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&models.Supplier{}, &models.Admin{}, &models.User{}); err != nil {
		t.Fatalf("auto migrate middleware tables: %v", err)
	}
	return db, repository.NewSupplierRepository(db), repository.NewAdminRepository(db)
}

func runSupplierMiddleware(t *testing.T, repo repository.SupplierRepository, token string, path string) int {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(SupplierJWTAuthMiddleware(middlewareTestSecret, repo))
	r.GET("/supplier/me", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	r.GET("/supplier/products", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	r.ServeHTTP(w, req)
	return businessStatusCode(t, w)
}

func runAdminMiddlewareWithToken(t *testing.T, repo repository.AdminRepository, token string) int {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(JWTAuthMiddleware(middlewareTestSecret, repo))
	r.GET("/admin/suppliers", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin/suppliers", nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	r.ServeHTTP(w, req)
	return businessStatusCode(t, w)
}

func businessStatusCode(t *testing.T, w *httptest.ResponseRecorder) int {
	t.Helper()
	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v body=%s", err, w.Body.String())
	}
	if okVal, hasOK := resp["ok"]; hasOK {
		if ok, _ := okVal.(bool); ok {
			return http.StatusOK
		}
	}
	if sc, ok := resp["status_code"].(float64); ok {
		return int(sc)
	}
	t.Fatalf("unexpected response body: %s", w.Body.String())
	return 0
}

func TestSupplierFeatureGateDisabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := &config.Config{}
	r := gin.New()
	r.Use(SupplierFeatureGateMiddleware(cfg))
	r.GET("/supplier/me", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/supplier/me", nil)
	r.ServeHTTP(w, req)
	if got := businessStatusCode(t, w); got != response.CodeForbidden {
		t.Fatalf("feature disabled status_code = %d, want %d", got, response.CodeForbidden)
	}
}

func TestAfterSaleFeatureGateDisabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := &config.Config{}
	r := gin.New()
	r.Use(AfterSaleFeatureGateMiddleware(cfg))
	r.POST("/after-sales", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/after-sales", nil)
	r.ServeHTTP(w, req)
	if got := businessStatusCode(t, w); got != response.CodeForbidden {
		t.Fatalf("after-sale feature disabled status_code = %d, want %d", got, response.CodeForbidden)
	}
}

func TestSupplierJWTMiddlewareAcceptsActiveSupplier(t *testing.T) {
	_, supplierRepo, _ := setupSupplierMiddlewareRepo(t)
	supplier := seedMiddlewareSupplier(t, supplierRepo, "active_supplier", models.SupplierStatusActive)
	token := signSupplierMiddlewareToken(t, supplier)

	got := runSupplierMiddleware(t, supplierRepo, token, "/supplier/me")
	if got != http.StatusOK {
		t.Fatalf("active supplier token status_code = %d, want 200", got)
	}
}

func TestSupplierJWTMiddlewareRejectsUserAndAdminTokens(t *testing.T) {
	_, supplierRepo, _ := setupSupplierMiddlewareRepo(t)
	now := time.Now()
	userToken := signToken(t, service.UserJWTClaims{
		UserID:       1,
		Email:        "user@example.com",
		TokenVersion: 0,
		Typ:          service.TokenTypAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	})
	adminToken := signToken(t, service.JWTClaims{
		AdminID:      1,
		Username:     "admin",
		TokenVersion: 0,
		Typ:          service.TokenTypAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	})

	if got := runSupplierMiddleware(t, supplierRepo, userToken, "/supplier/me"); got != response.CodeUnauthorized {
		t.Fatalf("user token against supplier API status_code = %d, want %d", got, response.CodeUnauthorized)
	}
	if got := runSupplierMiddleware(t, supplierRepo, adminToken, "/supplier/me"); got != response.CodeUnauthorized {
		t.Fatalf("admin token against supplier API status_code = %d, want %d", got, response.CodeUnauthorized)
	}
}

func TestSupplierJWTMiddlewareRejectsInactiveSuppliers(t *testing.T) {
	_, supplierRepo, _ := setupSupplierMiddlewareRepo(t)
	pending := seedMiddlewareSupplier(t, supplierRepo, "pending_supplier", models.SupplierStatusPendingReview)
	rejected := seedMiddlewareSupplier(t, supplierRepo, "rejected_supplier", models.SupplierStatusRejected)
	disabled := seedMiddlewareSupplier(t, supplierRepo, "disabled_supplier", models.SupplierStatusDisabled)

	for _, path := range []string{"/supplier/me", "/supplier/products"} {
		if got := runSupplierMiddleware(t, supplierRepo, signSupplierMiddlewareToken(t, pending), path); got != response.CodeUnauthorized {
			t.Fatalf("pending supplier path %s status_code = %d, want %d", path, got, response.CodeUnauthorized)
		}
		if got := runSupplierMiddleware(t, supplierRepo, signSupplierMiddlewareToken(t, rejected), path); got != response.CodeUnauthorized {
			t.Fatalf("rejected supplier path %s status_code = %d, want %d", path, got, response.CodeUnauthorized)
		}
		if got := runSupplierMiddleware(t, supplierRepo, signSupplierMiddlewareToken(t, disabled), path); got != response.CodeUnauthorized {
			t.Fatalf("disabled supplier path %s status_code = %d, want %d", path, got, response.CodeUnauthorized)
		}
	}
}

func TestSupplierJWTMiddlewareRejectsMalformedToken(t *testing.T) {
	_, supplierRepo, _ := setupSupplierMiddlewareRepo(t)
	if got := runSupplierMiddleware(t, supplierRepo, "not-a-jwt", "/supplier/me"); got != response.CodeUnauthorized {
		t.Fatalf("malformed supplier token status_code = %d, want %d", got, response.CodeUnauthorized)
	}
}

func TestSupplierJWTMiddlewareRejectsOldTokenAfterSupplierDisabled(t *testing.T) {
	_, supplierRepo, _ := setupSupplierMiddlewareRepo(t)
	supplier := seedMiddlewareSupplier(t, supplierRepo, "stale_supplier", models.SupplierStatusActive)
	token := signSupplierMiddlewareToken(t, supplier)
	if got := runSupplierMiddleware(t, supplierRepo, token, "/supplier/me"); got != http.StatusOK {
		t.Fatalf("active supplier token before disable status_code = %d, want 200", got)
	}

	now := time.Now()
	supplier.Status = models.SupplierStatusDisabled
	supplier.TokenVersion++
	supplier.TokenInvalidBefore = &now
	supplier.UpdatedAt = now
	if err := supplierRepo.Update(supplier); err != nil {
		t.Fatalf("disable supplier: %v", err)
	}
	if got := runSupplierMiddleware(t, supplierRepo, token, "/supplier/me"); got != response.CodeUnauthorized {
		t.Fatalf("old supplier token after disable status_code = %d, want %d", got, response.CodeUnauthorized)
	}
}

func TestSupplierTokenCannotAccessAdminMiddleware(t *testing.T) {
	_, supplierRepo, adminRepo := setupSupplierMiddlewareRepo(t)
	supplier := seedMiddlewareSupplier(t, supplierRepo, "admin_blocked_supplier", models.SupplierStatusActive)
	token := signSupplierMiddlewareToken(t, supplier)

	if got := runAdminMiddlewareWithToken(t, adminRepo, token); got != response.CodeUnauthorized {
		t.Fatalf("supplier token against admin API status_code = %d, want %d", got, response.CodeUnauthorized)
	}
}

func seedMiddlewareSupplier(t *testing.T, repo repository.SupplierRepository, username string, status string) *models.Supplier {
	t.Helper()
	now := time.Now()
	supplier := &models.Supplier{
		Username:     username,
		Email:        username + "@example.com",
		Phone:        supplierMiddlewareTestPhone(username),
		PasswordHash: "hash",
		DisplayName:  username,
		Status:       status,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := repo.Create(supplier); err != nil {
		t.Fatalf("seed supplier %s: %v", username, err)
	}
	return supplier
}

func supplierMiddlewareTestPhone(seed string) string {
	var sum int
	for _, r := range seed {
		sum = (sum*31 + int(r)) % 100000000
	}
	return "137" + fmt.Sprintf("%08d", sum)
}

func signSupplierMiddlewareToken(t *testing.T, supplier *models.Supplier) string {
	t.Helper()
	now := time.Now()
	return signToken(t, service.SupplierJWTClaims{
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
