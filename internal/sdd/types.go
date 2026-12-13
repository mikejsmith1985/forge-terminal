// Package sdd tracks a Spec Kit (Spec-Driven Development) pipeline per terminal session: it
// watches a feature directory for phase artifacts and records which phase each session is on.
// It never pauses the pipeline for approval. See specs/003-sdd-phase-orchestrator for history.
//
// types.go holds the core domain types (see data-model.md).
package sdd

// PhaseName identifies one of the pipeline phases.
type PhaseName string

const (
	PhaseSpecify       PhaseName = "specify"
	PhaseClarify       PhaseName = "clarify"
	PhasePlan          PhaseName = "plan"
	PhaseTasksGenerate PhaseName = "tasks"
	PhaseValidate      PhaseName = "validate"
	PhaseImplement     PhaseName = "implement"
)

// CompletionSignal describes how a phase's completion is detected.
type CompletionSignal string

const (
	// signalArtifactExists: a new artifact file appears and settles (Specify, Plan).
	signalArtifactExists CompletionSignal = "artifact-exists"
	// signalContentMarker: an existing artifact gains a marker section (Clarify).
	signalContentMarker CompletionSignal = "content-marker"
	// signalPTYQuiet: a report-only / code-producing command settles (Validate, Implement).
	signalPTYQuiet CompletionSignal = "pty-quiet"
)

// Phase is one stage of the pipeline and the rules for detecting and advancing it.
type Phase struct {
	Name             PhaseName
	Order            int    // 1-based position in the pipeline
	StartCommand     string // slash command that STARTS this phase, e.g. "/speckit-plan"
	CompletionSignal CompletionSignal
	ExpectedArtifact string // feature-relative path; "" when the phase writes no artifact
	IsTerminal       bool   // true for the final phase (Approve completes, not advances)
}

// NotificationEvent is the best-effort message sent to AzureWorkflowPOC (FR-011).
type NotificationEvent struct {
	Feature      string `json:"feature"`
	Phase        string `json:"phase"`
	ArtifactPath string `json:"artifactPath"`
	Timestamp    string `json:"timestamp"`
}

// PipelineStatus is the orchestrator's state-machine status.
type PipelineStatus string

const (
	StatusIdle PipelineStatus = "idle"
	// StatusRunning means a phase has started but has not finished yet.
	StatusRunning PipelineStatus = "running"
	// StatusPhaseComplete means the current phase finished and the next has not started.
	StatusPhaseComplete PipelineStatus = "phase-complete"
	// StatusComplete means the final phase finished.
	StatusComplete PipelineStatus = "complete"
)

// PipelineState is the orchestrator's in-memory state for one active pipeline (v1: single).
type PipelineState struct {
	FeatureDir   string
	SessionID    string
	CurrentPhase PhaseName
	Status       PipelineStatus
}

// PhaseDisplayStatus is the UI-facing status of a single pipeline phase shown in
// the SddPipelinePanel (specs/004-sdd-pipeline-dashboard).
type PhaseDisplayStatus string

const (
	PhaseDisplayPending  PhaseDisplayStatus = "pending"
	PhaseDisplayActive   PhaseDisplayStatus = "active"
	PhaseDisplayComplete PhaseDisplayStatus = "complete"
)

// PhaseStatusEntry is one row in the SDD_PHASE_STATUS WebSocket event, representing
// the current display state of a single pipeline phase.
type PhaseStatusEntry struct {
	Phase         PhaseName          `json:"phase"`
	Order         int                `json:"order"`
	DisplayStatus PhaseDisplayStatus `json:"displayStatus"`
	ArtifactPath  string             `json:"artifactPath"`
	// RunCount is the total number of times HandlePhaseComplete has fired for this phase
	// in the current session. 0 = never run; 1 = completed once; ≥2 = iterated.
	// Frontend shows ×N only when N ≥ 2. Omitted (zero) if absent for backward compat.
	RunCount int `json:"runCount,omitempty"`
}
