package dao

import (
	"strings"
	"testing"

	"github.com/go-redis/redismock/v9"
)

func TestProductDaoGetProducts(t *testing.T) {
	cache, _ := redismock.NewClientMock()
	productDao := NewProductDao(db, cache)

	products, err := productDao.List()
	if err != nil {
		t.Fatalf("Failed to get products: %v", err)
	}
	if len(products) == 0 {
		t.Fatal("Expected to get some products, but got none")
	}
	for _, p := range products {
		if len(p.Variants) == 0 {
			t.Fatalf("Expected product %s to have variants", p.ItemCode)
		}
	}
}

func TestProductDaoGetProductByIDAndItemCode(t *testing.T) {
	cache, _ := redismock.NewClientMock()
	productDao := NewProductDao(db, cache)

	product, err := productDao.FindByItemCode("L17")
	if err != nil {
		t.Fatalf("Failed to find L17 by item_code: %v", err)
	}
	if len(product.Variants) != 2 {
		t.Fatalf("Expected L17 to have 2 variants (Lunch/Dinner), got %d", len(product.Variants))
	}
	// Dinner Platter 应为默认规格，且挂载 spice_level + dinner_side_fixed
	def := product.DefaultVariant()
	if def == nil || def.SKUCode != "L17_dinner" {
		t.Fatalf("Expected L17 default variant to be L17_dinner, got %+v", def)
	}
	if len(def.ModifierGroups) != 2 || def.ModifierGroups[0].Code != "spice_level" || def.ModifierGroups[1].Code != "dinner_side_fixed" {
		t.Fatalf("Expected L17_dinner modifier groups [spice_level, dinner_side_fixed], got %+v", def.ModifierGroups)
	}
}

// TestSchemaConstraintsVerification 对照设计文档第 3.1 节清单，用 SHOW CREATE TABLE 验收表约束与无软删除设计。
func TestSchemaConstraintsVerification(t *testing.T) {
	noSoftDeleteTables := []string{
		"categories",
		"products",
		"product_variants",
		"store_schedules",
		"modifier_groups",
		"modifier_options",
		"variant_modifier_groups",
		"cart_items",
		"order_items",
	}

	requiredSnippets := map[string][]string{
		"categories":              {"idx_categories_slug", "idx_categories_sort"},
		"products":                {"idx_products_item_code", "idx_products_category_sort"},
		"product_variants":        {"idx_product_variants_sku_code", "idx_variants_product_sort", "chk_variants_price", "chk_variants_stock"},
		"store_schedules":         {"PRIMARY KEY (`schedule_key`)"},
		"modifier_groups":         {"idx_modifier_groups_code", "chk_modifier_groups_min", "chk_modifier_groups_max"},
		"modifier_options":        {"idx_modifier_options_code", "idx_modifier_options_group", "chk_modifier_options_price"},
		"variant_modifier_groups": {"PRIMARY KEY (`variant_id`,`modifier_group_id`)", "`sort_order`"},
		"cart_items":              {"uk_cart_user_variant_opts", "chk_cart_quantity"},
		"order_items":             {"idx_order_items_order", "chk_order_items_stock_deducted", "chk_order_items_base_price", "chk_order_items_mod_price", "chk_order_items_qty"},
	}

	for _, table := range noSoftDeleteTables {
		var tblName, createSQL string
		row := db.Raw("SHOW CREATE TABLE `" + table + "`").Row()
		if err := row.Scan(&tblName, &createSQL); err != nil {
			t.Fatalf("SHOW CREATE TABLE %s failed: %v", table, err)
		}
		if strings.Contains(createSQL, "`deleted_at`") {
			t.Errorf("table %s must not have deleted_at column, DDL:\n%s", table, createSQL)
		}
		for _, want := range requiredSnippets[table] {
			if !strings.Contains(createSQL, want) {
				t.Errorf("table %s missing expected DDL constraint/index %q, DDL:\n%s", table, want, createSQL)
			}
		}
	}
}
