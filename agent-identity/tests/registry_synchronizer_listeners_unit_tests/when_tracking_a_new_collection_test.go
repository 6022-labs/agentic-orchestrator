package registry_synchronizer_listeners_unit_tests

import (
	"context"
	"strings"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_common/abi"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_common/models"
	common_settings "github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_common/settings"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer_listeners"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/tests/common_tests"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/tests/registry_common_mocks/repositories_mocks"
	chain_metrics_mocks "github.com/6022-labs/agentic-orchestrator/agent-identity/tests/registry_synchronizer_listeners_mocks/metrics_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/tests/registry_synchronizer_mocks/services_mocks/interfaces_mocks"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenTrackingANewCollectionTestingSuite struct {
	sut *registry_synchronizer_listeners.AgentCollectionTransferListener

	chainEventMetricsMock     *chain_metrics_mocks.MockChainEventMetricsInterface
	agentCollectionRepository *repositories_mocks.MockAgentCollectionRepositoryInterface
	subscriptionProvider      *interfaces_mocks.MockAgentCollectionEventSubscriptionProviderInterface

	knownCollection common.Address
}

func WhenTrackingANewCollectionBeforeEach(t *testing.T) *WhenTrackingANewCollectionTestingSuite {
	mockController := gomock.NewController(t)

	chainEventMetricsMock := chain_metrics_mocks.NewMockChainEventMetricsInterface(mockController)
	agentCollectionRepository := repositories_mocks.NewMockAgentCollectionRepositoryInterface(mockController)
	subscriptionProvider := interfaces_mocks.NewMockAgentCollectionEventSubscriptionProviderInterface(mockController)

	return &WhenTrackingANewCollectionTestingSuite{
		sut: registry_synchronizer_listeners.NewAgentCollectionTransferListener(
			zap.NewNop(),
			chainEventMetricsMock,
			&common_settings.BlockchainSettings{ChainId: int64(testChainId)},
			agentCollectionRepository,
			interfaces_mocks.NewMockBlockEventsQueueInterface(mockController),
			interfaces_mocks.NewMockBlockFinalizerInterface(mockController),
			subscriptionProvider,
		),

		chainEventMetricsMock:     chainEventMetricsMock,
		agentCollectionRepository: agentCollectionRepository,
		subscriptionProvider:      subscriptionProvider,

		knownCollection: common_tests.RandomEthAddress(),
	}
}

func (s *WhenTrackingANewCollectionTestingSuite) expectSubscriptionMetrics() {
	s.chainEventMetricsMock.EXPECT().RecordSubscriptionOpened(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	s.chainEventMetricsMock.EXPECT().RecordSubscriptionClosed(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
}

// expectRuns expects each run to subscribe to the stored collection first.
func (s *WhenTrackingANewCollectionTestingSuite) expectRuns(times int) {
	s.expectSubscriptionMetrics()
	s.agentCollectionRepository.EXPECT().
		GetAll(gomock.Any()).
		Return([]*models.AgentCollection{{Address: strings.ToLower(s.knownCollection.Hex())}}, nil).
		Times(times)
	for range times {
		s.expectSubscription(newStubSubscription(), s.knownCollection)
	}
}

func (s *WhenTrackingANewCollectionTestingSuite) expectSubscription(
	subscription *stubSubscription,
	addresses ...common.Address,
) {
	s.subscriptionProvider.EXPECT().
		StartTransferSubscription(gomock.Any(), addresses).
		Return(make(<-chan *abi.AgentCollectionV1Transfer), subscription, nil).
		Times(1)
}

// stop waits for the goroutines of the listener.
func (s *WhenTrackingANewCollectionTestingSuite) stop(t *testing.T, ctx context.Context, cancel context.CancelFunc) {
	cancel()
	assert.NoError(t, s.sut.Listen(ctx))
}

func TestWhenTrackingANewCollection(t *testing.T) {
	t.Parallel()

	newCollection := common_tests.RandomEthAddress()

	t.Run("Given a previous run that tracked it and no stored collection", func(t *testing.T) {
		t.Parallel()

		t.Run("Should subscribe to it again", func(t *testing.T) {
			t.Parallel()

			suite := WhenTrackingANewCollectionBeforeEach(t)
			suite.expectSubscriptionMetrics()
			suite.agentCollectionRepository.EXPECT().GetAll(gomock.Any()).Return(nil, nil).Times(2)
			suite.expectSubscription(newStubSubscription(), newCollection)
			suite.expectSubscription(newStubSubscription(), newCollection)
			previousCtx, stopPreviousRun := context.WithCancel(context.Background())
			assert.NoError(t, suite.sut.SubscribeAll(previousCtx))
			assert.NoError(t, suite.sut.Subscribe(newCollection))
			suite.sut.OnBlockProcessed(previousCtx, 42)
			suite.stop(t, previousCtx, stopPreviousRun)
			ctx, cancel := context.WithCancel(context.Background())
			defer suite.stop(t, ctx, cancel)
			assert.NoError(t, suite.sut.SubscribeAll(ctx))
			assert.NoError(t, suite.sut.Subscribe(newCollection))

			suite.sut.OnBlockProcessed(ctx, 42)
		})
	})

	t.Run("Given a previous run that opened its subscription while stopping", func(t *testing.T) {
		t.Parallel()

		t.Run("Should close it when the next run subscribes", func(t *testing.T) {
			t.Parallel()

			suite := WhenTrackingANewCollectionBeforeEach(t)
			suite.expectRuns(2)
			previousCtx, stopPreviousRun := context.WithCancel(context.Background())
			assert.NoError(t, suite.sut.SubscribeAll(previousCtx))
			assert.NoError(t, suite.sut.Subscribe(newCollection))
			suite.stop(t, previousCtx, stopPreviousRun)
			lateSubscription := newStubSubscription()
			suite.expectSubscription(lateSubscription, suite.knownCollection, newCollection)
			suite.sut.OnBlockProcessed(previousCtx, 42)
			ctx, cancel := context.WithCancel(context.Background())
			defer suite.stop(t, ctx, cancel)

			assert.NoError(t, suite.sut.SubscribeAll(ctx))

			assert.True(t, lateSubscription.unsubscribed())
		})
	})
}
