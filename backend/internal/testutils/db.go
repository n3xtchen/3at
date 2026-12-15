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
		&m.Favorite{}, &m.VariantModifierGroup{}, &m.ModifierOption{},
		&m.ModifierGroup{}, &m.ProductVariant{}, &m.Product{},
		&m.Category{}, &m.StoreSchedule{}, &m.User{},
	)
	db.Exec("SET FOREIGN_KEY_CHECKS = 1")
	return err
}

func InitTestConfig() *conf.Config {
	log.Println("setup config")
	testConf := conf.InitConfig()
	if testConf.Secret == "" {
		testConf.Secret = "test-session-secret-1234567890"
	}
	log.Println("Config setup completed successfully.")
	return testConf
}

func InitTestDB(dbConf *conf.MySQLConfig) *gorm.DB {
	acquireTestDBLock()

	db := pkg.InitMySQL(dbConf.User, dbConf.Password, dbConf.Host, dbConf.Port, dbConf.Database)

	if err := dropAllTables(db); err != nil {
		releaseTestDBLock()
		log.Fatalf("Failed to reset test tables: %v", err)
	}

	if err := m.AutoMigrate(db); err != nil {
		releaseTestDBLock()
		log.Fatalf("Failed to migrate test database: %v", err)
	}

	log.Println("Database setup completed successfully.")
	return db
}

func SeedTestDB(db *gorm.DB) {
	log.Println("Database seeded with initial data.")

	for _, user := range s.UserSeed {
		if err := db.Create(&user).Error; err != nil {
			log.Fatalf("Failed to seed user: %v", err)
		}
	}
	for _, sched := range s.StoreScheduleSeed {
		if err := db.Create(&sched).Error; err != nil {
			log.Fatalf("Failed to seed store schedule: %v", err)
		}
	}
	for _, category := range s.CategorySeed {
		if err := db.Create(&category).Error; err != nil {
			log.Fatalf("Failed to seed category: %v", err)
		}
	}
	for _, product := range s.ProductSeed {
		if err := db.Create(&product).Error; err != nil {
			log.Fatalf("Failed to seed product: %v", err)
		}
	}
	for _, variant := range s.ProductVariantSeed {
		if err := db.Create(&variant).Error; err != nil {
			log.Fatalf("Failed to seed product variant: %v", err)
		}
	}
	for _, group := range s.ModifierGroupSeed {
		if err := db.Create(&group).Error; err != nil {
			log.Fatalf("Failed to seed modifier group: %v", err)
		}
	}
	for _, option := range s.ModifierOptionSeed {
		if err := db.Create(&option).Error; err != nil {
			log.Fatalf("Failed to seed modifier option: %v", err)
		}
	}
	for _, binding := range s.VariantModifierGroupSeed {
		if err := db.Create(&binding).Error; err != nil {
			log.Fatalf("Failed to seed variant modifier group: %v", err)
		}
	}
	for _, address := range s.AddressSeed {
		if err := db.Create(&address).Error; err != nil {
			log.Fatalf("Failed to seed address: %v", err)
		}
	}
	for _, order := range s.OrderSeed {
		if err := db.Create(&order).Error; err != nil {
			log.Fatalf("Failed to seed order: %v", err)
		}
	}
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
