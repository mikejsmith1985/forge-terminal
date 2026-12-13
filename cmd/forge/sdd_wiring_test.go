// sdd_wiring_test.go — verifies the per-session/eager wiring helpers: deriving a feature from an
// artifact path, repo-equality for bind idempotency, the SDD_PHASE_GATE envelope shape, and eager
// bind behavior (a session binds even with no feature yet, and re-binding the same repo is a no-op).
package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mikejsmith1985/forge-terminal/internal/sdd"
)

func TestDeriveSddFeature(t *testing.T) {
	repo := t.TempDir() // genuine absolute path (drive-qualified on Windows)
	cases := []struct {
		name        string
		changed     string
		wantFeature string // basename of the feature dir
		wantRel     string
		wantOK      bool
	}{
		{"repo-relative spec", filepath.Join("specs", "003-feat", "spec.md"), "003-feat", "spec.md", true},
		{"absolute plan", filepath.Join(repo, "specs", "003-feat", "plan.md"), "003-feat", "plan.md", true},
		{"nested artifact", filepath.Join("specs", "003-feat", "contracts", "x.md"), "003-feat", "contracts/x.md", true},
		{"outside specs", "README.md", "", "", false},
		{"feature dir only (no file)", filepath.Join("specs", "003-feat"), "", "", false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			featureDir, featureRel, ok := deriveSddFeature(testCase.changed, repo)
			if ok != testCase.wantOK {
				t.Fatalf("ok = %v, want %v", ok, testCase.wantOK)
			}
			if !ok {
				return
			}
			if filepath.Base(featureDir) != testCase.wantFeature || featureRel != testCase.wantRel {
				t.Errorf("got (%q, %q), want feature %q rel %q", filepath.Base(featureDir), featureRel, testCase.wantFeature, testCase.wantRel)
			}
		})
	}
}

func TestSameSddRepo(t *testing.T) {
	cases := []struct {
		left, right string
		want        bool
	}{
		{"C:/a/b", "C:/a/b", true},
		{"C:/a/b", "C:/a/b/", true}, // trailing slash tolerated
		{`C:\a\b`, "C:/a/b", true},  // separator-insensitive
		{"C:/A/B", "c:/a/b", true},  // case-insensitive (Windows)
		{"C:/a/b", "C:/a/c", false},
	}
	for _, testCase := range cases {
		if got := sameSddRepo(testCase.left, testCase.right); got != testCase.want {
			t.Errorf("sameSddRepo(%q,%q) = %v, want %v", testCase.left, testCase.right, got, testCase.want)
		}
	}
}

func TestHandleSddBind_RequiresFields(t *testing.T) {
	recorder := httptest.NewRecorder()
	handleSddBind(recorder, httptest.NewRequest(http.MethodPost, "/api/sdd/bind", strings.NewReader(`{}`)))
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("missing fields status = %d, want 400", recorder.Code)
	}
}

// ── buildPhaseStatuses ───────────────────────────────────────────────────────

// newTestPipeline creates a fresh sddPipeline with a real orchestrator for unit tests.
func newTestPipeline(t *testing.T, sessionID string) *sddPipeline {
	t.Helper()
	orchestrator := sdd.NewOrchestrator(sdd.Options{SessionID: sessionID})
	return &sddPipeline{orchestrator: orchestrator, repoRoot: t.TempDir()}
}

func TestBuildPhaseStatuses_NoPhasesStarted_AllPending(t *testing.T) {
	pipeline := newTestPipeline(t, "idle-sess")

	statuses := buildPhaseStatuses(pipeline)

	if len(statuses) != 6 {
		t.Fatalf("expected 6 phase statuses, got %d", len(statuses))
	}
	for _, entry := range statuses {
		if entry.DisplayStatus != sdd.PhaseDisplayPending {
			t.Errorf("phase %s: expected pending, got %s", entry.Phase, entry.DisplayStatus)
		}
	}
}

func TestBuildPhaseStatuses_TwoPhasesComplete_CorrectStatuses(t *testing.T) {
	pipeline := newTestPipeline(t, "two-done-sess")
	// Specify then Clarify finish with no approval step in between.
	pipeline.orchestrator.HandlePhaseComplete(sdd.PhaseSpecify, "spec.md")
	pipeline.orchestrator.HandlePhaseComplete(sdd.PhaseClarify, "spec.md")

	statuses := buildPhaseStatuses(pipeline)

	wantStatuses := map[sdd.PhaseName]sdd.PhaseDisplayStatus{
		sdd.PhaseSpecify:   sdd.PhaseDisplayComplete,
		sdd.PhaseClarify:   sdd.PhaseDisplayComplete,
		sdd.PhasePlan:      sdd.PhaseDisplayPending,
		sdd.PhaseValidate:  sdd.PhaseDisplayPending,
		sdd.PhaseImplement: sdd.PhaseDisplayPending,
	}
	for _, entry := range statuses {
		if want, ok := wantStatuses[entry.Phase]; ok && entry.DisplayStatus != want {
			t.Errorf("phase %s: got %s, want %s", entry.Phase, entry.DisplayStatus, want)
		}
	}
}

func TestBuildPhaseStatuses_ArtifactPaths_AbsoluteWhenFeatureDirSet(t *testing.T) {
	pipeline := newTestPipeline(t, "artifact-path-sess")
	featureDir := filepath.Join(t.TempDir(), "specs", "007-my-feature")
	pipeline.orchestrator.SetFeatureDir(featureDir)

	statuses := buildPhaseStatuses(pipeline)

	// Phases that produce a file artifact must carry the absolute path so the
	// frontend can open the file without resolving against the working directory.
	wantArtifactPaths := map[sdd.PhaseName]string{
		sdd.PhaseSpecify:       filepath.Join(featureDir, "spec.md"),
		sdd.PhaseClarify:       filepath.Join(featureDir, "spec.md"),
		sdd.PhasePlan:          filepath.Join(featureDir, "plan.md"),
		sdd.PhaseTasksGenerate: filepath.Join(featureDir, "tasks.md"),
		sdd.PhaseValidate:      "",
		sdd.PhaseImplement:     "",
	}
	for _, entry := range statuses {
		want, isDefined := wantArtifactPaths[entry.Phase]
		if !isDefined {
			t.Errorf("unexpected phase %s in statuses", entry.Phase)
			continue
		}
		if entry.ArtifactPath != want {
			t.Errorf("phase %s: ArtifactPath = %q, want %q", entry.Phase, entry.ArtifactPath, want)
		}
	}
}

func TestBuildPhaseStatuses_ArtifactPaths_EmptyForNoArtifactPhases(t *testing.T) {
	pipeline := newTestPipeline(t, "no-artifact-sess")
	pipeline.orchestrator.SetFeatureDir(filepath.Join(t.TempDir(), "specs", "007-no-art"))

	statuses := buildPhaseStatuses(pipeline)

	noArtifactPhases := map[sdd.PhaseName]bool{
		sdd.PhaseValidate:  true,
		sdd.PhaseImplement: true,
	}
	for _, entry := range statuses {
		if noArtifactPhases[entry.Phase] && entry.ArtifactPath != "" {
			t.Errorf("phase %s: expected empty ArtifactPath for no-artifact phase, got %q", entry.Phase, entry.ArtifactPath)
		}
	}
}

// ── derivePhaseDisplayStatus ─────────────────────────────────────────────────

func TestDerivePhaseDisplayStatus_RunningCurrentPhaseIsActive(t *testing.T) {
	// phaseOrder == currentOrder, status == StatusRunning → active while the phase runs.
	got := derivePhaseDisplayStatus(1, 1, sdd.StatusRunning)
	if got != sdd.PhaseDisplayActive {
		t.Errorf("StatusRunning current phase → got %q, want active", got)
	}
}

func TestBuildPhaseStatuses_PhaseRunning_ShowsActiveSpinner(t *testing.T) {
	pipeline := newTestPipeline(t, "running-sess")
	// Simulate artifact detected but terminal not yet settled (what trackSddArtifact does
	// synchronously before launching the settlement goroutine).
	pipeline.orchestrator.MarkPhaseRunning(sdd.PhaseSpecify)

	statuses := buildPhaseStatuses(pipeline)

	for _, entry := range statuses {
		switch entry.Phase {
		case sdd.PhaseSpecify:
			if entry.DisplayStatus != sdd.PhaseDisplayActive {
				t.Errorf("specify: got %q, want active while running", entry.DisplayStatus)
			}
		default:
			// All phases after specify must remain pending.
			if entry.DisplayStatus != sdd.PhaseDisplayPending {
				t.Errorf("phase %s: got %q, want pending (should not advance until specify settles)", entry.Phase, entry.DisplayStatus)
			}
		}
	}
}

func TestDerivePhaseDisplayStatus_PositionAndStatusCases(t *testing.T) {
	cases := []struct {
		phaseOrder, currentOrder int
		status                   sdd.PipelineStatus
		want                     sdd.PhaseDisplayStatus
	}{
		{1, 0, sdd.StatusIdle, sdd.PhaseDisplayPending},
		{1, 2, sdd.StatusRunning, sdd.PhaseDisplayComplete},
		{2, 2, sdd.StatusPhaseComplete, sdd.PhaseDisplayComplete},
		{6, 6, sdd.StatusComplete, sdd.PhaseDisplayComplete},
		{3, 2, sdd.StatusPhaseComplete, sdd.PhaseDisplayPending},
	}
	for _, tc := range cases {
		got := derivePhaseDisplayStatus(tc.phaseOrder, tc.currentOrder, tc.status)
		if got != tc.want {
			t.Errorf("derivePhaseDisplayStatus(%d,%d,%q) = %q, want %q",
				tc.phaseOrder, tc.currentOrder, tc.status, got, tc.want)
		}
	}
}

// Eager bind: a session binds even when the repo has no .specify/feature.json yet (the feature
// is learned lazily when an artifact appears). And re-binding the same repo is a no-op that
// reuses the existing pipeline rather than replacing it.
func TestHandleSddBind_EagerAndIdempotent(t *testing.T) {
	repo := t.TempDir() // no .specify/feature.json — eager bind must still succeed
	sessionID := "bind-test-session"
	body := `{"sessionId":"` + sessionID + `","repoRoot":"` + strings.ReplaceAll(repo, `\`, `\\`) + `"}`

	first := httptest.NewRecorder()
	handleSddBind(first, httptest.NewRequest(http.MethodPost, "/api/sdd/bind", strings.NewReader(body)))
	t.Cleanup(func() {
		if pipeline, ok := sddPipelineFor(sessionID); ok {
			pipeline.watcher.Stop()
			sddPipelines.Delete(sessionID)
		}
	})
	if first.Code != http.StatusOK || !strings.Contains(first.Body.String(), "bound") {
		t.Fatalf("eager bind status = %d body = %s, want 200 bound", first.Code, first.Body.String())
	}
	pipelineOne, ok := sddPipelineFor(sessionID)
	if !ok {
		t.Fatalf("expected a pipeline registered for %s", sessionID)
	}

	// Second identical bind must reuse the same pipeline (no replacement).
	second := httptest.NewRecorder()
	handleSddBind(second, httptest.NewRequest(http.MethodPost, "/api/sdd/bind", strings.NewReader(body)))
	if second.Code != http.StatusOK {
		t.Fatalf("re-bind status = %d, want 200", second.Code)
	}
	pipelineTwo, _ := sddPipelineFor(sessionID)
	if pipelineOne != pipelineTwo {
		t.Errorf("re-binding the same repo must reuse the pipeline, not replace it")
	}
}
