package main

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

// TestSyncForReadDoesNotWaitForSlowCloud: a stuck Things Cloud must not
// stall reads past readSyncWait, and reads that arrive during one sync join
// it instead of starting new ones.
func TestSyncForReadDoesNotWaitForSlowCloud(t *testing.T) {
	oldFn, oldWait := readSyncFn, readSyncWait
	defer func() { readSyncFn, readSyncWait = oldFn, oldWait }()

	release := make(chan struct{})
	var runs atomic.Int32
	readSyncFn = func() error {
		runs.Add(1)
		<-release
		return nil
	}
	readSyncWait = 50 * time.Millisecond

	start := time.Now()
	errs := make(chan error, 3)
	for i := 0; i < 3; i++ {
		go func() { errs <- syncForRead() }()
	}
	for i := 0; i < 3; i++ {
		if err := <-errs; err != nil {
			t.Fatalf("syncForRead: %v", err)
		}
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("reads waited %s for a stuck sync", elapsed)
	}
	if n := runs.Load(); n != 1 {
		t.Fatalf("expected 1 sync run, got %d", n)
	}
	close(release)

	// After the stuck run ends, the next read starts a new run and gets
	// its error when it fails fast.
	deadline := time.Now().Add(time.Second)
	for {
		readSyncMu.Lock()
		idle := readSyncCurrent == nil
		readSyncMu.Unlock()
		if idle || time.Now().After(deadline) {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	readSyncFn = func() error { return errors.New("boom") }
	if err := syncForRead(); err == nil || err.Error() != "boom" {
		t.Fatalf("expected the fast failure, got %v", err)
	}
}
