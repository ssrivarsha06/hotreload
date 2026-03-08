package runner_test

import (
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/ssrivarsha06/hotreload/internal/runner"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

func TestRunner_StartStop(t *testing.T) {
	r := runner.New("sleep 10", testLogger())
	r.Start()
	time.Sleep(100 * time.Millisecond)
	r.Stop()
}

func TestRunner_DoubleStop(t *testing.T) {
	r := runner.New("sleep 10", testLogger())
	r.Start()
	time.Sleep(100 * time.Millisecond)
	r.Stop()
	r.Stop() // must be safe
}

func TestRunner_RestartReplacesProcess(t *testing.T) {
	r := runner.New("sleep 10", testLogger())
	r.Start()
	time.Sleep(100 * time.Millisecond)
	r.Start() // kills first, starts second
	time.Sleep(100 * time.Millisecond)
	r.Stop()
}

func TestRunner_StopWithNoProcess(t *testing.T) {
	r := runner.New("sleep 10", testLogger())
	r.Stop() // never started — must not panic
}
