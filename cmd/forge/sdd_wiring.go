// sdd_wiring.go — wires the SDD phase tracker (internal/sdd) to live Forge subsystems:
// the WebSocket hub (status push) and the tutor file watcher (detect). The tracker never
// pauses a pipeline for approval; it only records which phase each session is on.
//
// Binding model (per-session, eager): each terminal session gets its OWN pipeline (orchestrator
// + watcher), keyed by sessionId, so multiple sessions gate independently instead of clobbering a
// single global. Binding is EAGER — a session is bound to its repo as soon as the frontend knows
// the working directory, WITHOUT requiring .specify/feature.json to exist yet. The watcher then
// LAZILY learns the active feature the moment a phase artifact (specs/<feature>/spec.md, plan.md…)
// is written — which is exactly when the developer runs /speckit-specify. This fixes the original
// failure where binding happened once, 409'd because no feature existed yet, and never retried.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/mikejsmith1985/forge-terminal/internal/sdd"
	"github.com/mikejsmith1985/forge-terminal/internal/tutor"
)

// PTY-quiet settlement tuning for a detected phase artifact. These are heuristics: "the
// terminal was silent for sddPhaseQuietMs" stands in for "the agent finished writing".
const (
	sddPhaseFloorMs = 4000           // let the agent keep writing before watching for quiet
	sddPhaseQuietMs = 8000           // 8s of terminal silence => the phase finished
	sddPhaseMaxMs   = 30 * 60 * 1000 // 30-minute safety cap (a phase can run long)
)

// sddPipeline is one session's bound pipeline: its orchestrator, the repo watcher feeding it,
// and the repo root it watches. One per terminal session.
type sddPipeline struct {
	orchestrator *sdd.Orchestrator
	watcher      *tutor.Watcher
	repoRoot     string
	// baselines holds the git work-tree snapshot (SHA) captured at each phase's start
	// (sdd.PhaseName -> string), so verification can diff the phase window (FR-014).
	baselines sync.Map
	// verifications holds the latest verification verdict per phase (sdd.PhaseName ->
	// sddPhaseVerification), so the status broadcast can say why a phase is blocked (specs/012).
	verifications sync.Map
	// Worktree binding (specs/011). gitCommonDir is the per-repo grouping key used to detect
	// concurrency; when isIsolated, the pipeline runs in worktreePath on its own branch instead
	// of the repository's main checkout, so repoRoot above already points at the worktree.
	gitCommonDir string
	mainRepoRoot string
	worktreePath string
	branch       string
	baseBranch   string
	isIsolated   bool
}

// storeBaseline records the git work-tree snapshot taken when a phase started (FR-014).
func (p *sddPipeline) storeBaseline(phase sdd.PhaseName, treeSHA string) {
	p.baselines.Store(phase, treeSHA)
}

// baselineFor returns the phase-start work-tree snapshot, or "" if none was captured.
func (p *sddPipeline) baselineFor(phase sdd.PhaseName) string {
	if value, ok := p.baselines.Load(phase); ok {
		return value.(string)
	}
	return ""
}

// sddPhaseVerification bundles a phase's assembled verification record with its verdict,
// so the status broadcast can carry the verdict and (on block) the reason (specs/012).
type sddPhaseVerification struct {
	record   phaseVerificationRecord
	decision gateDecision
}

// storeVerification records the gate verdict for a phase (specs/012 US2/US3/US4).
func (p *sddPipeline) storeVerification(phase sdd.PhaseName, record phaseVerificationRecord, decision gateDecision) {
	p.verifications.Store(phase, sddPhaseVerification{record: record, decision: decision})
}

// verificationFor returns the stored gate verdict for a phase, or (zero, false) if none.
func (p *sddPipeline) verificationFor(phase sdd.PhaseName) (sddPhaseVerification, bool) {
	if value, ok := p.verifications.Load(phase); ok {
		return value.(sddPhaseVerification), true
	}
	return sddPhaseVerification{}, false
}

// sddPipelines maps sessionId -> *sddPipeline. A sync.Map because binds (HTTP), phase events
// (HTTP), and the watcher goroutines all touch it concurrently.
var sddPipelines sync.Map

// sddPipelineFor returns the bound pipeline for a session, if any.
func sddPipelineFor(sessionID string) (*sddPipeline, bool) {
	value, ok := sddPipelines.Load(sessionID)
	if !ok {
		return nil, false
	}
	return value.(*sddPipeline), true
}

// sddBindRequest binds a terminal session and its repository to the pipeline.
type sddBindRequest struct {
	SessionID string `json:"sessionId"`
	RepoRoot  string `json:"repoRoot"`
}

// handleSddBind binds (eagerly) a terminal session to its repository so the orchestrator watches
// for phase artifacts. It does NOT require a feature to exist yet — the feature is learned lazily
// when the first artifact appears. Binding the same session to the same repo again is a no-op, so
// routine re-binds (e.g. tab switches) never tear down a pipeline.
func handleSddBind(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeSddError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var request sddBindRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeSddError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if request.SessionID == "" || request.RepoRoot == "" {
		writeSddError(w, http.StatusBadRequest, "sessionId and repoRoot are required")
		return
	}

	// Idempotent: an already-isolated session stays put (the frontend may briefly still report the
	// pre-cd path), and a re-bind to the same repo leaves the pipeline intact.
	if existing, ok := sddPipelineFor(request.SessionID); ok && (existing.isIsolated || sameSddRepo(existing.repoRoot, request.RepoRoot)) {
		writeSddJSON(w, http.StatusOK, sddBindResponse(existing))
		return
	}

	// Recovery-first (specs/013): a bind re-attaches to a recorded/existing worktree or stays on
	// the main checkout — it NEVER provisions one. Isolation is opt-in via POST /api/sdd/worktree.
	effectiveRepoRoot, binding := resolveSddWorkspace(request.SessionID, request.RepoRoot)
	startSddPipeline(request.SessionID, effectiveRepoRoot, binding)
	pipeline, _ := sddPipelineFor(request.SessionID)

	// Offer (never force) isolation when another ACTIVE pipeline already runs in this repo and
	// this session is on the shared main checkout — the real collision case (specs/013 FR-003).
	if !binding.isIsolated && binding.notice == "" && sddHasActiveConcurrentPipeline(request.SessionID, binding.gitCommonDir) {
		pushWorktreeCollisionPrompt(request.SessionID, effectiveRepoRoot)
	}

	response := sddBindResponse(pipeline)
	if binding.notice != "" {
		response["notice"] = binding.notice // one-time fallback message (FR-005).
	}
	writeSddJSON(w, http.StatusOK, response)
}

// sddBindResponse builds the bind reply, carrying the worktree binding additively so existing
// clients ignore the extra fields while the frontend can show the isolation indicator (FR-007).
func sddBindResponse(pipeline *sddPipeline) map[string]any {
	response := map[string]any{"status": "bound"}
	if pipeline != nil && pipeline.isIsolated {
		response["isolated"] = true
		response["worktreePath"] = pipeline.worktreePath
		response["branch"] = pipeline.branch
	}
	return response
}

// sameSddRepo compares two repo roots for binding idempotency, tolerant of separator/casing diffs.
func sameSddRepo(left, right string) bool {
	normalize := func(path string) string { return strings.ToLower(filepath.ToSlash(strings.TrimRight(path, "/\\"))) }
	return normalize(left) == normalize(right)
}

// startSddPipeline creates (or replaces, if the repo changed) the pipeline for a session and
// starts its watcher. Eager: no feature is required up front. The binding records whether the
// pipeline runs in an isolated worktree (specs/011); repoRoot is already the worktree path then.
func startSddPipeline(sessionID, repoRoot string, binding sddWorktreeBinding) {
	// Replace any prior pipeline for this session (e.g. the session moved to a different repo).
	if old, ok := sddPipelineFor(sessionID); ok {
		old.watcher.Stop()
		sddPipelines.Delete(sessionID)
	}

	orchestrator := sdd.NewOrchestrator(sdd.Options{SessionID: sessionID})

	// Broadcast phase status after every phase completion so the frontend stays current.
	orchestrator.Subscribe(func(_ sdd.PhaseName, _ string) {
		broadcastPhaseStatus(sessionID)
	})

	// Best-effort notifier on the shared completion seam (FR-011/012).
	notifier := sdd.NewNotifier()
	orchestrator.Subscribe(func(phase sdd.PhaseName, artifactPath string) {
		notifier.Notify(filepath.Base(orchestrator.State().FeatureDir), phase, artifactPath)
	})

	watcher := tutor.NewWatcher(repoRoot, "sdd-"+sessionID)
	if err := watcher.Start(); err != nil {
		log.Printf("[sdd] failed to start watcher on %s: %v", repoRoot, err)
		return
	}

	pipeline := &sddPipeline{
		orchestrator: orchestrator,
		watcher:      watcher,
		repoRoot:     repoRoot,
		gitCommonDir: binding.gitCommonDir,
		mainRepoRoot: binding.mainRepoRoot,
		worktreePath: binding.worktreePath,
		branch:       binding.branch,
		baseBranch:   binding.baseBranch,
		isIsolated:   binding.isIsolated,
	}
	sddPipelines.Store(sessionID, pipeline)
	go runSddDetector(pipeline, sessionID)
	log.Printf("[sdd] pipeline bound (eager): session=%s repo=%s isolated=%t", sessionID, repoRoot, binding.isIsolated)

	// On the first (main-checkout) bind to a repo, reclaim any merged+clean worktrees left over
	// from a previous run (specs/011, FR-013). Bound worktrees are skipped, so this is safe to run
	// while other tabs are open. Best-effort and async so the bind response is never blocked.
	if !binding.isIsolated && binding.gitCommonDir != "" {
		go sweepWorktreesOnStartup([]string{repoRoot})
	}
}

// runSddDetector consumes watcher notifications and tracks each recognized phase artifact.
func runSddDetector(pipeline *sddPipeline, sessionID string) {
	for notification := range pipeline.watcher.Notifications() {
		for _, change := range notification.Files {
			trackSddArtifact(pipeline, sessionID, change.Path)
		}
	}
}

// trackSddArtifact classifies one changed file and, if it is a phase artifact, drives the
// two-step completion: (1) immediately marks the phase as running, (2) waits for PTY silence on
// a goroutine before firing the completion seam. Waiting keeps a phase from being recorded as
// complete while the agent is still writing output. Duplicate watcher fires for an
// already-running phase are suppressed by MarkPhaseRunning returning false.
func trackSddArtifact(pipeline *sddPipeline, sessionID, changedPath string) {
	featureDir, featureRel, ok := deriveSddFeature(changedPath, pipeline.repoRoot)
	if !ok {
		return
	}
	content, err := os.ReadFile(filepath.Join(featureDir, filepath.FromSlash(featureRel)))
	if err != nil {
		return
	}
	phase, recognized := sdd.DetectCompletedPhase(featureRel, string(content))
	if !recognized {
		return
	}
	pipeline.orchestrator.BindSession(sessionID)
	pipeline.orchestrator.SetFeatureDir(featureDir)

	// Step 1 — mark running immediately. Returns false for a duplicate watcher fire, a complete
	// pipeline, OR when this phase was already claimed by the authoritative `started` signal from
	// the PreToolUse hook (specs/010). In the last case we still need the settlement goroutine —
	// the hook marks running early but never sends `complete`, so the watcher completes it.
	isNewTransition := pipeline.orchestrator.MarkPhaseRunning(phase)
	isAlreadyRunningThisPhase := !isNewTransition && pipeline.orchestrator.IsPhaseRunning(phase)
	if !isNewTransition && !isAlreadyRunningThisPhase {
		return // Duplicate fire or pipeline complete — nothing to do.
	}
	if isNewTransition {
		broadcastPhaseStatus(sessionID) // First transition: push the running phase to the frontend.
	}

	// Step 2 — wait for PTY silence, then complete the phase. This watcher path is the FALLBACK
	// (specs/010, FR-002): if the authoritative phase-event already completed the phase while we
	// were settling, the watcher stands down so the phase is never completed twice.
	go func() {
		settleArtifactPhase(sessionID)
		if !pipeline.orchestrator.IsPhaseRunning(phase) {
			return
		}
		// Route through the verification gate (specs/012): a behaviour change without
		// Red→Green evidence is blocked rather than presented as complete.
		gatedHandlePhaseComplete(pipeline, phase, featureRel, sessionID)
	}()
}

// settleArtifactPhase blocks until the terminal goes quiet after an artifact-detected phase
// finishes writing.
func settleArtifactPhase(sessionID string) {
	if termHandler == nil {
		return
	}
	session, found := termHandler.GetSession(sessionID)
	if !found {
		return
	}
	startedAt := time.Now()
	time.Sleep(time.Duration(sddPhaseFloorMs) * time.Millisecond)
	waitForPTYQuiet(session, sddPhaseQuietMs, sddPhaseMaxMs, startedAt, time.Now())
}

// deriveSddFeature splits a changed file path into the feature directory it belongs to and the
// path relative to that feature dir, recognizing the conventional specs/<feature>/<rel> layout.
// Returns false for any path not under a specs/<feature>/ tree.
func deriveSddFeature(changedPath, repoRoot string) (featureDir, featureRel string, ok bool) {
	relative := changedPath
	if filepath.IsAbs(relative) {
		if rebased, err := filepath.Rel(repoRoot, relative); err == nil {
			relative = rebased
		}
	}
	parts := strings.Split(filepath.ToSlash(relative), "/")
	// Need at least specs/<feature>/<file>.
	if len(parts) < 3 || parts[0] != "specs" || parts[1] == "" {
		return "", "", false
	}
	featureDir = filepath.Join(repoRoot, "specs", parts[1])
	featureRel = strings.Join(parts[2:], "/")
	return featureDir, featureRel, true
}

// sddPhaseStatusEnvelope is the SDD_PHASE_STATUS on-wire message pushed whenever a phase
// starts or completes and when a tab is isolated. The frontend reads its worktree binding.
type sddPhaseStatusEnvelope struct {
	Type      string                 `json:"type"`
	SessionID string                 `json:"sessionId"`
	Feature   string                 `json:"feature"`
	Phases    []sdd.PhaseStatusEntry `json:"phases"`
	Binding   sddBindingInfo         `json:"binding"`
	// Verification carries the current phase's verification verdict (specs/012 US4).
	// Omitted when the current phase has no recorded verdict.
	Verification *sddVerificationView `json:"verification,omitempty"`
}

// buildPhaseStatuses derives the display status for every pipeline phase. Orchestrator
// state is the primary source; disk truth overrides it for phases BEYOND the current
// position whose artifact file already exists — this prevents stale "pending" display
// when the watcher missed a completion event or the orchestrator's in-memory state lags
// the actual filesystem. Phases at or before the current position keep their
// orchestrator-derived status so a running phase is never silently shown as complete.
func buildPhaseStatuses(pipeline *sddPipeline) []sdd.PhaseStatusEntry {
	state := pipeline.orchestrator.State()

	currentOrder := 0
	if state.CurrentPhase != "" {
		if cp, ok := sdd.PhaseByName(state.CurrentPhase); ok {
			currentOrder = cp.Order
		}
	}

	phases := sdd.PhaseTable()
	entries := make([]sdd.PhaseStatusEntry, 0, len(phases))
	for _, phase := range phases {
		runCount := pipeline.orchestrator.PhaseRunCount(phase.Name)
		displayStatus := derivePhaseDisplayStatus(phase.Order, currentOrder, state.Status)

		// Disk truth: a phase beyond the orchestrator's current position shows as complete
		// when its artifact already exists on disk. The guard `phase.Order > currentOrder`
		// ensures we never override the currently-running phase.
		if phase.ExpectedArtifact != "" && state.FeatureDir != "" && phase.Order > currentOrder {
			artifactAbsPath := filepath.Join(state.FeatureDir, phase.ExpectedArtifact)
			if _, statErr := os.Stat(artifactAbsPath); statErr == nil {
				displayStatus = sdd.PhaseDisplayComplete
			}
		}

		// Build the absolute artifact path so the frontend can open the file
		// directly. Phases with no artifact (Validate, Implement) keep an empty
		// string; filepath.Join(dir, "") would return dir, not a file.
		artifactPath := ""
		if phase.ExpectedArtifact != "" {
			artifactPath = filepath.Join(state.FeatureDir, phase.ExpectedArtifact)
		}
		entries = append(entries, sdd.PhaseStatusEntry{
			Phase:         phase.Name,
			Order:         phase.Order,
			DisplayStatus: displayStatus,
			ArtifactPath:  artifactPath,
			RunCount:      runCount,
		})
	}
	return entries
}

// derivePhaseDisplayStatus maps a phase's position in the pipeline to its display status:
// phases before the current one are complete, the current one is active while running and
// complete once finished, and later phases are pending.
func derivePhaseDisplayStatus(phaseOrder, currentOrder int, pipelineStatus sdd.PipelineStatus) sdd.PhaseDisplayStatus {
	switch {
	case currentOrder == 0 || phaseOrder > currentOrder:
		return sdd.PhaseDisplayPending
	case phaseOrder < currentOrder:
		return sdd.PhaseDisplayComplete
	case pipelineStatus == sdd.StatusRunning:
		return sdd.PhaseDisplayActive
	case pipelineStatus == sdd.StatusPhaseComplete, pipelineStatus == sdd.StatusComplete:
		return sdd.PhaseDisplayComplete
	default:
		return sdd.PhaseDisplayPending
	}
}

// broadcastPhaseStatus pushes the full phase status array to all WebSocket clients
// in the session. Called whenever a phase starts or completes and when a tab is isolated.
// ReconcileFromDisk runs first so the broadcast always reflects disk reality even when
// the file-system watcher missed a completion event earlier in the session.
func broadcastPhaseStatus(sessionID string) {
	pipeline, ok := sddPipelineFor(sessionID)
	if !ok || termHandler == nil {
		return
	}
	state := pipeline.orchestrator.State()
	if state.FeatureDir != "" {
		pipeline.orchestrator.ReconcileFromDisk(state.FeatureDir)
		state = pipeline.orchestrator.State() // re-read after potential advance
	}
	termHandler.BroadcastJSONToSession(sessionID, sddPhaseStatusEnvelope{
		Type:         "SDD_PHASE_STATUS",
		SessionID:    sessionID,
		Feature:      filepath.Base(state.FeatureDir),
		Phases:       buildPhaseStatuses(pipeline),
		Binding:      sddBindingInfoFor(pipeline),
		Verification: phaseVerificationView(pipeline, state.CurrentPhase),
	})
}

// sddStateDir returns ~/.forge/sdd, where per-session worktree bindings are persisted.
func sddStateDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".forge", "sdd")
	}
	return filepath.Join(home, ".forge", "sdd")
}
