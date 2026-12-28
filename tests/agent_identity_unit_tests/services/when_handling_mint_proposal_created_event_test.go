package services_test

import (
	"context"

	"math/big"
	"strings"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services"
	agent_identity_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_identity_mocks/repositories_mocks"
	agent_identity_interfaces_mocks "github.com/6022-labs/agentic-orchestrator/tests/agent_identity_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/model_builders"
	runtime_common_mocks "github.com/6022-labs/agentic-orchestrator/tests/runtime_common_mocks/services_mocks/interfaces_mocks"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenHandlingMintProposalCreatedEventTestingSuite struct {
	agentRepositoryMock                *repositories_mocks.MockAgentRepositoryInterface
	agentAddressRepositoryMock         *repositories_mocks.MockAgentAddressRepositoryInterface
	agentCollectionRepositoryMock      *repositories_mocks.MockAgentCollectionRepositoryInterface
	agentCollectionRequesterMock       *agent_identity_interfaces_mocks.MockAgentCollectionBlockchainRequesterInterface
	decentralizedDomainNameBuilderMock *agent_identity_interfaces_mocks.MockDecentralizedDomainNameBuilderInterface

	sut *services.MintProposalCreatedEventHandler

	mockUnitOfWorkFactory *runtime_common_mocks.MockUnitOfWorkFactoryInterface
	mockUnitOfWork        *runtime_common_mocks.MockUnitOfWorkInterface
	unitOfWorkCtx         context.Context
}

func WhenHandlingMintProposalCreatedEventBeforeEach(t *testing.T) *WhenHandlingMintProposalCreatedEventTestingSuite {
	mockController := gomock.NewController(t)

	agentRepositoryMock := repositories_mocks.NewMockAgentRepositoryInterface(mockController)
	agentAddressRepositoryMock := repositories_mocks.NewMockAgentAddressRepositoryInterface(mockController)
	agentCollectionRepositoryMock := repositories_mocks.NewMockAgentCollectionRepositoryInterface(mockController)
	agentCollectionRequesterMock := agent_identity_interfaces_mocks.NewMockAgentCollectionBlockchainRequesterInterface(
		mockController,
	)
	decentralizedDomainNameBuilderMock := agent_identity_interfaces_mocks.NewMockDecentralizedDomainNameBuilderInterface(
		mockController,
	)

	mockUnitOfWorkFactory := runtime_common_mocks.NewMockUnitOfWorkFactoryInterface(mockController)
	mockUnitOfWork := runtime_common_mocks.NewMockUnitOfWorkInterface(mockController)
	unitOfWorkCtx := context.WithValue(context.Background(), unitOfWorkCtxKey{}, true)
	mockUnitOfWork.EXPECT().Context().Return(unitOfWorkCtx).AnyTimes()

	sut := services.NewMintProposalCreatedEventHandler(
		agentRepositoryMock,
		agentAddressRepositoryMock,
		agentCollectionRepositoryMock,
		agentCollectionRequesterMock,
		decentralizedDomainNameBuilderMock,
		mockUnitOfWorkFactory,
	)

	return &WhenHandlingMintProposalCreatedEventTestingSuite{
		agentRepositoryMock:                agentRepositoryMock,
		agentAddressRepositoryMock:         agentAddressRepositoryMock,
		agentCollectionRepositoryMock:      agentCollectionRepositoryMock,
		agentCollectionRequesterMock:       agentCollectionRequesterMock,
		decentralizedDomainNameBuilderMock: decentralizedDomainNameBuilderMock,

		sut: sut,

		mockUnitOfWorkFactory: mockUnitOfWorkFactory,
		mockUnitOfWork:        mockUnitOfWork,
		unitOfWorkCtx:         unitOfWorkCtx,
	}
}

func TestWhenHandlingMintProposalCreatedEvent(t *testing.T) {
	t.Parallel()

	// Proposals carry a btc entry first and checksummed evm values: handlers must skip
	// non-evm entries and lowercase evm ones.
	newMintProposal := func(proposalID uint64, wallets []common.Address) *agent_identity_interfaces.MintProposal {
		addresses := []agent_identity_interfaces.AgentAddress{{AddressType: "btc", Value: "bc1qexampleonly"}}
		for _, wallet := range wallets {
			addresses = append(
				addresses,
				agent_identity_interfaces.AgentAddress{AddressType: "evm", Value: wallet.Hex()},
			)
		}
		return &agent_identity_interfaces.MintProposal{
			Id:        new(big.Int).SetUint64(proposalID),
			Name:      "TestAgent",
			Owner:     common_tests.RandomEthAddress(),
			Creator:   common_tests.RandomEthAddress(),
			Addresses: addresses,
			Images:    []agent_identity_interfaces.KeyValue{{Key: "avatar", Value: "ipfs://test"}},
			Attributes: []agent_identity_interfaces.KeyValue{
				{Key: "role", Value: "expert"},
				{Key: "bio", Value: "test bio"},
			},
		}
	}

	newEvent := func(collectionAddress common.Address, proposalID uint64, blockNumber uint64) *agent_identity_interfaces.MintProposalCreatedEvent {
		return &agent_identity_interfaces.MintProposalCreatedEvent{
			From:              common_tests.RandomEthAddress(),
			ProposalId:        new(big.Int).SetUint64(proposalID),
			CollectionAddress: collectionAddress,
			BlockNumber:       blockNumber,
		}
	}

	t.Run("Given retrieving mint proposal fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingMintProposalCreatedEventTestingSuite) *agent_identity_interfaces.MintProposalCreatedEvent {
			collectionAddress := common_tests.RandomEthAddress()
			event := newEvent(collectionAddress, 1, 100)
			suite.agentCollectionRequesterMock.
				EXPECT().
				GetMintProposal(gomock.Any(), collectionAddress, gomock.Any(), uint64(100)).
				Return(nil, assert.AnError)

			return event
		}

		t.Run("Should return wrapped requester error", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingMintProposalCreatedEventBeforeEach(t)
			event := initSuite(suite)

			err := suite.sut.Handle(context.Background(), event)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to get mint proposal")
		})
	})

	t.Run("Given proposal carries only unknown address types", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingMintProposalCreatedEventTestingSuite) *agent_identity_interfaces.MintProposalCreatedEvent {
			collectionAddress := common_tests.RandomEthAddress()
			event := newEvent(collectionAddress, 2, 200)
			proposal := newMintProposal(2, []common.Address{})
			proposal.Addresses = []agent_identity_interfaces.AgentAddress{
				{AddressType: "solana", Value: "unknown-type-value"},
			}
			suite.agentCollectionRequesterMock.
				EXPECT().
				GetMintProposal(gomock.Any(), collectionAddress, gomock.Any(), uint64(200)).
				Return(proposal, nil)

			return event
		}

		t.Run("Should return validation error", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingMintProposalCreatedEventBeforeEach(t)
			event := initSuite(suite)

			err := suite.sut.Handle(context.Background(), event)

			assert.ErrorContains(t, err, "no known agent address found")
		})
	})

	t.Run("Given agent lookup fails with unexpected error", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingMintProposalCreatedEventTestingSuite) *agent_identity_interfaces.MintProposalCreatedEvent {
			collectionAddress := common_tests.RandomEthAddress()
			agentWallet := common_tests.RandomEthAddress()
			event := newEvent(collectionAddress, 3, 300)
			proposal := newMintProposal(3, []common.Address{agentWallet})
			suite.agentCollectionRequesterMock.
				EXPECT().
				GetMintProposal(gomock.Any(), collectionAddress, gomock.Any(), uint64(300)).
				Return(proposal, nil)
			suite.agentAddressRepositoryMock.
				EXPECT().
				GetByTypeAndAddress(gomock.Any(), enums.AddressTypeEvm, strings.ToLower(agentWallet.Hex())).
				Return(nil, assert.AnError)

			return event
		}

		t.Run("Should return wrapped repository error", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingMintProposalCreatedEventBeforeEach(t)
			event := initSuite(suite)

			err := suite.sut.Handle(context.Background(), event)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to get agent")
		})
	})

	t.Run("Given lookup of already-minted agent fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingMintProposalCreatedEventTestingSuite) *agent_identity_interfaces.MintProposalCreatedEvent {
			collectionAddress := common_tests.RandomEthAddress()
			agentWallet := common_tests.RandomEthAddress()
			event := newEvent(collectionAddress, 9, 900)
			proposal := newMintProposal(9, []common.Address{agentWallet})

			suite.agentCollectionRequesterMock.
				EXPECT().
				GetMintProposal(gomock.Any(), collectionAddress, gomock.Any(), uint64(900)).
				Return(proposal, nil)
			suite.agentAddressRepositoryMock.
				EXPECT().
				GetByTypeAndAddress(gomock.Any(), enums.AddressTypeEvm, strings.ToLower(agentWallet.Hex())).
				Return(model_builders.NewAgentAddressBuilder().Build(), nil)
			suite.agentRepositoryMock.
				EXPECT().
				GetById(gomock.Any(), gomock.Any()).
				Return(nil, assert.AnError)

			return event
		}

		t.Run("Should return wrapped repository error", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingMintProposalCreatedEventBeforeEach(t)
			event := initSuite(suite)

			err := suite.sut.Handle(context.Background(), event)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to get agent by address")
		})
	})

	t.Run("Given agent already exists and is already minted", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingMintProposalCreatedEventTestingSuite) *agent_identity_interfaces.MintProposalCreatedEvent {
			collectionAddress := common_tests.RandomEthAddress()
			agentWallet := common_tests.RandomEthAddress()
			event := newEvent(collectionAddress, 8, 800)
			proposal := newMintProposal(8, []common.Address{agentWallet})
			tokenId := uint64(42)
			mintedAgent := model_builders.NewAgentBuilder().
				WithCollectionAddress(strings.ToLower(collectionAddress.Hex())).
				WithCollectionTokenId(&tokenId).
				WithProposalId(nil).
				Build()

			suite.agentCollectionRequesterMock.
				EXPECT().
				GetMintProposal(gomock.Any(), collectionAddress, gomock.Any(), uint64(800)).
				Return(proposal, nil)
			suite.agentAddressRepositoryMock.
				EXPECT().
				GetByTypeAndAddress(gomock.Any(), enums.AddressTypeEvm, strings.ToLower(agentWallet.Hex())).
				Return(model_builders.NewAgentAddressBuilder().WithAgentId(mintedAgent.ID).Build(), nil)
			suite.agentRepositoryMock.
				EXPECT().
				GetById(gomock.Any(), mintedAgent.ID).
				Return(mintedAgent, nil)

			return event
		}

		t.Run("Should treat the event as a no-op and not error", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingMintProposalCreatedEventBeforeEach(t)
			event := initSuite(suite)

			err := suite.sut.Handle(context.Background(), event)

			assert.NoError(t, err)
		})
	})

	t.Run("Given the unit of work fails to start", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingMintProposalCreatedEventTestingSuite) *agent_identity_interfaces.MintProposalCreatedEvent {
			collectionAddress := common_tests.RandomEthAddress()
			agentWallet := common_tests.RandomEthAddress()
			agent := model_builders.NewAgentBuilder().
				WithCollectionAddress(strings.ToLower(collectionAddress.Hex())).
				WithCollectionTokenId(nil).
				Build()
			event := newEvent(collectionAddress, 6, 600)
			proposal := newMintProposal(6, []common.Address{agentWallet})
			suite.agentCollectionRequesterMock.
				EXPECT().
				GetMintProposal(gomock.Any(), collectionAddress, gomock.Any(), uint64(600)).
				Return(proposal, nil)
			suite.agentAddressRepositoryMock.
				EXPECT().
				GetByTypeAndAddress(gomock.Any(), enums.AddressTypeEvm, strings.ToLower(agentWallet.Hex())).
				Return(model_builders.NewAgentAddressBuilder().WithAgentId(agent.ID).Build(), nil)
			suite.agentRepositoryMock.
				EXPECT().
				GetById(gomock.Any(), agent.ID).
				Return(agent, nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(nil, assert.AnError).Times(1)

			return event
		}

		t.Run("Should return the error without saving the agent", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingMintProposalCreatedEventBeforeEach(t)
			event := initSuite(suite)

			err := suite.sut.Handle(context.Background(), event)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to start the unit of work")
		})
	})

	t.Run("Given saving agent fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingMintProposalCreatedEventTestingSuite) *agent_identity_interfaces.MintProposalCreatedEvent {
			collectionAddress := common_tests.RandomEthAddress()
			agentWallet := common_tests.RandomEthAddress()
			agent := model_builders.NewAgentBuilder().
				WithCollectionAddress(strings.ToLower(collectionAddress.Hex())).
				WithCollectionTokenId(nil).
				Build()
			event := newEvent(collectionAddress, 6, 600)
			proposal := newMintProposal(6, []common.Address{agentWallet})
			suite.agentCollectionRequesterMock.
				EXPECT().
				GetMintProposal(gomock.Any(), collectionAddress, gomock.Any(), uint64(600)).
				Return(proposal, nil)
			suite.agentAddressRepositoryMock.
				EXPECT().
				GetByTypeAndAddress(gomock.Any(), enums.AddressTypeEvm, strings.ToLower(agentWallet.Hex())).
				Return(model_builders.NewAgentAddressBuilder().WithAgentId(agent.ID).Build(), nil)
			suite.agentRepositoryMock.
				EXPECT().
				GetById(gomock.Any(), agent.ID).
				Return(agent, nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.agentRepositoryMock.
				EXPECT().
				Save(suite.unitOfWorkCtx, agent).
				Return(nil, assert.AnError)

			return event
		}

		t.Run("Should return wrapped save error", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingMintProposalCreatedEventBeforeEach(t)
			event := initSuite(suite)

			err := suite.sut.Handle(context.Background(), event)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to save agent")
		})
	})

	t.Run("Given saving the agent addresses fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingMintProposalCreatedEventTestingSuite) *agent_identity_interfaces.MintProposalCreatedEvent {
			collectionAddress := common_tests.RandomEthAddress()
			agentWallet := common_tests.RandomEthAddress()
			agent := model_builders.NewAgentBuilder().
				WithCollectionAddress(strings.ToLower(collectionAddress.Hex())).
				WithCollectionTokenId(nil).
				Build()
			event := newEvent(collectionAddress, 6, 600)
			proposal := newMintProposal(6, []common.Address{agentWallet})
			suite.agentCollectionRequesterMock.
				EXPECT().
				GetMintProposal(gomock.Any(), collectionAddress, gomock.Any(), uint64(600)).
				Return(proposal, nil)
			suite.agentAddressRepositoryMock.
				EXPECT().
				GetByTypeAndAddress(gomock.Any(), enums.AddressTypeEvm, strings.ToLower(agentWallet.Hex())).
				Return(model_builders.NewAgentAddressBuilder().WithAgentId(agent.ID).Build(), nil)
			suite.agentRepositoryMock.
				EXPECT().
				GetById(gomock.Any(), agent.ID).
				Return(agent, nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.agentRepositoryMock.
				EXPECT().
				Save(suite.unitOfWorkCtx, agent).
				Return(agent, nil)
			suite.agentAddressRepositoryMock.
				EXPECT().
				ReplaceAllForAgent(suite.unitOfWorkCtx, agent.ID, gomock.Any()).
				Return(assert.AnError)

			return event
		}

		t.Run("Should roll back and return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingMintProposalCreatedEventBeforeEach(t)
			event := initSuite(suite)

			err := suite.sut.Handle(context.Background(), event)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to save agent addresses")
		})
	})

	t.Run("Given the unit of work fails to commit", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingMintProposalCreatedEventTestingSuite) *agent_identity_interfaces.MintProposalCreatedEvent {
			collectionAddress := common_tests.RandomEthAddress()
			agentWallet := common_tests.RandomEthAddress()
			agent := model_builders.NewAgentBuilder().
				WithCollectionAddress(strings.ToLower(collectionAddress.Hex())).
				WithCollectionTokenId(nil).
				Build()
			event := newEvent(collectionAddress, 6, 600)
			proposal := newMintProposal(6, []common.Address{agentWallet})
			suite.agentCollectionRequesterMock.
				EXPECT().
				GetMintProposal(gomock.Any(), collectionAddress, gomock.Any(), uint64(600)).
				Return(proposal, nil)
			suite.agentAddressRepositoryMock.
				EXPECT().
				GetByTypeAndAddress(gomock.Any(), enums.AddressTypeEvm, strings.ToLower(agentWallet.Hex())).
				Return(model_builders.NewAgentAddressBuilder().WithAgentId(agent.ID).Build(), nil)
			suite.agentRepositoryMock.
				EXPECT().
				GetById(gomock.Any(), agent.ID).
				Return(agent, nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.agentRepositoryMock.
				EXPECT().
				Save(suite.unitOfWorkCtx, agent).
				Return(agent, nil)
			suite.agentAddressRepositoryMock.
				EXPECT().
				ReplaceAllForAgent(suite.unitOfWorkCtx, agent.ID, gomock.Any()).
				Return(nil)
			suite.mockUnitOfWork.EXPECT().Commit().Return(assert.AnError).Times(1)

			return event
		}

		t.Run("Should return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingMintProposalCreatedEventBeforeEach(t)
			event := initSuite(suite)

			err := suite.sut.Handle(context.Background(), event)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to commit the unit of work")
		})
	})

	t.Run("Given agent does not exist and is external", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingMintProposalCreatedEventTestingSuite) (*agent_identity_interfaces.MintProposalCreatedEvent, common.Address) {
			collectionAddress := common_tests.RandomEthAddress()
			agentWallet := common_tests.RandomEthAddress()
			event := newEvent(collectionAddress, 5, 500)
			proposal := newMintProposal(5, []common.Address{agentWallet})
			suite.agentCollectionRequesterMock.
				EXPECT().
				GetMintProposal(gomock.Any(), collectionAddress, gomock.Any(), uint64(500)).
				Return(proposal, nil)
			suite.agentAddressRepositoryMock.
				EXPECT().
				GetByTypeAndAddress(gomock.Any(), enums.AddressTypeEvm, strings.ToLower(agentWallet.Hex())).
				Return(nil, nil)
			suite.agentAddressRepositoryMock.
				EXPECT().
				GetByTypeAndAddress(gomock.Any(), enums.AddressTypeBtc, "bc1qexampleonly").
				Return(nil, nil)
			suite.agentCollectionRepositoryMock.
				EXPECT().
				GetByAddress(gomock.Any(), strings.ToLower(collectionAddress.Hex())).
				Return(model_builders.NewAgentCollectionBuilder().WithName("Genesis").Build(), nil)
			suite.decentralizedDomainNameBuilderMock.
				EXPECT().
				BuildDomainName("TestAgent", "Genesis").
				Return("testagent.genesis.eth")
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil).Times(1)
			suite.agentRepositoryMock.
				EXPECT().
				Save(suite.unitOfWorkCtx, gomock.Any()).
				DoAndReturn(func(_ context.Context, saved *models.Agent) (*models.Agent, error) {
					assert.Equal(t, strings.ToLower(collectionAddress.Hex()), saved.CollectionAddress)
					assert.Equal(t, "TestAgent", saved.Name)
					assert.Equal(t, "testagent.genesis.eth", saved.EnsDomain)
					if assert.NotNil(t, saved.Owner) {
						assert.Equal(t, strings.ToLower(proposal.Owner.Hex()), *saved.Owner)
					}
					assert.Equal(t, strings.ToLower(proposal.Creator.Hex()), saved.Creator)
					assert.Equal(t, map[string]string{"avatar": "ipfs://test"}, saved.Images)
					assert.Equal(t, map[string]string{"role": "expert", "bio": "test bio"}, saved.Attributes)
					if assert.NotNil(t, saved.ProposalId) {
						assert.Equal(t, uint64(5), *saved.ProposalId)
					}
					return saved, nil
				})
			suite.agentAddressRepositoryMock.
				EXPECT().
				ReplaceAllForAgent(suite.unitOfWorkCtx, gomock.Any(), map[enums.AddressType]string{
					enums.AddressTypeEvm: strings.ToLower(agentWallet.Hex()),
					enums.AddressTypeBtc: "bc1qexampleonly",
				}).
				Return(nil)

			return event, agentWallet
		}

		t.Run("Should create external agent with proposal id and save", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingMintProposalCreatedEventBeforeEach(t)
			event, _ := initSuite(suite)

			err := suite.sut.Handle(context.Background(), event)

			assert.NoError(t, err)
		})
	})

	t.Run("Given existing agent and event is valid", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingMintProposalCreatedEventTestingSuite) *agent_identity_interfaces.MintProposalCreatedEvent {
			collectionAddress := common_tests.RandomEthAddress()
			agentWallet := common_tests.RandomEthAddress()
			agent := model_builders.NewAgentBuilder().
				WithCollectionAddress(strings.ToLower(collectionAddress.Hex())).
				WithCollectionTokenId(nil).
				Build()
			event := newEvent(collectionAddress, 7, 700)
			proposal := newMintProposal(7, []common.Address{agentWallet})
			suite.agentCollectionRequesterMock.
				EXPECT().
				GetMintProposal(gomock.Any(), collectionAddress, gomock.Any(), uint64(700)).
				Return(proposal, nil)
			suite.agentAddressRepositoryMock.
				EXPECT().
				GetByTypeAndAddress(gomock.Any(), enums.AddressTypeEvm, strings.ToLower(agentWallet.Hex())).
				Return(model_builders.NewAgentAddressBuilder().WithAgentId(agent.ID).Build(), nil)
			suite.agentRepositoryMock.
				EXPECT().
				GetById(gomock.Any(), agent.ID).
				Return(agent, nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil).Times(1)
			suite.agentRepositoryMock.
				EXPECT().
				Save(suite.unitOfWorkCtx, agent).
				DoAndReturn(func(_ context.Context, saved *models.Agent) (*models.Agent, error) {
					if assert.NotNil(t, saved.ProposalId) {
						assert.Equal(t, uint64(7), *saved.ProposalId)
					}
					return saved, nil
				})
			suite.agentAddressRepositoryMock.
				EXPECT().
				ReplaceAllForAgent(suite.unitOfWorkCtx, agent.ID, map[enums.AddressType]string{
					enums.AddressTypeEvm: strings.ToLower(agentWallet.Hex()),
					enums.AddressTypeBtc: "bc1qexampleonly",
				}).
				Return(nil)
			return event
		}

		t.Run("Should set proposal id and save", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingMintProposalCreatedEventBeforeEach(t)
			event := initSuite(suite)

			err := suite.sut.Handle(context.Background(), event)

			assert.NoError(t, err)
		})
	})
}
