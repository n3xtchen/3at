package model

import "gorm.io/gorm"

// AllModels 返回全部需要迁移的模型列表（按外键依赖顺序排列）。
func AllModels() []any {
	return []any{
		&User{},
		&StoreSchedule{},
		&Category{},
		&Product{},
		&ProductVariant{},
		&ModifierGroup{},
		&ModifierOption{},
		&VariantModifierGroup{},
		&CartItem{},
		&Favorite{},
		&Address{},
		&Order{},
		&OrderItem{},
	}
}

// AutoMigrate 注册显式连接表并迁移全部模型。
func AutoMigrate(db *gorm.DB) error {
	if err := db.SetupJoinTable(&ProductVariant{}, "ModifierGroups", &VariantModifierGroup{}); err != nil {
		return err
	}
	return db.AutoMigrate(AllModels()...)
}
