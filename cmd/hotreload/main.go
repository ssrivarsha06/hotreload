package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/ssrivarsha06/hotreload/internal/builder"
	"github.com/ssrivarsha06/hotreload/internal/debounce"
	"github.com/ssrivarsha06/hotreload/internal/filter"
	"github.com/ssrivarsha06/hotreload/internal/runner"
	"github.com/ssrivarsha06/hotreload/internal/watcher"
)

func main() {
	// --- CLI flags ---
	root := flag.String("root", ".", "Directory to watch for file changes")
	buildCmd := flag.String("build", "", "Command to build the project")
	execCmd := flag.String("exec", "", "Command to run the built server")
	flag.Parse()

	if *buildCmd == "" || *execCmd == "" {
		slog.Error("--build and --exec flags are required")
		flag.Usage()
		os.Exit(1)
	}

	// --- Structured logger ---
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	slog.SetDefault(logger)

	slog.Info("hotreload starting",
		"root", *root,
		"build", *buildCmd,
		"exec", *execCmd,
	)

	// --- Context for graceful shutdown ---
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle Ctrl+C / SIGTERM
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		slog.Info("received signal, shutting down", "signal", sig)
		cancel()
	}()

	// --- Components ---
	fileFilter := filter.New()
	proc := runner.New(*execCmd, logger)
	bld := builder.New(*buildCmd, proc, logger)
	debounceDuration := debounce.DefaultDuration

	// --- Watcher ---
	w, err := watcher.New(*root, fileFilter, logger)
	if err != nil {
		slog.Error("failed to create watcher", "error", err)
		os.Exit(1)
	}
	defer w.Close()

	// --- Trigger first build immediately on startup ---
	triggerCh := make(chan struct{}, 1)
	triggerCh <- struct{}{}

	// --- File change events -> debounced trigger ---
	changeCh := w.Changes()
	go func() {
		db := debounce.New(debounceDuration, func() {
			select {
			case triggerCh <- struct{}{}:
			default:
			}
		})
		defer db.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case path, ok := <-changeCh:
				if !ok {
					return
				}
				slog.Debug("file changed", "path", path)
				db.Trigger()
			}
		}
	}()

	// --- Main build/run loop ---
	for {
		select {
		case <-ctx.Done():
			slog.Info("shutting down")
			proc.Stop()
			return
		case <-triggerCh:
			bld.Run(ctx)
		}
	}
}
