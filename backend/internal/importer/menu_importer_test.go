package importer

import (
	"os"
	"testing"

	m "github.com/n3xtchen/gin-3at/internal/model"
	"github.com/n3xtchen/gin-3at/internal/testutils"
)

func TestImportMenuFromXLSXIdempotent(t *testing.T) {
	xlsxPath := os.Getenv("MENU_XLSX_PATH")
	if xlsxPath == "" {
		t.Skip("MENU_XLSX_PATH not set")
	}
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

func TestResolveDefaultVariantsByItemAndParseLunchWindow(t *testing.T) {
	rows := []map[string]string{
		// 显式 is_default 优先
		{"variant_id": "X1_a", "item_code": "X1", "available_window": "ALL", "sort_order": "1", "is_default": "0"},
		{"variant_id": "X1_b", "item_code": "X1", "available_window": "ALL", "sort_order": "2", "is_default": "1"},
		// 未配置 is_default 时：全天可售规格优先于有限时段规格（不依赖菜号或分类名）
		{"variant_id": "Y1_lunch", "item_code": "Y1", "available_window": "LUNCH_WEEKDAY", "sort_order": "1"},
		{"variant_id": "Y1_allday", "item_code": "Y1", "available_window": "ALL", "sort_order": "2"},
		// 全部为全天可售时：取 sort_order 最小
		{"variant_id": "Z1_lg", "item_code": "Z1", "available_window": "ALL", "sort_order": "2"},
		{"variant_id": "Z1_sm", "item_code": "Z1", "available_window": "ALL", "sort_order": "1"},
	}

	defaults := resolveDefaultVariantsByItem(rows)
	if defaults["X1"] != "X1_b" {
		t.Fatalf("expected X1 default=X1_b, got %q", defaults["X1"])
	}
	if defaults["Y1"] != "Y1_allday" {
		t.Fatalf("expected Y1 default=Y1_allday, got %q", defaults["Y1"])
	}
	if defaults["Z1"] != "Z1_sm" {
		t.Fatalf("expected Z1 default=Z1_sm, got %q", defaults["Z1"])
	}

	rule := parseLunchWindowRule("MON-FRI 11:30-14:30")
	if len(rule.Days) != 5 || rule.Start != "11:30" || rule.End != "14:30" {
		t.Fatalf("unexpected parsed lunch rule: %+v", rule)
	}
	fallback := parseLunchWindowRule("")
	if len(fallback.Days) != 5 || fallback.Start != "11:00" || fallback.End != "15:00" {
		t.Fatalf("unexpected fallback lunch rule: %+v", fallback)
	}

	// 验证 store_config 解析 store_hours 与周二公休排除 lunch_window
	cfg := map[string]string{
		"closed_days":  "TUE",
		"hours_mon":    "11:00-22:00",
		"hours_tue":    "CLOSED",
		"hours_wed":    "11:00-22:00",
		"hours_thu":    "11:00-22:00",
		"hours_fri":    "11:00-22:00",
		"hours_sat":    "11:00-22:00",
		"hours_sun":    "12:00-22:00",
		"lunch_window": "MON-FRI 11:00-15:00",
	}
	closed := parseClosedDays(cfg)
	if !closed[2] || closed[1] {
		t.Fatalf("expected only Tuesday(2) closed, got %+v", closed)
	}
	hoursRules := parseStoreHoursRules(cfg, closed)
	if len(hoursRules) != 2 {
		t.Fatalf("expected 2 grouped store_hours rules, got %+v", hoursRules)
	}
	if len(hoursRules[0].Days) != 5 || hoursRules[0].Start != "11:00" || hoursRules[0].End != "22:00" {
		t.Fatalf("unexpected weekday+sat rule: %+v", hoursRules[0])
	}
	for _, d := range hoursRules[0].Days {
		if d == 2 {
			t.Fatalf("Tuesday should be excluded from store_hours: %+v", hoursRules[0])
		}
	}
	if len(hoursRules[1].Days) != 1 || hoursRules[1].Days[0] != 7 || hoursRules[1].Start != "12:00" || hoursRules[1].End != "22:00" {
		t.Fatalf("unexpected sunday rule: %+v", hoursRules[1])
	}
	lunchWithClosed := parseLunchWindowRuleWithClosedDays(cfg["lunch_window"], closed)
	if len(lunchWithClosed.Days) != 4 {
		t.Fatalf("expected lunch_window with Tue closed to have 4 days [1,3,4,5], got %+v", lunchWithClosed.Days)
	}
	for _, d := range lunchWithClosed.Days {
		if d == 2 {
			t.Fatalf("Tuesday should be excluded from lunch_window: %+v", lunchWithClosed.Days)
		}
	}
}
