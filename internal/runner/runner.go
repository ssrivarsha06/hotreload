package runner

import (
	"context"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	gracefulTimeout = 3 * time.Second
	crashWindow     = 2 * time.Second
	crashBackoff    = 3 * time.Second
)

// Runner manages a single server process.
type Runner struct {
	cmdStr    string
	logger    *slog.Logger
	mu        sync.Mutex
	cmd       *exec.Cmd
	cancel    context.CancelFunc
	lastStart time.Time
	crashes   int
}

// New creates a new Runner for the given shell command string.
func New(cmdStr string, logger *slog.Logger) *Runner {
	return &Runner{
		cmdStr: cmdStr,
		logger: logger,
	}
}

// Start launches the server process, replacing any currently-running one.
func (r *Runner) Start() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.stopLocked()

	// Crash-loop guard
	if !r.lastStart.IsZero() {
		since := time.Since(r.lastStart)
		if since < crashWindow {
			r.crashes++
			backoff := crashBackoff * time.Duration(r.crashes)
			if backoff > 30*time.Second {
				backoff = 30 * time.Second
			}
			r.logger.Warn("process crashed quickly, backing off",
				"uptime", since.Round(time.Millisecond),
				"backoff", backoff,
			)
			r.mu.Unlock()
			time.Sleep(backoff)
			r.mu.Lock()
		} else {
			r.crashes = 0
		}
	}
	r.lastStart = time.Now()

	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel

	args := parseCommand(r.cmdStr)
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)

	// Real-time log streaming — no buffering
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// New process group so we can kill child processes too
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	r.cmd = cmd

	if err := cmd.Start(); err != nil {
		r.logger.Error("failed to start process", "cmd", r.cmdStr, "error", err)
		cancel()
		r.cmd = nil
		r.cancel = nil
		return
	}

	r.logger.Info("process started", "pid", cmd.Process.Pid, "cmd", r.cmdStr)

	go func(c *exec.Cmd, pid int) {
		err := c.Wait()
		if err != nil && ctx.Err() == nil {
			r.logger.Warn("process exited unexpectedly", "pid", pid, "error", err)
		}
	}(cmd, cmd.Process.Pid)
}

// Stop terminates the current process (if any).
func (r *Runner) Stop() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stopLocked()
}

// stopLocked must be called with r.mu held.
func (r *Runner) stopLocked() {
	if r.cmd == nil || r.cmd.Process == nil {
		return
	}

	pid := r.cmd.Process.Pid
	pgid := -pid

	r.logger.Info("stopping process", "pid", pid)

	if r.cancel != nil {
		r.cancel()
		r.cancel = nil
	}

	// SIGTERM first
	if err := syscall.Kill(pgid, syscall.SIGTERM); err != nil && err != syscall.ESRCH {
		r.logger.Debug("SIGTERM failed", "pgid", pgid, "error", err)
	}

	// Wait or SIGKILL
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = r.cmd.Wait()
	}()

	select {
	case <-done:
		r.logger.Debug("process exited after SIGTERM", "pid", pid)
	case <-time.After(gracefulTimeout):
		r.logger.Warn("sending SIGKILL", "pid", pid)
		if err := syscall.Kill(pgid, syscall.SIGKILL); err != nil && err != syscall.ESRCH {
			r.logger.Error("SIGKILL failed", "pgid", pgid, "error", err)
		}
		<-done
	}

	r.cmd = nil
}

func parseCommand(s string) []string {
	var args []string
	var current strings.Builder
	inQuote := false
	quoteChar := rune(0)

	for _, ch := range s {
		switch {
		case inQuote && ch == quoteChar:
			inQuote = false
		case !inQuote && (ch == '"' || ch == '\''):
			inQuote = true
			quoteChar = ch
		case !inQuote && ch == ' ':
			if current.Len() > 0 {
				args = append(args, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(ch)
		}
	}
	if current.Len() > 0 {
		args = append(args, current.String())
	}
	return args
}
