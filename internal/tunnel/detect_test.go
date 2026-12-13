package tunnel

import (
	"context"
	"testing"
)

func withTempHomeDetect(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	return home
}

func TestDetectLAN(t *testing.T) {
	got := detectLAN(3005)
	if got.Mode != ModeIDLAN {
		t.Fatalf("wrong mode: %v", got.Mode)
	}
	if got.Stage == StageConfigured && got.URL == "" {
		t.Fatalf("configured LAN without URL")
	}
	// Any box running tests likely has at least one NIC, but CI
	// sandboxes sometimes don't — both outcomes are legal.
}

func TestDetectLANNoPort(t *testing.T) {
	got := detectLAN(0)
	if got.Stage != StageAbsent {
		t.Fatalf("port 0 should yield Absent, got %v", got.Stage)
	}
}

func TestPreferenceRoundTrip(t *testing.T) {
	withTempHomeDetect(t)
	if got := LoadPreference(); got.Mode != "" {
		t.Fatalf("fresh home should have empty preference, got %q", got.Mode)
	}
	if err := SavePreference(string(ModeIDTailscale)); err != nil {
		t.Fatalf("save: %v", err)
	}
	got := LoadPreference()
	if got.Mode != string(ModeIDTailscale) {
		t.Fatalf("expected tailscale, got %q", got.Mode)
	}
	if got.UpdatedAt.IsZero() {
		t.Fatalf("UpdatedAt not set")
	}
	if err := SavePreference(""); err != nil {
		t.Fatalf("clear: %v", err)
	}
	if got := LoadPreference(); got.Mode != "" {
		t.Fatalf("cleared preference should be empty, got %q", got.Mode)
	}
}

func TestPreferenceRejectsUnknown(t *testing.T) {
	withTempHomeDetect(t)
	// "named" and "quick" were the removed Cloudflare modes.
	for _, mode := range []string{"not-a-real-mode", "named", "quick"} {
		if err := SavePreference(mode); err == nil {
			t.Fatalf("mode %q should be rejected", mode)
		}
	}
}

func TestDetectAllPopulatesAll(t *testing.T) {
	withTempHomeDetect(t)
	r := NewRanker()
	DetectAll(context.Background(), r, 3005)
	all := r.All()
	if len(all) != 2 {
		t.Fatalf("expected 2 modes, got %d", len(all))
	}
	seen := map[ModeID]bool{}
	for _, s := range all {
		seen[s.Mode] = true
	}
	for _, m := range []ModeID{ModeIDTailscale, ModeIDLAN} {
		if !seen[m] {
			t.Fatalf("mode %q missing from DetectAll output", m)
		}
	}
}
