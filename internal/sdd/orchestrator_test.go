// orchestrator_test.go — state-machine tests: phases are tracked and completed without ever
// pausing for approval, run counts accumulate, and disk reconciliation never disrupts a run.
package sdd

import (
	"os"
	"path/filepath"
	"testing"
)

func newTestOrchestrator() *Orchestrator {
	return NewOrchestrator(Options{SessionID: "sess-1"})
}

// ── Completion never waits for approval ───────────────────────────────────────

func TestHandlePhaseComplete_MarksPhaseCompleteWithoutWaiting(t *testing.T) {
	orchestrator := newTestOrchestrator()
	orchestrator.MarkPhaseRunning(PhasePlan)

	orchestrator.HandlePhaseComplete(PhasePlan, "plan.md")

	state := orchestrator.State()
	if state.Status != StatusPhaseComplete || state.CurrentPhase != PhasePlan {
		t.Errorf("state = %q on %q, want phase-complete on plan", state.Status, state.CurrentPhase)
	}
}

func TestHandlePhaseComplete_NextPhaseCanStartStraightAway(t *testing.T) {
	orchestrator := newTestOrchestrator()
	orchestrator.HandlePhaseComplete(PhasePlan, "plan.md")

	if !orchestrator.MarkPhaseRunning(PhaseTasksGenerate) {
		t.Fatal("the next phase must be able to start without any approval step")
	}
	if !orchestrator.IsPhaseRunning(PhaseTasksGenerate) {
		t.Error("tasks should be the running phase")
	}
}

func TestHandlePhaseComplete_FinalPhaseCompletesThePipeline(t *testing.T) {
	orchestrator := newTestOrchestrator()

	orchestrator.HandlePhaseComplete(PhaseImplement, "")

	if status := orchestrator.State().Status; status != StatusComplete {
		t.Errorf("status = %q, want complete after the final phase", status)
	}
	if orchestrator.MarkPhaseRunning(PhaseSpecify) {
		t.Error("a complete pipeline must not restart from a stray signal")
	}
}

func TestHandlePhaseComplete_NotifiesSubscribers(t *testing.T) {
	orchestrator := newTestOrchestrator()
	var notifiedPhase PhaseName
	var notifiedArtifact string
	orchestrator.Subscribe(func(phase PhaseName, artifactPath string) {
		notifiedPhase, notifiedArtifact = phase, artifactPath
	})

	orchestrator.HandlePhaseComplete(PhaseSpecify, "spec.md")

	if notifiedPhase != PhaseSpecify || notifiedArtifact != "spec.md" {
		t.Errorf("subscriber got (%q, %q), want (specify, spec.md)", notifiedPhase, notifiedArtifact)
	}
}

func TestIsPhaseRunning_FalseOncePhaseCompletes(t *testing.T) {
	orchestrator := newTestOrchestrator()
	orchestrator.MarkPhaseRunning(PhaseSpecify)
	orchestrator.HandlePhaseComplete(PhaseSpecify, "spec.md")

	if orchestrator.IsPhaseRunning(PhaseSpecify) {
		t.Error("IsPhaseRunning(specify) = true; want false once the phase completed")
	}
}

// ── Run-count tracking ────────────────────────────────────────────────────────

func TestPhaseRunCount_ZeroBeforeAnyCompletion(t *testing.T) {
	orchestrator := newTestOrchestrator()

	if got := orchestrator.PhaseRunCount(PhaseSpecify); got != 0 {
		t.Errorf("PhaseRunCount before any completion = %d, want 0", got)
	}
}

func TestPhaseRunCount_OneAfterFirstHandlePhaseComplete(t *testing.T) {
	orchestrator := newTestOrchestrator()
	orchestrator.HandlePhaseComplete(PhaseSpecify, "spec.md")

	if got := orchestrator.PhaseRunCount(PhaseSpecify); got != 1 {
		t.Errorf("PhaseRunCount after first completion = %d, want 1", got)
	}
}

func TestPhaseRunCount_TwoAfterSecondHandlePhaseComplete(t *testing.T) {
	orchestrator := newTestOrchestrator()
	orchestrator.HandlePhaseComplete(PhaseSpecify, "spec.md")
	orchestrator.HandlePhaseComplete(PhaseSpecify, "spec.md")

	if got := orchestrator.PhaseRunCount(PhaseSpecify); got != 2 {
		t.Errorf("PhaseRunCount after second completion = %d, want 2", got)
	}
}

func TestPhaseRunCount_IndependentPerPhase(t *testing.T) {
	orchestrator := newTestOrchestrator()
	orchestrator.HandlePhaseComplete(PhaseSpecify, "spec.md")
	orchestrator.HandlePhaseComplete(PhaseSpecify, "spec.md")
	orchestrator.HandlePhaseComplete(PhasePlan, "plan.md")

	if got := orchestrator.PhaseRunCount(PhaseSpecify); got != 2 {
		t.Errorf("specify run count = %d, want 2", got)
	}
	if got := orchestrator.PhaseRunCount(PhasePlan); got != 1 {
		t.Errorf("plan run count = %d, want 1", got)
	}
	if got := orchestrator.PhaseRunCount(PhaseClarify); got != 0 {
		t.Errorf("clarify run count (never run) = %d, want 0", got)
	}
}

func TestMarkPhaseRunning_TransitionsFromIdleToRunning(t *testing.T) {
	orchestrator := newTestOrchestrator()

	wasTransitioned := orchestrator.MarkPhaseRunning(PhaseSpecify)

	if !wasTransitioned {
		t.Fatal("MarkPhaseRunning should return true when transitioning from idle")
	}
	state := orchestrator.State()
	if state.Status != StatusRunning {
		t.Errorf("status = %q, want running", state.Status)
	}
	if state.CurrentPhase != PhaseSpecify {
		t.Errorf("CurrentPhase = %q, want specify", state.CurrentPhase)
	}
}

func TestMarkPhaseRunning_IdempotentWhenAlreadyRunning(t *testing.T) {
	orchestrator := newTestOrchestrator()
	orchestrator.MarkPhaseRunning(PhaseSpecify)

	// Duplicate watcher fire for the same (or any) phase must be suppressed.
	wasTransitioned := orchestrator.MarkPhaseRunning(PhaseSpecify)

	if wasTransitioned {
		t.Fatal("MarkPhaseRunning should return false when pipeline is already in StatusRunning")
	}
	if orchestrator.State().Status != StatusRunning {
		t.Errorf("status must remain running, got %q", orchestrator.State().Status)
	}
}

func TestIsPhaseRunning_TrueWhenStatusRunningAndPhaseMatches(t *testing.T) {
	orchestrator := newTestOrchestrator()
	orchestrator.MarkPhaseRunning(PhaseSpecify)

	if !orchestrator.IsPhaseRunning(PhaseSpecify) {
		t.Error("IsPhaseRunning(specify) = false; want true while pipeline is StatusRunning for specify")
	}
}

func TestIsPhaseRunning_FalseWhenDifferentPhaseIsRunning(t *testing.T) {
	orchestrator := newTestOrchestrator()
	orchestrator.MarkPhaseRunning(PhaseSpecify)

	if orchestrator.IsPhaseRunning(PhaseClarify) {
		t.Error("IsPhaseRunning(clarify) = true; want false when specify is the running phase")
	}
}

func TestIsPhaseRunning_FalseWhenIdle(t *testing.T) {
	orchestrator := newTestOrchestrator()

	if orchestrator.IsPhaseRunning(PhaseSpecify) {
		t.Error("IsPhaseRunning(specify) = true; want false when pipeline is idle")
	}
}

func TestSetFeatureDir_UpdatesStateForLazyActivation(t *testing.T) {
	orchestrator := newTestOrchestrator()

	if orchestrator.State().FeatureDir != "" {
		t.Fatalf("expected empty feature dir before lazy activation, got %q", orchestrator.State().FeatureDir)
	}
	orchestrator.SetFeatureDir("specs/003-demo")
	if got := orchestrator.State().FeatureDir; got != "specs/003-demo" {
		t.Errorf("feature dir = %q, want specs/003-demo after SetFeatureDir", got)
	}
}

// ── ReconcileFromDisk tests (specs/008 US2) ───────────────────────────────────

func TestReconcileFromDisk_AdvancesPastExistingArtifacts(t *testing.T) {
	orchestrator := newTestOrchestrator()
	featureDir := t.TempDir()

	// spec.md and plan.md exist on disk; tasks.md does not.
	writeArtifact(t, featureDir, "spec.md", "# spec")
	writeArtifact(t, featureDir, "plan.md", "# plan")

	orchestrator.ReconcileFromDisk(featureDir)

	// Clarify shares spec.md with Specify so the scan advances through both;
	// it then finds plan.md and stops at tasks.md (missing).
	state := orchestrator.State()
	if state.CurrentPhase != PhasePlan {
		t.Errorf("CurrentPhase = %q, want %q (plan.md exists, tasks.md does not)", state.CurrentPhase, PhasePlan)
	}
}

func TestReconcileFromDisk_StopsAtFirstMissingArtifact(t *testing.T) {
	orchestrator := newTestOrchestrator()
	featureDir := t.TempDir()

	// Only spec.md; plan.md is absent, so scan must stop at Clarify (order 2).
	writeArtifact(t, featureDir, "spec.md", "# spec")

	orchestrator.ReconcileFromDisk(featureDir)

	state := orchestrator.State()
	if state.CurrentPhase != PhaseClarify {
		t.Errorf("CurrentPhase = %q, want %q (stopped at first gap)", state.CurrentPhase, PhaseClarify)
	}
}

func TestReconcileFromDisk_IsIdempotent(t *testing.T) {
	orchestrator := newTestOrchestrator()
	featureDir := t.TempDir()
	writeArtifact(t, featureDir, "spec.md", "# spec")
	writeArtifact(t, featureDir, "plan.md", "# plan")

	for iteration := 0; iteration < 10; iteration++ {
		orchestrator.ReconcileFromDisk(featureDir)
	}

	state := orchestrator.State()
	if state.CurrentPhase != PhasePlan {
		t.Errorf("CurrentPhase = %q after 10 reconciliations, want plan", state.CurrentPhase)
	}
}

func TestReconcileFromDisk_NeverRewindsCurrentPhase(t *testing.T) {
	orchestrator := newTestOrchestrator()
	featureDir := t.TempDir()
	writeArtifact(t, featureDir, "spec.md", "# spec")
	writeArtifact(t, featureDir, "plan.md", "# plan")

	orchestrator.ReconcileFromDisk(featureDir)
	// Delete plan.md — the orchestrator must NOT rewind to Clarify.
	if err := os.Remove(filepath.Join(featureDir, "plan.md")); err != nil {
		t.Fatalf("remove plan.md: %v", err)
	}
	orchestrator.ReconcileFromDisk(featureDir)

	state := orchestrator.State()
	if state.CurrentPhase != PhasePlan {
		t.Errorf("CurrentPhase rewound to %q, want plan (reconcile must never rewind)", state.CurrentPhase)
	}
}

func TestReconcileFromDisk_SkipsWhenPhaseIsRunning(t *testing.T) {
	orchestrator := newTestOrchestrator()
	featureDir := t.TempDir()
	writeArtifact(t, featureDir, "spec.md", "# spec")
	writeArtifact(t, featureDir, "plan.md", "# plan")

	// Simulate a running phase (artifact detected but PTY not yet quiet).
	orchestrator.MarkPhaseRunning(PhaseSpecify)

	orchestrator.ReconcileFromDisk(featureDir)

	// Must not advance while the phase is actively running.
	state := orchestrator.State()
	if state.Status != StatusRunning {
		t.Errorf("status = %q, want running", state.Status)
	}
}

func TestReconcileFromDisk_EmptyFeatureDirIsNoOp(t *testing.T) {
	orchestrator := newTestOrchestrator()

	orchestrator.ReconcileFromDisk("")

	state := orchestrator.State()
	if state.CurrentPhase != "" {
		t.Errorf("CurrentPhase = %q, want empty (no-op on empty featureDir)", state.CurrentPhase)
	}
}
