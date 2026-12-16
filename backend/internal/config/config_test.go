package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfig(t *testing.T) {
	conf := InitConfig()
	t.Log(conf)
}

func TestLoadDotEnvDoesNotOverrideExistingEnv(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	content := "# comment\nAPP_PORT=9090\nSTRIPE_CURRENCY='eur'\nexport STRIPE_SECRET_KEY=\"sk_test_from_file\"\n"
	if err := os.WriteFile(envPath, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp .env: %v", err)
	}

	t.Setenv("APP_PORT", "8081")
	t.Setenv("STRIPE_CURRENCY", "")
	_ = os.Unsetenv("STRIPE_CURRENCY")
	_ = os.Unsetenv("STRIPE_SECRET_KEY")
	t.Cleanup(func() {
		_ = os.Unsetenv("STRIPE_CURRENCY")
		_ = os.Unsetenv("STRIPE_SECRET_KEY")
	})

	if err := loadDotEnv(envPath); err != nil {
		t.Fatalf("loadDotEnv returned error: %v", err)
	}

	if got := os.Getenv("APP_PORT"); got != "8081" {
		t.Fatalf("expected existing APP_PORT=8081 to be preserved, got %q", got)
	}
	if got := os.Getenv("STRIPE_CURRENCY"); got != "eur" {
		t.Fatalf("expected STRIPE_CURRENCY=eur, got %q", got)
	}
	if got := os.Getenv("STRIPE_SECRET_KEY"); got != "sk_test_from_file" {
		t.Fatalf("expected STRIPE_SECRET_KEY=sk_test_from_file, got %q", got)
	}
}

func TestTaxRateDefaultAndOverride(t *testing.T) {
	t.Setenv("TAX_RATE", "")
	_ = os.Unsetenv("TAX_RATE")
	conf := InitConfig()
	if conf.TaxRate != 0.06625 {
		t.Fatalf("expected default NJ TaxRate=0.06625, got %v", conf.TaxRate)
	}

	t.Setenv("TAX_RATE", "0.07")
	confOverride := InitConfig()
	if confOverride.TaxRate != 0.07 {
		t.Fatalf("expected overridden TaxRate=0.07, got %v", confOverride.TaxRate)
	}
}

func TestStoreExtraEnvVars(t *testing.T) {
	t.Setenv("STORE_SHORT_NAME", "HGF")
	t.Setenv("PICKUP_PREP_MIN_MINUTES", "10")
	t.Setenv("PICKUP_PREP_MAX_MINUTES", "15")
	t.Setenv("DELIVERY_ETA_MIN_MINUTES", "30")
	t.Setenv("DELIVERY_ETA_MAX_MINUTES", "45")
	t.Setenv("TAX_INCLUDES_DELIVERY_FEE", "true")

	conf := InitConfig()
	if conf.StoreShortName != "HGF" {
		t.Fatalf("expected StoreShortName=HGF, got %q", conf.StoreShortName)
	}
	if conf.PickupPrepMinMinutes != 10 || conf.PickupPrepMaxMinutes != 15 {
		t.Fatalf("unexpected pickup prep minutes: %d-%d", conf.PickupPrepMinMinutes, conf.PickupPrepMaxMinutes)
	}
	if conf.DeliveryETAMinMinutes != 30 || conf.DeliveryETAMaxMinutes != 45 {
		t.Fatalf("unexpected delivery eta minutes: %d-%d", conf.DeliveryETAMinMinutes, conf.DeliveryETAMaxMinutes)
	}
	if !conf.TaxIncludesDeliveryFee {
		t.Fatalf("expected TaxIncludesDeliveryFee=true")
	}
}
