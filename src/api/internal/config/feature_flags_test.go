package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestNewModulesAreDisabledByDefault(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	cfg := Load()
	if cfg.Features.SupplierPortalEnabled {
		t.Fatal("supplier portal must be disabled by default")
	}
	if cfg.Features.SupplierRegistrationEnabled {
		t.Fatal("supplier registration must be disabled by default")
	}
	if cfg.Features.AfterSaleEnabled {
		t.Fatal("after-sale module must be disabled by default")
	}
}

func TestLoadReadsRedisAndQueueHostsFromConfig(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.yml"), []byte(`
redis:
  enabled: true
  host: redis
  port: 6379
  db: 0
  prefix: stg
queue:
  enabled: true
  host: redis
  port: 6379
  db: 1
  concurrency: 2
  queues:
    default: 2
    critical: 1
cors:
  allowed_origins:
    - https://staging-shop.example.com
    - https://staging-admin.example.com
  allowed_headers:
    - Content-Type
    - Authorization
    - X-Lang
features:
  supplier_portal_enabled: true
  supplier_registration_enabled: true
  after_sale_enabled: true
`), 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("get wd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir temp config dir: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(wd)
	})

	cfg := Load()
	if cfg.Redis.Host != "redis" {
		t.Fatalf("redis host = %q, want redis", cfg.Redis.Host)
	}
	if cfg.Queue.Host != "redis" {
		t.Fatalf("queue host = %q, want redis", cfg.Queue.Host)
	}
	if cfg.Redis.DB != 0 || cfg.Queue.DB != 1 {
		t.Fatalf("redis db=%d queue db=%d, want 0 and 1", cfg.Redis.DB, cfg.Queue.DB)
	}
	if !cfg.Features.SupplierPortalEnabled || !cfg.Features.SupplierRegistrationEnabled || !cfg.Features.AfterSaleEnabled {
		t.Fatal("feature flags were not read from config")
	}
	if !containsHeader(cfg.CORS.AllowedHeaders, "x-lang") {
		t.Fatalf("cors allowed headers = %v, want X-Lang", cfg.CORS.AllowedHeaders)
	}
	if !containsHeader(cfg.CORS.AllowedOrigins, "https://staging-shop.example.com") ||
		!containsHeader(cfg.CORS.AllowedOrigins, "https://staging-admin.example.com") {
		t.Fatalf("cors allowed origins = %v, want staging origins", cfg.CORS.AllowedOrigins)
	}
}

func TestDefaultCORSAllowedHeadersIncludesXLang(t *testing.T) {
	headers := DefaultCORSAllowedHeaders()
	if !containsHeader(headers, "x-lang") {
		t.Fatalf("default cors allowed headers = %v, want X-Lang", headers)
	}
}

func TestApplyFeatureOverridesFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yml")
	if err := os.WriteFile(path, []byte(`
features:
  supplier_portal_enabled: true
  supplier_registration_enabled: true
  after_sale_enabled: false
`), 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg := &Config{}
	applyFeatureOverridesFromFile(cfg, path)

	if !cfg.Features.SupplierPortalEnabled {
		t.Fatal("supplier_portal_enabled should be read from file")
	}
	if !cfg.Features.SupplierRegistrationEnabled {
		t.Fatal("supplier_registration_enabled should be read from file")
	}
	if cfg.Features.AfterSaleEnabled {
		t.Fatal("after_sale_enabled should remain false from file")
	}
}

func TestApplyCORSListOverridesFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yml")
	if err := os.WriteFile(path, []byte(`
cors:
  allowed_origins:
    - https://staging-shop.example.com
    - https://staging-admin.example.com
    - https://staging-supplier.example.com
  allowed_methods:
    - GET
    - POST
    - OPTIONS
  allowed_headers:
    - Content-Type
    - X-Lang
`), 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg := &Config{CORS: CORSConfig{
		AllowedOrigins: []string{"*"},
		AllowedMethods: DefaultCORSAllowedMethods(),
		AllowedHeaders: DefaultCORSAllowedHeaders(),
	}}
	applyCORSListOverridesFromFile(cfg, path)

	if containsHeader(cfg.CORS.AllowedOrigins, "*") {
		t.Fatalf("cors allowed origins = %v, should not keep wildcard", cfg.CORS.AllowedOrigins)
	}
	if !containsHeader(cfg.CORS.AllowedOrigins, "https://staging-supplier.example.com") {
		t.Fatalf("cors allowed origins = %v, want supplier staging origin", cfg.CORS.AllowedOrigins)
	}
	if !containsHeader(cfg.CORS.AllowedMethods, "OPTIONS") {
		t.Fatalf("cors allowed methods = %v, want OPTIONS", cfg.CORS.AllowedMethods)
	}
	if !containsHeader(cfg.CORS.AllowedHeaders, "X-Lang") {
		t.Fatalf("cors allowed headers = %v, want X-Lang", cfg.CORS.AllowedHeaders)
	}
}

func containsHeader(headers []string, want string) bool {
	for _, header := range headers {
		if strings.EqualFold(strings.TrimSpace(header), strings.TrimSpace(want)) {
			return true
		}
	}
	return false
}
