// Tests that update checks reuse one GitHub answer for a while, so polling never hits the rate limit.
package updater

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// resetLatestReleaseCache clears the shared cache so each test starts cold.
func resetLatestReleaseCache() {
	latestReleaseCacheMu.Lock()
	latestReleaseCached = nil
	latestReleaseFetchedAt = latestReleaseFetchedAt.AddDate(-1, 0, 0)
	latestReleaseCacheMu.Unlock()
}

// TestFetchLatestReleaseCachedReusesAnswer proves repeated checks inside the
// cache window cost GitHub one request, not one per check.
func TestFetchLatestReleaseCachedReusesAnswer(t *testing.T) {
	resetLatestReleaseCache()
	var requestCount int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requestCount, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tag_name":"v9.9.9"}`))
	}))
	defer server.Close()

	for checkIndex := 0; checkIndex < 3; checkIndex++ {
		release, err := fetchLatestReleaseCached(server.URL)
		if err != nil {
			t.Fatalf("check %d failed: %v", checkIndex, err)
		}
		if release == nil || release.TagName != "v9.9.9" {
			t.Fatalf("check %d returned %+v, want tag v9.9.9", checkIndex, release)
		}
	}
	if got := atomic.LoadInt32(&requestCount); got != 1 {
		t.Fatalf("GitHub was asked %d times, want 1", got)
	}
}

// TestFetchLatestReleaseCachedDoesNotCacheErrors proves a failed check is
// retried on the next call instead of being remembered.
func TestFetchLatestReleaseCachedDoesNotCacheErrors(t *testing.T) {
	resetLatestReleaseCache()
	var requestCount int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requestCount, 1)
		w.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()

	for checkIndex := 0; checkIndex < 2; checkIndex++ {
		if _, err := fetchLatestReleaseCached(server.URL); err == nil {
			t.Fatalf("check %d: want an error for a 403", checkIndex)
		}
	}
	if got := atomic.LoadInt32(&requestCount); got != 2 {
		t.Fatalf("GitHub was asked %d times, want 2", got)
	}
}
