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
