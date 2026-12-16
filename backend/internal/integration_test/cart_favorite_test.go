package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/n3xtchen/gin-3at/internal/dto"
)

func performJSONRequest(method, path string, body any, cookies []*http.Cookie) *httptest.ResponseRecorder {
	payload, _ := json.Marshal(body)
	request, _ := http.NewRequest(method, path, bytes.NewReader(payload))
	request.Header.Set("Content-Type", "application/json")
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	r.ServeHTTP(response, request)
	return response
}

func TestCartIntegration(t *testing.T) {
	unauthorized := performJSONRequest(http.MethodGet, "/api/v1/carts/list", nil, nil)
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("expected unauthenticated cart request to return 401, got %d", unauthorized.Code)
	}

	// Variant 7: A1 Fried Shrimp & Crab Stick (850 cents) + happy_meal_side option 10 (w. Fried Rice +75 cents)
	created := performJSONRequest(http.MethodPost, "/api/v1/carts/create", map[string]any{
		"variant_id": 7,
		"quantity":   2,
		"selected_modifiers": []map[string]uint{
			{"group_id": 5, "option_id": 10},
		},
		"special_instructions": "  extra   crispy  ",
	}, loginCookie)
	if created.Code != http.StatusCreated {
		t.Fatalf("expected cart item creation to return 201, got %d: %s", created.Code, created.Body.String())
	}

	var item dto.CartItemRes
	if err := json.Unmarshal(created.Body.Bytes(), &item); err != nil {
		t.Fatalf("failed to decode created cart item: %v", err)
	}
	if item.VariantID != 7 || item.Quantity != 2 || item.UnitPriceCents != 925 || item.SubtotalCents != 1850 {
		t.Fatalf("unexpected cart item: %+v", item)
	}

	// 相同选项 + 规范化后等价的备注 -> 去重累加
	duplicate := performJSONRequest(http.MethodPost, "/api/v1/carts/create", map[string]any{
		"variant_id": 7,
		"quantity":   1,
		"selected_modifiers": []map[string]uint{
			{"group_id": 5, "option_id": 10},
		},
		"special_instructions": "extra crispy",
	}, loginCookie)
	if duplicate.Code != http.StatusCreated {
		t.Fatalf("expected duplicate cart add to return 201, got %d: %s", duplicate.Code, duplicate.Body.String())
	}
	var duplicateItem dto.CartItemRes
	if err := json.Unmarshal(duplicate.Body.Bytes(), &duplicateItem); err != nil {
		t.Fatalf("failed to decode duplicate cart item: %v", err)
	}
	if duplicateItem.ID != item.ID || duplicateItem.Quantity != 3 {
		t.Fatalf("duplicate cart add should increment existing item: %+v", duplicateItem)
	}

	// 同规格不同选项 (option 9: Plain +0) -> 拆成独立购物车行
	distinct := performJSONRequest(http.MethodPost, "/api/v1/carts/create", map[string]any{
		"variant_id": 7,
		"quantity":   1,
		"selected_modifiers": []map[string]uint{
			{"group_id": 5, "option_id": 9},
		},
	}, loginCookie)
	if distinct.Code != http.StatusCreated {
		t.Fatalf("expected distinct modifier cart add to return 201, got %d: %s", distinct.Code, distinct.Body.String())
	}
	var distinctItem dto.CartItemRes
	_ = json.Unmarshal(distinct.Body.Bytes(), &distinctItem)
	if distinctItem.ID == item.ID || distinctItem.UnitPriceCents != 850 {
		t.Fatalf("distinct modifier selection should create separate cart row: %+v", distinctItem)
	}

	// 缺少必选修饰项 -> 400
	missingMod := performJSONRequest(http.MethodPost, "/api/v1/carts/create", map[string]any{
		"variant_id": 7,
		"quantity":   1,
	}, loginCookie)
	if missingMod.Code != http.StatusBadRequest {
		t.Fatalf("expected missing required modifier to return 400, got %d", missingMod.Code)
	}

	// 更新数量
	updated := performJSONRequest(http.MethodPost, "/api/v1/carts/update", map[string]int{
		"item_id":  item.ID,
		"quantity": 3,
	}, loginCookie)
	if updated.Code != http.StatusOK {
		t.Fatalf("expected cart update to return 200, got %d: %s", updated.Code, updated.Body.String())
	}

	// 其他用户不能修改他人购物车
	register := performJSONRequest(http.MethodPost, "/api/v1/users/register", map[string]string{
		"username": "cart_other",
		"password": "password123",
		"email":    "cart_other@example.com",
	}, nil)
	if register.Code != http.StatusCreated {
		t.Fatalf("expected second user registration to return 201, got %d: %s", register.Code, register.Body.String())
	}
	otherCookies := loginAndGetCookie("cart_other", "password123")
	forbiddenUpdate := performJSONRequest(http.MethodPost, "/api/v1/carts/update", map[string]int{
		"item_id":  item.ID,
		"quantity": 4,
	}, otherCookies)
	if forbiddenUpdate.Code != http.StatusNotFound {
		t.Fatalf("expected another user's update to return 404, got %d", forbiddenUpdate.Code)
	}

	listed := performJSONRequest(http.MethodGet, "/api/v1/carts/list", nil, loginCookie)
	if listed.Code != http.StatusOK {
		t.Fatalf("expected cart list to return 200, got %d", listed.Code)
	}
	var cart dto.CartRes
	if err := json.Unmarshal(listed.Body.Bytes(), &cart); err != nil {
		t.Fatalf("failed to decode cart: %v", err)
	}
	// 3*925 + 1*850 = 3625 cents
	if len(cart.Items) != 2 || cart.TotalQuantity != 4 || cart.SubtotalCents != 3625 {
		t.Fatalf("unexpected cart response: %+v", cart)
	}

	for _, id := range []int{item.ID, distinctItem.ID} {
		deleted := performJSONRequest(http.MethodPost, "/api/v1/carts/delete", map[string]int{"item_id": id}, loginCookie)
		if deleted.Code != http.StatusOK {
			t.Fatalf("expected cart delete to return 200, got %d: %s", deleted.Code, deleted.Body.String())
		}
	}

	// 测试 POST /api/v1/carts/clear 清空购物车
	readded := performJSONRequest(http.MethodPost, "/api/v1/carts/create", map[string]any{
		"variant_id": 1,
		"quantity":   2,
	}, loginCookie)
	if readded.Code != http.StatusCreated {
		t.Fatalf("expected cart add before clear to return 201, got %d: %s", readded.Code, readded.Body.String())
	}
	cleared := performJSONRequest(http.MethodPost, "/api/v1/carts/clear", nil, loginCookie)
	if cleared.Code != http.StatusOK {
		t.Fatalf("expected cart clear to return 200, got %d: %s", cleared.Code, cleared.Body.String())
	}
	afterClear := performJSONRequest(http.MethodGet, "/api/v1/carts/list", nil, loginCookie)
	var emptyCart dto.CartRes
	_ = json.Unmarshal(afterClear.Body.Bytes(), &emptyCart)
	if len(emptyCart.Items) != 0 || emptyCart.TotalQuantity != 0 {
		t.Fatalf("expected empty cart after clear, got %+v", emptyCart)
	}
}

func TestFavoriteIntegration(t *testing.T) {
	// Product 4 (L17 General Tso's Chicken) 默认规格是 Dinner Platter (1150 cents)
	for attempt := 0; attempt < 2; attempt++ {
		created := performJSONRequest(http.MethodPost, "/api/v1/favorites/create", map[string]int{"product_id": 4}, loginCookie)
		if created.Code != http.StatusCreated {
			t.Fatalf("expected favorite creation to return 201, got %d: %s", created.Code, created.Body.String())
		}
	}

	listed := performJSONRequest(http.MethodGet, "/api/v1/favorites/list", nil, loginCookie)
	if listed.Code != http.StatusOK {
		t.Fatalf("expected favorite list to return 200, got %d", listed.Code)
	}
	var favorites dto.FavoriteListRes
	if err := json.Unmarshal(listed.Body.Bytes(), &favorites); err != nil {
		t.Fatalf("failed to decode favorites: %v", err)
	}
	if favorites.Total != 1 || len(favorites.Items) != 1 || favorites.Items[0].PriceCents != 1150 || favorites.Items[0].DefaultVariantID != 6 {
		t.Fatalf("favorite should return default variant price (1150 cents): %+v", favorites)
	}

	deleted := performJSONRequest(http.MethodPost, "/api/v1/favorites/delete", map[string]int{"product_id": 4}, loginCookie)
	if deleted.Code != http.StatusOK {
		t.Fatalf("expected favorite delete to return 200, got %d: %s", deleted.Code, deleted.Body.String())
	}
}
