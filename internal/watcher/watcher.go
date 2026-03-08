package watcher

import (
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sync"

	"github.com/fsnotify/fsnotify"
	"github.com/ssrivarsha06/hotreload/internal/filter"
)

// Watcher watches a directory tree and emits the paths of changed files.
type Watcher struct {
	fw      *fsnotify.Watcher
	filter  *filter.Filter
	logger  *slog.Logger
	changes chan string
	mu      sync.Mutex
	watched map[string]struct{}
	done    chan struct{}
}

// New creates and starts a Watcher rooted at root.
func New(root string, f *filter.Filter, logger *slog.Logger) (*Watcher, error) {
	fw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	w := &Watcher{
		fw:      fw,
		filter:  f,
		logger:  logger,
		changes: make(chan string, 64),
		watched: make(map[string]struct{}),
		done:    make(chan struct{}),
	}

	if err := w.addTree(root); err != nil {
		fw.Close()
		return nil, err
	}

	go w.loop()
	return w, nil
}

// Changes returns a channel that emits file paths when they change.
func (w *Watcher) Changes() <-chan string {
	return w.changes
}

// Close stops the watcher.
func (w *Watcher) Close() {
	w.fw.Close()
	<-w.done
}

func (w *Watcher) addTree(dir string) error {
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			w.logger.Warn("walk error", "path", path, "error", err)
			return nil
		}
		if d.IsDir() {
			if !w.filter.ShouldWatchDir(path) {
				return filepath.SkipDir
			}
			w.addDir(path)
		}
		return nil
	})
}

func (w *Watcher) addDir(dir string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if _, ok := w.watched[dir]; ok {
		return
	}
	if err := w.fw.Add(dir); err != nil {
		w.logger.Warn("could not watch directory", "dir", dir, "error", err)
		return
	}
	w.watched[dir] = struct{}{}
	w.logger.Debug("watching directory", "dir", dir)
}

func (w *Watcher) removeDir(dir string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if _, ok := w.watched[dir]; !ok {
		return
	}
	_ = w.fw.Remove(dir)
	delete(w.watched, dir)
	w.logger.Debug("stopped watching directory", "dir", dir)
}

func (w *Watcher) loop() {
	defer close(w.done)
	defer close(w.changes)

	for {
		select {
		case event, ok := <-w.fw.Events:
			if !ok {
				return
			}
			w.handleEvent(event)

		case err, ok := <-w.fw.Errors:
			if !ok {
				return
			}
			w.logger.Warn("fsnotify error", "error", err)
		}
	}
}

func (w *Watcher) handleEvent(event fsnotify.Event) {
	path := event.Name

	if event.Has(fsnotify.Create) {
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			if w.filter.ShouldWatchDir(path) {
				if err := w.addTree(path); err != nil {
					w.logger.Warn("could not add new directory tree", "path", path, "error", err)
				}
			}
			return
		}
	}

	if event.Has(fsnotify.Remove) || event.Has(fsnotify.Rename) {
		w.removeDir(path)
	}

	if !w.filter.ShouldTrigger(path) {
		return
	}

	if event.Has(fsnotify.Write) || event.Has(fsnotify.Create) ||
		event.Has(fsnotify.Remove) || event.Has(fsnotify.Rename) {
		select {
		case w.changes <- path:
		default:
		}
	}
}
