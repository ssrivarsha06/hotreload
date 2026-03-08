package watcher_test

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ssrivarsha06/hotreload/internal/filter"
	"github.com/ssrivarsha06/hotreload/internal/watcher"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

func TestWatcher_DetectsFileWrite(t *testing.T) {
	dir := t.TempDir()

	filePath := filepath.Join(dir, "main.go")
	if err := os.WriteFile(filePath, []byte("package main"), 0644); err != nil {
		t.Fatal(err)
	}

	w, err := watcher.New(dir, filter.New(), testLogger())
	if err != nil {
		t.Fatalf("failed to create watcher: %v", err)
	}
	defer w.Close()

	time.Sleep(50 * time.Millisecond)
	if err := os.WriteFile(filePath, []byte("package main\n// changed"), 0644); err != nil {
		t.Fatal(err)
	}

	select {
	case got := <-w.Changes():
		if got != filePath {
			t.Errorf("got change for %q, want %q", got, filePath)
		}
	case <-time.After(3 * time.Second):
		t.Error("timed out waiting for file change event")
	}
}

func TestWatcher_IgnoresTempFiles(t *testing.T) {
	dir := t.TempDir()

	w, err := watcher.New(dir, filter.New(), testLogger())
	if err != nil {
		t.Fatalf("failed to create watcher: %v", err)
	}
	defer w.Close()

	swapPath := filepath.Join(dir, ".main.go.swp")
	time.Sleep(50 * time.Millisecond)
	if err := os.WriteFile(swapPath, []byte("swap"), 0644); err != nil {
		t.Fatal(err)
	}

	select {
	case path := <-w.Changes():
		t.Errorf("unexpected change event for %q", path)
	case <-time.After(500 * time.Millisecond):
		// Good — no event
	}
}

func TestWatcher_DetectsNewSubDirectory(t *testing.T) {
	dir := t.TempDir()

	w, err := watcher.New(dir, filter.New(), testLogger())
	if err != nil {
		t.Fatalf("failed to create watcher: %v", err)
	}
	defer w.Close()

	subDir := filepath.Join(dir, "internal")
	time.Sleep(50 * time.Millisecond)
	if err := os.Mkdir(subDir, 0755); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)

	filePath := filepath.Join(subDir, "foo.go")
	if err := os.WriteFile(filePath, []byte("package internal"), 0644); err != nil {
		t.Fatal(err)
	}

	select {
	case <-w.Changes():
		// Got an event — good
	case <-time.After(3 * time.Second):
		t.Error("timed out waiting for event in new subdirectory")
	}
}
