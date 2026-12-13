// types_test.go — locks the phase-name constants so the contract shared with the hook
// script and the frontend cannot drift silently.
package sdd

import "testing"

func TestPhaseNameConstants(t *testing.T) {
	pairs := map[PhaseName]string{
		PhaseSpecify: "specify", PhaseClarify: "clarify", PhasePlan: "plan",
		PhaseValidate: "validate", PhaseImplement: "implement",
	}
	for phase, want := range pairs {
		if string(phase) != want {
			t.Errorf("phase constant = %q, want %q", phase, want)
		}
	}
}
