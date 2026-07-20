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

	created := performJSONRequest(http.MethodPost, "/api/v1/carts/create", map[string]int{
		"product_id": 1,
		"quantity":   2,
	}, loginCookie)
	if created.Code != http.StatusCreated {
		t.Fatalf("expected cart item creation to return 201, got %d: %s", created.Code, created.Body.String())
	}

	var item dto.CartItemRes
	if err := json.Unmarshal(created.Body.Bytes(), &item); err != nil {
		t.Fatalf("failed to decode created cart item: %v", err)
	}
	if item.ProductID != 1 || item.Quantity != 2 {
		t.Fatalf("unexpected cart item: %+v", item)
	}

	duplicate := performJSONRequest(http.MethodPost, "/api/v1/carts/create", map[string]int{
		"product_id": 1,
		"quantity":   1,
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

	updated := performJSONRequest(http.MethodPost, "/api/v1/carts/update", map[string]int{
		"item_id":  item.ID,
		"quantity": 3,
	}, loginCookie)
	if updated.Code != http.StatusOK {
		t.Fatalf("expected cart update to return 200, got %d: %s", updated.Code, updated.Body.String())
	}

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
	if len(cart.Items) != 1 || cart.TotalQuantity != 3 {
		t.Fatalf("unexpected cart response: %+v", cart)
	}

	deleted := performJSONRequest(http.MethodPost, "/api/v1/carts/delete", map[string]int{"item_id": item.ID}, loginCookie)
	if deleted.Code != http.StatusOK {
		t.Fatalf("expected cart delete to return 200, got %d: %s", deleted.Code, deleted.Body.String())
	}
}

func TestFavoriteIntegration(t *testing.T) {
	for attempt := 0; attempt < 2; attempt++ {
		created := performJSONRequest(http.MethodPost, "/api/v1/favorites/create", map[string]int{"product_id": 2}, loginCookie)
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
	if favorites.Total != 1 || len(favorites.Items) != 1 {
		t.Fatalf("duplicate favorite should be idempotent: %+v", favorites)
	}

	deleted := performJSONRequest(http.MethodPost, "/api/v1/favorites/delete", map[string]int{"product_id": 2}, loginCookie)
	if deleted.Code != http.StatusOK {
		t.Fatalf("expected favorite delete to return 200, got %d: %s", deleted.Code, deleted.Body.String())
	}
}
