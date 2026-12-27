package telegramhelper

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// TestFileCleanerStopTerminatesGoroutine verifies that a started file cleaner
// does not outlive its job: after Stop returns, the cleaning goroutine has
// exited. Crawl jobs previously started a cleaner and never stopped it, so
// every Telegram job leaked a goroutine for the life of the process.
func TestFileCleanerStopTerminatesGoroutine(t *testing.T) {
	baseDir := t.TempDir()

	before := runtime.NumGoroutine()

	cleaner := NewFileCleaner(
		baseDir,
		[]string{filepath.Join(".tdlib", "files", "videos")},
		1, // cleanup interval minutes (never fires during the test)
		1, // file age threshold minutes
	)

	if err := cleaner.Start(); err != nil {
		t.Fatalf("failed to start file cleaner: %v", err)
	}

	// A second Start on a running cleaner must be refused, not leak a second
	// goroutine.
	if err := cleaner.Start(); err == nil {
		t.Fatal("expected an error when starting an already running cleaner")
	}

	// Give the goroutine time to enter cleaningLoop, then stop it. Stop must
	// wait for the goroutine to exit before returning.
	time.Sleep(50 * time.Millisecond)
	cleaner.Stop()

	// After Stop the goroutine count must return to (at most) the baseline.
	// Poll briefly: other runtime goroutines may also be winding down.
	deadline := time.Now().Add(5 * time.Second)
	for runtime.NumGoroutine() > before {
		if time.Now().After(deadline) {
			t.Fatalf("cleaner goroutine outlived Stop: %d goroutines before start, %d after",
				before, runtime.NumGoroutine())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// TestFileCleanerStopIsIdempotent verifies that Stop is safe to call more than
// once and on a cleaner that was never started.
func TestFileCleanerStopIsIdempotent(t *testing.T) {
	cleaner := NewFileCleaner(t.TempDir(), nil, 1, 1)

	// Stopping a never-started cleaner must not panic or block.
	cleaner.Stop()

	if err := cleaner.Start(); err != nil {
		t.Fatalf("failed to start file cleaner: %v", err)
	}
	cleaner.Stop()
	cleaner.Stop() // second stop is a no-op
}

// TestFileCleanerCleansOldFiles verifies the cleaner still removes old files
// from conn_* folders, exercising the cleaning loop end to end.
func TestFileCleanerCleansOldFiles(t *testing.T) {
	baseDir := t.TempDir()
	connDir := filepath.Join(baseDir, "conn_1", ".tdlib", "files", "videos")
	if err := os.MkdirAll(connDir, 0o755); err != nil {
		t.Fatal(err)
	}
	oldFile := filepath.Join(connDir, "old.mp4")
	if err := os.WriteFile(oldFile, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Backdate the file past the age threshold.
	stale := time.Now().Add(-10 * time.Minute)
	if err := os.Chtimes(oldFile, stale, stale); err != nil {
		t.Fatal(err)
	}
	freshFile := filepath.Join(connDir, "fresh.mp4")
	if err := os.WriteFile(freshFile, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	cleaner := NewFileCleaner(baseDir, []string{".tdlib/files/videos"}, 60, 5)
	cleaner.cleanOldFiles()

	if _, err := os.Stat(oldFile); !os.IsNotExist(err) {
		t.Fatalf("expected old file to be removed, stat err: %v", err)
	}
	if _, err := os.Stat(freshFile); err != nil {
		t.Fatalf("expected fresh file to survive, stat err: %v", err)
	}
}
