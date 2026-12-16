package main

import (
	"flag"
	"log"

	conf "github.com/n3xtchen/gin-3at/internal/config"
	"github.com/n3xtchen/gin-3at/internal/importer"
	m "github.com/n3xtchen/gin-3at/internal/model"
	"github.com/n3xtchen/gin-3at/internal/pkg"
)

func main() {
	xlsxPath := flag.String("file", "", "Path to menu_catalog.xlsx")
	imageMapPath := flag.String("image-map", "", "Optional path to JSON mapping image filename/path -> external URL")
	reset := flag.Bool("reset", false, "Drop and recreate catalog tables before importing")
	strict := flag.Bool("strict", false, "Fail when store_config is missing timezone or hours_* instead of falling back to demo defaults")
	flag.Parse()

	if *xlsxPath == "" {
		log.Fatal("missing required flag: --file <path-to-xlsx>")
	}

	opts := importer.ImportOptions{
		Strict: *strict,
	}
	if *imageMapPath != "" {
		imageMap, err := importer.LoadImageMap(*imageMapPath)
		if err != nil {
			log.Fatalf("Failed to load image map: %v", err)
		}
		opts.ImageMap = imageMap
	}

	appConf := conf.InitConfig()
	mysqlConf := appConf.MySQL
	db := pkg.InitMySQL(mysqlConf.User, mysqlConf.Password, mysqlConf.Host, mysqlConf.Port, mysqlConf.Database)

	if *reset {
		db.Exec("SET FOREIGN_KEY_CHECKS = 0")
		if err := db.Migrator().DropTable(
			&m.OrderItem{}, &m.Order{}, &m.CartItem{}, &m.Favorite{},
			&m.VariantModifierGroup{}, &m.ModifierOption{}, &m.ModifierGroup{},
			&m.ProductVariant{}, &m.Product{}, &m.Category{}, &m.StoreSchedule{},
		); err != nil {
			log.Fatalf("Failed to reset tables: %v", err)
		}
		db.Exec("SET FOREIGN_KEY_CHECKS = 1")
	}

	if err := m.AutoMigrate(db); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	stats, err := importer.ImportMenuFromXLSXWithOptions(db, *xlsxPath, opts)
	if err != nil {
		log.Fatalf("Menu import failed: %v", err)
	}

	log.Printf(
		"Menu imported & audited successfully: schedules=%d, categories=%d, products=%d, variants=%d, modifier_groups=%d, modifier_options=%d, variant_modifier_bindings=%d, images_mapped=%d",
		stats.StoreSchedules, stats.Categories, stats.Products, stats.ProductVariants,
		stats.ModifierGroups, stats.ModifierOptions, stats.VariantModifierGroups, stats.ImagesMapped,
	)
}
