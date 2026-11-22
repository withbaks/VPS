package apiserver

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIsPublicPath(t *testing.T) {
	cases := map[string]bool{
		"/health":                   true,
		"/v1/status":                true,
		"/v1/webhooks/github":       true,
		"/v1/github/oauth/start":    false, // requires auth; binds state to the logged-in user
		"/v1/github/oauth/callback": true,
		"/v1/auth/dev-login":        true,
		"/v1/auth/token-login":      true,
		"/v1/agent/jobs/next":       false,
		"/v1/agent/heartbeat":       false,
		"/v1/apps":                  false,
		"/v1/auth/me":               false,
	}
	for path, want := range cases {
		if got := isPublicPath(path); got != want {
			t.Errorf("isPublicPath(%q)=%v want %v", path, got, want)
		}
	}
}

func TestBearerTokenHeaderOnly(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/v1/apps?token=query-secret", nil)
	if got := bearerToken(req); got != "" {
		t.Fatalf("query token should be ignored, got %q", got)
	}
	req.Header.Set("Authorization", "Bearer header-secret")
	if got := bearerToken(req); got != "header-secret" {
		t.Fatalf("got %q", got)
	}
}

func TestAuthRequiredAlways(t *testing.T) {
	s := &Server{}
	t.Setenv("BAKS_AUTH_REQUIRED", "")
	if !s.authRequired() {
		t.Fatal("expected auth required when unset")
	}
	t.Setenv("BAKS_AUTH_REQUIRED", "false")
	if !s.authRequired() {
		t.Fatal("soft mode removed; auth still required when false")
	}
	t.Setenv("BAKS_AUTH_REQUIRED", "true")
	if !s.authRequired() {
		t.Fatal("expected required when true")
	}
}

func TestDevLoginGate(t *testing.T) {
	t.Setenv("BAKS_ALLOW_DEV_LOGIN", "false")
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/dev-login", nil)
	req.RemoteAddr = "203.0.113.10:443"
	if canUseDevLogin(req) {
		t.Fatal("non-loopback without allow should be blocked")
	}
	req.RemoteAddr = "127.0.0.1:54321"
	if !canUseDevLogin(req) {
		t.Fatal("loopback should be allowed")
	}
	t.Setenv("BAKS_ALLOW_DEV_LOGIN", "true")
	req.RemoteAddr = "203.0.113.10:443"
	if !canUseDevLogin(req) {
		t.Fatal("allow flag should permit non-loopback")
	}
}

func TestValidAgentToken(t *testing.T) {
	t.Setenv("BAKS_AGENT_TOKEN", "baks_agent_test_token_1234567890ab")
	if validAgentToken("") {
		t.Fatal("empty should fail")
	}
	if validAgentToken("wrong") {
		t.Fatal("wrong should fail")
	}
	if !validAgentToken("baks_agent_test_token_1234567890ab") {
		t.Fatal("exact match should pass")
	}
	t.Setenv("BAKS_AGENT_TOKEN", "")
	if validAgentToken("anything") {
		t.Fatal("unset token must fail closed")
	}
}

func TestAgentPathRequiresToken(t *testing.T) {
	t.Setenv("BAKS_AGENT_TOKEN", "secret-agent-token-value!!")
	s := &Server{}
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a := authFrom(r)
		if a == nil || !a.Agent {
			t.Error("expected agent auth context")
		}
		w.WriteHeader(http.StatusNoContent)
	})
	h := s.withAuthMiddleware(okHandler)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/agent/jobs/next", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated agent call: got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/v1/agent/jobs/next", nil)
	req.Header.Set("Authorization", "Bearer wrong-token-xxxxxxxxxxxxxxx")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("bad agent token: got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/v1/agent/jobs/next", nil)
	req.Header.Set("Authorization", "Bearer secret-agent-token-value!!")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("good agent token: got %d body %s", rec.Code, rec.Body.String())
	}
}

func TestUserRouteAuthRequired(t *testing.T) {
	t.Setenv("BAKS_AUTH_REQUIRED", "true")
	s := &Server{}
	h := s.withAuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/apps", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestCORSAllowsDashboardOrigin(t *testing.T) {
	t.Setenv("BAKS_DASHBOARD_URL", "http://127.0.0.1:43121")
	h := withCORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/status", nil)
	req.Header.Set("Origin", "http://127.0.0.1:43121")
	h.ServeHTTP(rec, req)
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://127.0.0.1:43121" {
		t.Fatalf("Allow-Origin=%q", got)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/v1/status", nil)
	req.Header.Set("Origin", "https://evil.example")
	h.ServeHTTP(rec, req)
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("evil origin should be rejected, got %q", got)
	}
}
