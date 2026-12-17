package seed

import (
	"fmt"

	"gorm.io/gorm"

	m "github.com/n3xtchen/gin-3at/internal/model"
)

// AutoMigrateAndSeed migrates all domain tables and inserts initial seed rows
// into empty catalog, store schedule, and user tables.
func AutoMigrateAndSeed(db *gorm.DB) error {
	if err := m.AutoMigrate(db); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}
	return SeedIfEmpty(db)
}

// SeedIfEmpty inserts initial demo rows into empty catalog, store schedule, and user tables.
func SeedIfEmpty(db *gorm.DB) error {
	if err := seedIfEmpty(db, &m.StoreSchedule{}, StoreScheduleSeed, "store schedule"); err != nil {
		return err
	}
	if err := seedIfEmpty(db, &m.Category{}, CategorySeed, "category"); err != nil {
		return err
	}
	if err := seedIfEmpty(db, &m.Product{}, ProductSeed, "product"); err != nil {
		return err
	}
	if err := seedIfEmpty(db, &m.ProductVariant{}, ProductVariantSeed, "product variant"); err != nil {
		return err
	}
	if err := seedIfEmpty(db, &m.ModifierGroup{}, ModifierGroupSeed, "modifier group"); err != nil {
		return err
	}
	if err := seedIfEmpty(db, &m.ModifierOption{}, ModifierOptionSeed, "modifier option"); err != nil {
		return err
	}
	if err := seedIfEmpty(db, &m.VariantModifierGroup{}, VariantModifierGroupSeed, "variant modifier group"); err != nil {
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
