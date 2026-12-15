package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
)

// LocaleText 单语言的展示文案
type LocaleText = e.LocaleText

// TranslationsMap 多语言映射，key 为 ISO 639-1 语言码（如 "zh", "es"）
type TranslationsMap map[string]LocaleText

func (t TranslationsMap) Value() (driver.Value, error) {
	if t == nil {
		return nil, nil
	}
	return json.Marshal(t)
}

func (t *TranslationsMap) Scan(value any) error {
	if value == nil {
		*t = nil
		return nil
	}
	b, err := jsonBytes(value)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, t)
}

func jsonBytes(value any) ([]byte, error) {
	switch v := value.(type) {
	case []byte:
		return v, nil
	case string:
		return []byte(v), nil
	default:
		return nil, errors.New("invalid json column type")
	}
}

func toEntityTranslations(t TranslationsMap) e.TranslationsMap {
	if t == nil {
		return nil
	}
	res := make(e.TranslationsMap, len(t))
	for k, v := range t {
		res[k] = v
	}
	return res
}

func fromEntityTranslations(t e.TranslationsMap) TranslationsMap {
	if t == nil {
		return nil
	}
	res := make(TranslationsMap, len(t))
	for k, v := range t {
		res[k] = v
	}
	return res
}

// ScheduleRule 时段规则
type ScheduleRule = e.ScheduleRule

// CartModifierSelection 购物车修饰项选择
type CartModifierSelection = e.CartModifierSelection

// OrderModifierSnapshot 订单项修饰项快照
type OrderModifierSnapshot = e.OrderModifierSnapshot
