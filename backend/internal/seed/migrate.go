package seed

import (
	"fmt"

	"gorm.io/gorm"

	m "github.com/n3xtchen/gin-3at/internal/model"
)

// AutoMigrateAndSeed migrates all domain tables and inserts initial seed rows
// into empty Category, Product, and User tables.
func AutoMigrateAndSeed(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&m.User{},
		&m.Category{},
		&m.Product{},
		&m.CartItem{},
		&m.Favorite{},
		&m.Address{},
		&m.Order{},
		&m.OrderItem{},
	); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	if err := seedIfEmpty(db, &m.Category{}, CategorySeed, "category"); err != nil {
		return err
	}
	if err := seedIfEmpty(db, &m.Product{}, ProductSeed, "product"); err != nil {
		return err
	}
	if err := seedIfEmpty(db, &m.User{}, UserSeed, "user"); err != nil {
		return err
	}

	return nil
}

func seedIfEmpty[T any](db *gorm.DB, model any, rows []T, name string) error {
	var count int64
	if err := db.Model(model).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to count %s rows: %w", name, err)
	}
	if count > 0 {
		return nil
	}
	for i := range rows {
		if err := db.Create(&rows[i]).Error; err != nil {
			return fmt.Errorf("failed to seed %s: %w", name, err)
		}
	}
	return nil
}
