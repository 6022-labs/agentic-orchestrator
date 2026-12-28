package agent_identity_listeners_unit_tests

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/models"
	agent_identity_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_listeners"
	runtime_common_settings "github.com/6022-labs/agentic-orchestrator/src/runtime_common/settings"
	chain_metrics_mocks "github.com/6022-labs/agentic-orchestrator/tests/agent_identity_listeners_mocks/metrics_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_identity_mocks/repositories_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_identity_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_identity_mocks/use_cases_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenListeningToTransferEventsTestingSuite struct {
	sut *agent_identity_listeners.AgentCollectionTransferListener

	agentCollectionRepository *repositories_mocks.MockAgentCollectionRepositoryInterface
	chainEventMetricsMock     *chain_metrics_mocks.MockChainEventMetricsInterface
	subscriptionProvider      *interfaces_mocks.MockAgentCollectionEventSubscriptionProviderInterface
	handleTransfer            *use_cases_mocks.MockHandleTransferInterface

	knownCollection common.Address
	events          chan *agent_identity_interfaces.TransferEvent
	subscription    *stubSubscription
}

func WhenListeningToTransferEventsBeforeEach(t *testing.T) *WhenListeningToTransferEventsTestingSuite {
	mockController := gomock.NewController(t)

	chainEventMetricsMock := chain_metrics_mocks.NewMockChainEventMetricsInterface(mockController)
	agentCollectionRepository := repositories_mocks.NewMockAgentCollectionRepositoryInterface(mockController)
	handleTransfer := use_cases_mocks.NewMockHandleTransferInterface(mockController)
	subscriptionProvider := interfaces_mocks.NewMockAgentCollectionEventSubscriptionProviderInterface(mockController)

	knownCollection := common_tests.RandomEthAddress()
	events := make(chan *agent_identity_interfaces.TransferEvent, 1)
	subscription := newStubSubscription()

	agentCollectionRepository.EXPECT().
		GetAll(gomock.Any()).
		Return([]*models.AgentCollection{{Address: strings.ToLower(knownCollection.Hex())}}, nil)

	subscriptionProvider.EXPECT().
		StartTransferSubscription(gomock.Any(), gomock.Any()).
		Return((<-chan *agent_identity_interfaces.TransferEvent)(events), subscription, nil)

	sut := agent_identity_listeners.NewAgentCollectionTransferListener(
		zap.NewNop(),
		chainEventMetricsMock,
		&runtime_common_settings.BlockchainSettings{ChainId: int64(testChainId)},
		agentCollectionRepository,
		handleTransfer,
		subscriptionProvider,
	)

	return &WhenListeningToTransferEventsTestingSuite{
		sut: sut,

		agentCollectionRepository: agentCollectionRepository,
		chainEventMetricsMock:     chainEventMetricsMock,
		subscriptionProvider:      subscriptionProvider,
		handleTransfer:            handleTransfer,

		knownCollection: knownCollection,
		events:          events,
		subscription:    subscription,
	}
}

func newTransferEvent(blockNumber uint64) *agent_identity_interfaces.TransferEvent {
	return &agent_identity_interfaces.TransferEvent{BlockNumber: blockNumber}
}

func TestWhenListeningToTransferEvents(t *testing.T) {
	t.Parallel()

	t.Run("Given the subscription is opened and then closed", func(t *testing.T) {
		t.Parallel()

		t.Run("Should leave no subscription counted as open", func(t *testing.T) {
			t.Parallel()

			suite := WhenListeningToTransferEventsBeforeEach(t)

			opened := make(chan struct{})
			closed := make(chan struct{})
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionOpened(gomock.Any(), "Transfer", testChainId).
				Do(func(context.Context, string, uint64) { close(opened) })
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionClosed(gomock.Any(), "Transfer", testChainId).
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

		t.Run("Should record it as handled", func(t *testing.T) {
			t.Parallel()

			suite := WhenListeningToTransferEventsBeforeEach(t)

			suite.chainEventMetricsMock.EXPECT().RecordSubscriptionOpened(gomock.Any(), "Transfer", testChainId)

			closed := make(chan struct{})
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionClosed(gomock.Any(), "Transfer", testChainId).
				Do(func(context.Context, string, uint64) { close(closed) })

			event := newTransferEvent(42)
			suite.handleTransfer.EXPECT().
				Handle(gomock.Any(), event).
				Return(nil)

			recorded := make(chan string, 1)
			suite.chainEventMetricsMock.EXPECT().
				RecordEvent(gomock.Any(), "Transfer", testChainId, gomock.Any(), gomock.Any()).
				Do(func(_ context.Context, _ string, _ uint64, outcome string, _ time.Duration) {
					recorded <- outcome
				})

			ctx, cancel := context.WithCancel(context.Background())
			assert.NoError(t, suite.sut.SubscribeAll(ctx))

			suite.events <- event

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
	})

	t.Run("Given handling the event fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should record it as failed", func(t *testing.T) {
			t.Parallel()

			suite := WhenListeningToTransferEventsBeforeEach(t)

			suite.chainEventMetricsMock.EXPECT().RecordSubscriptionOpened(gomock.Any(), "Transfer", testChainId)

			closed := make(chan struct{})
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionClosed(gomock.Any(), "Transfer", testChainId).
				Do(func(context.Context, string, uint64) { close(closed) })

			event := newTransferEvent(43)
			suite.handleTransfer.EXPECT().
				Handle(gomock.Any(), event).
				Return(assert.AnError)

			recorded := make(chan string, 1)
			suite.chainEventMetricsMock.EXPECT().
				RecordEvent(gomock.Any(), "Transfer", testChainId, gomock.Any(), gomock.Any()).
				Do(func(_ context.Context, _ string, _ uint64, outcome string, _ time.Duration) {
					recorded <- outcome
				})

			ctx, cancel := context.WithCancel(context.Background())
			assert.NoError(t, suite.sut.SubscribeAll(ctx))

			suite.events <- event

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

			suite := WhenListeningToTransferEventsBeforeEach(t)

			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionOpened(gomock.Any(), "Transfer", testChainId)
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionError(gomock.Any(), "Transfer", testChainId)
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionClosed(gomock.Any(), "Transfer", testChainId)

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

			suite := WhenListeningToTransferEventsBeforeEach(t)

			closed := make(chan struct{})
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionOpened(gomock.Any(), "Transfer", testChainId)
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionError(gomock.Any(), "Transfer", testChainId)
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionClosed(gomock.Any(), "Transfer", testChainId).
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
