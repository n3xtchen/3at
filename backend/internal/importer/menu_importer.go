package importer

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"path"
	"strconv"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	m "github.com/n3xtchen/gin-3at/internal/model"
)

// ImportStats 汇总一次幂等菜单导入的记录统计。
type ImportStats struct {
	StoreSchedules        int
	Categories            int
	Products              int
	ProductVariants       int
	ModifierGroups        int
	ModifierOptions       int
	VariantModifierGroups int
	ImagesMapped          int
}

// ImportOptions 控制菜单导入的可选增强行为（例如将相对图片路径映射为外部图床/Google Drive 直链，或启用严格校验模式）。
type ImportOptions struct {
	ImageMap map[string]string
	Strict   bool
}

// LoadImageMap 从 JSON 文件加载「原路径或文件名 -> 目标图片 URL」映射表。
func LoadImageMap(filePath string) (map[string]string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read image map %s: %w", filePath, err)
	}
	var raw map[string]string
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse image map %s: %w", filePath, err)
	}
	normalized := make(map[string]string, len(raw))
	for k, v := range raw {
		tk := strings.TrimSpace(k)
		tv := strings.TrimSpace(v)
		if tk != "" && tv != "" {
			normalized[tk] = tv
		}
	}
	return normalized, nil
}

// ImportMenuFromXLSX 从 menu_catalog.xlsx 幂等导入全量菜单并执行导入后巡检。
func ImportMenuFromXLSX(db *gorm.DB, xlsxPath string) (*ImportStats, error) {
	return ImportMenuFromXLSXWithOptions(db, xlsxPath, ImportOptions{})
}

// ImportMenuFromXLSXWithOptions 支持通过选项（如 ImageMap）从 Excel 幂等导入全量菜单并执行巡检。
func ImportMenuFromXLSXWithOptions(db *gorm.DB, xlsxPath string, opts ImportOptions) (*ImportStats, error) {
	wb, err := ReadXLSX(xlsxPath)
	if err != nil {
		return nil, err
	}

	catRows, err := wb.SheetRecords("categories")
	if err != nil {
		return nil, err
	}
	itemRows, err := wb.SheetRecords("items")
	if err != nil {
		return nil, err
	}
	variantRows, err := wb.SheetRecords("item_variants")
	if err != nil {
		return nil, err
	}
	groupRows, err := wb.SheetRecords("modifier_groups")
	if err != nil {
		return nil, err
	}
	optionRows, err := wb.SheetRecords("modifier_options")
	if err != nil {
		return nil, err
	}

	// 可选读取 store_config（用于动态解析午市窗口等配置；缺失时安全降级到默认值）
	storeConfigMap := make(map[string]string)
	if cfgRows, cfgErr := wb.SheetRecords("store_config"); cfgErr == nil {
		for _, r := range cfgRows {
			k := strings.TrimSpace(r["key"])
			if k != "" {
				storeConfigMap[k] = strings.TrimSpace(r["value"])
			}
		}
	}

	timezone := strings.TrimSpace(storeConfigMap["timezone"])
	if timezone == "" {
		if opts.Strict {
			return nil, fmt.Errorf("strict mode: store_config is missing required 'timezone'")
		}
		log.Printf("WARN: store_config is missing 'timezone'; falling back to default %q", "America/New_York")
		timezone = "America/New_York"
	}
	if !hasAnyStoreHoursKey(storeConfigMap) {
		if opts.Strict {
			return nil, fmt.Errorf("strict mode: store_config is missing required hours_mon..hours_sun")
		}
		log.Printf("WARN: store_config is missing hours_mon..hours_sun; falling back to demo default schedule")
	}
	if strings.TrimSpace(storeConfigMap["lunch_window"]) == "" {
		log.Printf("WARN: store_config is missing 'lunch_window'; falling back to default 11:00-15:00")
	}

	stats := &ImportStats{}

	err = db.Transaction(func(tx *gorm.DB) error {
		closedDays := parseClosedDays(storeConfigMap)

		// 1a. 幂等写入 store_schedules（store_hours：从 store_config.hours_mon..hours_sun 与 closed_days 解析）
		storeHoursRules := parseStoreHoursRules(storeConfigMap, closedDays)
		storeHoursSchedule := m.StoreSchedule{
			ScheduleKey: "store_hours",
			Timezone:    timezone,
			Rules:       storeHoursRules,
		}
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "schedule_key"}},
			DoUpdates: clause.AssignmentColumns([]string{"timezone", "rules", "updated_at"}),
		}).Create(&storeHoursSchedule).Error; err != nil {
			return fmt.Errorf("upsert store_schedule store_hours: %w", err)
		}

		// 1b. 幂等写入 store_schedules（lunch_window：优先从 store_config.lunch_window 解析并排除公休日）
		lunchRule := parseLunchWindowRuleWithClosedDays(storeConfigMap["lunch_window"], closedDays)
		lunchSchedule := m.StoreSchedule{
			ScheduleKey: "lunch_window",
			Timezone:    timezone,
			Rules:       []m.ScheduleRule{lunchRule},
		}
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "schedule_key"}},
			DoUpdates: clause.AssignmentColumns([]string{"timezone", "rules", "updated_at"}),
		}).Create(&lunchSchedule).Error; err != nil {
			return fmt.Errorf("upsert store_schedule lunch_window: %w", err)
		}
		stats.StoreSchedules = 2

		// 2. 幂等导入 categories（按 slug）
		categoryIDBySlug := make(map[string]uint, len(catRows))
		for _, r := range catRows {
			slug := r["category_id"]
			if slug == "" {
				continue
			}
			var trans m.TranslationsMap
			if zh := r["category_zh"]; zh != "" {
				trans = m.TranslationsMap{"zh": {Name: zh}}
			}
			sectionGroup := strings.TrimSpace(r["section_group"])
			if sectionGroup == "" {
				sectionGroup = strings.TrimSpace(r["group"])
			}
			cat := m.Category{
				Slug:         slug,
				Name:         r["category_en"],
				Description:  r["subtitle_en"],
				Translations: trans,
				SectionGroup: sectionGroup,
				SortOrder:    parseInt(r["sort_order"], 0),
				IsActive:     parseBool(r["is_active"], true),
			}
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "slug"}},
				DoUpdates: clause.AssignmentColumns([]string{"name", "description", "translations", "section_group", "sort_order", "is_active", "updated_at"}),
			}).Create(&cat).Error; err != nil {
				return fmt.Errorf("upsert category %s: %w", slug, err)
			}
			var saved m.Category
			if err := tx.Where("slug = ?", slug).First(&saved).Error; err != nil {
				return err
			}
			categoryIDBySlug[slug] = saved.ID
			stats.Categories++
		}

		// 3. 幂等导入 modifier_groups（按 code）
		groupIDByCode := make(map[string]uint, len(groupRows))
		for _, r := range groupRows {
			code := r["group_id"]
			if code == "" {
				continue
			}
			var trans m.TranslationsMap
			if zh := r["title_zh"]; zh != "" {
				trans = m.TranslationsMap{"zh": {Title: zh}}
			}
			group := m.ModifierGroup{
				Code:         code,
				Title:        r["title_en"],
				Translations: trans,
				MinSelect:    parseInt(r["min_select"], 0),
				MaxSelect:    parseInt(r["max_select"], 1),
			}
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "code"}},
				DoUpdates: clause.AssignmentColumns([]string{"title", "translations", "min_select", "max_select", "updated_at"}),
			}).Create(&group).Error; err != nil {
				return fmt.Errorf("upsert modifier_group %s: %w", code, err)
			}
			var saved m.ModifierGroup
			if err := tx.Where("code = ?", code).First(&saved).Error; err != nil {
				return err
			}
			groupIDByCode[code] = saved.ID
			stats.ModifierGroups++
		}

		// 4. 幂等导入 modifier_options（按 code）
		for _, r := range optionRows {
			code := r["option_id"]
			groupCode := r["group_id"]
			if code == "" {
				continue
			}
			groupID, ok := groupIDByCode[groupCode]
			if !ok {
				return fmt.Errorf("modifier_option %s references unknown group %q", code, groupCode)
			}
			var trans m.TranslationsMap
			if zh := r["option_name_zh"]; zh != "" {
				trans = m.TranslationsMap{"zh": {Name: zh}}
			}
			opt := m.ModifierOption{
				GroupID:         groupID,
				Code:            code,
				Name:            r["option_name_en"],
				Translations:    trans,
				ExtraPriceCents: parseDollarsToCents(r["extra_price"]),
				IsAvailable:     parseBool(r["is_active"], true),
				SortOrder:       parseInt(r["sort_order"], 0),
			}
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "code"}},
				DoUpdates: clause.AssignmentColumns([]string{"group_id", "name", "translations", "extra_price_cents", "is_available", "sort_order", "updated_at"}),
			}).Create(&opt).Error; err != nil {
				return fmt.Errorf("upsert modifier_option %s: %w", code, err)
			}
			stats.ModifierOptions++
		}

		// 5. 幂等导入 products（按 item_code），同时记录商品级默认修饰组与分类 slug 供后续展开
		type itemMeta struct {
			ID                   uint
			CategorySlug         string
			DefaultModifierCodes []string
		}
		itemMetaByCode := make(map[string]itemMeta, len(itemRows))
		for _, r := range itemRows {
			itemCode := r["item_code"]
			if itemCode == "" {
				continue
			}
			catSlug := r["category_id"]
			catID, ok := categoryIDBySlug[catSlug]
			if !ok {
				return fmt.Errorf("product %s references unknown category %q", itemCode, catSlug)
			}
			var trans m.TranslationsMap
			if zh := r["name_zh"]; zh != "" {
				trans = m.TranslationsMap{"zh": {Name: zh}}
			}
			imageURL, mapped := resolveImageURL(r["image_url"], opts.ImageMap)
			if mapped {
				stats.ImagesMapped++
			}
			prod := m.Product{
				ItemCode:     itemCode,
				CategoryID:   catID,
				Name:         r["name_en"],
				Description:  r["description"],
				Translations: trans,
				ImageURL:     imageURL,
				IsFeatured:   parseBool(r["is_featured"], false),
				Badge:        strings.TrimSpace(r["badge"]),
				IsUpsell:     parseBool(r["is_upsell"], false),
				IsSpicy:      parseBool(r["is_spicy"], false),
				IsAvailable:  parseBool(r["is_active"], true),
				SortOrder:    parseInt(r["sort_order"], 0),
			}
			if err := tx.Clauses(clause.OnConflict{
				Columns: []clause.Column{{Name: "item_code"}},
				DoUpdates: clause.AssignmentColumns([]string{
					"category_id", "name", "description", "translations",
					"image_url", "is_featured", "badge", "is_upsell", "is_spicy", "is_available", "sort_order", "updated_at",
				}),
			}).Create(&prod).Error; err != nil {
				return fmt.Errorf("upsert product %s: %w", itemCode, err)
			}
			var saved m.Product
			if err := tx.Where("item_code = ?", itemCode).First(&saved).Error; err != nil {
				return err
			}
			itemMetaByCode[itemCode] = itemMeta{
				ID:                   saved.ID,
				CategorySlug:         catSlug,
				DefaultModifierCodes: splitCSV(r["default_modifier_groups"]),
			}
			stats.Products++
		}

		// 6. 幂等导入 product_variants（按 sku_code）并展开绑定 variant_modifier_groups
		// 预先基于 Excel is_default 列（或通用全天优先规则）确定每个商品的默认规格，不硬编码具体菜号/分类名
		defaultVariantByItem := resolveDefaultVariantsByItem(variantRows)
		for _, r := range variantRows {
			skuCode := r["variant_id"]
			itemCode := r["item_code"]
			if skuCode == "" {
				continue
			}
			meta, ok := itemMetaByCode[itemCode]
			if !ok {
				return fmt.Errorf("variant %s references unknown item_code %q", skuCode, itemCode)
			}

			sortOrder := parseInt(r["sort_order"], 1)
			variantName := r["variant_name"]
			isDefault := defaultVariantByItem[itemCode] == skuCode

			scheduleKey, err := mapAvailableWindow(r["available_window"])
			if err != nil {
				return fmt.Errorf("variant %s: %w", skuCode, err)
			}

			variant := m.ProductVariant{
				ProductID:   meta.ID,
				SKUCode:     skuCode,
				Name:        variantName,
				PriceCents:  parseDollarsToCents(r["price"]),
				Stock:       nil, // 菜单默认不限库存
				IsDefault:   isDefault,
				IsAvailable: parseBool(r["is_active"], true),
				ScheduleKey: scheduleKey,
				SortOrder:   sortOrder,
			}
			if err := tx.Clauses(clause.OnConflict{
				Columns: []clause.Column{{Name: "sku_code"}},
				DoUpdates: clause.AssignmentColumns([]string{
					"product_id", "name", "price_cents", "is_default",
					"is_available", "schedule_key", "sort_order", "updated_at",
				}),
			}).Create(&variant).Error; err != nil {
				return fmt.Errorf("upsert variant %s: %w", skuCode, err)
			}
			var saved m.ProductVariant
			if err := tx.Where("sku_code = ?", skuCode).First(&saved).Error; err != nil {
				return err
			}
			stats.ProductVariants++

			// 展开商品级 default_modifier_groups + 规格级 variant_modifier_groups，幂等重建该规格的绑定
			mergedCodes := mergeUniqueStrings(meta.DefaultModifierCodes, splitCSV(r["variant_modifier_groups"]))
			if err := tx.Where("variant_id = ?", saved.ID).Delete(&m.VariantModifierGroup{}).Error; err != nil {
				return err
			}
			for idx, gCode := range mergedCodes {
				gID, ok := groupIDByCode[gCode]
				if !ok {
					return fmt.Errorf("variant %s references unknown modifier group %q", skuCode, gCode)
				}
				binding := m.VariantModifierGroup{
					VariantID:       saved.ID,
					ModifierGroupID: gID,
					SortOrder:       idx + 1,
				}
				if err := tx.Create(&binding).Error; err != nil {
					return fmt.Errorf("create variant_modifier_group (%s, %s): %w", skuCode, gCode, err)
				}
				stats.VariantModifierGroups++
			}
		}

		// 7. 导入后巡检（第 7 节要求）
		if err := AuditImportedCatalog(tx); err != nil {
			return fmt.Errorf("post-import audit failed: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	return stats, nil
}

// AuditImportedCatalog 导入后巡检：
// 1. 每个商品恰有一个默认规格 (is_default = true)
// 2. 所有非空 schedule_key 均能在 store_schedules 中找到
func AuditImportedCatalog(db *gorm.DB) error {
	var products []m.Product
	if err := db.Preload("Variants").Find(&products).Error; err != nil {
		return err
	}
	var schedules []m.StoreSchedule
	if err := db.Find(&schedules).Error; err != nil {
		return err
	}
	schedSet := make(map[string]struct{}, len(schedules))
	for _, s := range schedules {
		schedSet[s.ScheduleKey] = struct{}{}
	}

	for _, p := range products {
		defaultCount := 0
		for _, v := range p.Variants {
			if v.IsDefault {
				defaultCount++
			}
			if v.ScheduleKey != nil && *v.ScheduleKey != "" {
				if _, ok := schedSet[*v.ScheduleKey]; !ok {
					return fmt.Errorf("variant %s references missing schedule_key %q", v.SKUCode, *v.ScheduleKey)
				}
			}
		}
		if defaultCount != 1 {
			return fmt.Errorf("product %s (%s) must have exactly 1 default variant, got %d", p.ItemCode, p.Name, defaultCount)
		}
	}
	return nil
}

// resolveDefaultVariantsByItem 为每个商品选出唯一默认规格 SKU：
// 1. 若 Excel item_variants 表中对该商品显式配置了 is_default=1/true，优先采用显式配置；
// 2. 若未配置 is_default 列（向后兼容旧表），按通用规则优先选全天可售（available_window 为空或 ALL）且 sort_order 最小的规格；
// 3. 若所有规格均有时段限制，则回退到 sort_order 最小的规格。
func resolveDefaultVariantsByItem(variantRows []map[string]string) map[string]string {
	type candidate struct {
		skuCode      string
		sortOrder    int
		isAllDay     bool
		explicitBool *bool
		rowIdx       int
	}
	byItem := make(map[string][]candidate)
	for idx, r := range variantRows {
		skuCode := strings.TrimSpace(r["variant_id"])
		itemCode := strings.TrimSpace(r["item_code"])
		if skuCode == "" || itemCode == "" {
			continue
		}
		window := strings.ToUpper(strings.TrimSpace(r["available_window"]))
		isAllDay := window == "" || window == "ALL"
		var explicit *bool
		if raw := strings.TrimSpace(r["is_default"]); raw != "" {
			val := parseBool(raw, false)
			explicit = &val
		}
		byItem[itemCode] = append(byItem[itemCode], candidate{
			skuCode:      skuCode,
			sortOrder:    parseInt(r["sort_order"], 1),
			isAllDay:     isAllDay,
			explicitBool: explicit,
			rowIdx:       idx,
		})
	}

	result := make(map[string]string, len(byItem))
	for itemCode, list := range byItem {
		// 1. 优先采用 Excel 中显式 is_default=true 的规格
		chosen := ""
		for _, c := range list {
			if c.explicitBool != nil && *c.explicitBool {
				chosen = c.skuCode
				break
			}
		}
		if chosen != "" {
			result[itemCode] = chosen
			continue
		}

		// 2. 否则选 sort_order 最小的全天可售规格
		var best *candidate
		for i := range list {
			c := &list[i]
			if !c.isAllDay {
				continue
			}
			if best == nil || c.sortOrder < best.sortOrder || (c.sortOrder == best.sortOrder && c.rowIdx < best.rowIdx) {
				best = c
			}
		}
		// 3. 若全部有时段限制，回退到 sort_order 最小的规格
		if best == nil {
			for i := range list {
				c := &list[i]
				if best == nil || c.sortOrder < best.sortOrder || (c.sortOrder == best.sortOrder && c.rowIdx < best.rowIdx) {
					best = c
				}
			}
		}
		if best != nil {
			result[itemCode] = best.skuCode
		}
	}
	return result
}

// parseClosedDays 从 store_config.closed_days 及 hours_*="CLOSED" 中汇总公休日（ISO 1..7）。
func parseClosedDays(storeConfig map[string]string) map[int]bool {
	closed := make(map[int]bool)
	if raw := strings.TrimSpace(storeConfig["closed_days"]); raw != "" {
		for _, d := range parseWeekdayRange(raw) {
			closed[d] = true
		}
	}
	dayKeys := []struct {
		isoDay int
		key    string
	}{
		{1, "hours_mon"},
		{2, "hours_tue"},
		{3, "hours_wed"},
		{4, "hours_thu"},
		{5, "hours_fri"},
		{6, "hours_sat"},
		{7, "hours_sun"},
	}
	for _, dk := range dayKeys {
		if strings.EqualFold(strings.TrimSpace(storeConfig[dk.key]), "CLOSED") {
			closed[dk.isoDay] = true
		}
	}
	return closed
}

var storeHoursDayKeys = []struct {
	isoDay int
	key    string
}{
	{1, "hours_mon"},
	{2, "hours_tue"},
	{3, "hours_wed"},
	{4, "hours_thu"},
	{5, "hours_fri"},
	{6, "hours_sat"},
	{7, "hours_sun"},
}

func hasAnyStoreHoursKey(storeConfig map[string]string) bool {
	for _, dk := range storeHoursDayKeys {
		if strings.TrimSpace(storeConfig[dk.key]) != "" {
			return true
		}
	}
	return false
}

// parseStoreHoursRules 解析 store_config.hours_mon..hours_sun 与 closed_days 生成营业时间规则；
// 若未提供任何 hours_* 字段则回退到默认营业时间（周一/三-六 11:00-22:00，周日 12:00-22:00，周二公休）。
func parseStoreHoursRules(storeConfig map[string]string, closedDays map[int]bool) []m.ScheduleRule {
	dayKeys := storeHoursDayKeys

	if !hasAnyStoreHoursKey(storeConfig) {
		return []m.ScheduleRule{
			{Days: filterOutClosedDays([]int{1, 3, 4, 5, 6}, closedDays), Start: "11:00", End: "22:00"},
			{Days: filterOutClosedDays([]int{7}, closedDays), Start: "12:00", End: "22:00"},
		}
	}

	type timeWindow struct {
		start string
		end   string
	}
	var order []timeWindow
	daysByWindow := make(map[timeWindow][]int)

	for _, dk := range dayKeys {
		if closedDays[dk.isoDay] {
			continue
		}
		raw := strings.TrimSpace(storeConfig[dk.key])
		if raw == "" || strings.EqualFold(raw, "CLOSED") {
			continue
		}
		parts := strings.Split(raw, "-")
		if len(parts) != 2 {
			continue
		}
		start := strings.TrimSpace(parts[0])
		end := strings.TrimSpace(parts[1])
		if start == "" || end == "" {
			continue
		}
		win := timeWindow{start: start, end: end}
		if _, exists := daysByWindow[win]; !exists {
			order = append(order, win)
		}
		daysByWindow[win] = append(daysByWindow[win], dk.isoDay)
	}

	rules := make([]m.ScheduleRule, 0, len(order))
	for _, win := range order {
		rules = append(rules, m.ScheduleRule{
			Days:  daysByWindow[win],
			Start: win.start,
			End:   win.end,
		})
	}
	return rules
}

func filterOutClosedDays(days []int, closedDays map[int]bool) []int {
	if len(closedDays) == 0 {
		return days
	}
	out := make([]int, 0, len(days))
	for _, d := range days {
		if !closedDays[d] {
			out = append(out, d)
		}
	}
	return out
}

// parseLunchWindowRuleWithClosedDays 解析午市窗口并剔除门店公休日，避免公休日显示可点午市。
func parseLunchWindowRuleWithClosedDays(raw string, closedDays map[int]bool) m.ScheduleRule {
	rule := parseLunchWindowRule(raw)
	rule.Days = filterOutClosedDays(rule.Days, closedDays)
	return rule
}

// parseLunchWindowRule 解析 store_config.lunch_window（如 "MON-FRI 11:00-15:00"），格式缺失或异常时回退默认规则。
func parseLunchWindowRule(raw string) m.ScheduleRule {
	fallback := m.ScheduleRule{Days: []int{1, 2, 3, 4, 5}, Start: "11:00", End: "15:00"}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return fallback
	}
	fields := strings.Fields(trimmed)
	if len(fields) < 2 {
		return fallback
	}
	days := parseWeekdayRange(fields[0])
	timeParts := strings.Split(fields[1], "-")
	if len(days) == 0 || len(timeParts) != 2 {
		return fallback
	}
	start := strings.TrimSpace(timeParts[0])
	end := strings.TrimSpace(timeParts[1])
	if start == "" || end == "" {
		return fallback
	}
	return m.ScheduleRule{Days: days, Start: start, End: end}
}

func parseWeekdayRange(expr string) []int {
	dayMap := map[string]int{
		"MON": 1, "TUE": 2, "WED": 3, "THU": 4, "FRI": 5, "SAT": 6, "SUN": 7,
	}
	upper := strings.ToUpper(strings.TrimSpace(expr))
	if strings.Contains(upper, "-") {
		parts := strings.SplitN(upper, "-", 2)
		startDay, ok1 := dayMap[strings.TrimSpace(parts[0])]
		endDay, ok2 := dayMap[strings.TrimSpace(parts[1])]
		if ok1 && ok2 && startDay <= endDay {
			days := make([]int, 0, endDay-startDay+1)
			for d := startDay; d <= endDay; d++ {
				days = append(days, d)
			}
			return days
		}
		return nil
	}
	var days []int
	for _, token := range strings.Split(upper, ",") {
		if d, ok := dayMap[strings.TrimSpace(token)]; ok {
			days = append(days, d)
		}
	}
	return days
}

func mapAvailableWindow(window string) (*string, error) {
	switch strings.ToUpper(strings.TrimSpace(window)) {
	case "", "ALL":
		return nil, nil
	case "LUNCH_WEEKDAY":
		key := "lunch_window"
		return &key, nil
	default:
		return nil, fmt.Errorf("unsupported available_window %q", window)
	}
}

func parseDollarsToCents(s string) int64 {
	s = strings.TrimSpace(strings.TrimPrefix(s, "$"))
	if s == "" {
		return 0
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return int64(math.Round(v * 100))
}

func parseInt(s string, fallback int) int {
	if s == "" {
		return fallback
	}
	if v, err := strconv.Atoi(s); err == nil {
		return v
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return int(math.Round(f))
	}
	return fallback
}

func parseBool(s string, fallback bool) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes":
		return true
	case "0", "false", "no":
		return false
	default:
		return fallback
	}
}

func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	res := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			res = append(res, trimmed)
		}
	}
	return res
}

func mergeUniqueStrings(lists ...[]string) []string {
	seen := make(map[string]struct{})
	var res []string
	for _, list := range lists {
		for _, item := range list {
			if _, ok := seen[item]; !ok {
				seen[item] = struct{}{}
				res = append(res, item)
			}
		}
	}
	return res
}

// resolveImageURL 按原路径、去前导斜杠路径或纯文件名依次查找图片映射表。
func resolveImageURL(raw string, imageMap map[string]string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || len(imageMap) == 0 {
		return trimmed, false
	}
	if mapped, ok := imageMap[trimmed]; ok {
		return mapped, true
	}
	noLeadingSlash := strings.TrimPrefix(trimmed, "/")
	if mapped, ok := imageMap[noLeadingSlash]; ok {
		return mapped, true
	}
	base := path.Base(trimmed)
	if base != "" && base != "." && base != "/" {
		if mapped, ok := imageMap[base]; ok {
			return mapped, true
		}
	}
	return trimmed, false
}
