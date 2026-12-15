package importer

import (
	"os"
	"testing"

	m "github.com/n3xtchen/gin-3at/internal/model"
	"github.com/n3xtchen/gin-3at/internal/testutils"
)

func TestImportMenuFromXLSXIdempotent(t *testing.T) {
	xlsxPath := "./testdata/menu_catalog.xlsx"
	if _, err := os.Stat(xlsxPath); err != nil {
		t.Skipf("menu xlsx not present at %s: %v", xlsxPath, err)
	}

	conf := testutils.InitTestConfig()
	db := testutils.InitTestDB(&conf.MySQL)
	defer testutils.TeardownDB(db)

	// 连续导入两次，验证幂等性
	for run := 1; run <= 2; run++ {
		stats, err := ImportMenuFromXLSX(db, xlsxPath)
		if err != nil {
			t.Fatalf("run %d: ImportMenuFromXLSX failed: %v", run, err)
		}
		if stats.Categories != 16 || stats.Products != 126 || stats.ProductVariants != 243 ||
			stats.ModifierGroups != 12 || stats.ModifierOptions != 33 {
			t.Fatalf("run %d: unexpected import stats: %+v", run, stats)
		}
	}

	// 验证表内实际行数未被重复写入
	var catCnt, prodCnt, varCnt, grpCnt, optCnt int64
	db.Model(&m.Category{}).Count(&catCnt)
	db.Model(&m.Product{}).Count(&prodCnt)
	db.Model(&m.ProductVariant{}).Count(&varCnt)
	db.Model(&m.ModifierGroup{}).Count(&grpCnt)
	db.Model(&m.ModifierOption{}).Count(&optCnt)
	if catCnt != 16 || prodCnt != 126 || varCnt != 243 || grpCnt != 12 || optCnt != 33 {
		t.Fatalf("unexpected row counts after idempotent double import: cat=%d prod=%d var=%d grp=%d opt=%d",
			catCnt, prodCnt, varCnt, grpCnt, optCnt)
	}

	// 抽查关键菜品映射：L17 (Lunch/Dinner), L20 (仅 Dinner), C7 (c7_protein_sub + spice_level)
	var l17 m.Product
	if err := db.Preload("Variants").Where("item_code = ?", "L17").First(&l17).Error; err != nil {
		t.Fatalf("load L17: %v", err)
	}
	if len(l17.Variants) != 2 {
		t.Fatalf("L17 should have 2 variants, got %d", len(l17.Variants))
	}
	for _, v := range l17.Variants {
		if v.SKUCode == "L17_dinner" && !v.IsDefault {
			t.Fatalf("L17_dinner must be default")
		}
		if v.SKUCode == "L17_lunch" && (v.IsDefault || v.ScheduleKey == nil || *v.ScheduleKey != "lunch_window") {
			t.Fatalf("L17_lunch must not be default and must have lunch_window, got %+v", v)
		}
	}

	var c7 m.Product
	if err := db.Preload("Variants").Where("item_code = ?", "C7").First(&c7).Error; err != nil {
		t.Fatalf("load C7: %v", err)
	}
	var c7Bindings []m.VariantModifierGroup
	db.Where("variant_id = ?", c7.Variants[0].ID).Order("sort_order ASC").Find(&c7Bindings)
	if len(c7Bindings) != 2 {
		t.Fatalf("C7 variant should bind 2 modifier groups (c7_protein_sub + spice_level), got %d", len(c7Bindings))
	}
}

func TestResolveImageURLAndLoadImageMap(t *testing.T) {
	tmpFile, err := os.CreateTemp(t.TempDir(), "image-map-*.json")
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	content := `{
  "7.jpg": "https://lh3.googleusercontent.com/d/FILE_7",
  "/images/C5.jpg": "https://lh3.googleusercontent.com/d/FILE_C5"
}`
	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatalf("write temp file: %v", err)
	}
	_ = tmpFile.Close()

	imgMap, err := LoadImageMap(tmpFile.Name())
	if err != nil {
		t.Fatalf("LoadImageMap failed: %v", err)
	}

	got, ok := resolveImageURL("/images/7.jpg", imgMap)
	if !ok || got != "https://lh3.googleusercontent.com/d/FILE_7" {
		t.Fatalf("expected filename match for /images/7.jpg, got (%q, %v)", got, ok)
	}

	got, ok = resolveImageURL("/images/C5.jpg", imgMap)
	if !ok || got != "https://lh3.googleusercontent.com/d/FILE_C5" {
		t.Fatalf("expected exact path match for /images/C5.jpg, got (%q, %v)", got, ok)
	}

	got, ok = resolveImageURL("/images/missing.jpg", imgMap)
	if ok || got != "/images/missing.jpg" {
		t.Fatalf("expected unmapped path to stay unchanged, got (%q, %v)", got, ok)
	}
}
