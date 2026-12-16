package service

import (
	"testing"
	"time"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
	repo "github.com/n3xtchen/gin-3at/internal/domain/repository"
)

type stubStoreProductRepo struct {
	repo.ProductRepository
	schedules map[string]e.StoreSchedule
}

func (s *stubStoreProductRepo) ListSchedules() (map[string]e.StoreSchedule, error) {
	return s.schedules, nil
}

func TestStoreServiceAllowsZeroTaxAndZeroMinDeliveryAndCustomETAs(t *testing.T) {
	repo := &stubStoreProductRepo{
		schedules: map[string]e.StoreSchedule{
			"store_hours": {
				ScheduleKey: "store_hours",
				Timezone:    "America/New_York",
				Rules: []e.ScheduleRule{
					{Days: []int{1, 2, 3, 4, 5, 6, 7}, Start: "10:00", End: "22:00"},
				},
			},
		},
	}

	svc := NewStoreService(repo, StoreConfig{
		Name:                     "Golden Lotus Kitchen",
		ShortName:                "GLK",
		Address:                  "88 Oak Ave, Jersey City, NJ 07302",
		Phone:                    "(201) 555-0142",
		Timezone:                 "America/New_York",
		PickupPrepMinMinutes:     10,
		PickupPrepMaxMinutes:     15,
		DeliveryETAMinMinutes:    30,
		DeliveryETAMaxMinutes:    45,
		DeliveryFeeCents:         0,
		MinDeliverySubtotalCents: 0,
		TaxRate:                  0,
	}).(*StoreServiceImp)
	svc.NowFunc = func() time.Time {
		return time.Date(2026, 4, 15, 16, 0, 0, 0, time.UTC) // 12:00 PM EDT
	}

	info, err := svc.GetStoreInfo()
	if err != nil {
		t.Fatalf("GetStoreInfo failed: %v", err)
	}
	if info.Name != "Golden Lotus Kitchen" || info.ShortName != "GLK" {
		t.Fatalf("unexpected store name/short_name: %+v", info)
	}
	if info.MinDeliverySubtotalCents != 0 || info.TaxRate != 0 || info.DeliveryFeeCents != 0 {
		t.Fatalf("expected zero pricing values to be preserved, got min=%d tax=%v fee=%d",
			info.MinDeliverySubtotalCents, info.TaxRate, info.DeliveryFeeCents)
	}
	if info.PickupPrepMinutes.Min != 10 || info.PickupPrepMinutes.Max != 15 {
		t.Fatalf("unexpected pickup prep minutes: %+v", info.PickupPrepMinutes)
	}
	if info.DeliveryETAMinutes.Min != 30 || info.DeliveryETAMinutes.Max != 45 {
		t.Fatalf("unexpected delivery eta minutes: %+v", info.DeliveryETAMinutes)
	}
	if len(info.LunchWindow.Days) != 0 || info.LunchWindow.Start != "" || info.LunchWindow.End != "" || info.LunchWindow.IsActiveNow {
		t.Fatalf("expected empty lunch_window when missing in DB, got %+v", info.LunchWindow)
	}
}

func TestStoreServiceProductionMissingScheduleReturnsClosed(t *testing.T) {
	repo := &stubStoreProductRepo{schedules: map[string]e.StoreSchedule{}}
	svc := NewStoreService(repo, StoreConfig{
		Name:    "Golden Lotus Kitchen",
		Address: "88 Oak Ave, Jersey City, NJ 07302",
		Phone:   "(201) 555-0142",
		Env:     "production",
	}).(*StoreServiceImp)
	svc.NowFunc = func() time.Time {
		return time.Date(2026, 4, 15, 16, 0, 0, 0, time.UTC)
	}

	info, err := svc.GetStoreInfo()
	if err != nil {
		t.Fatalf("GetStoreInfo failed: %v", err)
	}
	if info.IsOpen {
		t.Fatalf("expected IsOpen=false when store_hours missing in production")
	}
	if len(info.Hours) != 0 {
		t.Fatalf("expected empty Hours when store_hours missing in production, got %+v", info.Hours)
	}
}

func TestValidateScheduleMissingInProduction(t *testing.T) {
	now := time.Date(2026, 4, 15, 16, 0, 0, 0, time.UTC)
	empty := map[string]e.StoreSchedule{}

	if err := ValidateStoreOpenForASAPWithEnv(now, empty, "production"); err != ErrStoreClosed {
		t.Fatalf("expected ErrStoreClosed in production with missing store_hours, got %v", err)
	}
	schedAt := now.Add(1 * time.Hour)
	if err := ValidateScheduledAtWithEnv(now, &schedAt, schedAt.Format(time.RFC3339), empty, "production"); err != ErrInvalidScheduleTime {
		t.Fatalf("expected ErrInvalidScheduleTime in production with missing store_hours, got %v", err)
	}
}

func TestNewOrderServiceWithPricingPreservesZeroMinSubtotal(t *testing.T) {
	svc := NewOrderServiceWithPricing(nil, nil, OrderPricingConfig{
		TaxRate:                 0,
		DeliveryFeeCents:        250,
		MinDeliverySubtotalCent: 0,
	}).(*OrderServiceImp)
	if svc.Pricing.MinDeliverySubtotalCent != 0 {
		t.Fatalf("expected MinDeliverySubtotalCent=0 to be preserved, got %d", svc.Pricing.MinDeliverySubtotalCent)
	}
}
