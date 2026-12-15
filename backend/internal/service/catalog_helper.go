package service

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"sort"
	"strconv"
	"strings"
	"time"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
)

const DefaultStoreTimezone = "America/New_York"

// NormalizeSpecialInstructions 对特殊备注做首尾去空格与多空白压缩。
func NormalizeSpecialInstructions(s string) string {
	fields := strings.Fields(strings.TrimSpace(s))
	return strings.Join(fields, " ")
}

// ComputeOptionsHash 按第 6.2 节规范计算购物车去重哈希：
// 1. 按 (group_id ASC, option_id ASC) 排序并去重；
// 2. 规范化 special_instructions；
// 3. 序列化 "{g1:o1,g2:o2}|note={normalized_note}" 并计算 SHA-256 hex。
func ComputeOptionsHash(modifiers []e.CartModifierSelection, specialInstructions string) (string, []e.CartModifierSelection, string) {
	sorted := make([]e.CartModifierSelection, len(modifiers))
	copy(sorted, modifiers)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].GroupID != sorted[j].GroupID {
			return sorted[i].GroupID < sorted[j].GroupID
		}
		return sorted[i].OptionID < sorted[j].OptionID
	})

	deduped := make([]e.CartModifierSelection, 0, len(sorted))
	for _, m := range sorted {
		if len(deduped) > 0 && deduped[len(deduped)-1] == m {
			continue
		}
		deduped = append(deduped, m)
	}

	parts := make([]string, 0, len(deduped))
	for _, m := range deduped {
		parts = append(parts, fmt.Sprintf("%d:%d", m.GroupID, m.OptionID))
	}

	normalizedNote := NormalizeSpecialInstructions(specialInstructions)
	canonical := fmt.Sprintf("{%s}|note=%s", strings.Join(parts, ","), normalizedNote)
	sum := sha256.Sum256([]byte(canonical))
	return hex.EncodeToString(sum[:]), deduped, normalizedNote
}

// IsWithinSchedule 按第 3.3 节规则判定当前时刻是否在允许时段内。
func IsWithinSchedule(now time.Time, scheduleKey *string, schedules map[string]e.StoreSchedule) bool {
	if scheduleKey == nil || *scheduleKey == "" {
		return true
	}
	sched, ok := schedules[*scheduleKey]
	if !ok {
		log.Printf("WARN: unknown schedule_key %q; treating variant as unavailable", *scheduleKey)
		return false
	}

	tzName := sched.Timezone
	if tzName == "" {
		tzName = DefaultStoreTimezone
	}
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		log.Printf("WARN: invalid timezone %q for schedule_key %q: %v", tzName, *scheduleKey, err)
		return false
	}

	localNow := now.In(loc)
	isoDay := int(localNow.Weekday())
	if isoDay == 0 {
		isoDay = 7
	}
	curMinutes := localNow.Hour()*60 + localNow.Minute()

	for _, rule := range sched.Rules {
		if !containsInt(rule.Days, isoDay) {
			continue
		}
		startMin, okStart := parseHHMM(rule.Start)
		endMin, okEnd := parseHHMM(rule.End)
		if !okStart || !okEnd {
			continue
		}
		if startMin <= curMinutes && curMinutes < endMin {
			return true
		}
	}
	return false
}

// ComputeVariantAvailability 按第 6.1 节计算规格实时可用状态。
func ComputeVariantAvailability(productAvailable bool, variant *e.ProductVariant, now time.Time, schedules map[string]e.StoreSchedule) (bool, string) {
	if !productAvailable || !variant.IsAvailable {
		return false, "SOLD_OUT"
	}
	if variant.Stock != nil && *variant.Stock <= 0 {
		return false, "OUT_OF_STOCK"
	}
	if !IsWithinSchedule(now, variant.ScheduleKey, schedules) {
		if variant.ScheduleKey != nil && *variant.ScheduleKey == "lunch_window" {
			return false, "LUNCH_ONLY"
		}
		return false, "OUTSIDE_SCHEDULE"
	}
	return true, ""
}

// ValidateAndResolveModifiers 校验提交的修饰项归属、可用性、重复项与组选数约束，并返回快照、规范化引用与总加价（美分）。
func ValidateAndResolveModifiers(groups []e.ModifierGroup, submitted []e.CartModifierSelection) ([]e.OrderModifierSnapshot, []e.CartModifierSelection, int64, error) {
	type optionBinding struct {
		group  e.ModifierGroup
		option e.ModifierOption
	}

	optionIndex := make(map[uint]optionBinding)
	for _, g := range groups {
		for _, opt := range g.Options {
			optionIndex[uint(opt.ID)] = optionBinding{group: g, option: opt}
		}
	}

	seenOptions := make(map[uint]struct{}, len(submitted))
	countByGroup := make(map[int]int, len(groups))
	snapshots := make([]e.OrderModifierSnapshot, 0, len(submitted))
	canonicalSelections := make([]e.CartModifierSelection, 0, len(submitted))
	var extraCents int64

	for _, sel := range submitted {
		if sel.OptionID == 0 {
			return nil, nil, 0, ErrInvalidModifiers
		}
		if _, dup := seenOptions[sel.OptionID]; dup {
			return nil, nil, 0, ErrInvalidModifiers
		}
		seenOptions[sel.OptionID] = struct{}{}

		binding, ok := optionIndex[sel.OptionID]
		if !ok {
			return nil, nil, 0, ErrInvalidModifiers
		}
		if sel.GroupID != 0 && sel.GroupID != uint(binding.group.ID) {
			return nil, nil, 0, ErrInvalidModifiers
		}
		if !binding.option.IsAvailable {
			return nil, nil, 0, ErrInvalidModifiers
		}

		countByGroup[binding.group.ID]++
		extraCents += binding.option.ExtraPriceCents
		canonicalSelections = append(canonicalSelections, e.CartModifierSelection{
			GroupID:  uint(binding.group.ID),
			OptionID: uint(binding.option.ID),
		})
		snapshots = append(snapshots, e.OrderModifierSnapshot{
			GroupID:         uint(binding.group.ID),
			GroupCode:       binding.group.Code,
			GroupTitle:      binding.group.Title,
			OptionID:        uint(binding.option.ID),
			OptionName:      binding.option.Name,
			Translations:    binding.option.Translations,
			ExtraPriceCents: binding.option.ExtraPriceCents,
		})
	}

	for _, g := range groups {
		cnt := countByGroup[g.ID]
		if cnt < g.MinSelect || cnt > g.MaxSelect {
			return nil, nil, 0, ErrInvalidModifiers
		}
	}

	// 按 (group_id ASC, option_id ASC) 保持稳定顺序
	sort.Slice(canonicalSelections, func(i, j int) bool {
		if canonicalSelections[i].GroupID != canonicalSelections[j].GroupID {
			return canonicalSelections[i].GroupID < canonicalSelections[j].GroupID
		}
		return canonicalSelections[i].OptionID < canonicalSelections[j].OptionID
	})
	sort.Slice(snapshots, func(i, j int) bool {
		if snapshots[i].GroupID != snapshots[j].GroupID {
			return snapshots[i].GroupID < snapshots[j].GroupID
		}
		return snapshots[i].OptionID < snapshots[j].OptionID
	})

	return snapshots, canonicalSelections, extraCents, nil
}

func containsInt(list []int, target int) bool {
	for _, v := range list {
		if v == target {
			return true
		}
	}
	return false
}

func parseHHMM(s string) (int, bool) {
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		return 0, false
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || h < 0 || h > 24 || m < 0 || m > 59 {
		return 0, false
	}
	if h == 24 && m > 0 {
		return 0, false
	}
	return h*60 + m, true
}
