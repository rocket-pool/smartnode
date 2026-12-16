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

// Done marks the job as finished. Calling it more than once is harmless.
func (g *Guard) Done() {
	g.running.Store(false)
}
