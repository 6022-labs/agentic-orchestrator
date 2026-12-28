package services_test

import (
	"context"
	"strings"

	"math/big"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services"
	agent_identity_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_identity_mocks/repositories_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/model_builders"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenHandlingMintProposalRemovedEventTestingSuite struct {
	agentRepositoryMock *repositories_mocks.MockAgentRepositoryInterface

	sut *services.MintProposalRemovedEventHandler
}

func WhenHandlingMintProposalRemovedEventBeforeEach(t *testing.T) *WhenHandlingMintProposalRemovedEventTestingSuite {
	mockController := gomock.NewController(t)

	agentRepositoryMock := repositories_mocks.NewMockAgentRepositoryInterface(mockController)

	sut := services.NewMintProposalRemovedEventHandler(
		zap.NewNop(),
		agentRepositoryMock,
	)

	return &WhenHandlingMintProposalRemovedEventTestingSuite{
		agentRepositoryMock: agentRepositoryMock,

		sut: sut,
	}
}

func TestWhenHandlingMintProposalRemovedEvent(t *testing.T) {
	t.Parallel()

	newEvent := func(collectionAddress common.Address, proposalID uint64) *agent_identity_interfaces.MintProposalRemovedEvent {
		return &agent_identity_interfaces.MintProposalRemovedEvent{
			Owner:             common_tests.RandomEthAddress(),
			ProposalId:        new(big.Int).SetUint64(proposalID),
			CollectionAddress: collectionAddress,
		}
	}

	t.Run("Given agent lookup fails with unexpected error", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingMintProposalRemovedEventTestingSuite) *agent_identity_interfaces.MintProposalRemovedEvent {
			collectionAddress := common_tests.RandomEthAddress()
			event := newEvent(collectionAddress, 1)
			suite.agentRepositoryMock.
				EXPECT().
				GetNotYetMintedByCollectionAddressAndProposalId(gomock.Any(), strings.ToLower(collectionAddress.Hex()), uint64(1)).
				Return(nil, assert.AnError)
			return event
		}

		t.Run("Should return repository error", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingMintProposalRemovedEventBeforeEach(t)
			event := initSuite(suite)

			err := suite.sut.Handle(context.Background(), event)

			assert.Equal(t, assert.AnError, err)
		})
	})

	t.Run("Given agent does not exists", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingMintProposalRemovedEventTestingSuite) *agent_identity_interfaces.MintProposalRemovedEvent {
			collectionAddress := common_tests.RandomEthAddress()
			event := newEvent(collectionAddress, 2)
			suite.agentRepositoryMock.
				EXPECT().
				GetNotYetMintedByCollectionAddressAndProposalId(gomock.Any(), strings.ToLower(collectionAddress.Hex()), uint64(2)).
				Return(nil, nil)
			return event
		}

		t.Run("Should treat the event as a no-op and not error", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingMintProposalRemovedEventBeforeEach(t)
			event := initSuite(suite)

			err := suite.sut.Handle(context.Background(), event)

			assert.NoError(t, err)
		})
	})

	t.Run("Given removing agent fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingMintProposalRemovedEventTestingSuite) *agent_identity_interfaces.MintProposalRemovedEvent {
			collectionAddress := common_tests.RandomEthAddress()
			event := newEvent(collectionAddress, 3)
			agent := model_builders.NewAgentBuilder().Build()

			suite.agentRepositoryMock.
				EXPECT().
				GetNotYetMintedByCollectionAddressAndProposalId(gomock.Any(), strings.ToLower(collectionAddress.Hex()), uint64(3)).
				Return(agent, nil)
			suite.agentRepositoryMock.
				EXPECT().
				Remove(gomock.Any(), agent).
				Return(assert.AnError)

			return event
		}

		t.Run("Should return wrapped remove error", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingMintProposalRemovedEventBeforeEach(t)
			event := initSuite(suite)

			err := suite.sut.Handle(context.Background(), event)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to remove agent from proposal")
		})
	})

	t.Run("Given event is valid", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingMintProposalRemovedEventTestingSuite) *agent_identity_interfaces.MintProposalRemovedEvent {
			collectionAddress := common_tests.RandomEthAddress()
			event := newEvent(collectionAddress, 4)
			agent := model_builders.NewAgentBuilder().Build()

			suite.agentRepositoryMock.
				EXPECT().
				GetNotYetMintedByCollectionAddressAndProposalId(gomock.Any(), strings.ToLower(collectionAddress.Hex()), uint64(4)).
				Return(agent, nil)
			suite.agentRepositoryMock.
				EXPECT().
				Remove(gomock.Any(), agent).
				Return(nil)

			return event
		}

		t.Run("Should remove matched agent", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingMintProposalRemovedEventBeforeEach(t)
			event := initSuite(suite)

			err := suite.sut.Handle(context.Background(), event)

			assert.NoError(t, err)
		})
	})
}
