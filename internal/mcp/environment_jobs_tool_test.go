// environment_jobs_tool_test.go proves the job tools always return complete JSON, however long the job history or log.

package mcp

import (
	"encoding/json"
	"strings"
	"testing"
)

// longCommandLength makes each saved job big enough that a long history passes the response cap.
const longCommandLength = 600

func seedEnvironmentJobs(t *testing.T, store *EnvironmentJobStore, jobCount int) {
	t.Helper()
	for jobIndex := 0; jobIndex < jobCount; jobIndex++ {
		_, createErr := store.CreateJob(EnvironmentJobCreateOptions{
			Command:              strings.Repeat("x", longCommandLength),
			RequestedEnvironment: "native",
		})
		if createErr != nil {
			t.Fatalf("seeding job %d: %v", jobIndex, createErr)
		}
	}
}

func decodeToolJSON(t *testing.T, result *CallToolResult) map[string]any {
	t.Helper()
	if result.IsError {
		t.Fatalf("expected success, got: %v", result.Content)
	}
	text := result.Content[0].Text
	if len(text) > outputSizeCap {
		t.Fatalf("response is %d bytes, over the %d byte cap", len(text), outputSizeCap)
	}
	var decoded map[string]any
	if decodeErr := json.Unmarshal([]byte(text), &decoded); decodeErr != nil {
		t.Fatalf("response is not valid JSON: %v (ends with %q)", decodeErr, text[max(0, len(text)-80):])
	}
	return decoded
}

func TestEnvironmentJobsTool_LongHistoryReturnsNewestPageAsValidJSON(t *testing.T) {
	store := NewEnvironmentJobStore(t.TempDir())
	seedEnvironmentJobs(t, store, 200)
	tool := newEnvironmentJobsTool(NewEnvironmentJobManager(nil, store))

	result, _ := tool.Execute(map[string]any{})
	response := decodeToolJSON(t, result)

	if response["total"].(float64) != 200 {
		t.Fatalf("expected total 200, got %v", response["total"])
	}
	if len(response["jobs"].([]any)) != defaultEnvironmentJobsLimit {
		t.Fatalf("expected %d jobs by default, got %d", defaultEnvironmentJobsLimit, len(response["jobs"].([]any)))
	}
	if response["has_more"] != true {
		t.Fatalf("expected has_more true, got %v", response["has_more"])
	}
}

func TestEnvironmentJobsTool_LargeLimitStillFitsTheResponseCap(t *testing.T) {
	store := NewEnvironmentJobStore(t.TempDir())
	seedEnvironmentJobs(t, store, 200)
	tool := newEnvironmentJobsTool(NewEnvironmentJobManager(nil, store))

	result, _ := tool.Execute(map[string]any{"limit": float64(1000)})
	response := decodeToolJSON(t, result)

	returnedCount := len(response["jobs"].([]any))
	if returnedCount == 0 || returnedCount >= 200 {
		t.Fatalf("expected a partial page that fits the cap, got %d jobs", returnedCount)
	}
	if response["count"].(float64) != float64(returnedCount) || response["has_more"] != true {
		t.Fatalf("count/has_more do not describe the trimmed page: %v", response)
	}
}

func TestEnvironmentReadJobTool_HugeLogStillReturnsValidJSON(t *testing.T) {
	store := NewEnvironmentJobStore(t.TempDir())
	job, createErr := store.CreateJob(EnvironmentJobCreateOptions{Command: "build", RequestedEnvironment: "native"})
	if createErr != nil {
		t.Fatalf("creating job: %v", createErr)
	}
	// Control characters expand six-fold when JSON-escaped, the worst case for size.
	if appendErr := store.AppendLog(job.JobID, strings.Repeat("\x01", 200*1024)+"LAST LINE"); appendErr != nil {
		t.Fatalf("appending log: %v", appendErr)
	}
	tool := newEnvironmentReadJobTool(NewEnvironmentJobManager(nil, store))

	result, _ := tool.Execute(map[string]any{"job_id": job.JobID, "max_log_bytes": float64(500 * 1024)})
	response := decodeToolJSON(t, result)

	if !strings.HasSuffix(response["log"].(string), "LAST LINE") {
		t.Fatal("expected the log tail to be kept")
	}
}
