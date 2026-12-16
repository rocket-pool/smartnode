// Package task defines the interface shared by the node daemon's periodic tasks.
package task

import (
	"time"

	"github.com/rocket-pool/smartnode/shared/services/state"
)

// Task is a duty the node daemon runs on every pass of its task loop. Each
// task package has a New(s *Services) Task, which returns nil when the task is
// disabled, by config or by the protocol version. Both only change when the
// daemon restarts.
type Task interface {
	// Run performs the task against the latest network state.
	Run(state *state.NetworkStateIndex) error

	// GetCooldown returns how long the task loop waits after running this task,
	// given the daemon's default.
	GetCooldown(defaultCooldown time.Duration) time.Duration
}

// Cooldown implements Task.GetCooldown. Embed it in a task struct.
type Cooldown struct {
	// Wait after Run; nil means the daemon's default
	Duration *time.Duration
}

// GetCooldown returns how long the task loop waits after running the task.
func (c Cooldown) GetCooldown(defaultCooldown time.Duration) time.Duration {
	if c.Duration == nil {
		return defaultCooldown
	}
	return *c.Duration
}
