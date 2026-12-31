package interfaces

import (
	"context"
	"errors"
)

var ErrBlockEventsDequeueDaemonRunning = errors.New("the block events dequeue daemon is already running")

type BlockEventsDequeueDaemonInterface interface {
	// Start processes queued block events in the background until Stop, then can be called again.
	// It fails with ErrBlockEventsDequeueDaemonRunning when Stop was not called since the last Start.
	Start(ctx context.Context) error
	// Stop cancels the block in progress and waits for it to return.
	Stop()
	// Failed yields the error that ended the last started daemon; a Stop yields nothing.
	Failed() <-chan error
}
