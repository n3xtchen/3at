package config

import (
	"math"
	"os"
	"path/filepath"
	"strings"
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

func validProductionConfig() *Config {
	return &Config{
		Env:                      "production",
		Secret:                   "0123456789abcdef0123456789abcdef",
		SeedData:                 false,
		SessionMaxAge:            604800,
		TrustedProxies:           "127.0.0.1",
		TaxRate:                  0.06625,
		DeliveryFeeCents:         300,
		MinDeliverySubtotalCents: 1500,
		StoreName:                "Golden Lotus Kitchen",
		StoreAddress:             "88 Oak Ave, Jersey City, NJ 07302",
		StorePhone:               "(201) 555-0142",
		StoreTimezone:            "America/New_York",
		Stripe: StripeConfig{
			SecretKey:     "sk_live_example",
			WebhookSecret: "whsec_example",
			Currency:      "usd",
		},
	}
}

func TestSessionAndProxyConfigDefaultsAndOverrides(t *testing.T) {
	t.Setenv("SESSION_MAX_AGE_SECONDS", "")
	t.Setenv("TRUSTED_PROXIES", "")
	_ = os.Unsetenv("SESSION_MAX_AGE_SECONDS")
	_ = os.Unsetenv("TRUSTED_PROXIES")

	conf := InitConfig()
	if conf.SessionMaxAge != 604800 {
		t.Fatalf("expected default SessionMaxAge=604800, got %d", conf.SessionMaxAge)
	}
	if conf.TrustedProxies != "127.0.0.1" {
		t.Fatalf("expected default TrustedProxies=127.0.0.1, got %q", conf.TrustedProxies)
	}

	t.Setenv("SESSION_MAX_AGE_SECONDS", "3600")
	t.Setenv("TRUSTED_PROXIES", "127.0.0.1,10.0.0.0/8")
	confOverride := InitConfig()
	if confOverride.SessionMaxAge != 3600 {
		t.Fatalf("expected SessionMaxAge=3600, got %d", confOverride.SessionMaxAge)
	}
	if confOverride.TrustedProxies != "127.0.0.1,10.0.0.0/8" {
		t.Fatalf("expected TrustedProxies override, got %q", confOverride.TrustedProxies)
	}
}

func TestIsProduction(t *testing.T) {
	cases := []struct {
		env  string
		want bool
	}{
		{"production", true},
		{"PRODUCTION", true},
		{"  Production  ", true},
		{"\tproduction\n", true},
		{"development", false},
		{"staging", false},
		{"", false},
	}

	for _, tc := range cases {
		if got := IsProduction(tc.env); got != tc.want {
			t.Fatalf("IsProduction(%q) = %v, want %v", tc.env, got, tc.want)
		}
	}
}

func TestValidateConfig(t *testing.T) {
	t.Run("nil config fails", func(t *testing.T) {
		err := ValidateConfig(nil)
		if err == nil || !strings.Contains(err.Error(), "nil") {
			t.Fatalf("expected nil config error, got %v", err)
		}
	})

	t.Run("complete production config passes", func(t *testing.T) {
		if err := ValidateConfig(validProductionConfig()); err != nil {
			t.Fatalf("expected valid production config to pass, got: %v", err)
		}
	})

	t.Run("uppercase padded production env is normalized and passes when valid", func(t *testing.T) {
		cfg := validProductionConfig()
		cfg.Env = "  PRODUCTION  "
		if err := ValidateConfig(cfg); err != nil {
			t.Fatalf("expected valid padded uppercase production config to pass, got: %v", err)
		}
	})

	t.Run("uppercase padded production env enforces strict checks", func(t *testing.T) {
		cfg := validProductionConfig()
		cfg.Env = "  PRODUCTION  "
		cfg.Secret = "short-secret"
		cfg.SeedData = true
		err := ValidateConfig(cfg)
		if err == nil || !strings.Contains(err.Error(), "APP_SECRET") || !strings.Contains(err.Error(), "APP_SEED_DATA") {
			t.Fatalf("expected production validation errors for padded uppercase APP_ENV, got: %v", err)
		}
	})

	t.Run("development config with demo defaults passes", func(t *testing.T) {
		cfg := &Config{
			Env:                      "development",
			Secret:                   "1234567890abcdef",
			SeedData:                 true,
			SessionMaxAge:            604800,
			TrustedProxies:           "127.0.0.1",
			TaxRate:                  0.06625,
			DeliveryFeeCents:         300,
			MinDeliverySubtotalCents: 1500,
			StoreName:                "3AT Bistro",
			StoreAddress:             "123 Main St, New York, NY 10001",
			StorePhone:               "(212) 555-0199",
			StoreTimezone:            "America/New_York",
		}
		if err := ValidateConfig(cfg); err != nil {
			t.Fatalf("expected development config to pass, got: %v", err)
		}
	})

	t.Run("development empty or whitespace secret fails", func(t *testing.T) {
		for _, secret := range []string{"", "   "} {
			cfg := &Config{
				Env:            "development",
				Secret:         secret,
				SessionMaxAge:  604800,
				TrustedProxies: "127.0.0.1",
				TaxRate:        0.06625,
				StoreTimezone:  "America/New_York",
			}
			err := ValidateConfig(cfg)
			if err == nil || !strings.Contains(err.Error(), "APP_SECRET") {
				t.Fatalf("expected APP_SECRET error for secret=%q, got %v", secret, err)
			}
		}
	})

	t.Run("boundary values pass", func(t *testing.T) {
		cfg := validProductionConfig()
		cfg.SessionMaxAge = 1
		cfg.TaxRate = 0
		cfg.DeliveryFeeCents = 0
		cfg.MinDeliverySubtotalCents = 0
		cfg.Secret = strings.Repeat("a", 32)
		cfg.TrustedProxies = "::1, 10.0.0.0/8, fd00::/8"
		if err := ValidateConfig(cfg); err != nil {
			t.Fatalf("expected boundary values to pass, got: %v", err)
		}

		cfg.TaxRate = 0.9999
		cfg.TrustedProxies = ""
		if err := ValidateConfig(cfg); err != nil {
			t.Fatalf("expected TaxRate=0.9999 and empty TrustedProxies to pass, got: %v", err)
		}
	})

	cases := []struct {
		name    string
		mutate  func(*Config)
		wantErr string
	}{
		{
			name: "production empty secret",
			mutate: func(c *Config) {
				c.Secret = ""
			},
			wantErr: "APP_SECRET",
		},
		{
			name: "production weak secret",
			mutate: func(c *Config) {
				c.Secret = "short-secret"
			},
			wantErr: "APP_SECRET",
		},
		{
			name: "production 31 char secret",
			mutate: func(c *Config) {
				c.Secret = strings.Repeat("a", 31)
			},
			wantErr: "APP_SECRET",
		},
		{
			name: "production padded short secret",
			mutate: func(c *Config) {
				c.Secret = "   " + strings.Repeat("a", 31) + "   "
			},
			wantErr: "APP_SECRET",
		},
		{
			name: "production example secret",
			mutate: func(c *Config) {
				c.Secret = "1234567890abcdef"
			},
			wantErr: "APP_SECRET",
		},
		{
			name: "production demo store name",
			mutate: func(c *Config) {
				c.StoreName = "3AT Bistro"
			},
			wantErr: "STORE_NAME",
		},
		{
			name: "production case-insensitive demo store name",
			mutate: func(c *Config) {
				c.StoreName = "My 3at bistro Express"
			},
			wantErr: "STORE_NAME",
		},
		{
			name: "production empty store name",
			mutate: func(c *Config) {
				c.StoreName = "   "
			},
			wantErr: "STORE_NAME",
		},
		{
			name: "production demo store address",
			mutate: func(c *Config) {
				c.StoreAddress = "123 Main St, New York, NY 10001"
			},
			wantErr: "STORE_ADDRESS",
		},
		{
			name: "production case-insensitive demo store address",
			mutate: func(c *Config) {
				c.StoreAddress = "123 MAIN ST, NEW YORK, NY 10001"
			},
			wantErr: "STORE_ADDRESS",
		},
		{
			name: "production demo store phone",
			mutate: func(c *Config) {
				c.StorePhone = "(212) 555-0199"
			},
			wantErr: "STORE_PHONE",
		},
		{
			name: "production empty store phone",
			mutate: func(c *Config) {
				c.StorePhone = ""
			},
			wantErr: "STORE_PHONE",
		},
		{
			name: "production missing stripe secret key",
			mutate: func(c *Config) {
				c.Stripe.SecretKey = ""
			},
			wantErr: "STRIPE_SECRET_KEY",
		},
		{
			name: "production missing stripe webhook secret",
			mutate: func(c *Config) {
				c.Stripe.WebhookSecret = ""
			},
			wantErr: "STRIPE_WEBHOOK_SECRET",
		},
		{
			name: "production seed data enabled",
			mutate: func(c *Config) {
				c.SeedData = true
			},
			wantErr: "APP_SEED_DATA",
		},
		{
			name: "zero session max age",
			mutate: func(c *Config) {
				c.SessionMaxAge = 0
			},
			wantErr: "SESSION_MAX_AGE_SECONDS",
		},
		{
			name: "negative session max age",
			mutate: func(c *Config) {
				c.SessionMaxAge = -10
			},
			wantErr: "SESSION_MAX_AGE_SECONDS",
		},
		{
			name: "empty timezone",
			mutate: func(c *Config) {
				c.StoreTimezone = "  "
			},
			wantErr: "STORE_TIMEZONE",
		},
		{
			name: "invalid timezone",
			mutate: func(c *Config) {
				c.StoreTimezone = "Invalid/Timezone"
			},
			wantErr: "STORE_TIMEZONE",
		},
		{
			name: "negative tax rate",
			mutate: func(c *Config) {
				c.TaxRate = -0.01
			},
			wantErr: "TAX_RATE",
		},
		{
			name: "tax rate equal to 1",
			mutate: func(c *Config) {
				c.TaxRate = 1.0
			},
			wantErr: "TAX_RATE",
		},
		{
			name: "tax rate greater than 1",
			mutate: func(c *Config) {
				c.TaxRate = 1.25
			},
			wantErr: "TAX_RATE",
		},
		{
			name: "tax rate NaN",
			mutate: func(c *Config) {
				c.TaxRate = math.NaN()
			},
			wantErr: "TAX_RATE",
		},
		{
			name: "tax rate +Inf",
			mutate: func(c *Config) {
				c.TaxRate = math.Inf(1)
			},
			wantErr: "TAX_RATE",
		},
		{
			name: "tax rate -Inf",
			mutate: func(c *Config) {
				c.TaxRate = math.Inf(-1)
			},
			wantErr: "TAX_RATE",
		},
		{
			name: "negative delivery fee",
			mutate: func(c *Config) {
				c.DeliveryFeeCents = -1
			},
			wantErr: "DELIVERY_FEE_CENTS",
		},
		{
			name: "negative min delivery subtotal",
			mutate: func(c *Config) {
				c.MinDeliverySubtotalCents = -1
			},
			wantErr: "MIN_DELIVERY_SUBTOTAL_CENTS",
		},
		{
			name: "invalid trusted proxy ip",
			mutate: func(c *Config) {
				c.TrustedProxies = "not-an-ip"
			},
			wantErr: "TRUSTED_PROXIES",
		},
		{
			name: "invalid trusted proxy cidr",
			mutate: func(c *Config) {
				c.TrustedProxies = "127.0.0.1, 10.0.0.0/33"
			},
			wantErr: "TRUSTED_PROXIES",
		},
		{
			name: "invalid trusted proxy hostname",
			mutate: func(c *Config) {
				c.TrustedProxies = "localhost"
			},
			wantErr: "TRUSTED_PROXIES",
		},
		{
			name: "invalid trusted proxy ipv6 zone",
			mutate: func(c *Config) {
				c.TrustedProxies = "fe80::1%eth0"
			},
			wantErr: "TRUSTED_PROXIES",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := validProductionConfig()
			tc.mutate(cfg)
			err := ValidateConfig(cfg)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tc.wantErr, err.Error())
			}
		})
	}
}
