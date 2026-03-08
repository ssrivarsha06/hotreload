package debounce_test

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/ssrivarsha06/hotreload/internal/debounce"
)

func TestDebounce_FiresOnce(t *testing.T) {
	var count atomic.Int64
	d := debounce.New(50*time.Millisecond, func() { count.Add(1) })
	defer d.Stop()

	for i := 0; i < 10; i++ {
		d.Trigger()
		time.Sleep(5 * time.Millisecond)
	}

	time.Sleep(200 * time.Millisecond)

	if got := count.Load(); got != 1 {
		t.Errorf("expected callback to fire exactly once, got %d", got)
	}
}

func TestDebounce_FiresAfterQuiet(t *testing.T) {
	var count atomic.Int64
	d := debounce.New(50*time.Millisecond, func() { count.Add(1) })
	defer d.Stop()

	d.Trigger()
	time.Sleep(200 * time.Millisecond)

	d.Trigger()
	time.Sleep(200 * time.Millisecond)

	if got := count.Load(); got != 2 {
		t.Errorf("expected 2 callbacks, got %d", got)
	}
}

func TestDebounce_StopPreventsCallback(t *testing.T) {
	var count atomic.Int64
	d := debounce.New(100*time.Millisecond, func() { count.Add(1) })

	d.Trigger()
	d.Stop()

	time.Sleep(200 * time.Millisecond)

	if got := count.Load(); got != 0 {
		t.Errorf("expected 0 callbacks after Stop, got %d", got)
	}
}
