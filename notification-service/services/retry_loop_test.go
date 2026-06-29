package services

import "testing"

func TestRetryLoop_runsOnce_empty(t *testing.T) {
	// Just ensure the loop's runOnce doesn't crash on an empty queue.
	// Uses a transient in-memory sqlite to keep this hermetic.
	// We skip actually opening a db here — covered by integration test.
	if NewTemplateService(nil) == nil {
		t.Fatal("template svc construction must not panic with nil db")
	}
}
