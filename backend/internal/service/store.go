package service

import (
	"fmt"
	"log"
	"strings"
	"time"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	repo "github.com/n3xtchen/gin-3at/internal/domain/repository"
)

type StoreConfig struct {
	Name                     string
	ShortName                string
	Address                  string
	Phone                    string
	Timezone                 string
	PickupPrepMinMinutes     int
	PickupPrepMaxMinutes     int
	DeliveryETAMinMinutes    int
	DeliveryETAMaxMinutes    int
	DeliveryFeeCents         int64
	MinDeliverySubtotalCents int64
	TaxRate                  float64
	Env                      string
}

type MinutesRange struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

type StoreHourRuleRes struct {
	Days  []int  `json:"days"`
	Start string `json:"start"`
	End   string `json:"end"`
	Label string `json:"label"`
}

type LunchWindowRes struct {
	Days        []int  `json:"days"`
	Start       string `json:"start"`
	End         string `json:"end"`
	Timezone    string `json:"timezone"`
	IsActiveNow bool   `json:"is_active_now"`
	Label       string `json:"label"`
}

type StoreInfo struct {
	Name                     string             `json:"name"`
	ShortName                string             `json:"short_name,omitempty"`
	Address                  string             `json:"address"`
	Phone                    string             `json:"phone"`
	Timezone                 string             `json:"timezone"`
	IsOpen                   bool               `json:"is_open"`
	ServerTime               string             `json:"server_time"`
	Hours                    []StoreHourRuleRes `json:"hours"`
	LunchWindow              LunchWindowRes     `json:"lunch_window"`
	PickupPrepMinutes        MinutesRange       `json:"pickup_prep_minutes"`
	DeliveryETAMinutes       MinutesRange       `json:"delivery_eta_minutes"`
	DeliveryFeeCents         int64              `json:"delivery_fee_cents"`
	MinDeliverySubtotalCents int64              `json:"min_delivery_subtotal_cents"`
	TaxRate                  float64            `json:"tax_rate"`
}

type StoreService interface {
	GetStoreInfo() (*StoreInfo, error)
}

type StoreServiceImp struct {
	productRepo repo.ProductRepository
	cfg         StoreConfig
	NowFunc     func() time.Time
}

func NewStoreService(productRepo repo.ProductRepository, cfg StoreConfig) StoreService {
	cfg.Name = strings.TrimSpace(cfg.Name)
	cfg.ShortName = strings.TrimSpace(cfg.ShortName)
	cfg.Address = strings.TrimSpace(cfg.Address)
	cfg.Phone = strings.TrimSpace(cfg.Phone)
	cfg.Timezone = strings.TrimSpace(cfg.Timezone)
	if cfg.Timezone == "" {
		cfg.Timezone = DefaultStoreTimezone
	}
	if cfg.DeliveryFeeCents < 0 {
		log.Printf("WARN: invalid negative DeliveryFeeCents %d; clamping to 0", cfg.DeliveryFeeCents)
		cfg.DeliveryFeeCents = 0
	}
	if cfg.MinDeliverySubtotalCents < 0 {
		log.Printf("WARN: invalid negative MinDeliverySubtotalCents %d; clamping to 0", cfg.MinDeliverySubtotalCents)
		cfg.MinDeliverySubtotalCents = 0
	}
	if cfg.TaxRate < 0 {
		log.Printf("WARN: invalid negative TaxRate %v; clamping to 0", cfg.TaxRate)
		cfg.TaxRate = 0
	}
	if cfg.PickupPrepMinMinutes <= 0 {
		cfg.PickupPrepMinMinutes = 15
	}
	if cfg.PickupPrepMaxMinutes <= 0 || cfg.PickupPrepMaxMinutes < cfg.PickupPrepMinMinutes {
		cfg.PickupPrepMaxMinutes = maxInt(20, cfg.PickupPrepMinMinutes)
	}
	if cfg.DeliveryETAMinMinutes <= 0 {
		cfg.DeliveryETAMinMinutes = 40
	}
	if cfg.DeliveryETAMaxMinutes <= 0 || cfg.DeliveryETAMaxMinutes < cfg.DeliveryETAMinMinutes {
		cfg.DeliveryETAMaxMinutes = maxInt(55, cfg.DeliveryETAMinMinutes)
	}
	return &StoreServiceImp{
		productRepo: productRepo,
		cfg:         cfg,
		NowFunc:     time.Now,
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (s *StoreServiceImp) GetStoreInfo() (*StoreInfo, error) {
	nowFn := s.NowFunc
	if nowFn == nil {
		nowFn = time.Now
	}
	now := nowFn()

	var schedules map[string]e.StoreSchedule
	if s.productRepo != nil {
		loaded, err := s.productRepo.ListSchedules()
		if err != nil {
			log.Printf("error: StoreService.GetStoreInfo failed to load store schedules: %v", err)
			return nil, fmt.Errorf("failed to load store schedules: %w", err)
		}
		schedules = loaded
	}
	if schedules == nil {
		schedules = map[string]e.StoreSchedule{}
	}

	storeHours, ok := schedules["store_hours"]
	if !ok {
		if strings.EqualFold(strings.TrimSpace(s.cfg.Env), "production") {
			log.Printf("ERROR: StoreService.GetStoreInfo missing store_hours schedule in production; treating store as closed")
			storeHours = e.StoreSchedule{
				ScheduleKey: "store_hours",
				Timezone:    s.cfg.Timezone,
				Rules:       nil,
			}
		} else {
			storeHours = DefaultStoreHoursSchedule()
			storeHours.Timezone = s.cfg.Timezone
		}
	}

	storeHoursKey := "store_hours"
	schedMap := map[string]e.StoreSchedule{
		storeHoursKey: storeHours,
	}
	isOpen := IsWithinSchedule(now, &storeHoursKey, schedMap)

	hours := make([]StoreHourRuleRes, 0, len(storeHours.Rules))
	for _, rule := range storeHours.Rules {
		hours = append(hours, StoreHourRuleRes{
			Days:  rule.Days,
			Start: rule.Start,
			End:   rule.End,
			Label: formatScheduleRuleLabel(rule.Days, rule.Start, rule.End, ": "),
		})
	}

	lunchSched, hasLunch := schedules["lunch_window"]
	lunchDays := []int{}
	lunchStart := ""
	lunchEnd := ""
	lunchLabel := ""
	isLunchActive := false
	tz := s.cfg.Timezone
	if hasLunch && len(lunchSched.Rules) > 0 {
		lunchKey := "lunch_window"
		if lunchSched.Timezone == "" {
			lunchSched.Timezone = s.cfg.Timezone
		}
		schedMap[lunchKey] = lunchSched
		isLunchActive = IsWithinSchedule(now, &lunchKey, schedMap)
		lunchDays = lunchSched.Rules[0].Days
		lunchStart = lunchSched.Rules[0].Start
		lunchEnd = lunchSched.Rules[0].End
		lunchLabel = formatScheduleRuleLabel(lunchDays, lunchStart, lunchEnd, " ")
		if lunchSched.Timezone != "" {
			tz = lunchSched.Timezone
		}
	}

	return &StoreInfo{
		Name:       s.cfg.Name,
		ShortName:  s.cfg.ShortName,
		Address:    s.cfg.Address,
		Phone:      s.cfg.Phone,
		Timezone:   tz,
		IsOpen:     isOpen,
		ServerTime: now.UTC().Format(time.RFC3339),
		Hours:      hours,
		LunchWindow: LunchWindowRes{
			Days:        lunchDays,
			Start:       lunchStart,
			End:         lunchEnd,
			Timezone:    tz,
			IsActiveNow: isLunchActive,
			Label:       lunchLabel,
		},
		PickupPrepMinutes:        MinutesRange{Min: s.cfg.PickupPrepMinMinutes, Max: s.cfg.PickupPrepMaxMinutes},
		DeliveryETAMinutes:       MinutesRange{Min: s.cfg.DeliveryETAMinMinutes, Max: s.cfg.DeliveryETAMaxMinutes},
		DeliveryFeeCents:         s.cfg.DeliveryFeeCents,
		MinDeliverySubtotalCents: s.cfg.MinDeliverySubtotalCents,
		TaxRate:                  s.cfg.TaxRate,
	}, nil
}

func formatScheduleRuleLabel(days []int, start, end, sep string) string {
	dayLabel := formatISODaysLabel(days)
	timeLabel := fmt.Sprintf("%s – %s", formatHHMM12Hour(start), formatHHMM12Hour(end))
	if dayLabel == "" {
		return timeLabel
	}
	return dayLabel + sep + timeLabel
}

func formatISODaysLabel(days []int) string {
	if len(days) == 0 {
		return ""
	}
	names := map[int]string{
		1: "Mon", 2: "Tue", 3: "Wed", 4: "Thu", 5: "Fri", 6: "Sat", 7: "Sun",
	}
	if len(days) == 1 {
		return names[days[0]]
	}
	isContiguous := true
	for i := 1; i < len(days); i++ {
		if days[i] != days[i-1]+1 {
			isContiguous = false
			break
		}
	}
	if isContiguous {
		return fmt.Sprintf("%s–%s", names[days[0]], names[days[len(days)-1]])
	}
	parts := make([]string, 0, len(days))
	for _, d := range days {
		if n, ok := names[d]; ok {
			parts = append(parts, n)
		}
	}
	return strings.Join(parts, ", ")
}

func formatHHMM12Hour(hhmm string) string {
	minutes, ok := parseHHMM(hhmm)
	if !ok {
		return hhmm
	}
	h24 := (minutes / 60) % 24
	m := minutes % 60
	suffix := "AM"
	h12 := h24
	if h24 >= 12 {
		suffix = "PM"
		if h24 > 12 {
			h12 = h24 - 12
		}
	}
	if h12 == 0 {
		h12 = 12
	}
	return fmt.Sprintf("%d:%02d %s", h12, m, suffix)
}
