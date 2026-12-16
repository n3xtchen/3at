package config

import (
	"bufio"
	"log"
	"os"
	"strings"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Port                     string  `env:"APP_PORT" envDefault:"8080"`
	Env                      string  `env:"APP_ENV" envDefault:"development"`
	Secret                   string  `env:"APP_SECRET"`
	SeedData                 bool    `env:"APP_SEED_DATA" envDefault:"false"`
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
