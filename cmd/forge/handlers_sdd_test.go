// handlers_sdd_test.go — verifies the status recovery endpoint and that the gate check an
// installed hook calls always reports closed. The orchestrator is real.
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mikejsmith1985/forge-terminal/internal/sdd"
)

// bindTestPipeline registers a pipeline for sessionID whose given phase has just completed,
// and cleans it out of the global registry afterward.
func bindTestPipeline(t *testing.T, sessionID string, phase sdd.PhaseName) *sdd.Orchestrator {
	t.Helper()
	orchestrator := sdd.NewOrchestrator(sdd.Options{SessionID: sessionID})
	orchestrator.HandlePhaseComplete(phase, string(phase)+".md")
	sddPipelines.Store(sessionID, &sddPipeline{orchestrator: orchestrator, repoRoot: "C:/repo/" + sessionID})
	t.Cleanup(func() { sddPipelines.Delete(sessionID) })
	return orchestrator
}

// --- T017: handleSddStatus unit tests (Red: fails until T009 implements the handler) ---

func getStatus(t *testing.T, sessionID string) *httptest.ResponseRecorder {
	t.Helper()
	target := "/api/sdd/status"
	if sessionID != "" {
		target += "?sessionId=" + sessionID
	}
	recorder := httptest.NewRecorder()
	handleSddStatus(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	return recorder
}

func TestHandleSddStatus_NoPipelineBound_ReturnsEmptyPhases(t *testing.T) {
	recorder := getStatus(t, "ghost-session")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", recorder.Code, recorder.Body.String())
	}
	var body map[string]any
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["feature"] != "" {
		t.Errorf("feature = %q, want empty string for no pipeline", body["feature"])
	}
	phases, ok := body["phases"].([]any)
	if !ok || len(phases) != 0 {
		t.Errorf("phases should be empty array for no pipeline, got %v", body["phases"])
	}
}

func TestHandleSddStatus_ActivePipeline_ReturnsPhasesArray(t *testing.T) {
	sessionID := "status-active-sess"
	bindTestPipeline(t, sessionID, sdd.PhasePlan)

	recorder := getStatus(t, sessionID)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", recorder.Code, recorder.Body.String())
	}
	var body map[string]any
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	phases, ok := body["phases"].([]any)
	if !ok || len(phases) != 6 {
		t.Errorf("want 6 phases, got %v", body["phases"])
	}
}

func TestHandleSddStatus_MissingSessionId_Returns400(t *testing.T) {
	recorder := getStatus(t, "")

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 for missing sessionId; body=%s", recorder.Code, recorder.Body.String())
	}
}

// --- end T017 ---

// ── handleSddGateCheck tests (specs/008 US1 gate enforcement endpoint) ────────

func getGateCheck(t *testing.T, sessionID string) *httptest.ResponseRecorder {
	t.Helper()
	target := "/api/sdd/gate-check"
	if sessionID != "" {
		target += "?sessionId=" + sessionID
	}
	recorder := httptest.NewRecorder()
	handleSddGateCheck(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	return recorder
}

func TestHandleSddGateCheck_NoPipelinesRegistered_ReturnsGateNotOpen(t *testing.T) {
	recorder := getGateCheck(t, "no-such-session")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", recorder.Code, recorder.Body.String())
	}
	var body map[string]any
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["isGateOpen"] != false {
		t.Errorf("isGateOpen = %v, want false when no pipelines registered", body["isGateOpen"])
	}
}

// TestHandleSddGateCheck_CompletedPhaseNeverOpensGate proves a finished phase no longer waits
// for approval: an installed hook asking about it is told the gate is closed.
func TestHandleSddGateCheck_CompletedPhaseNeverOpensGate(t *testing.T) {
	bindTestPipeline(t, "sess-phase-done", sdd.PhasePlan)

	recorder := getGateCheck(t, "sess-phase-done")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", recorder.Code, recorder.Body.String())
	}
	var body map[string]any
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["isGateOpen"] != false {
		t.Errorf("isGateOpen = %v, want false: phases never wait for approval", body["isGateOpen"])
	}
}

func TestHandleSddGateCheck_MethodNotAllowed(t *testing.T) {
	recorder := httptest.NewRecorder()
	handleSddGateCheck(recorder, httptest.NewRequest(http.MethodPost, "/api/sdd/gate-check", nil))

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405 for POST on gate-check", recorder.Code)
	}
}
