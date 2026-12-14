package main

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"
)

// fakeBuilds records each build and blocks it until the test releases it.
type fakeBuilds struct {
	mu      sync.Mutex
	calls   []bool
	release chan error
}

func newFakeBuilds() *fakeBuilds {
	return &fakeBuilds{release: make(chan error)}
}

func (f *fakeBuilds) build(ctx context.Context, ui bool) error {
	f.mu.Lock()
	f.calls = append(f.calls, ui)
	f.mu.Unlock()
	select {
	case err := <-f.release:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// builds returns the ui argument of each build so far.
func (f *fakeBuilds) builds() []bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]bool{}, f.calls...)
}

// startQueue runs a queue until the test ends. Call it inside synctest.Test.
func startQueue(t *testing.T, f *fakeBuilds, onSuccess func()) (*queue, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	q := newQueue()
	done := make(chan struct{})
	go func() {
		defer close(done)
		q.run(ctx, f.build, onSuccess)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	return q, cancel
}

func TestQueueCollapsesRequestsDuringABuild(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFakeBuilds()
		var successes atomic.Int32
		q, _ := startQueue(t, f, func() { successes.Add(1) })

		q.request(false)
		synctest.Wait()
		assert.Equal(t, len(f.builds()), 1)

		// Three saves while the first build runs.
		q.request(false)
		q.request(false)
		q.request(false)

		f.release <- nil
		synctest.Wait()
		assert.Equal(t, len(f.builds()), 2, "want exactly one follow-up build")

		f.release <- nil
		synctest.Wait()
		assert.Check(t, cmp.Len(f.builds(), 2))
		assert.Check(t, cmp.Equal(successes.Load(), int32(2)))
	})
}

func TestQueueKeepsUIRequest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFakeBuilds()
		q, _ := startQueue(t, f, func() {})

		q.request(false)
		synctest.Wait()

		// A UI change and a docs change during the build need one build
		// that includes the UI.
		q.request(true)
		q.request(false)
		f.release <- nil
		synctest.Wait()

		assert.Check(t, cmp.DeepEqual(f.builds(), []bool{false, true}))
		f.release <- nil
	})
}

func TestQueueReloadsOnlyAfterSuccess(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFakeBuilds()
		var successes atomic.Int32
		q, _ := startQueue(t, f, func() { successes.Add(1) })

		q.request(false)
		synctest.Wait()
		f.release <- errors.New("build failed")
		synctest.Wait()
		assert.Equal(t, successes.Load(), int32(0), "reloaded after a failed build")

		q.request(false)
		synctest.Wait()
		f.release <- nil
		synctest.Wait()
		assert.Check(t, cmp.Equal(successes.Load(), int32(1)))
	})
}

func TestQueueStopsRunningBuildOnCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFakeBuilds()
		var successes atomic.Int32
		q, cancel := startQueue(t, f, func() { successes.Add(1) })

		q.request(false)
		synctest.Wait()
		cancel()
		synctest.Wait()

		assert.Check(t, cmp.Equal(successes.Load(), int32(0)), "reloaded after a cancelled build")
	})
}
