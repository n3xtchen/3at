package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

var (
	orderMock = map[string]interface{}{
		"address": map[string]interface{}{
			"name":    "John Doe",
			"phone":   "(973) 555-0188",
			"address": "123 Main St",
		},
		"order_items": []map[string]interface{}{
			{
				"variant_id": 1, // Roast Pork Egg Roll (195 cents, unlimited stock)
				"quantity":   2,
			},
			{
				"variant_id": 2, // Pork Dumplings (775 cents, limited stock, required dumpling_style)
				"quantity":   1,
				"selected_modifiers": []map[string]uint{
					{"group_id": 1, "option_id": 1},
				},
			},
		},
	}
)

func TestOrderIntegration(t *testing.T) {
	jsonBody, _ := json.Marshal(orderMock)

	req, _ := http.NewRequest("POST", "/api/v1/orders", bytes.NewBuffer(jsonBody))
	for _, cookie := range loginCookie {
		req.AddCookie(cookie)
	}
	req.Header.Set("Content-Type", "application/json")

	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", resp.Code, resp.Body.String())
	}
}
