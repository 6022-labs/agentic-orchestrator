package agent_identity_listeners_unit_tests

import (
	"context"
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
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenListeningToAgentAttributeUpdatedEventsTestingSuite struct {
	sut *agent_identity_listeners.AgentCollectionAgentAttributeUpdatedListener

	agentCollectionRepository   *repositories_mocks.MockAgentCollectionRepositoryInterface
	chainEventMetricsMock       *chain_metrics_mocks.MockChainEventMetricsInterface
	subscriptionProvider        *interfaces_mocks.MockAgentCollectionEventSubscriptionProviderInterface
	handleAgentAttributeUpdated *use_cases_mocks.MockHandleAgentAttributeUpdatedInterface

	events       chan *agent_identity_interfaces.AgentAttributeUpdatedEvent
	subscription *stubSubscription
}

func WhenListeningToAgentAttributeUpdatedEventsBeforeEach(
	t *testing.T,
) *WhenListeningToAgentAttributeUpdatedEventsTestingSuite {
	mockController := gomock.NewController(t)

	chainEventMetricsMock := chain_metrics_mocks.NewMockChainEventMetricsInterface(mockController)
	agentCollectionRepository := repositories_mocks.NewMockAgentCollectionRepositoryInterface(mockController)
	handleAgentAttributeUpdated := use_cases_mocks.NewMockHandleAgentAttributeUpdatedInterface(mockController)
	subscriptionProvider := interfaces_mocks.NewMockAgentCollectionEventSubscriptionProviderInterface(mockController)

	events := make(chan *agent_identity_interfaces.AgentAttributeUpdatedEvent, 1)
	subscription := newStubSubscription()

	agentCollectionRepository.EXPECT().
		GetAll(gomock.Any()).
		Return([]*models.AgentCollection{{Address: "0x1111111111111111111111111111111111111111"}}, nil)

	subscriptionProvider.EXPECT().
		StartAgentAttributeUpdatedSubscription(gomock.Any(), gomock.Any()).
		Return((<-chan *agent_identity_interfaces.AgentAttributeUpdatedEvent)(events), subscription, nil)

	sut := agent_identity_listeners.NewAgentCollectionAgentAttributeUpdatedListener(
		zap.NewNop(),
		chainEventMetricsMock,
		&runtime_common_settings.BlockchainSettings{ChainId: int64(testChainId)},
		agentCollectionRepository,
		handleAgentAttributeUpdated,
		subscriptionProvider,
	)

	return &WhenListeningToAgentAttributeUpdatedEventsTestingSuite{
		sut: sut,

		agentCollectionRepository:   agentCollectionRepository,
		chainEventMetricsMock:       chainEventMetricsMock,
		subscriptionProvider:        subscriptionProvider,
		handleAgentAttributeUpdated: handleAgentAttributeUpdated,

		events:       events,
		subscription: subscription,
	}
}

func newAgentAttributeUpdatedEvent(blockNumber uint64) *agent_identity_interfaces.AgentAttributeUpdatedEvent {
	return &agent_identity_interfaces.AgentAttributeUpdatedEvent{BlockNumber: blockNumber}
}

func TestWhenListeningToAgentAttributeUpdatedEvents(t *testing.T) {
	t.Parallel()

	t.Run("Given the subscription is opened and then closed", func(t *testing.T) {
		t.Parallel()

		t.Run("Should leave no subscription counted as open", func(t *testing.T) {
			t.Parallel()

			suite := WhenListeningToAgentAttributeUpdatedEventsBeforeEach(t)

			opened := make(chan struct{})
			closed := make(chan struct{})
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionOpened(gomock.Any(), "AgentAttributeUpdated", testChainId).
				Do(func(context.Context, string, uint64) { close(opened) })
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionClosed(gomock.Any(), "AgentAttributeUpdated", testChainId).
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

			suite := WhenListeningToAgentAttributeUpdatedEventsBeforeEach(t)

			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionOpened(gomock.Any(), "AgentAttributeUpdated", testChainId)

			closed := make(chan struct{})
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionClosed(gomock.Any(), "AgentAttributeUpdated", testChainId).
				Do(func(context.Context, string, uint64) { close(closed) })

			event := newAgentAttributeUpdatedEvent(42)
			suite.handleAgentAttributeUpdated.EXPECT().
				Handle(gomock.Any(), event).
				Return(nil)

			recorded := make(chan string, 1)
			suite.chainEventMetricsMock.EXPECT().
				RecordEvent(gomock.Any(), "AgentAttributeUpdated", testChainId, gomock.Any(), gomock.Any()).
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

			suite := WhenListeningToAgentAttributeUpdatedEventsBeforeEach(t)

			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionOpened(gomock.Any(), "AgentAttributeUpdated", testChainId)

			closed := make(chan struct{})
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionClosed(gomock.Any(), "AgentAttributeUpdated", testChainId).
				Do(func(context.Context, string, uint64) { close(closed) })

			event := newAgentAttributeUpdatedEvent(43)
			suite.handleAgentAttributeUpdated.EXPECT().
				Handle(gomock.Any(), event).
				Return(assert.AnError)

			recorded := make(chan string, 1)
			suite.chainEventMetricsMock.EXPECT().
				RecordEvent(gomock.Any(), "AgentAttributeUpdated", testChainId, gomock.Any(), gomock.Any()).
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

			suite := WhenListeningToAgentAttributeUpdatedEventsBeforeEach(t)

			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionOpened(gomock.Any(), "AgentAttributeUpdated", testChainId)
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionError(gomock.Any(), "AgentAttributeUpdated", testChainId)
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionClosed(gomock.Any(), "AgentAttributeUpdated", testChainId)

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

			suite := WhenListeningToAgentAttributeUpdatedEventsBeforeEach(t)

			closed := make(chan struct{})
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionOpened(gomock.Any(), "AgentAttributeUpdated", testChainId)
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionError(gomock.Any(), "AgentAttributeUpdated", testChainId)
			suite.chainEventMetricsMock.EXPECT().
				RecordSubscriptionClosed(gomock.Any(), "AgentAttributeUpdated", testChainId).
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
