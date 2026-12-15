package model

import (
	"time"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
)

// StoreSchedule 门店级共享时段，按 schedule_key 引用
type StoreSchedule struct {
	ScheduleKey string         `gorm:"type:varchar(32);primaryKey"`
	Timezone    string         `gorm:"type:varchar(64);not null;default:'America/New_York'"`
	Rules       []ScheduleRule `gorm:"type:json;serializer:json;not null"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (s StoreSchedule) ToEntity() e.StoreSchedule {
	rules := make([]e.ScheduleRule, len(s.Rules))
	copy(rules, s.Rules)
	return e.StoreSchedule{
		ScheduleKey: s.ScheduleKey,
		Timezone:    s.Timezone,
		Rules:       rules,
		CreatedAt:   s.CreatedAt,
		UpdatedAt:   s.UpdatedAt,
	}
}
