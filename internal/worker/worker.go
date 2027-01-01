package worker

import (
	"fmt"
	"time"
)

// StatsFunc is a function type that returns current requests count and keys count
type StatsFunc func() (requests int64, keys int)

// Worker runs a background loop that logs server stats on an interval
type Worker struct {
	interval time.Duration
	stats    StatsFunc
	stopCh   chan struct{}
	doneCh   chan struct{}
}

// New creates a new Worker
func New(interval time.Duration, stats StatsFunc) *Worker {
	return &Worker{
		interval: interval,
		stats:    stats,
		stopCh:   make(chan struct{}),
		doneCh:   make(chan struct{}),
	}
}

// Start runs the worker loop It should be called inside a goroutine
func (w *Worker) Start() {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	defer close(w.doneCh)

	for {
		select {
		case <-ticker.C:
			reqs, keys := w.stats()
			fmt.Printf("[worker] requests=%d keys=%d\n", reqs, keys)
		case <-w.stopCh:
			fmt.Println("[worker] stopped")
			return
		}
	}
}

// Stop signals the worker to exit and waits until it has finished cleanup.
func (w *Worker) Stop() {
	close(w.stopCh)
	<-w.doneCh
}

