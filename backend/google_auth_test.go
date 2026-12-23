package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"eneba-assignment/backend/db"
	"github.com/gin-gonic/gin"
)

func TestGoogleDoesNotLinkPasswordAccount(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if _, err = database.Exec(`INSERT INTO users(email,password_hash) VALUES('victim@example.test','existing-hash')`); err != nil {
		t.Fatal(err)
	}
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"aud":"client","iss":"https://accounts.google.com","email":"victim@example.test","email_verified":"true","sub":"victim-google-id","exp":"4102444800"}`)
	}))
	defer provider.Close()
	app := gin.New()
	app.POST("/google", googleAuthWithClient(database, []byte("test-secret-at-least-32-characters"), "client", provider.Client(), provider.URL))
	w := httptest.NewRecorder()
	app.ServeHTTP(w, httptest.NewRequest("POST", "/google", strings.NewReader(`{"credential":"test"}`)))
	if w.Code != http.StatusConflict {
		t.Fatalf("Google linked an existing password account: status %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "different sign-in method") || strings.Contains(w.Body.String(), `"token"`) {
		t.Fatal("conflict should return a clear message without a token")
	}
}

func TestGoogleSubjectBinding(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	sub, email := "subject-1", "google@example.test"
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"aud":"client","iss":"accounts.google.com","email":%q,"email_verified":"true","sub":%q,"exp":"4102444800"}`, email, sub)
	}))
	defer provider.Close()
	app := gin.New()
	app.POST("/google", googleAuthWithClient(database, []byte("test-secret-at-least-32-characters"), "client", provider.Client(), provider.URL))
	call := func() int {
		w := httptest.NewRecorder()
		app.ServeHTTP(w, httptest.NewRequest("POST", "/google", strings.NewReader(`{"credential":"test"}`)))
		return w.Code
	}
	if got := call(); got != 200 {
		t.Fatalf("create: %d", got)
	}
	if got := call(); got != 200 {
		t.Fatalf("same subject: %d", got)
	}
	sub = "other-subject"
	if got := call(); got != 409 {
		t.Fatalf("different subject: %d", got)
	}
	sub = ""
	if got := call(); got != 401 {
		t.Fatalf("missing subject: %d", got)
	}
	sub = "subject-1"
	email = "other@example.test"
	if got := call(); got != 409 {
		t.Fatalf("subject collision: %d", got)
	}
	var count int
	if err := database.QueryRow(`SELECT COUNT(*) FROM users WHERE google_sub='subject-1'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("subject rows: %d %v", count, err)
	}
}

func TestGoogleRejectsInvalidTokenClaims(t *testing.T) {
	cases := []struct {
		name, aud, issuer, verified, expiration string
	}{
		{"wrong audience", "other-client", "accounts.google.com", "true", "4102444800"},
		{"wrong issuer", "client", "https://example.test", "true", "4102444800"},
		{"unverified email", "client", "accounts.google.com", "false", "4102444800"},
		{"expired token", "client", "accounts.google.com", "true", "1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			database, err := db.Open(filepath.Join(t.TempDir(), "auth.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer database.Close()
			provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprintf(w, `{"aud":%q,"iss":%q,"email":"test@example.test","email_verified":%q,"sub":"subject","exp":%q}`, tc.aud, tc.issuer, tc.verified, tc.expiration)
			}))
			defer provider.Close()
			app := gin.New()
			app.POST("/google", googleAuthWithClient(database, []byte("test-secret-at-least-32-characters"), "client", provider.Client(), provider.URL))
			response := httptest.NewRecorder()
			app.ServeHTTP(response, httptest.NewRequest("POST", "/google", strings.NewReader(`{"credential":"test"}`)))
			if response.Code != http.StatusUnauthorized {
				t.Fatalf("expected unauthorized, got %d", response.Code)
			}
			var count int
			if err := database.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count); err != nil || count != 0 {
				t.Fatalf("invalid token created %d users: %v", count, err)
			}
		})
	}
}
