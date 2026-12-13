# sdd-gate-check.ps1 — PreToolUse hook that reports Spec Kit phase starts to Forge Terminal.
#
# Claude Code calls this script before every Skill tool invocation. For speckit-* skills that
# map to a pipeline phase it POSTs phase-event{started}, scoped to THIS terminal session via
# FORGE_SESSION_ID, so Forge knows which phase each tab is on (specs/010, FR-001/FR-001b).
#
# It NEVER blocks the agent. Forge used to pause the pipeline after each phase until the
# developer clicked Approve; that approval gate was removed together with the SDD dashboard,
# so the script always exits 0 — including when Forge Terminal is not running.
#
# Exit code: always 0 (allow).

param()

$apiBase = 'http://localhost:3005'

# Read the tool-use request Claude Code passes on stdin.
$rawInput = [System.Console]::In.ReadToEnd()

$toolUse = $null
try {
    $toolUse = $rawInput | ConvertFrom-Json -ErrorAction Stop
} catch {
    # Cannot parse input — allow rather than blocking valid non-SDD work.
    exit 0
}

$skillName = $toolUse.tool_input.skill
if (-not $skillName -or -not $skillName.StartsWith('speckit-')) {
    exit 0  # Not a speckit skill; nothing to report.
}

# Per-tab identity. Absent => this session has no pipeline bound (injection failed or Spec Kit
# not in use); there is nothing to report (FR-011a).
$sessionId = $env:FORGE_SESSION_ID
if (-not $sessionId) {
    exit 0
}

# --- Authoritative signal: this pipeline phase is now starting (FR-001/FR-001b) ----
# Map the speckit skill to its pipeline phase. Non-pipeline speckit skills (e.g.
# constitution, checklist) emit no phase-event.
$phaseForSkill = @{
    'speckit-specify'   = 'specify'
    'speckit-clarify'   = 'clarify'
    'speckit-plan'      = 'plan'
    'speckit-tasks'     = 'tasks'
    'speckit-analyze'   = 'validate'
    'speckit-implement' = 'implement'
}
$phaseName = $phaseForSkill[$skillName]
if ($phaseName) {
    $startedBody = @{ sessionId = $sessionId; phase = $phaseName; event = 'started' } | ConvertTo-Json -Compress
    try {
        Invoke-RestMethod -Uri "$apiBase/api/sdd/phase-event" -Method Post `
            -Body $startedBody -ContentType 'application/json' -TimeoutSec 3 -ErrorAction Stop | Out-Null
    } catch {
        # Best-effort: the started signal is advisory (disk reconciliation is the fallback),
        # and Forge may simply not be running. A failure here never blocks the phase.
    }
}

exit 0
