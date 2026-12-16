package service

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
)

const (
	DefaultStoreTimezone = "America/New_York"
	MinScheduleLeadTime  = 15 * time.Minute
	MaxScheduleHorizon   = 7 * 24 * time.Hour
)

// DefaultStoreHoursSchedule 返回门店默认营业时间（America/New_York，周二公休，周一/三-六 11:00-22:00，周日 12:00-22:00）。
func DefaultStoreHoursSchedule() e.StoreSchedule {
	return e.StoreSchedule{
		ScheduleKey: "store_hours",
		Timezone:    DefaultStoreTimezone,
		Rules: []e.ScheduleRule{
			{Days: []int{1, 3, 4, 5, 6}, Start: "11:00", End: "22:00"},
			{Days: []int{7}, Start: "12:00", End: "22:00"},
		},
	}
}

// DefaultLunchWindowSchedule 返回默认午市时段（工作日排除周二公休，11:00-15:00）。
func DefaultLunchWindowSchedule() e.StoreSchedule {
	return e.StoreSchedule{
		ScheduleKey: "lunch_window",
		Timezone:    DefaultStoreTimezone,
		Rules: []e.ScheduleRule{
			{Days: []int{1, 3, 4, 5}, Start: "11:00", End: "15:00"},
		},
	}
}

// NormalizeServiceType 规范化履约方式（pickup | delivery），兼容旧字段 is_delivery。
func NormalizeServiceType(serviceType string, isDelivery bool) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(serviceType)) {
	case "delivery":
		return "delivery", true
	case "pickup":
		return "pickup", false
	default:
		if isDelivery {
			return "delivery", true
		}
		return "pickup", false
	}
}

// NormalizeUSPhone 校验美国 10 位号码（兼容 +1 / 1 前缀与常见括号/短横线/空格格式），并规范化为 E.164（+1XXXXXXXXXX）。
func NormalizeUSPhone(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", ErrInvalidPhone
	}
	var digits strings.Builder
	for i, r := range trimmed {
		switch {
		case r >= '0' && r <= '9':
			digits.WriteRune(r)
		case r == '+' && i == 0:
			// allow leading +
		case r == ' ' || r == '-' || r == '(' || r == ')' || r == '.':
			// allow common formatting separators
		default:
			return "", ErrInvalidPhone
		}
	}
	d := digits.String()
	if len(d) == 11 && d[0] == '1' {
		d = d[1:]
	}
	if len(d) != 10 {
		return "", ErrInvalidPhone
	}
	// US NANP area code & exchange cannot start with 0 or 1
	if d[0] < '2' || d[3] < '2' {
		return "", ErrInvalidPhone
	}
	return "+1" + d, nil
}

// ValidateStoreOpenForASAP 校验 ASAP 模式下门店当前是否营业。
func ValidateStoreOpenForASAP(now time.Time, schedules map[string]e.StoreSchedule) error {
	return ValidateStoreOpenForASAPWithEnv(now, schedules, "")
}

// ValidateStoreOpenForASAPWithEnv 校验 ASAP 模式下门店当前是否营业；production 环境下缺失 store_hours 时拒绝静默回退并视为歇业。
func ValidateStoreOpenForASAPWithEnv(now time.Time, schedules map[string]e.StoreSchedule, env string) error {
	storeHours, ok := schedules["store_hours"]
	if !ok {
		if strings.EqualFold(strings.TrimSpace(env), "production") {
			log.Printf("ERROR: ValidateStoreOpenForASAPWithEnv missing store_hours schedule in production; treating store as closed")
			return ErrStoreClosed
		}
		storeHours = DefaultStoreHoursSchedule()
	}
	storeHoursKey := "store_hours"
	storeScheduleMap := map[string]e.StoreSchedule{
		storeHoursKey: storeHours,
	}
	if !IsWithinSchedule(now, &storeHoursKey, storeScheduleMap) {
		return ErrStoreClosed
	}
	return nil
}

// ValidateScheduledAt 校验预约模式下的 scheduled_at：必填、必须在 [now+15m, now+7d] 内且处于门店营业时间内。
func ValidateScheduledAt(now time.Time, scheduledAt *time.Time, rawScheduledAt string, schedules map[string]e.StoreSchedule) error {
	return ValidateScheduledAtWithEnv(now, scheduledAt, rawScheduledAt, schedules, "")
}

// ValidateScheduledAtWithEnv 校验预约模式下的 scheduled_at；production 环境下缺失 store_hours 时拒绝静默回退。
func ValidateScheduledAtWithEnv(now time.Time, scheduledAt *time.Time, rawScheduledAt string, schedules map[string]e.StoreSchedule, env string) error {
	if scheduledAt == nil {
		return ErrInvalidScheduleTime
	}
	if strings.TrimSpace(rawScheduledAt) != "" {
		if _, err := time.Parse(time.RFC3339, strings.TrimSpace(rawScheduledAt)); err != nil {
			return ErrInvalidScheduleTime
		}
	}
	minTime := now.Add(MinScheduleLeadTime)
	maxTime := now.Add(MaxScheduleHorizon)
	if scheduledAt.Before(minTime) || scheduledAt.After(maxTime) {
		return ErrInvalidScheduleTime
	}

	storeHours, ok := schedules["store_hours"]
	if !ok {
		if strings.EqualFold(strings.TrimSpace(env), "production") {
			log.Printf("ERROR: ValidateScheduledAtWithEnv missing store_hours schedule in production; rejecting scheduled time")
			return ErrInvalidScheduleTime
		}
		storeHours = DefaultStoreHoursSchedule()
	}
	storeHoursKey := "store_hours"
	storeScheduleMap := map[string]e.StoreSchedule{
		storeHoursKey: storeHours,
	}
	if !IsWithinSchedule(*scheduledAt, &storeHoursKey, storeScheduleMap) {
		return ErrInvalidScheduleTime
	}
	return nil
}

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

// IsOrderAllowedInSchedule 根据取餐模式校验时段限制：
// - asap 模式：按当前时间 now 校验；
// - schedule 模式：必须传入合法 scheduledAt，并按 scheduledAt 校验时段窗口（严禁不传时间放行）。
func IsOrderAllowedInSchedule(now time.Time, fulfillmentMode string, scheduledAt *time.Time, scheduleKey *string, schedules map[string]e.StoreSchedule) bool {
	if scheduleKey == nil || *scheduleKey == "" {
		return true
	}
	if strings.EqualFold(strings.TrimSpace(fulfillmentMode), "schedule") {
		if scheduledAt == nil {
			return false
		}
		return IsWithinSchedule(*scheduledAt, scheduleKey, schedules)
	}
	return IsWithinSchedule(now, scheduleKey, schedules)
}

// CalculateTaxCents 按税率计算消费税（四舍五入到美分）。
func CalculateTaxCents(taxableBase int64, taxRate float64) int64 {
	if taxableBase <= 0 || taxRate <= 0 {
		return 0
	}
	return int64(math.Round(float64(taxableBase) * taxRate))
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
