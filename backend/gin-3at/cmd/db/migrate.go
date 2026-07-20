package main

import (
	"log"

	conf "github.com/n3xtchen/gin-3at/internal/config"
	m "github.com/n3xtchen/gin-3at/internal/model"
	"github.com/n3xtchen/gin-3at/internal/pkg"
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

	log.Println("Database setup completed successfully.")
}
