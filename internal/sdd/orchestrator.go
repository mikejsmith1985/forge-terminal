// orchestrator.go — the pipeline state machine. It tracks which Spec Kit phase a session is
// on so Forge can report it, and never pauses the pipeline for approval: a completed phase is
// recorded and the agent carries straight on. HandlePhaseComplete is the shared completion
// seam that fans each completion out to subscribers (e.g. the best-effort notifier).
package sdd

import (
	"os"
	"path/filepath"
	"sync"
)

// CompletionHandler is invoked once per phase completion via the shared seam.
type CompletionHandler func(phase PhaseName, artifactPath string)

// Options configures a new Orchestrator.
type Options struct {
	FeatureDir string
	SessionID  string
}

// Orchestrator holds one session's pipeline state and drives its transitions.
type Orchestrator struct {
	mu          sync.Mutex
	state       PipelineState
	subscribers []CompletionHandler
	// phaseRunCounts tracks how many times HandlePhaseComplete has fired per phase.
	// Incremented under mu before fan-out so subscribers see the updated count.
	phaseRunCounts map[PhaseName]int
}

// NewOrchestrator builds an idle orchestrator. Subscribers attach via Subscribe.
func NewOrchestrator(opts Options) *Orchestrator {
	return &Orchestrator{
		state:          PipelineState{FeatureDir: opts.FeatureDir, SessionID: opts.SessionID, Status: StatusIdle},
		phaseRunCounts: make(map[PhaseName]int),
	}
}

// Subscribe registers a handler called on every phase completion (the shared seam, I1).
func (o *Orchestrator) Subscribe(handler CompletionHandler) {
	o.mu.Lock()
	o.subscribers = append(o.subscribers, handler)
	o.mu.Unlock()
}

// BindSession records the terminal session this pipeline belongs to, on first bind only.
func (o *Orchestrator) BindSession(sessionID string) {
	o.mu.Lock()
	if o.state.SessionID == "" {
		o.state.SessionID = sessionID
	}
	o.mu.Unlock()
}

// MarkPhaseRunning transitions the pipeline to StatusRunning for the given phase, signalling
// that the phase has started but has not yet finished. Returns true if the transition was
// applied, or false when the pipeline is already running a phase or is complete — both of which
// mean the caller must not launch a settlement goroutine (a duplicate watcher fire or an
// out-of-order event).
func (o *Orchestrator) MarkPhaseRunning(phase PhaseName) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	switch o.state.Status {
	case StatusRunning, StatusComplete:
		return false
	}
	o.state.CurrentPhase = phase
	o.state.Status = StatusRunning
	return true
}

// IsPhaseRunning reports whether the pipeline is currently in StatusRunning for the exact
// given phase. The watcher fallback uses this to determine whether a `started` signal from
// the PreToolUse hook already claimed the running slot — if so, the watcher must still launch
// its settlement goroutine even though MarkPhaseRunning returned false (specs/010 interaction fix).
func (o *Orchestrator) IsPhaseRunning(phase PhaseName) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.state.Status == StatusRunning && o.state.CurrentPhase == phase
}

// ReconcileFromDisk forward-scans the phase table and advances CurrentPhase to the highest
// phase whose expected artifact exists on disk. It stops at the first missing artifact so that
// only a contiguous prefix of completed phases is recognised. The method is idempotent and
// never rewinds CurrentPhase — it can be called on every broadcast cycle without risk.
//
// Phases with no ExpectedArtifact (Validate, Implement) are skipped; PTY-quiet is their
// completion signal, not file existence, so os.Stat cannot prove they completed.
//
// ReconcileFromDisk is a no-op while a phase is running so an in-progress phase is never
// silently overwritten.
func (o *Orchestrator) ReconcileFromDisk(featureDir string) {
	if featureDir == "" {
		return
	}

	o.mu.Lock()
	defer o.mu.Unlock()

	// Don't advance state while a phase is actively running: the state machine is
	// mid-transition and must not be disrupted.
	if o.state.Status == StatusRunning {
		return
	}

	currentOrder := 0
	if existing, ok := PhaseByName(o.state.CurrentPhase); ok {
		currentOrder = existing.Order
	}

	for _, phase := range phaseTable {
		if phase.ExpectedArtifact == "" {
			continue // Validate and Implement have no file artifact to check
		}
		artifactPath := filepath.Join(featureDir, phase.ExpectedArtifact)
		if _, statErr := os.Stat(artifactPath); statErr != nil {
			break // stop at the first gap — later phases cannot be complete
		}
		if phase.Order > currentOrder {
			o.state.CurrentPhase = phase.Name
			currentOrder = phase.Order
		}
	}
}

// SetFeatureDir points the orchestrator at the feature directory whose artifacts it should
// track. This supports eager-bind/lazy-watch: a pipeline can be bound to a repo before any
// feature exists, then have its feature directory set the moment the watcher detects the first
// phase artifact (and re-set if the developer later moves on to a new feature).
func (o *Orchestrator) SetFeatureDir(featureDir string) {
	o.mu.Lock()
	o.state.FeatureDir = featureDir
	o.mu.Unlock()
}

// State returns a snapshot of the current pipeline state (for the HTTP layer and tests).
func (o *Orchestrator) State() PipelineState {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.state
}

// HandlePhaseComplete is the shared completion seam: record the phase as finished, then fan
// out to all subscribers. The pipeline never waits for approval: the final phase completes the
// pipeline, and any other phase leaves it ready for the next one to start.
func (o *Orchestrator) HandlePhaseComplete(phase PhaseName, artifactPath string) {
	o.mu.Lock()
	o.state.CurrentPhase = phase
	o.state.Status = statusAfterPhase(phase)
	o.phaseRunCounts[phase]++
	subscribers := append([]CompletionHandler(nil), o.subscribers...)
	o.mu.Unlock()

	for _, handler := range subscribers {
		handler(phase, artifactPath)
	}
}

// statusAfterPhase is StatusComplete once the final phase finishes, else StatusPhaseComplete.
func statusAfterPhase(phase PhaseName) PipelineStatus {
	if definition, found := PhaseByName(phase); found && definition.IsTerminal {
		return StatusComplete
	}
	return StatusPhaseComplete
}

// PhaseRunCount returns the number of times HandlePhaseComplete has fired for phase in
// this session. Returns 0 before the phase has ever completed.
func (o *Orchestrator) PhaseRunCount(phase PhaseName) int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.phaseRunCounts[phase]
}
