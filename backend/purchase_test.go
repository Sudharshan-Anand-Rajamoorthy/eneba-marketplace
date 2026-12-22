package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"eneba-assignment/backend/db"
)

func TestPurchaseJourney(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "orders.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	app := router(database, []byte("test-secret-at-least-32-characters"), "")
	request := func(method, path, token, key, body string, want int) map[string]json.RawMessage {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		response := httptest.NewRecorder()
		app.ServeHTTP(response, req)
		if response.Code != want {
			t.Fatalf("%s %s: got %d want %d: %s", method, path, response.Code, want, response.Body.String())
		}
		var result map[string]json.RawMessage
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	register := func(email string) string {
		t.Helper()
		data := request("POST", "/api/auth/register", "", "", fmt.Sprintf(`{"email":%q,"password":"password123"}`, email), 200)
		var token string
		json.Unmarshal(data["token"], &token)
		if token == "" {
			t.Fatal("missing token")
		}
		return token
	}
	token := register("Buyer@Example.com")
	other := register("other@example.com")
	var passwordHash string
	if err := database.QueryRow(`SELECT password_hash FROM users WHERE email='buyer@example.com'`).Scan(&passwordHash); err != nil || passwordHash == "password123" {
		t.Fatal("password was not hashed", err)
	}
	request("POST", "/api/auth/register", "", "", `{"email":"buyer@example.com","password":"password123"}`, 409)
	request("POST", "/api/auth/login", "", "", `{"email":"buyer@example.com","password":"incorrect"}`, 401)
	request("POST", "/api/auth/login", "", "", `{"email":"buyer@example.com","password":"password123"}`, 200)
	request("GET", "/api/auth/me", token, "", "", 200)
	request("GET", "/api/auth/me", "invalid.token.value", "", "", 401)
	body := `{"items":[{"offer_id":1,"quantity":2,"unit_price_cents":2199}]}`
	key := "checkout-test-key-123456"
	request("POST", "/api/checkout", "", key, body, 401)
	request("POST", "/api/cart/quote", "", "", `{"items":[{"offer_id":1,"quantity":2}]}`, 200)
	request("POST", "/api/cart/quote", "", "", `{"items":[{"offer_id":999,"quantity":1}]}`, 409)
	request("POST", "/api/checkout", token, "bad-price-key-123456", `{"items":[{"offer_id":1,"quantity":1,"unit_price_cents":1}]}`, 409)
	request("POST", "/api/checkout", token, "missing-offer-123456", `{"items":[{"offer_id":999,"quantity":1,"unit_price_cents":1}]}`, 409)
	request("POST", "/api/checkout", token, "high-quantity-123456", `{"items":[{"offer_id":1,"quantity":100,"unit_price_cents":2199}]}`, 409)
	request("POST", "/api/checkout", token, "duplicate-line-12345", `{"items":[{"offer_id":1,"quantity":1,"unit_price_cents":2199},{"offer_id":1,"quantity":1,"unit_price_cents":2199}]}`, 400)
	created := request("POST", "/api/checkout", token, key, body, 201)
	var o order
	if err := json.Unmarshal(mustJSON(created), &o); err != nil {
		t.Fatal(err)
	}
	if o.TotalCents != 4398 || o.Status != "paid" || len(o.Items) != 1 || len(o.Items[0].Keys) != 2 || o.Items[0].Keys[0] == o.Items[0].Keys[1] {
		t.Fatalf("bad order %+v", o)
	}
	retry := request("POST", "/api/checkout", token, key, body, 200)
	var retryOrder order
	json.Unmarshal(mustJSON(retry), &retryOrder)
	if retryOrder.ID != o.ID {
		t.Fatal("retry created new order")
	}
	request("POST", "/api/checkout", token, key, `{"items":[{"offer_id":1,"quantity":1,"unit_price_cents":2199}]}`, 409)
	var count, stock int
	database.QueryRow(`SELECT COUNT(*) FROM orders`).Scan(&count)
	database.QueryRow(`SELECT stock FROM offers WHERE id=1`).Scan(&stock)
	if count != 1 || stock != 18 {
		t.Fatalf("orders %d stock %d", count, stock)
	}
	request("GET", "/api/orders", token, "", "", 200)
	request("GET", fmt.Sprintf("/api/orders/%d", o.ID), token, "", "", 200)
	request("GET", fmt.Sprintf("/api/orders/%d", o.ID), other, "", "", 404)
	request("GET", "/api/orders", "", "", "", 401)
	otherOrders := request("GET", "/api/orders", other, "", "", 200)
	var list []order
	json.Unmarshal(otherOrders["items"], &list)
	if len(list) != 0 {
		t.Fatal("other user saw orders")
	}
}
func mustJSON(value any) []byte { data, _ := json.Marshal(value); return data }
func TestOldTokenRejectedAfterDatabaseReset(t *testing.T) {
	secret := []byte("test-secret-at-least-32-characters")
	register := func(app interface {
		ServeHTTP(http.ResponseWriter, *http.Request)
	}, email string) string {
		t.Helper()
		body := fmt.Sprintf(`{"email":%q,"password":"password123"}`, email)
		req := httptest.NewRequest("POST", "/api/auth/register", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		app.ServeHTTP(response, req)
		if response.Code != 200 {
			t.Fatalf("register: %s", response.Body.String())
		}
		var result struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result.Token
	}
	first, err := db.Open(filepath.Join(t.TempDir(), "first.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	oldToken := register(router(first, secret, ""), "first@example.com")
	second, err := db.Open(filepath.Join(t.TempDir(), "second.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	app := router(second, secret, "")
	register(app, "second@example.com")
	req := httptest.NewRequest("GET", "/api/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+oldToken)
	response := httptest.NewRecorder()
	app.ServeHTTP(response, req)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("old token accepted after reset: %d", response.Code)
	}
}
