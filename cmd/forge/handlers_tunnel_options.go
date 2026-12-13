package main

// handlers_tunnel_options.go — the capability-ranked tunnel options
// endpoints.
//
// GET  /api/tunnel/options — returns every detectable tunnel mode with
//                             its current HealthState + the user's
//                             active preference, sorted best-first.
// POST /api/tunnel/select  — persists a mode preference (or clears it
//                             back to auto-pick) under
//                             ~/.forge/tunnel/preference.json.
//
// The ranker lives at package scope so every request reads and refreshes
// the same state.

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/mikejsmith1985/forge-terminal/internal/tunnel"
)

// tunnelRanker is the package-wide capability ranker. Detection runs
// on-demand on each GET /options request.
var tunnelRanker = tunnel.NewRanker()

// handleTunnelOptions returns the full ranked list plus the user's
// current preference so the UI can render the active state correctly.
func handleTunnelOptions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	tunnel.DetectAll(ctx, tunnelRanker, activePort)
	all := tunnelRanker.All()
	pref := tunnel.LoadPreference()

	// Active mode = preference if set AND still healthy/configured;
	// otherwise the ranker's top pick.
	var active tunnel.ModeID
	if pref.Mode != "" {
		for _, s := range all {
			if string(s.Mode) == pref.Mode &&
				(s.Stage == tunnel.StageHealthy || s.Stage == tunnel.StageConfigured) {
				active = s.Mode
				break
			}
		}
	}
	if active == "" && len(all) > 0 {
		active = all[0].Mode
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"active":     string(active),
		"preference": pref,
		"options":    all,
	})
}

// tunnelSelectRequest is the JSON body of POST /api/tunnel/select.
// Empty string for Mode means "clear preference, resume auto-pick".
type tunnelSelectRequest struct {
	Mode string `json:"mode"`
}

// handleTunnelSelect persists the user's mode preference.
func handleTunnelSelect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req tunnelSelectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	if err := tunnel.SavePreference(req.Mode); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, tunnel.LoadPreference())
}
