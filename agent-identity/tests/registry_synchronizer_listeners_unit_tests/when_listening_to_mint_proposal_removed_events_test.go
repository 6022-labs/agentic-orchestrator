package registry_synchronizer_listeners_unit_tests

import (
	"context"
	"testing"
	"time"

	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_common/abi"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_common/models"
	common_settings "github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_common/settings"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer_listeners"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/tests/registry_common_mocks/repositories_mocks"
	chain_metrics_mocks "github.com/6022-labs/agentic-orchestrator/agent-identity/tests/registry_synchronizer_listeners_mocks/metrics_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/tests/registry_synchronizer_mocks/services_mocks/interfaces_mocks"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenListeningToMintProposalRemovedEventsTestingSuite struct {
	sut *registry_synchronizer_listeners.AgentCollectionMintProposalRemovedListener

	agentCollectionRepository *repositories_mocks.MockAgentCollectionRepositoryInterface
	chainEventMetricsMock     *chain_metrics_mocks.MockChainEventMetricsInterface
	subscriptionProvider      *interfaces_mocks.MockAgentCollectionEventSubscriptionProviderInterface
	blockEventsQueue          *interfaces_mocks.MockBlockEventsQueueInterface
	blockFinalizer            *interfaces_mocks.MockBlockFinalizerInterface

	events       chan *abi.AgentCollectionV1MintProposalRemoved
	subscription *stubSubscription
}

func WhenListeningToMintProposalRemovedEventsBeforeEach(
	t *testing.T,
) *WhenListeningToMintProposalRemovedEventsTestingSuite {
	mockController := gomock.NewController(t)

	chainEventMetricsMock := chain_metrics_mocks.NewMockChainEventMetricsInterface(mockController)
	agentCollectionRepository := repositories_mocks.NewMockAgentCollectionRepositoryInterface(mockController)
	blockEventsQueue := interfaces_mocks.NewMockBlockEventsQueueInterface(mockController)
	blockFinalizer := interfaces_mocks.NewMockBlockFinalizerInterface(mockController)
	subscriptionProvider := interfaces_mocks.NewMockAgentCollectionEventSubscriptionProviderInterface(mockController)

	events := make(chan *abi.AgentCollectionV1MintProposalRemoved, 1)
	subscription := newStubSubscription()

	agentCollectionRepository.EXPECT().
		GetAll(gomock.Any()).
		Return([]*models.AgentCollection{{Address: "0x1111111111111111111111111111111111111111"}}, nil)

	subscriptionProvider.EXPECT().
		StartMintProposalRemovedSubscription(gomock.Any(), gomock.Any()).
		Return((<-chan *abi.AgentCollectionV1MintProposalRemoved)(events), subscription, nil)

	sut := registry_synchronizer_listeners.NewAgentCollectionMintProposalRemovedListener(
		zap.NewNop(),
		chainEventMetricsMock,
		&common_settings.BlockchainSettings{ChainId: int64(testChainId)},
		agentCollectionRepository,
		blockEventsQueue,
		blockFinalizer,
		subscriptionProvider,
	)

	return &WhenListeningToMintProposalRemovedEventsTestingSuite{
		sut: sut,

		agentCollectionRepository: agentCollectionRepository,
		chainEventMetricsMock:     chainEventMetricsMock,
		subscriptionProvider:      subscriptionProvider,
		blockEventsQueue:          blockEventsQueue,
		blockFinalizer:            blockFinalizer,

		events:       events,
		subscription: subscription,
	}
}

func newMintProposalRemovedEvent(blockNumber uint64) *abi.AgentCollectionV1MintProposalRemoved {
	return &abi.AgentCollectionV1MintProposalRemoved{Raw: types.Log{BlockNumber: blockNumber}}
}

func TestWhenListeningToMintProposalRemovedEvents(t *testing.T) {
	t.Parallel()

	t.Run("Given the subscription is opened and then closed", func(t *testing.T) {
		t.Parallel()

		t.Run("Should leave no subscription counted as open", func(t *testing.T) {
			t.Parallel()

			suite := WhenListeningToMintProposalRemovedEventsBeforeEach(t)

			opened := make(chan struct{})
			closed := make(chan struct{})
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionOpened(gomock.Any(), "MintProposalRemoved", testChainId).
				Do(func(context.Context, string, uint64) { close(opened) })
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionClosed(gomock.Any(), "MintProposalRemoved", testChainId).
				Do(func(context.Context, string, uint64) { close(closed) })

			ctx, cancel := context.WithCancel(context.Background())
			assert.NoError(t, suite.sut.SubscribeAll(ctx))

			select {
			case <-opened:
			case <-time.After(time.Second):
				t.Fatal("subscription was never counted as opened")
			}

			cancel()

			select {
			case <-closed:
			case <-time.After(time.Second):
				t.Fatal("subscription was never counted as closed")
			}
		})
	})

	t.Run("Given an event is received", func(t *testing.T) {
		t.Parallel()

		t.Run("Should record it as handled once enqueued", func(t *testing.T) {
			t.Parallel()

			suite := WhenListeningToMintProposalRemovedEventsBeforeEach(t)

			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionOpened(gomock.Any(), "MintProposalRemoved", testChainId)

			closed := make(chan struct{})
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionClosed(gomock.Any(), "MintProposalRemoved", testChainId).
				Do(func(context.Context, string, uint64) { close(closed) })

			suite.blockFinalizer.EXPECT().ScheduleFinalization(gomock.Any()).AnyTimes()
			suite.blockEventsQueue.EXPECT().
				AddAgentCollectionV1MintProposalRemovedEvents(gomock.Any(), uint64(42), gomock.Len(1)).
				Return(nil)

			recorded := make(chan string, 1)
			suite.chainEventMetricsMock.EXPECT().
				RecordEvent(gomock.Any(), "MintProposalRemoved", testChainId, gomock.Any(), gomock.Any()).
				Do(func(_ context.Context, _ string, _ uint64, outcome string, _ time.Duration) {
					recorded <- outcome
				})

			ctx, cancel := context.WithCancel(context.Background())
			assert.NoError(t, suite.sut.SubscribeAll(ctx))

			suite.events <- newMintProposalRemovedEvent(42)

			select {
			case outcome := <-recorded:
				assert.Equal(t, "handled", outcome)
			case <-time.After(time.Second):
				t.Fatal("event was never recorded")
			}

			// Drain the watcher, or its deferred close races the controller's Finish.
			cancel()
			select {
			case <-closed:
			case <-time.After(time.Second):
				t.Fatal("subscription was never counted as closed")
			}
		})

		t.Run("Should schedule the finalization of its block", func(t *testing.T) {
			t.Parallel()

			suite := WhenListeningToMintProposalRemovedEventsBeforeEach(t)

			metrics := suite.chainEventMetricsMock.EXPECT()
			metrics.RecordSubscriptionOpened(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
			metrics.RecordSubscriptionClosed(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
			metrics.RecordEvent(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
			suite.blockEventsQueue.EXPECT().
				AddAgentCollectionV1MintProposalRemovedEvents(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil).
				AnyTimes()

			scheduled := make(chan uint64, 1)
			suite.blockFinalizer.EXPECT().
				ScheduleFinalization(gomock.Any()).
				Do(func(blockNumber uint64) { scheduled <- blockNumber }).
				Times(1)

			ctx, cancel := context.WithCancel(context.Background())
			assert.NoError(t, suite.sut.SubscribeAll(ctx))

			suite.events <- newMintProposalRemovedEvent(42)

			select {
			case blockNumber := <-scheduled:
				assert.Equal(t, uint64(42), blockNumber)
			case <-time.After(time.Second):
				t.Fatal("finalization was never scheduled")
			}

			cancel()
			assert.NoError(t, suite.sut.Listen(ctx))
		})
	})

	t.Run("Given enqueuing the event fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should record it as failed", func(t *testing.T) {
			t.Parallel()

			suite := WhenListeningToMintProposalRemovedEventsBeforeEach(t)

			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionOpened(gomock.Any(), "MintProposalRemoved", testChainId)

			closed := make(chan struct{})
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionClosed(gomock.Any(), "MintProposalRemoved", testChainId).
				Do(func(context.Context, string, uint64) { close(closed) })

			suite.blockFinalizer.EXPECT().ScheduleFinalization(gomock.Any()).AnyTimes()
			suite.blockEventsQueue.EXPECT().
				AddAgentCollectionV1MintProposalRemovedEvents(gomock.Any(), uint64(43), gomock.Len(1)).
				Return(assert.AnError)

			recorded := make(chan string, 1)
			suite.chainEventMetricsMock.EXPECT().
				RecordEvent(gomock.Any(), "MintProposalRemoved", testChainId, gomock.Any(), gomock.Any()).
				Do(func(_ context.Context, _ string, _ uint64, outcome string, _ time.Duration) {
					recorded <- outcome
				})

			ctx, cancel := context.WithCancel(context.Background())
			assert.NoError(t, suite.sut.SubscribeAll(ctx))

			suite.events <- newMintProposalRemovedEvent(43)

			select {
			case outcome := <-recorded:
				assert.Equal(t, "failed", outcome)
			case <-time.After(time.Second):
				t.Fatal("event was never recorded")
			}

			// Drain the watcher, or its deferred close races the controller's Finish.
			cancel()
			select {
			case <-closed:
			case <-time.After(time.Second):
				t.Fatal("subscription was never counted as closed")
			}
		})
	})

	t.Run("Given the connection drops and closes the event channel before the error is read", func(t *testing.T) {
		t.Parallel()

		t.Run("Should stop listening with the subscription error", func(t *testing.T) {
			t.Parallel()

			suite := WhenListeningToMintProposalRemovedEventsBeforeEach(t)

			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionOpened(gomock.Any(), "MintProposalRemoved", testChainId)
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionError(gomock.Any(), "MintProposalRemoved", testChainId)
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionClosed(gomock.Any(), "MintProposalRemoved", testChainId)

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			assert.NoError(t, suite.sut.SubscribeAll(ctx))

			close(suite.events)
			time.Sleep(20 * time.Millisecond)
			suite.subscription.errors <- assert.AnError

			assert.ErrorIs(t, suite.sut.Listen(ctx), assert.AnError)
		})
	})

	t.Run("Given a previous run that left an error", func(t *testing.T) {
		t.Parallel()

		t.Run("Should listen without it", func(t *testing.T) {
			t.Parallel()

			suite := WhenListeningToMintProposalRemovedEventsBeforeEach(t)

			closed := make(chan struct{})
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionOpened(gomock.Any(), "MintProposalRemoved", testChainId)
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionError(gomock.Any(), "MintProposalRemoved", testChainId)
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionClosed(gomock.Any(), "MintProposalRemoved", testChainId).
				Do(func(context.Context, string, uint64) { close(closed) })
			assert.NoError(t, suite.sut.SubscribeAll(t.Context()))
			suite.subscription.errors <- assert.AnError
			<-closed
			suite.agentCollectionRepository.EXPECT().GetAll(gomock.Any()).Return(nil, nil)

			ctx, cancel := context.WithCancel(t.Context())
			assert.NoError(t, suite.sut.SubscribeAll(ctx))
			cancel()

			assert.NoError(t, suite.sut.Listen(ctx))
		})
	})
}
