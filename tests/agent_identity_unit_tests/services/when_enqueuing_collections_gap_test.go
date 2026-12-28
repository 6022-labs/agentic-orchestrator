package services_test

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenEnqueuingCollectionsGapTestingSuite struct {
	*WhenEnqueuingBlockEventsGapTestingSuite
}

func WhenEnqueuingCollectionsGapBeforeEach(t *testing.T) *WhenEnqueuingCollectionsGapTestingSuite {
	return &WhenEnqueuingCollectionsGapTestingSuite{WhenEnqueuingBlockEventsGapBeforeEach(t)}
}

func (suite *WhenEnqueuingCollectionsGapTestingSuite) expectHead(block uint64) {
	suite.mockBlockchainRequester.EXPECT().GetLatestBlockNumber(gomock.Any()).Return(&block, nil).Times(1)
}

func TestWhenEnqueuingCollectionsGap(t *testing.T) {
	t.Parallel()

	collectionAddresses := []common.Address{common_tests.RandomEthAddress()}

	t.Run("Given getting live block number fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenEnqueuingCollectionsGapTestingSuite) {
			suite.mockBlockchainRequester.EXPECT().
				GetLiveBlockNumber(gomock.Any()).
				Return(nil, assert.AnError).
				Times(1)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()
			suite := WhenEnqueuingCollectionsGapBeforeEach(t)
			initSuite(suite)

			err := suite.sut.EnqueueCollectionsGapSince(context.Background(), 105, collectionAddresses)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "error getting live block number")
		})
	})

	t.Run("Given getting latest block number fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenEnqueuingCollectionsGapTestingSuite) {
			suite.expectSubscribedHead(105)
			suite.mockBlockchainRequester.EXPECT().
				GetLatestBlockNumber(gomock.Any()).
				Return(nil, assert.AnError).
				Times(1)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()
			suite := WhenEnqueuingCollectionsGapBeforeEach(t)
			initSuite(suite)

			err := suite.sut.EnqueueCollectionsGapSince(context.Background(), 105, collectionAddresses)

			assert.ErrorIs(t, err, assert.AnError)
		})
	})

	t.Run("Given the context ends before the node reaches the first block", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenEnqueuingCollectionsGapTestingSuite) {
			suite.expectSubscribedHead(103)
			block := uint64(104)
			suite.mockBlockchainRequester.EXPECT().
				GetLatestBlockNumber(gomock.Any()).
				Return(&block, nil).
				MinTimes(11)
		}

		t.Run("Should return the context error", func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				suite := WhenEnqueuingCollectionsGapBeforeEach(t)
				initSuite(suite)

				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
				defer cancel()

				err := suite.sut.EnqueueCollectionsGapSince(ctx, 105, collectionAddresses)

				assert.ErrorIs(t, err, context.DeadlineExceeded)
			})
		})
	})

	t.Run("Given getting the collections events fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenEnqueuingCollectionsGapTestingSuite) {
			suite.expectSubscribedHead(106)
			suite.expectHead(106)
			suite.mockAgentCollectionBlockchainRequester.EXPECT().
				GetAgentCollectionV1MintedEvent(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, assert.AnError).
				Times(1)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()
			suite := WhenEnqueuingCollectionsGapBeforeEach(t)
			initSuite(suite)

			err := suite.sut.EnqueueCollectionsGapSince(context.Background(), 105, collectionAddresses)

			assert.ErrorIs(t, err, assert.AnError)
		})
	})

	t.Run("Given the node reaches the first block late", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenEnqueuingCollectionsGapTestingSuite) {
			suite.expectSubscribedHead(105)
			suite.expectHead(104)
			suite.expectHead(106)
			suite.expectNonMintedCollectionQueries(1)
			suite.mockSyncMetrics.EXPECT().RecordBackfilledBlocks(gomock.Any(), int64(0)).Times(1)
			suite.mockBlockFinalizer.EXPECT().ScheduleFinalization(uint64(106)).Times(1)
		}

		t.Run("Should query the collections from the first block", func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				suite := WhenEnqueuingCollectionsGapBeforeEach(t)
				initSuite(suite)
				suite.mockAgentCollectionBlockchainRequester.EXPECT().
					GetAgentCollectionV1MintedEvent(gomock.Any(), uint64(105), uint64(106), collectionAddresses).
					Return(nil, nil).
					Times(1)

				err := suite.sut.EnqueueCollectionsGapSince(context.Background(), 105, collectionAddresses)

				assert.NoError(t, err)
			})
		})
	})

	t.Run("Given the subscriptions are ahead of the node", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenEnqueuingCollectionsGapTestingSuite) {
			suite.expectSubscribedHead(107)
			suite.expectHead(105)
			suite.expectHead(107)
			suite.expectNonMintedCollectionQueries(1)
			suite.mockSyncMetrics.EXPECT().RecordBackfilledBlocks(gomock.Any(), int64(0)).Times(1)
			suite.mockBlockFinalizer.EXPECT().ScheduleFinalization(uint64(107)).Times(1)
		}

		t.Run("Should query the collections up to the live block", func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				suite := WhenEnqueuingCollectionsGapBeforeEach(t)
				initSuite(suite)
				suite.mockAgentCollectionBlockchainRequester.EXPECT().
					GetAgentCollectionV1MintedEvent(gomock.Any(), uint64(105), uint64(107), collectionAddresses).
					Return(nil, nil).
					Times(1)

				err := suite.sut.EnqueueCollectionsGapSince(context.Background(), 105, collectionAddresses)

				assert.NoError(t, err)
			})
		})
	})

	t.Run("Given a gap wider than one window", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenEnqueuingCollectionsGapTestingSuite) {
			suite.expectSubscribedHead(116)
			suite.expectHead(116)
			suite.expectNonMintedCollectionQueries(2)
			suite.mockSyncMetrics.EXPECT().RecordBackfilledBlocks(gomock.Any(), int64(0)).Times(2)
			suite.mockBlockFinalizer.EXPECT().ScheduleFinalization(uint64(116)).Times(1)
		}

		t.Run("Should query the collections in each window of at most the configured size", func(t *testing.T) {
			t.Parallel()
			suite := WhenEnqueuingCollectionsGapBeforeEach(t)
			initSuite(suite)
			minted := suite.mockAgentCollectionBlockchainRequester.EXPECT()
			gomock.InOrder(
				minted.GetAgentCollectionV1MintedEvent(gomock.Any(), uint64(105), uint64(114), collectionAddresses).
					Return(nil, nil).Times(1),
				minted.GetAgentCollectionV1MintedEvent(gomock.Any(), uint64(115), uint64(116), collectionAddresses).
					Return(nil, nil).Times(1),
			)

			err := suite.sut.EnqueueCollectionsGapSince(context.Background(), 105, collectionAddresses)

			assert.NoError(t, err)
		})
	})

	t.Run("Given the block events gap already covers the first blocks", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenEnqueuingCollectionsGapTestingSuite) {
			suite.expectHeadAndCheckpoint(109)
			suite.expectWindowsDequeued(109)
			suite.mockAgentCollectionRepository.EXPECT().GetAll(gomock.Any()).Return(nil, nil).Times(1)
			suite.mockAgentCollectionsManagerBlockchainRequester.EXPECT().
				GetAgentCollectionsManagerCollectionCreatedEvent(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, nil).
				Times(1)
			suite.mockAgentCollectionBlockchainRequester.EXPECT().
				GetAgentCollectionV1MintedEvent(gomock.Any(), uint64(100), uint64(109), gomock.Any()).
				Return(nil, nil).
				Times(1)
			suite.expectNonMintedCollectionQueries(2)
			suite.mockSyncMetrics.EXPECT().RecordBackfilledBlocks(gomock.Any(), int64(0)).Times(2)
			suite.mockBlockFinalizer.EXPECT().ScheduleFinalization(uint64(112)).Times(1)
		}

		t.Run("Should start right after it", func(t *testing.T) {
			t.Parallel()
			suite := WhenEnqueuingCollectionsGapBeforeEach(t)
			initSuite(suite)
			assert.NoError(t, suite.sut.EnqueueGapSinceCheckpoint(context.Background()))
			suite.expectSubscribedHead(112)
			suite.expectHead(112)
			suite.mockAgentCollectionBlockchainRequester.EXPECT().
				GetAgentCollectionV1MintedEvent(gomock.Any(), uint64(110), uint64(112), collectionAddresses).
				Return(nil, nil).
				Times(1)

			err := suite.sut.EnqueueCollectionsGapSince(context.Background(), 105, collectionAddresses)

			assert.NoError(t, err)
		})
	})

	t.Run("Given the block events gap already covers the current block", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenEnqueuingCollectionsGapTestingSuite) {
			suite.expectHeadAndCheckpoint(109)
			suite.expectWindowsDequeued(109)
			suite.mockAgentCollectionRepository.EXPECT().GetAll(gomock.Any()).Return(nil, nil).Times(1)
			suite.mockAgentCollectionsManagerBlockchainRequester.EXPECT().
				GetAgentCollectionsManagerCollectionCreatedEvent(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, nil).
				Times(1)
			suite.mockAgentCollectionBlockchainRequester.EXPECT().
				GetAgentCollectionV1MintedEvent(gomock.Any(), uint64(100), uint64(109), gomock.Any()).
				Return(nil, nil).
				Times(1)
			suite.expectNonMintedCollectionQueries(1)
			suite.mockSyncMetrics.EXPECT().RecordBackfilledBlocks(gomock.Any(), int64(0)).Times(1)
		}

		t.Run("Should not query the collections again", func(t *testing.T) {
			t.Parallel()
			suite := WhenEnqueuingCollectionsGapBeforeEach(t)
			initSuite(suite)
			assert.NoError(t, suite.sut.EnqueueGapSinceCheckpoint(context.Background()))
			suite.expectSubscribedHead(109)
			suite.expectHead(109)

			err := suite.sut.EnqueueCollectionsGapSince(context.Background(), 105, collectionAddresses)

			assert.NoError(t, err)
		})
	})

	t.Run("Given a previous run whose gap ended later than this one", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenEnqueuingCollectionsGapTestingSuite) {
			suite.expectHeadAndCheckpoint(109)
			suite.mockAgentCollectionRepository.EXPECT().GetAll(gomock.Any()).Return(nil, assert.AnError).Times(1)
			suite.expectHeadAndCheckpoint(99)
			suite.expectSubscribedHead(106)
			suite.expectHead(106)
			suite.expectNonMintedCollectionQueries(1)
			suite.mockSyncMetrics.EXPECT().RecordBackfilledBlocks(gomock.Any(), int64(0)).Times(2)
			suite.mockAgentCollectionBlockchainRequester.EXPECT().
				GetAgentCollectionV1MintedEvent(gomock.Any(), uint64(105), uint64(106), collectionAddresses).
				Return(nil, nil).
				Times(1)
			suite.mockBlockFinalizer.EXPECT().ScheduleFinalization(uint64(106)).Times(1)
		}

		t.Run("Should ignore the end of the previous gap", func(t *testing.T) {
			t.Parallel()
			suite := WhenEnqueuingCollectionsGapBeforeEach(t)
			initSuite(suite)
			assert.ErrorIs(t, suite.sut.EnqueueGapSinceCheckpoint(context.Background()), assert.AnError)
			assert.NoError(t, suite.sut.EnqueueGapSinceCheckpoint(context.Background()))

			err := suite.sut.EnqueueCollectionsGapSince(context.Background(), 105, collectionAddresses)

			assert.NoError(t, err)
		})
	})

	t.Run("Given a collection minted an agent in its creation block, still the current one", func(t *testing.T) {
		t.Parallel()

		minted := []*interfaces.MintedEvent{{BlockNumber: 105}}
		initSuite := func(suite *WhenEnqueuingCollectionsGapTestingSuite) {
			suite.expectSubscribedHead(105)
			suite.expectHead(105)
			suite.mockAgentCollectionBlockchainRequester.EXPECT().
				GetAgentCollectionV1MintedEvent(gomock.Any(), uint64(105), uint64(105), collectionAddresses).
				Return(minted, nil).
				Times(1)
			suite.expectNonMintedQueriesOf(uint64(105), uint64(105), collectionAddresses, 1)
			suite.mockSyncMetrics.EXPECT().RecordBackfilledBlocks(gomock.Any(), int64(1)).Times(1)

			queue := suite.mockBlockEventsQueue.EXPECT()
			queue.AddAgentCollectionsManagerCollectionCreatedEvents(gomock.Any(), uint64(105), gomock.Len(0)).
				Return(nil)
			queue.AddAgentCollectionV1TransferEvents(gomock.Any(), uint64(105), gomock.Len(0)).Return(nil)
			queue.AddAgentCollectionV1AgentImageUpdatedEvents(gomock.Any(), uint64(105), gomock.Len(0)).Return(nil)
			queue.AddAgentCollectionV1AgentImageRemovedEvents(gomock.Any(), uint64(105), gomock.Len(0)).Return(nil)
			queue.AddAgentCollectionV1AgentAttributeUpdatedEvents(gomock.Any(), uint64(105), gomock.Len(0)).Return(nil)
			queue.AddAgentCollectionV1AgentAddressAddedEvents(gomock.Any(), uint64(105), gomock.Len(0)).Return(nil)
			queue.AddAgentCollectionV1AgentAddressRemovedEvents(gomock.Any(), uint64(105), gomock.Len(0)).Return(nil)
			queue.AddAgentCollectionV1MintProposalCreatedEvents(gomock.Any(), uint64(105), gomock.Len(0)).Return(nil)
			queue.AddAgentCollectionV1MintProposalRemovedEvents(gomock.Any(), uint64(105), gomock.Len(0)).Return(nil)
		}

		t.Run("Should enqueue the mint at its block", func(t *testing.T) {
			t.Parallel()
			suite := WhenEnqueuingCollectionsGapBeforeEach(t)
			initSuite(suite)
			suite.mockBlockFinalizer.EXPECT().ScheduleFinalization(gomock.Any()).AnyTimes()
			suite.mockBlockEventsQueue.EXPECT().
				AddAgentCollectionV1MintedEvents(gomock.Any(), uint64(105), minted).
				Return(nil).
				Times(1)

			err := suite.sut.EnqueueCollectionsGapSince(context.Background(), 105, collectionAddresses)

			assert.NoError(t, err)
		})

		t.Run("Should schedule the finalization of its block once the mint is enqueued", func(t *testing.T) {
			t.Parallel()
			suite := WhenEnqueuingCollectionsGapBeforeEach(t)
			initSuite(suite)
			gomock.InOrder(
				suite.mockBlockEventsQueue.EXPECT().
					AddAgentCollectionV1MintedEvents(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(nil),
				suite.mockBlockFinalizer.EXPECT().ScheduleFinalization(uint64(105)).Times(1),
			)

			err := suite.sut.EnqueueCollectionsGapSince(context.Background(), 105, collectionAddresses)

			assert.NoError(t, err)
		})
	})
}
