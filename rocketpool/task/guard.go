package task

import "sync/atomic"

// Guard keeps a task from starting a background job while the previous one is
// still running. The zero value is ready to use.
type Guard struct {
	running atomic.Bool
}

// TryStart marks the job as running. It returns false if it already was.
func (g *Guard) TryStart() bool {
	return g.running.CompareAndSwap(false, true)
}

// Running reports whether the job is running.
func (g *Guard) Running() bool {
	return g.running.Load()
}

// Go runs a job claimed with TryStart in the background, releasing the guard
// when it returns and passing any error to fail.
func (g *Guard) Go(job func() error, fail func(error)) {
	go func() {
		defer g.Done()
		if err := job(); err != nil {
			fail(err)
		}
	}()
}

// Done marks the job as finished. Calling it more than once is harmless.
func (g *Guard) Done() {
	g.running.Store(false)
}
