package service

import (
	"testing"
	"time"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
)

func TestComputeOptionsHash(t *testing.T) {
	// 不同输入顺序、重复项与多余空格应产生相同的 options_hash
	h1, m1, n1 := ComputeOptionsHash([]e.CartModifierSelection{
		{GroupID: 2, OptionID: 5},
		{GroupID: 1, OptionID: 2},
		{GroupID: 2, OptionID: 5},
	}, "  no   onion \t please  ")

	h2, m2, n2 := ComputeOptionsHash([]e.CartModifierSelection{
		{GroupID: 1, OptionID: 2},
		{GroupID: 2, OptionID: 5},
	}, "no onion please")

	if h1 != h2 {
		t.Fatalf("expected identical hash, got %s vs %s", h1, h2)
	}
	if len(h1) != 64 {
		t.Fatalf("expected 64-char sha256 hex, got len=%d", len(h1))
	}
	if len(m1) != 2 || len(m2) != 2 || n1 != "no onion please" || n2 != "no onion please" {
		t.Fatalf("unexpected normalized output: m1=%+v n1=%q", m1, n1)
	}

	// 不同选项或不同备注必须产生不同 hash
	h3, _, _ := ComputeOptionsHash([]e.CartModifierSelection{
		{GroupID: 1, OptionID: 1},
		{GroupID: 2, OptionID: 5},
	}, "no onion please")
	if h3 == h1 {
		t.Fatalf("different modifier option must produce different hash")
	}
}

func TestIsWithinScheduleAndAvailability(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatalf("failed to load NY timezone: %v", err)
	}
	schedules := map[string]e.StoreSchedule{
		"lunch_window": {
			ScheduleKey: "lunch_window",
			Timezone:    "America/New_York",
			Rules: []e.ScheduleRule{
				{Days: []int{1, 2, 3, 4, 5}, Start: "11:00", End: "15:00"},
			},
		},
	}

	lunchKey := "lunch_window"
	unknownKey := "nonexistent_window"

	// 周一 11:00（左闭）-> 可售
	mon1100 := time.Date(2026, 12, 14, 11, 0, 0, 0, loc)
	if !IsWithinSchedule(mon1100, &lunchKey, schedules) {
		t.Fatalf("expected Monday 11:00 to be within lunch_window")
	}

	// 周一 15:00（右开）-> 不可售
	mon1500 := time.Date(2026, 12, 14, 15, 0, 0, 0, loc)
	if IsWithinSchedule(mon1500, &lunchKey, schedules) {
		t.Fatalf("expected Monday 15:00 to be outside lunch_window (right-open)")
	}

	// 周日 12:00（time.Weekday == 0 -> ISO 7）-> 不可售
	sun1200 := time.Date(2026, 12, 13, 12, 0, 0, 0, loc)
	if IsWithinSchedule(sun1200, &lunchKey, schedules) {
		t.Fatalf("expected Sunday 12:00 to be outside weekday lunch_window")
	}

	// 未知 schedule_key -> 不可售
	if IsWithinSchedule(mon1100, &unknownKey, schedules) {
		t.Fatalf("expected unknown schedule_key to be unavailable")
	}

	// 动态可用性原因验证
	zero := 0
	five := 5
	vLunch := &e.ProductVariant{IsAvailable: true, ScheduleKey: &lunchKey}
	if ok, reason := ComputeVariantAvailability(true, vLunch, mon1500, schedules); ok || reason != "LUNCH_ONLY" {
		t.Fatalf("expected (false, LUNCH_ONLY), got (%v, %q)", ok, reason)
	}
	vOutOfStock := &e.ProductVariant{IsAvailable: true, Stock: &zero}
	if ok, reason := ComputeVariantAvailability(true, vOutOfStock, mon1100, schedules); ok || reason != "OUT_OF_STOCK" {
		t.Fatalf("expected (false, OUT_OF_STOCK), got (%v, %q)", ok, reason)
	}
	vSoldOut := &e.ProductVariant{IsAvailable: false, Stock: &five}
	if ok, reason := ComputeVariantAvailability(true, vSoldOut, mon1100, schedules); ok || reason != "SOLD_OUT" {
		t.Fatalf("expected (false, SOLD_OUT), got (%v, %q)", ok, reason)
	}
}

func TestValidateAndResolveModifiers(t *testing.T) {
	groups := []e.ModifierGroup{
		{
			ID:        1,
			Code:      "dumpling_style",
			Title:     "Preparation",
			MinSelect: 1,
			MaxSelect: 1,
			Options: []e.ModifierOption{
				{ID: 1, GroupID: 1, Code: "fried", Name: "Fried", ExtraPriceCents: 0, IsAvailable: true},
				{ID: 2, GroupID: 1, Code: "steamed", Name: "Steamed", ExtraPriceCents: 0, IsAvailable: false},
			},
		},
		{
			ID:        5,
			Code:      "happy_meal_side",
			Title:     "Side Choice",
			MinSelect: 0,
			MaxSelect: 1,
			Options: []e.ModifierOption{
				{ID: 10, GroupID: 5, Code: "fried_rice", Name: "w. Fried Rice", ExtraPriceCents: 75, IsAvailable: true},
			},
		},
	}

	// 缺少必选组 -> 失败
	if _, _, _, err := ValidateAndResolveModifiers(groups, nil); err == nil {
		t.Fatalf("expected error when required modifier group is missing")
	}

	// 提交错误的 group_id -> 失败
	if _, _, _, err := ValidateAndResolveModifiers(groups, []e.CartModifierSelection{{GroupID: 5, OptionID: 1}}); err == nil {
		t.Fatalf("expected error when submitted group_id mismatches DB group_id")
	}

	// 提交不可用选项 -> 失败
	if _, _, _, err := ValidateAndResolveModifiers(groups, []e.CartModifierSelection{{GroupID: 1, OptionID: 2}}); err == nil {
		t.Fatalf("expected error when selecting unavailable modifier option")
	}

	// 重复提交同一选项 -> 失败
	if _, _, _, err := ValidateAndResolveModifiers(groups, []e.CartModifierSelection{{GroupID: 1, OptionID: 1}, {GroupID: 1, OptionID: 1}}); err == nil {
		t.Fatalf("expected error on duplicate modifier option")
	}

	// 合法选择 -> 计算加价并生成快照
	snaps, canonical, extra, err := ValidateAndResolveModifiers(groups, []e.CartModifierSelection{
		{GroupID: 1, OptionID: 1},
		{GroupID: 5, OptionID: 10},
	})
	if err != nil {
		t.Fatalf("expected valid modifier selection, got err: %v", err)
	}
	if extra != 75 || len(snaps) != 2 || len(canonical) != 2 {
		t.Fatalf("unexpected modifier resolution: extra=%d snaps=%+v", extra, snaps)
	}
}

func TestIsOrderAllowedInScheduleAndTax(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatalf("failed to load NY timezone: %v", err)
	}
	schedules := map[string]e.StoreSchedule{
		"lunch_window": {
			ScheduleKey: "lunch_window",
			Timezone:    "America/New_York",
			Rules: []e.ScheduleRule{
				{Days: []int{1, 2, 3, 4, 5}, Start: "11:00", End: "15:00"},
			},
		},
	}
	lunchKey := "lunch_window"
	dinnerTime := time.Date(2026, 12, 14, 18, 30, 0, 0, loc)      // Mon 6:30 PM
	nextLunchTime := time.Date(2026, 12, 15, 12, 30, 0, 0, loc)   // Tue 12:30 PM
	sundayLunchTime := time.Date(2026, 12, 13, 12, 30, 0, 0, loc) // Sun 12:30 PM

	// ASAP 在晚市下单午市菜 -> 拒绝
	if IsOrderAllowedInSchedule(dinnerTime, "asap", nil, &lunchKey, schedules) {
		t.Fatalf("expected asap dinner time to reject lunch_window item")
	}
	// Schedule 不传具体时间 -> 必须拒绝（堵住 P0 午市套利漏洞）
	if IsOrderAllowedInSchedule(dinnerTime, "schedule", nil, &lunchKey, schedules) {
		t.Fatalf("expected schedule mode without scheduledAt to reject lunch_window item")
	}
	// Schedule 传合法工作日午市时间 -> 允许
	if !IsOrderAllowedInSchedule(dinnerTime, "schedule", &nextLunchTime, &lunchKey, schedules) {
		t.Fatalf("expected schedule mode with weekday lunch scheduledAt to allow lunch_window item")
	}
	// Schedule 传周日午市时间 -> 拒绝
	if IsOrderAllowedInSchedule(dinnerTime, "schedule", &sundayLunchTime, &lunchKey, schedules) {
		t.Fatalf("expected schedule mode with Sunday scheduledAt to reject weekday lunch_window item")
	}

	// NJ 6.625% 消费税计算（四舍五入到美分）
	if got := CalculateTaxCents(1000, DefaultNJSalesTaxRate); got != 66 {
		t.Fatalf("expected NJ tax on $10.00 to be 66 cents, got %d", got)
	}
	if got := CalculateTaxCents(1500, DefaultNJSalesTaxRate); got != 99 {
		t.Fatalf("expected NJ tax on $15.00 to be 99 cents, got %d", got)
	}
	if got := CalculateTaxCents(2000, DefaultNJSalesTaxRate); got != 133 {
		t.Fatalf("expected NJ tax on $20.00 to be 133 cents, got %d", got)
	}
}

func TestNormalizeUSPhone(t *testing.T) {
	validCases := []string{
		"9735550188",
		"973-555-0188",
		"(973) 555-0188",
		"+1 973 555 0188",
		"1-973-555-0188",
		"+19735550188",
	}
	for _, raw := range validCases {
		got, err := NormalizeUSPhone(raw)
		if err != nil {
			t.Fatalf("expected %q to be valid US phone, got err: %v", raw, err)
		}
		if got != "+19735550188" {
			t.Fatalf("expected +19735550188 for %q, got %q", raw, got)
		}
	}

	invalidCases := []string{
		"",
		"13800138000", // Chinese 11-digit mobile (area code 380 ok if stripped, wait 1+3800138000 starts with 1 and 380-013 has exchange 0 -> invalid!)
		"123456789",
		"0125550188",
		"9731550188",
		"973-555-01889",
		"abc-def-ghij",
	}
	for _, raw := range invalidCases {
		if got, err := NormalizeUSPhone(raw); err == nil {
			t.Fatalf("expected %q to be rejected, but got %q", raw, got)
		}
	}
}

func TestValidateScheduledAt(t *testing.T) {
	loc, _ := time.LoadLocation("America/New_York")
	now := time.Date(2026, 12, 14, 18, 0, 0, 0, loc) // Mon 6:00 PM
	schedules := map[string]e.StoreSchedule{}

	// Nil -> rejected
	if err := ValidateScheduledAt(now, nil, "", schedules); err == nil {
		t.Fatalf("expected nil scheduled_at to be rejected")
	}

	// Too soon (+10 min) -> rejected
	tooSoon := now.Add(10 * time.Minute)
	if err := ValidateScheduledAt(now, &tooSoon, tooSoon.Format(time.RFC3339), schedules); err == nil {
		t.Fatalf("expected +10min scheduled_at to be rejected")
	}

	// Too far (+8 days) -> rejected
	tooFar := now.Add(8 * 24 * time.Hour)
	if err := ValidateScheduledAt(now, &tooFar, tooFar.Format(time.RFC3339), schedules); err == nil {
		t.Fatalf("expected +8d scheduled_at to be rejected")
	}

	// Outside store hours (Tue 3:00 AM) -> rejected
	afterHours := time.Date(2026, 12, 15, 3, 0, 0, 0, loc)
	if err := ValidateScheduledAt(now, &afterHours, afterHours.Format(time.RFC3339), schedules); err == nil {
		t.Fatalf("expected after-hours scheduled_at to be rejected")
	}

	// Closed day (Tue 12:30 PM) -> rejected
	closedTuesday := time.Date(2026, 12, 15, 12, 30, 0, 0, loc)
	if err := ValidateScheduledAt(now, &closedTuesday, closedTuesday.Format(time.RFC3339), schedules); err == nil {
		t.Fatalf("expected closed Tuesday slot to be rejected")
	}

	// Valid future lunch slot (Wed 12:30 PM) -> accepted
	validLunch := time.Date(2026, 12, 16, 12, 30, 0, 0, loc)
	if err := ValidateScheduledAt(now, &validLunch, validLunch.Format(time.RFC3339), schedules); err != nil {
		t.Fatalf("expected valid Wed 12:30 PM slot to pass, got %v", err)
	}
}

func TestValidateStoreOpenForASAP(t *testing.T) {
	loc, _ := time.LoadLocation("America/New_York")
	schedules := map[string]e.StoreSchedule{}

	// Open: Mon 6:30 PM -> allowed
	openMon := time.Date(2026, 12, 14, 18, 30, 0, 0, loc)
	if err := ValidateStoreOpenForASAP(openMon, schedules); err != nil {
		t.Fatalf("expected Mon 6:30 PM to allow ASAP, got %v", err)
	}

	// Closed: Mon 10:30 PM -> ErrStoreClosed
	closedLate := time.Date(2026, 12, 14, 22, 30, 0, 0, loc)
	if err := ValidateStoreOpenForASAP(closedLate, schedules); err != ErrStoreClosed {
		t.Fatalf("expected Mon 10:30 PM to return ErrStoreClosed, got %v", err)
	}

	// Closed day: Tue 12:30 PM -> ErrStoreClosed
	closedTue := time.Date(2026, 12, 15, 12, 30, 0, 0, loc)
	if err := ValidateStoreOpenForASAP(closedTue, schedules); err != ErrStoreClosed {
		t.Fatalf("expected Tue 12:30 PM (closed day) to return ErrStoreClosed, got %v", err)
	}
}
