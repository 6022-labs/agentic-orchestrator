package agent_identity_listeners_unit_tests

import (
	"context"
	"testing"

	agent_identity_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type WhenTrackingANewCollectionTestingSuite struct {
	*WhenListeningToTransferEventsTestingSuite
}

func WhenTrackingANewCollectionBeforeEach(t *testing.T) *WhenTrackingANewCollectionTestingSuite {
	suite := WhenListeningToTransferEventsBeforeEach(t)
	suite.chainEventMetricsMock.EXPECT().RecordSubscriptionOpened(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	suite.chainEventMetricsMock.EXPECT().RecordSubscriptionClosed(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	return &WhenTrackingANewCollectionTestingSuite{suite}
}

// stop waits for the goroutines of the listener.
func (s *WhenTrackingANewCollectionTestingSuite) stop(t *testing.T, ctx context.Context, cancel context.CancelFunc) {
	cancel()
	assert.NoError(t, s.sut.Listen(ctx))
}

func TestWhenTrackingANewCollection(t *testing.T) {
	t.Parallel()

	newCollection := common_tests.RandomEthAddress()

	t.Run("Given the new subscription cannot be opened", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenTrackingANewCollectionTestingSuite) {
			suite.subscriptionProvider.EXPECT().
				StartTransferSubscription(gomock.Any(), gomock.Len(2)).
				Return(nil, nil, assert.AnError).
				Times(1)
		}

		t.Run("Should stop listening with the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenTrackingANewCollectionBeforeEach(t)
			require.NoError(t, suite.sut.SubscribeAll(t.Context()))
			initSuite(suite)
			require.NoError(t, suite.sut.Subscribe(newCollection))

			suite.sut.OnBlockProcessed(t.Context(), 42)

			assert.ErrorIs(t, suite.sut.Listen(t.Context()), assert.AnError)
		})
	})

	t.Run("Given the new subscription opens", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenTrackingANewCollectionTestingSuite) {
			suite.subscriptionProvider.EXPECT().
				StartTransferSubscription(gomock.Any(), []common.Address{suite.knownCollection, newCollection}).
				Return(make(<-chan *agent_identity_interfaces.TransferEvent), newStubSubscription(), nil).
				Times(1)
		}

		t.Run("Should keep the previous one until the next block", func(t *testing.T) {
			t.Parallel()

			suite := WhenTrackingANewCollectionBeforeEach(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer suite.stop(t, ctx, cancel)
			require.NoError(t, suite.sut.SubscribeAll(ctx))
			initSuite(suite)
			require.NoError(t, suite.sut.Subscribe(newCollection))

			suite.sut.OnBlockProcessed(ctx, 42)

			assert.False(t, suite.subscription.unsubscribed())
		})

		t.Run("Should close the previous one at the next block", func(t *testing.T) {
			t.Parallel()

			suite := WhenTrackingANewCollectionBeforeEach(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer suite.stop(t, ctx, cancel)
			require.NoError(t, suite.sut.SubscribeAll(ctx))
			initSuite(suite)
			require.NoError(t, suite.sut.Subscribe(newCollection))
			suite.sut.OnBlockProcessed(ctx, 42)

			suite.sut.OnBlockProcessed(ctx, 43)

			assert.True(t, suite.subscription.unsubscribed())
		})
	})

	t.Run("Given a previous run that tracked it and no stored collection", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenTrackingANewCollectionTestingSuite) {
			suite.agentCollectionRepository.EXPECT().GetAll(gomock.Any()).Return(nil, nil)
			suite.subscriptionProvider.EXPECT().
				StartTransferSubscription(gomock.Any(), []common.Address{newCollection}).
				Return(make(<-chan *agent_identity_interfaces.TransferEvent), newStubSubscription(), nil).
				Times(1)
		}

		t.Run("Should subscribe to it again", func(t *testing.T) {
			t.Parallel()

			suite := WhenTrackingANewCollectionBeforeEach(t)
			previousCtx, stopPreviousRun := context.WithCancel(context.Background())
			require.NoError(t, suite.sut.SubscribeAll(previousCtx))
			require.NoError(t, suite.sut.Subscribe(newCollection))
			suite.stop(t, previousCtx, stopPreviousRun)
			initSuite(suite)
			ctx, cancel := context.WithCancel(context.Background())
			defer suite.stop(t, ctx, cancel)
			require.NoError(t, suite.sut.SubscribeAll(ctx))
			require.NoError(t, suite.sut.Subscribe(newCollection))

			suite.sut.OnBlockProcessed(ctx, 42)
		})
	})

	t.Run("Given a previous run that opened its subscription while stopping", func(t *testing.T) {
		t.Parallel()

		t.Run("Should close it when the next run subscribes", func(t *testing.T) {
			t.Parallel()

			suite := WhenTrackingANewCollectionBeforeEach(t)
			previousCtx, stopPreviousRun := context.WithCancel(context.Background())
			require.NoError(t, suite.sut.SubscribeAll(previousCtx))
			require.NoError(t, suite.sut.Subscribe(newCollection))
			suite.stop(t, previousCtx, stopPreviousRun)
			lateSubscription := newStubSubscription()
			suite.subscriptionProvider.EXPECT().
				StartTransferSubscription(gomock.Any(), gomock.Len(2)).
				Return(make(<-chan *agent_identity_interfaces.TransferEvent), lateSubscription, nil)
			suite.sut.OnBlockProcessed(previousCtx, 42)
			suite.agentCollectionRepository.EXPECT().GetAll(gomock.Any()).Return(nil, nil)

			require.NoError(t, suite.sut.SubscribeAll(t.Context()))

			assert.True(t, lateSubscription.unsubscribed())
		})
	})
}
