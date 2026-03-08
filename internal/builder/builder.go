package builder

import (
	"context"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/ssrivarsha06/hotreload/internal/runner"
)

// Builder orchestrates build → run cycles.
type Builder struct {
	cmdStr      string
	runner      *runner.Runner
	logger      *slog.Logger
	mu          sync.Mutex
	cancelBuild context.CancelFunc
}

// New creates a Builder.
func New(cmdStr string, r *runner.Runner, logger *slog.Logger) *Builder {
	return &Builder{
		cmdStr: cmdStr,
		runner: r,
		logger: logger,
	}
}

// Run cancels any in-flight build, then starts a new build.
func (b *Builder) Run(ctx context.Context) {
	b.mu.Lock()
	if b.cancelBuild != nil {
		b.cancelBuild()
	}
	buildCtx, cancel := context.WithCancel(ctx)
	b.cancelBuild = cancel
	b.mu.Unlock()

	go func() {
		defer cancel()
		b.build(buildCtx)
	}()
}

func (b *Builder) build(ctx context.Context) {
	start := time.Now()
	b.logger.Info("building...", "cmd", b.cmdStr)

	args := parseCommand(b.cmdStr)
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			b.logger.Debug("build cancelled (superseded by newer change)")
			return
		}
		b.logger.Error("build failed", "error", err, "elapsed", time.Since(start).Round(time.Millisecond))
		return
	}

	b.logger.Info("build succeeded", "elapsed", time.Since(start).Round(time.Millisecond))
	b.runner.Start()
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
