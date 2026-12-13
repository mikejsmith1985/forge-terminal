// sdd_phase_changes.go — works out which files a Spec Kit phase touched, for the
// verification check (specs/012).
//
// "Files touched" is scoped to the phase execution window (FR-014): we snapshot the
// full working tree (tracked + untracked) as a git tree object at phase start and
// diff it against a second snapshot at phase completion. The snapshots use a private
// GIT_INDEX_FILE so the developer's real staging area is never touched.
package main

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// sddFileChange is one file touched during a phase. Added/Removed are nil when the
// magnitude is unavailable (e.g. a binary file), per FR-013 — the file is still listed.
type sddFileChange struct {
	Path    string `json:"path"`
	Added   *int   `json:"added,omitempty"`
	Removed *int   `json:"removed,omitempty"`
}

// sddVerificationView is a phase's verification verdict as sent in SDD_PHASE_STATUS (specs/012):
// the decision plus, on a block, the human-readable reason. Additive and omitempty.
type sddVerificationView struct {
	Decision     string `json:"decision"`               // pass | block | exempt
	BlockReason  string `json:"blockReason,omitempty"`  // why a behaviour change was blocked (TDD/UX unmet).
	ExemptReason string `json:"exemptReason,omitempty"` // why a docs/refactor phase needed no test.
	Bypassed     bool   `json:"bypassed,omitempty"`     // true when an audited override was used.
}

// captureWorkTree snapshots the full working tree (tracked + untracked, minus
// gitignored) as a git tree-object SHA, WITHOUT touching the developer's index. It
// stages into a private temp index via GIT_INDEX_FILE. Returns "" if git is
// unavailable or the directory is not a repo — verification then degrades (FR-013).
func captureWorkTree(repoRoot string) string {
	if repoRoot == "" {
		return ""
	}
	tmpIndex, err := os.CreateTemp("", "forge-sdd-index-*")
	if err != nil {
		return ""
	}
	tmpPath := tmpIndex.Name()
	_ = tmpIndex.Close()
	// git treats an existing 0-byte index as corrupt; GIT_INDEX_FILE must point at a
	// path it can create fresh, so remove the empty placeholder first.
	_ = os.Remove(tmpPath)
	defer os.Remove(tmpPath)

	indexEnv := append(os.Environ(), "GIT_INDEX_FILE="+tmpPath)

	// Stage the whole working tree into the empty temp index, then write it as a tree.
	addCmd := newRepoGitCommand(repoRoot, "add", "-A")
	addCmd.Env = indexEnv
	if runErr := addCmd.Run(); runErr != nil {
		return ""
	}
	writeCmd := newRepoGitCommand(repoRoot, "write-tree")
	writeCmd.Env = indexEnv
	out, writeErr := writeCmd.Output()
	if writeErr != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// newRepoGitCommand builds a git invocation rooted at repoRoot with the console
// window suppressed. Report cards are generated when an SDD phase completes in the
// background; without suppression each git spawn steals keyboard focus on Windows.
func newRepoGitCommand(repoRoot string, args ...string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	cmd.Dir = repoRoot
	hideWindow(cmd)
	return cmd
}

// diffWorkTrees returns the per-file changes between two tree SHAs (the phase window).
// Returns nil when either snapshot is missing or git fails.
func diffWorkTrees(repoRoot, startTree, endTree string) []sddFileChange {
	if repoRoot == "" || startTree == "" || endTree == "" || startTree == endTree {
		return nil
	}
	cmd := newRepoGitCommand(repoRoot, "diff", "--numstat", startTree, endTree)
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	return parseNumstat(string(out))
}

// parseNumstat turns `git diff --numstat` output into file changes. A "-" magnitude
// (binary files) is left nil so the file is still listed with magnitude unavailable.
func parseNumstat(numstat string) []sddFileChange {
	var changes []sddFileChange
	for _, line := range strings.Split(strings.TrimSpace(numstat), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.SplitN(line, "\t", 3)
		if len(fields) != 3 {
			continue
		}
		change := sddFileChange{Path: fields[2]}
		if added, convErr := strconv.Atoi(fields[0]); convErr == nil {
			change.Added = &added
		}
		if removed, convErr := strconv.Atoi(fields[1]); convErr == nil {
			change.Removed = &removed
		}
		changes = append(changes, change)
	}
	return changes
}

// newVerificationView projects a stored verdict into the additive status view (specs/012).
func newVerificationView(verification sddPhaseVerification) *sddVerificationView {
	return &sddVerificationView{
		Decision:     string(verification.decision),
		BlockReason:  verification.record.BlockReason,
		ExemptReason: verification.record.Classification.ExemptReason,
		Bypassed:     verification.record.Bypassed,
	}
}
