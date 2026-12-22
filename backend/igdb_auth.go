package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// igdbAuth keeps Twitch credentials and the short-lived access token on the server.
type igdbAuth struct {
	clientID, clientSecret, tokenURL string
	httpClient                       *http.Client
	mu                               sync.Mutex
	token                            string
	expires                          time.Time
}

func (a *igdbAuth) accessToken(ctx context.Context) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.token != "" && time.Now().Before(a.expires) {
		return a.token, nil
	}
	if a.clientID == "" || a.clientSecret == "" {
		return "", errors.New("IGDB credentials not configured")
	}
	form := url.Values{"client_id": {a.clientID}, "client_secret": {a.clientSecret}, "grant_type": {"client_credentials"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", errors.New("cannot create Twitch authentication request")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := a.httpClient.Do(req)
	if err != nil {
		return "", errors.New("Twitch authentication unavailable")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", errors.New("Twitch authentication failed")
	}
	var body struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		TokenType   string `json:"token_type"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&body); err != nil || body.AccessToken == "" || body.ExpiresIn <= 0 || !strings.EqualFold(body.TokenType, "bearer") {
		return "", errors.New("invalid Twitch authentication response")
	}
	a.token = body.AccessToken
	lifetime := time.Duration(body.ExpiresIn) * time.Second
	margin := time.Minute
	if lifetime <= margin {
		margin = lifetime / 10
	}
	a.expires = time.Now().Add(lifetime - margin)
	return a.token, nil
}
