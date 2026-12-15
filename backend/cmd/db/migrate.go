package main

import (
	"log"

	conf "github.com/n3xtchen/gin-3at/internal/config"
	"github.com/n3xtchen/gin-3at/internal/pkg"
	s "github.com/n3xtchen/gin-3at/internal/seed"
)

func main() {
	appConf := conf.InitConfig()

	mysqlConf := appConf.MySQL
	db := pkg.InitMySQL(mysqlConf.User, mysqlConf.Password, mysqlConf.Host, mysqlConf.Port, mysqlConf.Database)

	if err := s.AutoMigrateAndSeed(db); err != nil {
		log.Fatal(err)
	}

	log.Println("Database setup completed successfully.")
}
