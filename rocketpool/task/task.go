// Package task defines the interface shared by the node daemon's periodic tasks.
package task

import (
	"time"

	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/shared/services/state"
)

// Task is a duty the node daemon runs on every pass of its task loop.
type Task interface {
	// Init loads the services and settings the task needs. It is called once
	// on a zero-value task before the first Run.
	Init(c *cli.Command) error

	// Run performs the task against the latest network state.
	Run(state *state.NetworkStateIndex) error

	// GetCooldown returns how long the task loop waits after running this task.
	GetCooldown() time.Duration
}

// DefaultCooldown is the cooldown for tasks that don't set their own.
const DefaultCooldown = time.Second
