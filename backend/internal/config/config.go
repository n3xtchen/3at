package config

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"math"
	"net/netip"
	"os"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Port                     string  `env:"APP_PORT" envDefault:"8080"`
	Env                      string  `env:"APP_ENV" envDefault:"development"`
	Secret                   string  `env:"APP_SECRET"`
	SeedData                 bool    `env:"APP_SEED_DATA" envDefault:"false"`
	SessionMaxAge            int     `env:"SESSION_MAX_AGE_SECONDS" envDefault:"604800"`
	TrustedProxies           string  `env:"TRUSTED_PROXIES" envDefault:"127.0.0.1"`
	TaxRate                  float64 `env:"TAX_RATE" envDefault:"0.06625"`
	DeliveryFeeCents         int64   `env:"DELIVERY_FEE_CENTS" envDefault:"300"`
	MinDeliverySubtotalCents int64   `env:"MIN_DELIVERY_SUBTOTAL_CENTS" envDefault:"1500"`
	StoreName                string  `env:"STORE_NAME" envDefault:"3AT Bistro"`
	StoreShortName           string  `env:"STORE_SHORT_NAME"`
	StoreAddress             string  `env:"STORE_ADDRESS" envDefault:"123 Main St, New York, NY 10001"`
	StorePhone               string  `env:"STORE_PHONE" envDefault:"(212) 555-0199"`
	StoreTimezone            string  `env:"STORE_TIMEZONE" envDefault:"America/New_York"`
	PickupPrepMinMinutes     int     `env:"PICKUP_PREP_MIN_MINUTES" envDefault:"15"`
	PickupPrepMaxMinutes     int     `env:"PICKUP_PREP_MAX_MINUTES" envDefault:"20"`
	DeliveryETAMinMinutes    int     `env:"DELIVERY_ETA_MIN_MINUTES" envDefault:"40"`
	DeliveryETAMaxMinutes    int     `env:"DELIVERY_ETA_MAX_MINUTES" envDefault:"55"`
	TaxIncludesDeliveryFee   bool    `env:"TAX_INCLUDES_DELIVERY_FEE" envDefault:"false"`
	MySQL                    MySQLConfig
	Redis                    RedisConfig
	Stripe                   StripeConfig
}

type StripeConfig struct {
	SecretKey     string `env:"STRIPE_SECRET_KEY"`
	WebhookSecret string `env:"STRIPE_WEBHOOK_SECRET"`
	Currency      string `env:"STRIPE_CURRENCY" envDefault:"usd"`
}

type MySQLConfig struct {
	Host         string `env:"MYSQL_HOST" envDefault:"localhost"`
	Port         int    `env:"MYSQL_PORT" envDefault:"3306"`
	User         string `env:"MYSQL_USER" envDefault:"root"`
	Password     string `env:"MYSQL_PASSWORD"`
	Database     string `env:"MYSQL_DB" envDefault:"test"`
	TestDatabase string `env:"MYSQL_TEST_DB" envDefault:"test_unit"`
}

type RedisConfig struct {
	Host     string `env:"REDIS_HOST" envDefault:"localhost"`
	Port     int    `env:"REDIS_PORT" envDefault:"6379"`
	Password string `env:"REDIS_PASSWORD"`
	Database int    `env:"REDIS_DB" envDefault:"0"`
}

func InitConfig() *Config {
	if err := loadDotEnv(".env"); err != nil {
		log.Printf("warning: failed to load .env: %v", err)
	}

	var conf Config
	if err := env.Parse(&conf); err != nil {
		log.Fatal("MySQL config parse error:", err)
	}

	return &conf
}

const (
	demoSecret       = "1234567890abcdef"
	demoStoreName    = "3AT Bistro"
	demoStoreAddress = "123 Main St, New York, NY 10001"
	demoStorePhone   = "(212) 555-0199"
)

// IsProduction reports whether env represents the production environment,
// ignoring leading/trailing whitespace and letter case.
func IsProduction(env string) bool {
	return strings.EqualFold(strings.TrimSpace(env), "production")
}

// ValidateConfig checks general configuration invariants across all environments
// and enforces strict security and store-identity requirements in production.
func ValidateConfig(cfg *Config) error {
	if cfg == nil {
		return errors.New("config must not be nil")
	}

	var errs []error

	if cfg.SessionMaxAge <= 0 {
		errs = append(errs, fmt.Errorf("SESSION_MAX_AGE_SECONDS must be > 0, got %d", cfg.SessionMaxAge))
	}
	if math.IsNaN(cfg.TaxRate) || math.IsInf(cfg.TaxRate, 0) || cfg.TaxRate < 0 || cfg.TaxRate >= 1 {
		errs = append(errs, fmt.Errorf("TAX_RATE must be a finite value in [0, 1), got %v", cfg.TaxRate))
	}
	if cfg.DeliveryFeeCents < 0 {
		errs = append(errs, fmt.Errorf("DELIVERY_FEE_CENTS must be >= 0, got %d", cfg.DeliveryFeeCents))
	}
	if cfg.MinDeliverySubtotalCents < 0 {
		errs = append(errs, fmt.Errorf("MIN_DELIVERY_SUBTOTAL_CENTS must be >= 0, got %d", cfg.MinDeliverySubtotalCents))
	}

	tz := strings.TrimSpace(cfg.StoreTimezone)
	if tz == "" {
		errs = append(errs, errors.New("STORE_TIMEZONE must not be empty"))
	} else if _, err := time.LoadLocation(tz); err != nil {
		errs = append(errs, fmt.Errorf("STORE_TIMEZONE %q is invalid: %w", cfg.StoreTimezone, err))
	}

	for _, rawProxy := range strings.Split(cfg.TrustedProxies, ",") {
		proxy := strings.TrimSpace(rawProxy)
		if proxy == "" {
			continue
		}
		if addr, err := netip.ParseAddr(proxy); err == nil && addr.Zone() == "" {
			continue
		}
		if _, err := netip.ParsePrefix(proxy); err == nil {
			continue
		}
		errs = append(errs, fmt.Errorf("TRUSTED_PROXIES contains invalid IP or CIDR %q", proxy))
	}

	secret := strings.TrimSpace(cfg.Secret)
	if secret == "" {
		errs = append(errs, errors.New("APP_SECRET must not be empty"))
	} else if IsProduction(cfg.Env) && (strings.EqualFold(secret, demoSecret) || len(secret) < 32) {
		errs = append(errs, errors.New("APP_SECRET must be at least 32 characters in production and must not use the example value"))
	}

	if IsProduction(cfg.Env) {
		validateProdStoreField := func(envName, val, demoDefault string) {
			trimmed := strings.TrimSpace(val)
			if trimmed == "" || strings.Contains(strings.ToLower(trimmed), strings.ToLower(demoDefault)) {
				errs = append(errs, fmt.Errorf("%s must be explicitly configured in production and must not contain demo default %q", envName, demoDefault))
			}
		}
		validateProdStoreField("STORE_NAME", cfg.StoreName, demoStoreName)
		validateProdStoreField("STORE_ADDRESS", cfg.StoreAddress, demoStoreAddress)
		validateProdStoreField("STORE_PHONE", cfg.StorePhone, demoStorePhone)

		if strings.TrimSpace(cfg.Stripe.SecretKey) == "" {
			errs = append(errs, errors.New("STRIPE_SECRET_KEY must not be empty in production"))
		}
		if strings.TrimSpace(cfg.Stripe.WebhookSecret) == "" {
			errs = append(errs, errors.New("STRIPE_WEBHOOK_SECRET must not be empty in production"))
		}
		if cfg.SeedData {
			errs = append(errs, errors.New("APP_SEED_DATA must be false in production"))
		}
	}

	return errors.Join(errs...)
}

// loadDotEnv loads KEY=VALUE pairs from path into process env without
// overriding variables already set in the environment.
func loadDotEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		if key == "" {
			continue
		}
		val := strings.TrimSpace(line[idx+1:])
		if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
	return scanner.Err()
}
