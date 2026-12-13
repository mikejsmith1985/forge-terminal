// environment_jobs_response.go keeps job tool replies small enough to arrive as complete JSON.
//
// Every tool reply is cut at outputSizeCap by textContent. Cutting JSON midway leaves a document
// no client can parse, which is how environment_jobs broke once a PC had saved about 100+ jobs.
// These helpers shrink the payload itself (fewer jobs, shorter log tail) before it reaches the cap.

package mcp

import (
	"encoding/json"
	"fmt"
	"unicode/utf8"
)

const (
	// defaultEnvironmentJobsLimit is how many of the newest jobs environment_jobs lists when no limit is given.
	defaultEnvironmentJobsLimit = 20
	// environmentJobsResponseBudget leaves room under outputSizeCap so a reply is never cut.
	environmentJobsResponseBudget = outputSizeCap - 1024
	// minimumLogTailBytes stops log trimming from looping on a reply that cannot shrink further.
	minimumLogTailBytes = 0
)

// environmentJobsPage is the environment_jobs reply: the newest jobs, plus how many exist in total.
type environmentJobsPage struct {
	Jobs    []EnvironmentJob `json:"jobs"`
	Count   int              `json:"count"`
	Total   int              `json:"total"`
	HasMore bool             `json:"has_more"`
}

// parseEnvironmentJobsLimit reads the optional "limit" argument, falling back to the default.
func parseEnvironmentJobsLimit(args map[string]any) int {
	rawLimit, isNumber := args["limit"].(float64)
	if !isNumber || rawLimit < 1 {
		return defaultEnvironmentJobsLimit
	}
	return int(rawLimit)
}

// marshalEnvironmentJobsPage returns up to limit of the newest jobs as JSON, dropping the
// oldest of those until the reply fits the response budget. Jobs arrive newest first.
func marshalEnvironmentJobsPage(jobs []EnvironmentJob, limit int) ([]byte, error) {
	pageSize := min(limit, len(jobs))
	for {
		page := environmentJobsPage{
			Jobs:    jobs[:pageSize],
			Count:   pageSize,
			Total:   len(jobs),
			HasMore: pageSize < len(jobs),
		}
		output, marshalErr := json.MarshalIndent(page, "", "  ")
		if marshalErr != nil || len(output) <= environmentJobsResponseBudget || pageSize == 0 {
			return output, marshalErr
		}
		pageSize--
	}
}

// marshalEnvironmentJobWithLog returns one job and its log as JSON, keeping the end of the log
// (where build errors appear) and dropping its start until the reply fits the response budget.
func marshalEnvironmentJobWithLog(job *EnvironmentJob, logText string) ([]byte, error) {
	for {
		output, marshalErr := json.MarshalIndent(map[string]any{"job": job, "log": logText}, "", "  ")
		if marshalErr != nil || len(output) <= environmentJobsResponseBudget {
			return output, marshalErr
		}
		if len(logText) <= minimumLogTailBytes {
			return nil, fmt.Errorf("job record alone is %d bytes, over the %d byte limit", len(output), environmentJobsResponseBudget)
		}
		logText = keepLogTail(logText, len(logText)/2)
	}
}

// keepLogTail returns the last keepBytes of logText, starting on a whole character.
func keepLogTail(logText string, keepBytes int) string {
	startIndex := len(logText) - keepBytes
	for startIndex < len(logText) && !utf8.RuneStart(logText[startIndex]) {
		startIndex++
	}
	return logText[startIndex:]
}
