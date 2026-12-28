package agent_identity_listeners_unit_tests

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_listeners"
	"github.com/6022-labs/agentic-orchestrator/src/common/recovery"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_identity_listeners_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_identity_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

const whenRunningTheSynchronizerWait = 5 * time.Second

type WhenRunningTheSynchronizerTestingSuite struct {
	eventListener            *agent_identity_listeners_mocks.MockEventListenerInterface
	otherEventListener       *agent_identity_listeners_mocks.MockEventListenerInterface
	blockEventsQueue         *interfaces_mocks.MockBlockEventsQueueInterface
	blockFinalizer           *interfaces_mocks.MockBlockFinalizerInterface
	blockEventsGapEnqueuer   *interfaces_mocks.MockBlockEventsGapEnqueuerInterface
	blockEventsDequeueDaemon *interfaces_mocks.MockBlockEventsDequeueDaemonInterface

	sut *agent_identity_listeners.Synchronizer
}

func WhenRunningTheSynchronizerBeforeEach(t *testing.T) *WhenRunningTheSynchronizerTestingSuite {
	mockController := gomock.NewController(t)

	eventListener := agent_identity_listeners_mocks.NewMockEventListenerInterface(mockController)
	otherEventListener := agent_identity_listeners_mocks.NewMockEventListenerInterface(mockController)
	blockEventsQueue := interfaces_mocks.NewMockBlockEventsQueueInterface(mockController)
	blockFinalizer := interfaces_mocks.NewMockBlockFinalizerInterface(mockController)
	blockEventsGapEnqueuer := interfaces_mocks.NewMockBlockEventsGapEnqueuerInterface(mockController)
	blockEventsDequeueDaemon := interfaces_mocks.NewMockBlockEventsDequeueDaemonInterface(mockController)

	sut := agent_identity_listeners.NewSynchronizer(agent_identity_listeners.SynchronizerParams{
		Logger:                   zap.NewNop(),
		PanicRecoverer:           recovery.NewPanicRecoverer(zap.NewNop()),
		BlockFinalizer:           blockFinalizer,
		EventListeners:           []agent_identity_listeners.EventListenerInterface{eventListener, otherEventListener},
		BlockEventsQueue:         blockEventsQueue,
		BlockEventsGapEnqueuer:   blockEventsGapEnqueuer,
		BlockEventsDequeueDaemon: blockEventsDequeueDaemon,
	})

	return &WhenRunningTheSynchronizerTestingSuite{
		eventListener:            eventListener,
		otherEventListener:       otherEventListener,
		blockEventsQueue:         blockEventsQueue,
		blockFinalizer:           blockFinalizer,
		blockEventsGapEnqueuer:   blockEventsGapEnqueuer,
		blockEventsDequeueDaemon: blockEventsDequeueDaemon,
		sut:                      sut,
	}
}

// listenUntilCancelled makes Listen block until its context ends, like a healthy listener.
func listenUntilCancelled(eventListener *agent_identity_listeners_mocks.MockEventListenerInterface) {
	eventListener.EXPECT().Listen(gomock.Any()).DoAndReturn(func(ctx context.Context) error {
		<-ctx.Done()
		return nil
	})
}

// runSynchronizer returns what Run returns, failing the test when it does not return in time.
func runSynchronizer(t *testing.T, ctx context.Context, suite *WhenRunningTheSynchronizerTestingSuite) error {
	result := make(chan error, 1)
	go func() { result <- suite.sut.Run(ctx) }()

	select {
	case err := <-result:
		return err
	case <-time.After(whenRunningTheSynchronizerWait):
		t.Fatal("Run did not return")
		return nil
	}
}

func TestWhenRunningTheSynchronizer(t *testing.T) {
	t.Parallel()

	t.Run("Given a listener fails to subscribe", func(t *testing.T) {
		t.Parallel()

		subscribeErr := errors.New("subscribe failed")

		initSuite := func(t *testing.T) *WhenRunningTheSynchronizerTestingSuite {
			suite := WhenRunningTheSynchronizerBeforeEach(t)
			suite.blockEventsQueue.EXPECT().Reset(gomock.Any())
			suite.blockFinalizer.EXPECT().Stop()
			suite.eventListener.EXPECT().SubscribeAll(gomock.Any()).Return(subscribeErr)
			return suite
		}

		t.Run("Should return the subscription error", func(t *testing.T) {
			t.Parallel()

			suite := initSuite(t)

			err := runSynchronizer(t, context.Background(), suite)

			assert.ErrorIs(t, err, subscribeErr)
		})
	})

	t.Run("Given any listener stops with an error", func(t *testing.T) {
		t.Parallel()

		listenErr := errors.New("listen failed")

		initSuite := func(t *testing.T) *WhenRunningTheSynchronizerTestingSuite {
			suite := WhenRunningTheSynchronizerBeforeEach(t)
			suite.blockEventsQueue.EXPECT().Reset(gomock.Any())
			suite.blockFinalizer.EXPECT().Stop()
			suite.eventListener.EXPECT().SubscribeAll(gomock.Any()).Return(nil)
			listenUntilCancelled(suite.eventListener)
			suite.otherEventListener.EXPECT().SubscribeAll(gomock.Any()).Return(nil)
			suite.otherEventListener.EXPECT().Listen(gomock.Any()).Return(listenErr)
			suite.blockEventsGapEnqueuer.EXPECT().EnqueueGapSinceCheckpoint(gomock.Any()).Return(nil).AnyTimes()
			suite.blockFinalizer.EXPECT().Start().AnyTimes()
			suite.blockEventsDequeueDaemon.EXPECT().Start(gomock.Any()).Return(nil).AnyTimes()
			suite.blockEventsDequeueDaemon.EXPECT().Stop().AnyTimes()
			suite.blockEventsDequeueDaemon.EXPECT().Failed().Return(make(chan error)).AnyTimes()
			return suite
		}

		t.Run("Should return the listen error", func(t *testing.T) {
			t.Parallel()

			suite := initSuite(t)

			err := runSynchronizer(t, context.Background(), suite)

			assert.ErrorIs(t, err, listenErr)
		})
	})

	t.Run("Given a listener panics", func(t *testing.T) {
		t.Parallel()

		initSuite := func(t *testing.T) *WhenRunningTheSynchronizerTestingSuite {
			suite := WhenRunningTheSynchronizerBeforeEach(t)
			suite.blockEventsQueue.EXPECT().Reset(gomock.Any())
			suite.blockFinalizer.EXPECT().Stop()
			suite.eventListener.EXPECT().SubscribeAll(gomock.Any()).Return(nil)
			listenUntilCancelled(suite.eventListener)
			suite.otherEventListener.EXPECT().SubscribeAll(gomock.Any()).Return(nil)
			suite.otherEventListener.EXPECT().Listen(gomock.Any()).Do(func(context.Context) { panic("boom") })
			suite.blockEventsGapEnqueuer.EXPECT().EnqueueGapSinceCheckpoint(gomock.Any()).Return(nil).AnyTimes()
			suite.blockFinalizer.EXPECT().Start().AnyTimes()
			suite.blockEventsDequeueDaemon.EXPECT().Start(gomock.Any()).Return(nil).AnyTimes()
			suite.blockEventsDequeueDaemon.EXPECT().Stop().AnyTimes()
			suite.blockEventsDequeueDaemon.EXPECT().Failed().Return(make(chan error)).AnyTimes()
			return suite
		}

		t.Run("Should return the panic as an error", func(t *testing.T) {
			t.Parallel()

			suite := initSuite(t)

			err := runSynchronizer(t, context.Background(), suite)

			assert.ErrorContains(t, err, "boom")
		})
	})

	t.Run("Given the dequeue daemon is already running", func(t *testing.T) {
		t.Parallel()

		initSuite := func(t *testing.T) *WhenRunningTheSynchronizerTestingSuite {
			suite := WhenRunningTheSynchronizerBeforeEach(t)
			suite.blockEventsQueue.EXPECT().Reset(gomock.Any())
			suite.blockFinalizer.EXPECT().Stop()
			suite.eventListener.EXPECT().SubscribeAll(gomock.Any()).Return(nil)
			suite.otherEventListener.EXPECT().SubscribeAll(gomock.Any()).Return(nil)
			listenUntilCancelled(suite.eventListener)
			listenUntilCancelled(suite.otherEventListener)
			suite.blockEventsDequeueDaemon.EXPECT().
				Start(gomock.Any()).
				Return(interfaces.ErrBlockEventsDequeueDaemonRunning)
			return suite
		}

		t.Run("Should return the already running error", func(t *testing.T) {
			t.Parallel()

			suite := initSuite(t)

			err := runSynchronizer(t, context.Background(), suite)

			assert.ErrorIs(t, err, interfaces.ErrBlockEventsDequeueDaemonRunning)
		})
	})

	t.Run("Given the block gap cannot be enqueued", func(t *testing.T) {
		t.Parallel()

		enqueueErr := errors.New("enqueue failed")

		initSuite := func(t *testing.T) *WhenRunningTheSynchronizerTestingSuite {
			suite := WhenRunningTheSynchronizerBeforeEach(t)
			suite.blockEventsQueue.EXPECT().Reset(gomock.Any())
			suite.blockFinalizer.EXPECT().Stop()
			suite.eventListener.EXPECT().SubscribeAll(gomock.Any()).Return(nil)
			suite.otherEventListener.EXPECT().SubscribeAll(gomock.Any()).Return(nil)
			listenUntilCancelled(suite.eventListener)
			listenUntilCancelled(suite.otherEventListener)
			suite.blockEventsDequeueDaemon.EXPECT().Start(gomock.Any()).Return(nil)
			suite.blockEventsDequeueDaemon.EXPECT().Stop()
			suite.blockEventsDequeueDaemon.EXPECT().Failed().Return(make(chan error)).AnyTimes()
			suite.blockEventsGapEnqueuer.EXPECT().EnqueueGapSinceCheckpoint(gomock.Any()).Return(enqueueErr)
			return suite
		}

		t.Run("Should return the enqueue error", func(t *testing.T) {
			t.Parallel()

			suite := initSuite(t)

			err := runSynchronizer(t, context.Background(), suite)

			assert.ErrorIs(t, err, enqueueErr)
		})
	})

	t.Run("Given the dequeue daemon fails", func(t *testing.T) {
		t.Parallel()

		daemonErr := errors.New("daemon failed")

		initSuite := func(t *testing.T) *WhenRunningTheSynchronizerTestingSuite {
			suite := WhenRunningTheSynchronizerBeforeEach(t)
			suite.blockEventsQueue.EXPECT().Reset(gomock.Any())
			suite.blockFinalizer.EXPECT().Stop()
			suite.eventListener.EXPECT().SubscribeAll(gomock.Any()).Return(nil)
			suite.otherEventListener.EXPECT().SubscribeAll(gomock.Any()).Return(nil)
			listenUntilCancelled(suite.eventListener)
			listenUntilCancelled(suite.otherEventListener)
			suite.blockEventsGapEnqueuer.EXPECT().EnqueueGapSinceCheckpoint(gomock.Any()).Return(nil)
			suite.blockFinalizer.EXPECT().Start()

			failed := make(chan error, 1)
			failed <- daemonErr
			suite.blockEventsDequeueDaemon.EXPECT().Start(gomock.Any()).Return(nil)
			suite.blockEventsDequeueDaemon.EXPECT().Stop()
			suite.blockEventsDequeueDaemon.EXPECT().Failed().Return((<-chan error)(failed)).AnyTimes()
			return suite
		}

		t.Run("Should return the daemon error", func(t *testing.T) {
			t.Parallel()

			suite := initSuite(t)

			err := runSynchronizer(t, context.Background(), suite)

			assert.ErrorIs(t, err, daemonErr)
		})
	})

	t.Run("Given the context ends", func(t *testing.T) {
		t.Parallel()

		initSuite := func(t *testing.T) *WhenRunningTheSynchronizerTestingSuite {
			suite := WhenRunningTheSynchronizerBeforeEach(t)
			gomock.InOrder(
				suite.blockEventsQueue.EXPECT().Reset(gomock.Any()),
				suite.eventListener.EXPECT().SubscribeAll(gomock.Any()).Return(nil),
				suite.otherEventListener.EXPECT().SubscribeAll(gomock.Any()).Return(nil),
				suite.blockEventsDequeueDaemon.EXPECT().Start(gomock.Any()).Return(nil),
				suite.blockEventsGapEnqueuer.EXPECT().EnqueueGapSinceCheckpoint(gomock.Any()).Return(nil),
				suite.blockFinalizer.EXPECT().Start(),
				suite.blockEventsDequeueDaemon.EXPECT().Stop(),
				suite.blockFinalizer.EXPECT().Stop(),
			)
			listenUntilCancelled(suite.eventListener)
			listenUntilCancelled(suite.otherEventListener)
			suite.blockEventsDequeueDaemon.EXPECT().Failed().Return(make(chan error)).AnyTimes()
			return suite
		}

		t.Run("Should have started the finalizer only after the gap", func(t *testing.T) {
			t.Parallel()

			suite := initSuite(t)
			ctx, cancel := context.WithCancel(context.Background())
			time.AfterFunc(200*time.Millisecond, cancel)

			err := runSynchronizer(t, ctx, suite)

			assert.NoError(t, err)
		})
	})

	t.Run("Given a previous run failed", func(t *testing.T) {
		t.Parallel()

		initSuite := func(t *testing.T) *WhenRunningTheSynchronizerTestingSuite {
			suite := WhenRunningTheSynchronizerBeforeEach(t)
			suite.blockEventsQueue.EXPECT().Reset(gomock.Any()).Times(2)
			suite.blockFinalizer.EXPECT().Stop().Times(2)
			gomock.InOrder(
				suite.eventListener.EXPECT().SubscribeAll(gomock.Any()).Return(assert.AnError),
				suite.eventListener.EXPECT().SubscribeAll(gomock.Any()).Return(nil),
			)
			suite.otherEventListener.EXPECT().SubscribeAll(gomock.Any()).Return(nil)
			listenUntilCancelled(suite.eventListener)
			listenUntilCancelled(suite.otherEventListener)
			suite.blockEventsDequeueDaemon.EXPECT().Start(gomock.Any()).Return(nil)
			suite.blockEventsDequeueDaemon.EXPECT().Stop()
			suite.blockEventsDequeueDaemon.EXPECT().Failed().Return(make(chan error)).AnyTimes()
			suite.blockEventsGapEnqueuer.EXPECT().EnqueueGapSinceCheckpoint(gomock.Any()).Return(nil)
			return suite
		}

		t.Run("Should catch up and follow the chain again", func(t *testing.T) {
			t.Parallel()

			suite := initSuite(t)
			ctx, cancel := context.WithCancel(context.Background())
			suite.blockFinalizer.EXPECT().Start().Do(cancel)
			assert.ErrorIs(t, runSynchronizer(t, ctx, suite), assert.AnError)

			err := runSynchronizer(t, ctx, suite)

			assert.NoError(t, err)
		})
	})
}
