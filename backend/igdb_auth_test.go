package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestIGDBAuthCachesAndRefreshes(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != http.MethodPost || r.ParseForm() != nil || r.Form.Get("client_id") != "id" || r.Form.Get("client_secret") != "secret" || r.Form.Get("grant_type") != "client_credentials" {
			t.Error("invalid OAuth request")
			w.WriteHeader(400)
			return
		}
		fmt.Fprintf(w, `{"access_token":"token%d","expires_in":3600,"token_type":"bearer"}`, calls)
	}))
	defer server.Close()
	auth := igdbAuth{clientID: "id", clientSecret: "secret", tokenURL: server.URL, httpClient: server.Client()}
	first, err := auth.accessToken(context.Background())
	if err != nil || first != "token1" {
		t.Fatal(first, err)
	}
	second, err := auth.accessToken(context.Background())
	if err != nil || second != first || calls != 1 {
		t.Fatal(second, err, calls)
	}
	auth.expires = time.Now().Add(-time.Second)
	third, err := auth.accessToken(context.Background())
	if err != nil || third != "token2" || calls != 2 {
		t.Fatal(third, err, calls)
	}
}
