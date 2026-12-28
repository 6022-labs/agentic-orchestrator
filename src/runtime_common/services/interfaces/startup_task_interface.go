package interfaces

import "context"

// StartupTaskInterface is work that must succeed before the runtime listens.
// A module that has some provides it into the "startup_tasks" dig group.
type StartupTaskInterface interface {
	Run(ctx context.Context) error
}
