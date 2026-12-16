package dto

import (
	"encoding/json"
	"testing"

	e "github.com/n3xtchen/gin-3at/internal/domain/entity"
)

func TestToProductRes_FeaturedAndBadge(t *testing.T) {
	prod := &e.Product{
		ID:          1,
		ItemCode:    "C1",
		Name:        "General Tso's Chicken",
		ImageURL:    "https://cdn.example.org/c1.jpg",
		IsFeatured:  true,
		Badge:       "Most Popular",
		IsSpicy:     true,
		IsAvailable: true,
	}

	res := ToProductRes(prod)
	if !res.IsFeatured || res.Badge != "Most Popular" {
		t.Fatalf("expected is_featured=true and badge='Most Popular', got %+v", res)
	}

	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("marshal ProductRes: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal ProductRes: %v", err)
	}
	if decoded["is_featured"] != true || decoded["badge"] != "Most Popular" {
		t.Fatalf("unexpected JSON fields: %+v", decoded)
	}

	// 空 badge 时应被 omitempty 省略
	plain := ToProductRes(&e.Product{ID: 2, ItemCode: "A1", Name: "Egg Roll"})
	rawPlain, _ := json.Marshal(plain)
	var decodedPlain map[string]any
	_ = json.Unmarshal(rawPlain, &decodedPlain)
	if _, exists := decodedPlain["badge"]; exists {
		t.Fatalf("expected empty badge to be omitted from JSON, got %+v", decodedPlain)
	}
}
