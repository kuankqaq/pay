package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNormalizeEmail(t *testing.T) {
	got := normalizeEmail("  User@Example.COM ")
	if got != "user@example.com" {
		t.Fatalf("normalizeEmail() = %q", got)
	}
}

func TestAuthorizeURLIncludesPKCE(t *testing.T) {
	svc := NewUserService(nil, nil, UserSSOConfig{
		Issuer:      "http://sso.local/",
		ClientID:    "points-pay",
		RedirectURI: "http://pay.local/api/v1/user/sso/callback",
		Scope:       "openid profile email",
	})

	authURL, err := svc.authorizeURL("state-1", "verifier-1")
	if err != nil {
		t.Fatalf("authorizeURL() error = %v", err)
	}
	for _, part := range []string{
		"http://sso.local/authorize?",
		"client_id=points-pay",
		"redirect_uri=http%3A%2F%2Fpay.local%2Fapi%2Fv1%2Fuser%2Fsso%2Fcallback",
		"response_type=code",
		"scope=openid+profile+email",
		"state=state-1",
		"code_challenge_method=S256",
	} {
		if !strings.Contains(authURL, part) {
			t.Fatalf("authorizeURL() missing %q in %q", part, authURL)
		}
	}
}

func TestExchangeCodeAndFetchUserInfo(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("failed to decode token body: %v", err)
			}
			if body["code"] != "code-1" || body["code_verifier"] != "verifier-1" {
				t.Fatalf("unexpected token body: %#v", body)
			}
			_ = json.NewEncoder(w).Encode(map[string]string{"access_token": "access-1"})
		case "/userinfo":
			if r.Header.Get("authorization") != "Bearer access-1" {
				t.Fatalf("unexpected authorization header: %q", r.Header.Get("authorization"))
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"sub":            "sso-user-1",
				"email":          "User@Example.COM",
				"email_verified": true,
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	svc := NewUserService(nil, nil, UserSSOConfig{
		Issuer:      server.URL,
		ClientID:    "points-pay",
		RedirectURI: "http://pay.local/api/v1/user/sso/callback",
	})
	svc.HTTP = server.Client()

	token, err := svc.exchangeCode(context.Background(), "code-1", "verifier-1")
	if err != nil {
		t.Fatalf("exchangeCode() error = %v", err)
	}
	info, err := svc.fetchUserInfo(context.Background(), token.AccessToken)
	if err != nil {
		t.Fatalf("fetchUserInfo() error = %v", err)
	}
	if normalizeEmail(info.Email) != "user@example.com" {
		t.Fatalf("userinfo email = %q", info.Email)
	}
	if info.EmailVerified == nil || !*info.EmailVerified {
		t.Fatal("expected verified email")
	}
}

func TestExchangeCodeRejectsTokenErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusBadGateway)
	}))
	defer server.Close()

	svc := NewUserService(nil, nil, UserSSOConfig{
		Issuer:      server.URL,
		ClientID:    "points-pay",
		RedirectURI: "http://pay.local/api/v1/user/sso/callback",
	})
	svc.HTTP = server.Client()

	if _, err := svc.exchangeCode(context.Background(), "code-1", "verifier-1"); err == nil {
		t.Fatal("expected token exchange error")
	}
}
