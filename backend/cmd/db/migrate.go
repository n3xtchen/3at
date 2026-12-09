package main

import (
	"log"

	conf "github.com/n3xtchen/gin-3at/internal/config"
	m "github.com/n3xtchen/gin-3at/internal/model"
	"github.com/n3xtchen/gin-3at/internal/pkg"
	s "github.com/n3xtchen/gin-3at/internal/seed"
)

// todo: 后面使用 golang-migrate/migrate 来做迁移
func main() {

	appConf := conf.InitConfig()

	// Initialize Database
	mysqlConf := appConf.MySQL
	db := pkg.InitMySQL(mysqlConf.User, mysqlConf.Password, mysqlConf.Host, mysqlConf.Port, mysqlConf.Database)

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
		log.Fatalf("Failed to migrate database: %v", err)
	}

	var categoryCount int64
	db.Model(&m.Category{}).Count(&categoryCount)
	if categoryCount == 0 {
		for _, category := range s.CategorySeed {
			if err := db.Create(&category).Error; err != nil {
				log.Fatalf("Failed to seed category: %v", err)
			}
		}
	}

	var productCount int64
	db.Model(&m.Product{}).Count(&productCount)
	if productCount == 0 {
		for _, product := range s.ProductSeed {
			if err := db.Create(&product).Error; err != nil {
				log.Fatalf("Failed to seed product: %v", err)
			}
		}
	}

	var userCount int64
	db.Model(&m.User{}).Count(&userCount)
	if userCount == 0 {
		for _, user := range s.UserSeed {
			if err := db.Create(&user).Error; err != nil {
				log.Fatalf("Failed to seed user: %v", err)
			}
		}
	}

	log.Println("Database setup completed successfully.")
}
