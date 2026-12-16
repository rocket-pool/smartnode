// Package task defines the interface shared by the node daemon's periodic tasks.
package task

import (
	"time"

	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/shared/services/state"
)

// Task is a duty the node daemon runs on every pass of its task loop.
type Task interface {
	// Init sets up anything the task needs beyond its Services, which the
	// daemon has already set. It is called once, before the first Run. Most
	// tasks need nothing and return nil.
	Init(c *cli.Command) error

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

// Disabler is implemented by tasks that can be turned off, by config or by the
// protocol version. The daemon asks once, after Init, and leaves disabled tasks
// out of its loop. Both only change when the daemon restarts.
type Disabler interface {
	Disabled() bool
}

// IsDisabled reports whether t is a Disabler that is disabled.
func IsDisabled(t Task) bool {
	d, ok := t.(Disabler)
	return ok && d.Disabled()
}
