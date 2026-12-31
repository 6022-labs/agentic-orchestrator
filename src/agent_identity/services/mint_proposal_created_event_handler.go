package services

import (
	"context"

	"fmt"
	"math/big"
	"strings"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/repositories"
	agent_identity_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	runtime_common_interfaces "github.com/6022-labs/agentic-orchestrator/src/runtime_common/services/interfaces"
	"github.com/ethereum/go-ethereum/common"
	"github.com/samber/lo"
)

type MintProposalCreatedEventHandler struct {
	*AbstractAgentAddressEventHandler
	agentCollectionRepository      repositories.AgentCollectionRepositoryInterface
	agentCollectionRequester       agent_identity_interfaces.AgentCollectionBlockchainRequesterInterface
	decentralizedDomainNameBuilder agent_identity_interfaces.DecentralizedDomainNameBuilderInterface
	unitOfWorkFactory              runtime_common_interfaces.UnitOfWorkFactoryInterface
}

func NewMintProposalCreatedEventHandler(
	agentRepository repositories.AgentRepositoryInterface,
	agentAddressRepository repositories.AgentAddressRepositoryInterface,
	agentCollectionRepository repositories.AgentCollectionRepositoryInterface,
	agentCollectionRequester agent_identity_interfaces.AgentCollectionBlockchainRequesterInterface,
	decentralizedDomainNameBuilder agent_identity_interfaces.DecentralizedDomainNameBuilderInterface,
	unitOfWorkFactory runtime_common_interfaces.UnitOfWorkFactoryInterface,
) *MintProposalCreatedEventHandler {
	return &MintProposalCreatedEventHandler{
		AbstractAgentAddressEventHandler: NewAbstractAgentAddressEventHandler(agentRepository, agentAddressRepository),

		agentCollectionRepository:      agentCollectionRepository,
		agentCollectionRequester:       agentCollectionRequester,
		decentralizedDomainNameBuilder: decentralizedDomainNameBuilder,
		unitOfWorkFactory:              unitOfWorkFactory,
	}
}

func (handler *MintProposalCreatedEventHandler) Handle(
	ctx context.Context,
	event *agent_identity_interfaces.MintProposalCreatedEvent,
) error {
	collectionAddress := common.HexToAddress(event.CollectionAddress.Hex())
	storedCollectionAddress := strings.ToLower(collectionAddress.Hex())
	proposalId := new(big.Int).SetUint64(event.ProposalId.Uint64())

	atBlock := event.BlockNumber
	mintProposal, err := handler.agentCollectionRequester.GetMintProposal(ctx, collectionAddress, proposalId, atBlock)
	if err != nil {
		return fmt.Errorf("failed to get mint proposal for collection address %s and proposal id %d: %w",
			collectionAddress.Hex(),
			proposalId.Uint64(),
			err,
		)
	}

	addresses := handler.typedAddresses(mintProposal.Addresses)
	if len(addresses) == 0 {
		return fmt.Errorf("no known agent address found for collection address %s and proposal id %d",
			collectionAddress.Hex(),
			proposalId.Uint64(),
		)
	}

	agent, err := handler.findAgentByAddresses(ctx, addresses)
	if err != nil {
		return fmt.Errorf("failed to get agent by address: %w", err)
	}

	// An agent already minted (or drafted in another collection) holds one of the addresses; nothing to sync.
	if agent != nil && (agent.CollectionAddress != storedCollectionAddress || agent.CollectionTokenId != nil) {
		return nil
	}

	if agent == nil {
		agentCollection, err := handler.agentCollectionRepository.GetByAddress(ctx, storedCollectionAddress)
		if err != nil {
			return fmt.Errorf("failed to get agent collection by address %s: %w", collectionAddress.Hex(), err)
		}

		ownerHex := strings.ToLower(mintProposal.Owner.Hex())

		agent = &models.Agent{
			CollectionAddress: storedCollectionAddress,
			Name:              mintProposal.Name,
			Creator:           strings.ToLower(mintProposal.Creator.Hex()),
			Owner:             &ownerHex,
			EnsDomain: handler.decentralizedDomainNameBuilder.BuildDomainName(
				mintProposal.Name,
				agentCollection.Name,
			),
			Images:     map[string]string{},
			Attributes: map[string]string{},
		}

		if mintProposal.CloneOf != nil {
			cloneOf := mintProposal.CloneOf.Uint64()
			agent.CloneOf = &cloneOf
		}

		for _, image := range mintProposal.Images {
			agent.Images[image.Key] = image.Value
		}

		for _, attribute := range mintProposal.Attributes {
			agent.Attributes[attribute.Key] = attribute.Value
		}
	}

	agent.ProposalId = lo.ToPtr(proposalId.Uint64())

	// One scope: a retry finds the agent by its addresses, so an agent saved without them would be duplicated.
	unitOfWork, err := handler.unitOfWorkFactory.Start(ctx)
	if err != nil {
		return fmt.Errorf("failed to start the unit of work: %w", err)
	}
	defer func() { _ = unitOfWork.Rollback() }()
	scopedCtx := unitOfWork.Context()

	_, err = handler.agentRepository.Save(scopedCtx, agent)
	if err != nil {
		return fmt.Errorf("failed to save agent with collection address %s and proposal id %d: %w",
			collectionAddress.Hex(),
			proposalId.Uint64(),
			err,
		)
	}

	if err := handler.agentAddressRepository.ReplaceAllForAgent(scopedCtx, agent.ID, addresses); err != nil {
		return fmt.Errorf("failed to save agent addresses: %w", err)
	}

	if err := unitOfWork.Commit(); err != nil {
		return fmt.Errorf("failed to commit the unit of work: %w", err)
	}

	return nil
}
