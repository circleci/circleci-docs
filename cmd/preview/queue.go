package main

import (
	"context"
	"sync"
)

// queue runs one build at a time. Requests that arrive while a build is
// running collapse into a single follow-up build.
type queue struct {
	mu        sync.Mutex
	pending   bool
	pendingUI bool
	wake      chan struct{}
}

func newQueue() *queue {
	return &queue{wake: make(chan struct{}, 1)}
}

// request asks for a build. ui asks for the UI bundle to be rebuilt too.
func (q *queue) request(ui bool) {
	q.mu.Lock()
	q.pending = true
	q.pendingUI = q.pendingUI || ui
	q.mu.Unlock()

	select {
	case q.wake <- struct{}{}:
	default:
	}
}

// run processes build requests until ctx is cancelled. It calls onSuccess
// after each build that returns no error.
func (q *queue) run(ctx context.Context, build func(ctx context.Context, ui bool) error, onSuccess func()) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-q.wake:
		}

		q.mu.Lock()
		if !q.pending {
			q.mu.Unlock()
			continue
		}
		ui := q.pendingUI
		q.pending, q.pendingUI = false, false
		q.mu.Unlock()

		if err := build(ctx, ui); err == nil && ctx.Err() == nil {
			onSuccess()
		}
	}
}
