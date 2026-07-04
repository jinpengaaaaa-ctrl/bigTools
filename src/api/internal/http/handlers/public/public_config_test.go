package public

import (
	"testing"

	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/provider"
)

func TestPublicFeatureFlagsExposeOnlySafeBooleans(t *testing.T) {
	h := &Handler{Container: &provider.Container{Config: &config.Config{
		Features: config.FeatureConfig{
			SupplierPortalEnabled:       true,
			SupplierRegistrationEnabled: false,
			AfterSaleEnabled:            true,
		},
	}}}

	flags := h.publicFeatureFlags()
	if len(flags) != 3 {
		t.Fatalf("feature flag count = %d, want 3", len(flags))
	}
	if !flags["supplier_portal_enabled"] {
		t.Fatalf("supplier_portal_enabled = false, want true")
	}
	if flags["supplier_registration_enabled"] {
		t.Fatalf("supplier_registration_enabled = true, want false")
	}
	if !flags["after_sale_enabled"] {
		t.Fatalf("after_sale_enabled = false, want true")
	}
	if _, ok := flags["jwt"]; ok {
		t.Fatalf("public feature flags must not expose jwt")
	}
}

func TestPublicFeatureFlagsDefaultClosedWithoutConfig(t *testing.T) {
	flags := (&Handler{}).publicFeatureFlags()
	for key, value := range flags {
		if value {
			t.Fatalf("%s = true, want false", key)
		}
	}
}
