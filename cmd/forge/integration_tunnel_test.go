package main

// integration_tunnel_test.go — end-to-end sequences across the tunnel
// HTTP surface. These tests exercise multiple handlers in one t.Run so
// that inter-handler contracts (preference persistence, CSP header
// composition) are verified as a
// whole, not just as isolated units.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mikejsmith1985/forge-terminal/internal/tunnel"
)

// TestIntegration_TunnelOptionsRoundTrip verifies that
//   1. GET /api/tunnel/options returns both modes on a clean home.
//   2. POST /api/tunnel/select persists a preference to disk.
//   3. GET /api/tunnel/options then reports the preference as active
//      (since Tailscale detection will be Stopped, it falls back to
//      the ranker's top pick — but the preference field is still
//      preserved in the response).
//   4. POST /api/tunnel/select with empty mode clears the preference.
func TestIntegration_TunnelOptionsRoundTrip(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	// 1. Initial GET
	req1 := httptest.NewRequest(http.MethodGet, "/api/tunnel/options", nil)
	rec1 := httptest.NewRecorder()
	handleTunnelOptions(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("first GET want 200 got %d: %s", rec1.Code, rec1.Body.String())
	}

	// 2. POST preference
	req2 := httptest.NewRequest(http.MethodPost, "/api/tunnel/select",
		strings.NewReader(`{"mode":"lan"}`))
	rec2 := httptest.NewRecorder()
	handleTunnelSelect(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("POST select want 200 got %d: %s", rec2.Code, rec2.Body.String())
	}

	// 3. Second GET surfaces the preference
	req3 := httptest.NewRequest(http.MethodGet, "/api/tunnel/options", nil)
	rec3 := httptest.NewRecorder()
	handleTunnelOptions(rec3, req3)
	var resp3 struct {
		Preference tunnel.Preference `json:"preference"`
	}
	if err := json.NewDecoder(rec3.Body).Decode(&resp3); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp3.Preference.Mode != "lan" {
		t.Fatalf("preference not round-tripped, got %q", resp3.Preference.Mode)
	}

	// 4. Clear preference
	req4 := httptest.NewRequest(http.MethodPost, "/api/tunnel/select",
		strings.NewReader(`{"mode":""}`))
	rec4 := httptest.NewRecorder()
	handleTunnelSelect(rec4, req4)
	if rec4.Code != http.StatusOK {
		t.Fatalf("clear want 200 got %d", rec4.Code)
	}
	if tunnel.LoadPreference().Mode != "" {
		t.Fatalf("preference should be cleared")
	}
}

// TestIntegration_CSPIncludesTunnelHostname verifies that the Tailscale
// Funnel URL saved as BaseURL is allowed in the CSP connect-src, and that
// the removed Cloudflare Quick Tunnel wildcard is no longer allowed.
func TestIntegration_CSPIncludesTunnelHostname(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	if err := saveNotifyConfig(NotifyConfig{BaseURL: "https://mypc.tail1234.ts.net/"}); err != nil {
		t.Fatalf("seed notify cfg: %v", err)
	}

	csp := buildCSP()
	if !strings.Contains(csp, "https://mypc.tail1234.ts.net") {
		t.Fatalf("CSP missing tunnel hostname, got: %s", csp)
	}
	if strings.Contains(csp, "trycloudflare.com") {
		t.Fatalf("CSP still allows Cloudflare Quick Tunnel hosts, got: %s", csp)
	}
}
