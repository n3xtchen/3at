package testutils

import (
	"log"
	"os"
	"path/filepath"
	"syscall"

	"gorm.io/gorm"

	conf "github.com/n3xtchen/gin-3at/internal/config"
	m "github.com/n3xtchen/gin-3at/internal/model"
	"github.com/n3xtchen/gin-3at/internal/pkg"
	s "github.com/n3xtchen/gin-3at/internal/seed"
)

var testDBLockFile *os.File

func acquireTestDBLock() {
	lockPath := filepath.Join(os.TempDir(), "3at-backend-test-db.lock")
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		log.Fatalf("Failed to open test DB lock file: %v", err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		_ = f.Close()
		log.Fatalf("Failed to acquire test DB lock: %v", err)
	}
	testDBLockFile = f
}

func releaseTestDBLock() {
	if testDBLockFile == nil {
		return
	}
	_ = syscall.Flock(int(testDBLockFile.Fd()), syscall.LOCK_UN)
	_ = testDBLockFile.Close()
	testDBLockFile = nil
}

func dropAllTables(db *gorm.DB) error {
	db.Exec("SET FOREIGN_KEY_CHECKS = 0")
	err := db.Migrator().DropTable(
		&m.OrderItem{}, &m.Order{}, &m.Address{}, &m.CartItem{},
		&m.Favorite{}, &m.Product{}, &m.Category{}, &m.User{},
	)
	db.Exec("SET FOREIGN_KEY_CHECKS = 1")
	return err
}

func InitTestConfig() *conf.Config {
	log.Println("setup config")
	testConf := conf.InitConfig()
	if testConf.Secret == "" {
		// The integrated repository intentionally does not copy a local .env.
		// Tests need a deterministic signing key without weakening production config.
		testConf.Secret = "test-session-secret-1234567890"
	}
	log.Println("Config setup completed successfully.")
	return testConf
}

func InitTestDB(dbConf *conf.MySQLConfig) *gorm.DB {
	// Serialize test packages sharing the same MySQL database so concurrent
	// `go test ./...` runs do not drop/migrate tables under each other.
	acquireTestDBLock()

	db := pkg.InitMySQL(dbConf.User, dbConf.Password, dbConf.Host, dbConf.Port, dbConf.Database)

	// Tests use a shared MySQL database. Recreate the tables so stale schemas and
	// seed rows from a previous run cannot affect the current test suite.
	if err := dropAllTables(db); err != nil {
		releaseTestDBLock()
		log.Fatalf("Failed to reset test tables: %v", err)
	}

	if err := db.AutoMigrate(&m.User{}, &m.Category{}, &m.Product{}, &m.CartItem{}, &m.Favorite{}, &m.Address{}, &m.Order{}, &m.OrderItem{}); err != nil {
		releaseTestDBLock()
		log.Fatalf("Failed to migrate test database: %v", err)
	}

	log.Println("Database setup completed successfully.")

	return db
}

func SeedTestDB(db *gorm.DB) {

	log.Println("Database seeded with initial data.")

	// Seed UserSeed
	for _, user := range s.UserSeed {
		if err := db.Create(&user).Error; err != nil {
			log.Fatalf("Failed to seed user: %v", err)
		}
	}

	// Seed Categories
	for _, category := range s.CategorySeed {
		if err := db.Create(&category).Error; err != nil {
			log.Fatalf("Failed to seed category: %v", err)
		}
	}

	// Seed ProductSeed
	for _, product := range s.ProductSeed {
		if err := db.Create(&product).Error; err != nil {
			log.Fatalf("Failed to seed product: %v", err)
		}
	}

	// Seed AddressSeed
	for _, address := range s.AddressSeed {
		if err := db.Create(&address).Error; err != nil {
			log.Fatalf("Failed to seed address: %v", err)
		}
	}

	// seed OrderSeed
	for _, order := range s.OrderSeed {
		if err := db.Create(&order).Error; err != nil {
			log.Fatalf("Failed to seed order: %v", err)
		}
	}

	// Seed OrderItemSeed
	for _, orderItem := range s.OrderItemSeed {
		if err := db.Create(&orderItem).Error; err != nil {
			log.Fatalf("Failed to seed order item: %v", err)
		}
	}

}

func TeardownDB(db *gorm.DB) {
	defer releaseTestDBLock()
	log.Println("teardown DB")
	if err := dropAllTables(db); err != nil {
		log.Fatalf("Failed to drop tables: %v", err)
	}
	log.Println("Tables dropped successfully.")
}
