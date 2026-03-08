package debounce

import (
	"sync"
	"time"
)

// DefaultDuration is how long to wait after the last event before firing.
const DefaultDuration = 150 * time.Millisecond

// Debouncer fires a callback after no new triggers arrive within the duration window.
type Debouncer struct {
	mu       sync.Mutex
	duration time.Duration
	callback func()
	timer    *time.Timer
}

// New creates a new Debouncer.
func New(d time.Duration, fn func()) *Debouncer {
	return &Debouncer{
		duration: d,
		callback: fn,
	}
}

// Trigger resets (or starts) the debounce timer.
func (d *Debouncer) Trigger() {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.timer != nil {
		d.timer.Stop()
	}
	d.timer = time.AfterFunc(d.duration, d.callback)
}

// Stop cancels any pending timer.
func (d *Debouncer) Stop() {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.timer != nil {
		d.timer.Stop()
		d.timer = nil
	}
}
