package tunnel

import (
	"testing"
)

// TestRanker_EmptyReturnsLANAbsent ensures a freshly-constructed ranker
// still has a deterministic Best() result during the brief startup
// window before any detector has reported.
func TestRanker_EmptyReturnsLANAbsent(t *testing.T) {
	r := NewRanker()

	best := r.Best()
	if best.Mode != ModeIDLAN {
		t.Errorf("expected LAN fallback, got %s", best.Mode)
	}
	if best.Stage != StageAbsent {
		t.Errorf("expected Absent stage, got %s", best.Stage)
	}
}

// TestRanker_HealthyBeatsConfigured is the core contract: a
// less-preferred-but-healthy mode wins over a more-preferred-but-not-running
// mode, so the phone is never pointed at a dead URL.
func TestRanker_HealthyBeatsConfigured(t *testing.T) {
	r := NewRanker()

	r.Set(HealthState{Mode: ModeIDTailscale, Stage: StageConfigured})
	r.Set(HealthState{Mode: ModeIDLAN, Stage: StageHealthy, URL: "http://192.168.0.2:3005"})

	best := r.Best()
	if best.Mode != ModeIDLAN {
		t.Errorf("expected healthy LAN to win over configured Tailscale, got %s", best.Mode)
	}
}

// TestRanker_HealthyTiebreakByModePreference confirms the
// Tailscale > LAN ordering for equal-health ties.
func TestRanker_HealthyTiebreakByModePreference(t *testing.T) {
	r := NewRanker()
	r.Set(HealthState{Mode: ModeIDLAN, Stage: StageHealthy, URL: "l"})
	r.Set(HealthState{Mode: ModeIDTailscale, Stage: StageHealthy, URL: "t"})

	best := r.Best()
	if best.Mode != ModeIDTailscale {
		t.Errorf("expected Tailscale to win tie, got %s", best.Mode)
	}
}

// TestRanker_DegradedRanksBelowConfigured — if we KNOW a mode is broken,
// prefer a mode we haven't even tried yet.
func TestRanker_DegradedRanksBelowConfigured(t *testing.T) {
	r := NewRanker()
	r.Set(HealthState{Mode: ModeIDTailscale, Stage: StageDegraded,
		LastError: "funnel unreachable"})
	r.Set(HealthState{Mode: ModeIDLAN, Stage: StageConfigured})

	best := r.Best()
	if best.Mode != ModeIDLAN {
		t.Errorf("expected configured LAN to beat degraded Tailscale, got %s (stage=%s)",
			best.Mode, best.Stage)
	}
}

// TestRanker_AllReturnsSortedBestFirst exercises the full list that the
// "Other ways to connect" expander will render.
func TestRanker_AllReturnsSortedBestFirst(t *testing.T) {
	r := NewRanker()
	r.Set(HealthState{Mode: ModeIDTailscale, Stage: StageDegraded})
	r.Set(HealthState{Mode: ModeIDLAN, Stage: StageHealthy, URL: "http://192.168.0.2"})

	all := r.All()
	if len(all) != 2 {
		t.Fatalf("expected 2 states, got %d", len(all))
	}
	want := []ModeID{ModeIDLAN, ModeIDTailscale}
	for i, w := range want {
		if all[i].Mode != w {
			t.Errorf("position %d: want %s, got %s", i, w, all[i].Mode)
		}
	}
}

// TestRanker_SetOverwrites confirms that re-reporting a mode replaces
// the prior state (detectors may transition from Healthy → Degraded and
// we must not accumulate history in the live Ranker).
func TestRanker_SetOverwrites(t *testing.T) {
	r := NewRanker()
	r.Set(HealthState{Mode: ModeIDTailscale, Stage: StageHealthy, URL: "x"})
	r.Set(HealthState{Mode: ModeIDTailscale, Stage: StageDegraded, LastError: "probe failed"})

	got := r.Get(ModeIDTailscale)
	if got.Stage != StageDegraded {
		t.Errorf("expected latest state (Degraded), got %s", got.Stage)
	}
	if got.LastError != "probe failed" {
		t.Errorf("expected latest error to be carried, got %q", got.LastError)
	}
}

// TestHealthState_IsUsable guards the contract that only StageHealthy
// counts as "safe to publish to the user's phone".
func TestHealthState_IsUsable(t *testing.T) {
	cases := []struct {
		stage HealthStage
		want  bool
	}{
		{StageHealthy, true},
		{StageStarting, false},
		{StageConfigured, false},
		{StageDegraded, false},
		{StageStopped, false},
		{StageAbsent, false},
	}
	for _, tc := range cases {
		h := HealthState{Mode: ModeIDTailscale, Stage: tc.stage}
		if got := h.IsUsable(); got != tc.want {
			t.Errorf("stage %s: IsUsable()=%v, want %v", tc.stage, got, tc.want)
		}
	}
}
