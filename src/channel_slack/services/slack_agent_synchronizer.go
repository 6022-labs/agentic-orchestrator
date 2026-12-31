package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/repositories"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/services/interfaces"
	channel_slack_interfaces "github.com/6022-labs/agentic-orchestrator/src/channel_slack/services/interfaces"
)

type SlackAgentSynchronizer struct {
	agentDirectory       interfaces.AgentDirectoryInterface
	slackAgentRepository repositories.SlackAgentRepositoryInterface
	conversationBroker   channel_slack_interfaces.ConversationBrokerInterface
}

func NewSlackAgentSynchronizer(
	agentDirectory interfaces.AgentDirectoryInterface,
	slackAgentRepository repositories.SlackAgentRepositoryInterface,
	conversationBroker channel_slack_interfaces.ConversationBrokerInterface,
) *SlackAgentSynchronizer {
	return &SlackAgentSynchronizer{
		agentDirectory:       agentDirectory,
		slackAgentRepository: slackAgentRepository,
		conversationBroker:   conversationBroker,
	}
}

func (s *SlackAgentSynchronizer) Sync(
	ctx context.Context,
	collectionAddress string,
	collectionTokenId uint64,
) (*models.SlackAgent, error) {
	collectionAddress = strings.ToLower(collectionAddress)

	agentIdentity, err := s.agentDirectory.GetAgent(ctx, collectionAddress, collectionTokenId)
	if err != nil {
		return nil, fmt.Errorf("failed to get agent from orchestrator: %w", err)
	}
	ownerWallet := strings.ToLower(agentIdentity.OwnerWallet)

	slackAgentInDatabase, err := s.slackAgentRepository.GetByCollectionAddressAndCollectionTokenId(ctx,
		collectionAddress,
		collectionTokenId,
	)
	if err != nil {
		return nil, err
	}

	if slackAgentInDatabase == nil {
		brokerParticipantId, err := s.conversationBroker.RegisterAgent(
			ctx,
			collectionAddress,
			collectionTokenId,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to register agent participant with broker: %w", err)
		}

		slackAgentInDatabase = &models.SlackAgent{
			CollectionAddress:   collectionAddress,
			CollectionTokenId:   collectionTokenId,
			EnsDomain:           agentIdentity.EnsDomain,
			Role:                agentIdentity.Role,
			IconImageCid:        agentIdentity.IconImageCid,
			OwnerWallet:         ownerWallet,
			BrokerParticipantId: &brokerParticipantId,
		}

		slackAgentInDatabase, err = s.slackAgentRepository.Save(ctx, slackAgentInDatabase)
		if err != nil {
			return nil, err
		}

		return slackAgentInDatabase, nil
	}

	if slackAgentInDatabase.OwnerWallet != ownerWallet {
		slackAgentInDatabase.OwnerWallet = ownerWallet
		err = s.slackAgentRepository.UpdateOwnerWallet(
			ctx,
			collectionAddress,
			collectionTokenId,
			ownerWallet,
		)
		if err != nil {
			return nil, err
		}
	}

	if (slackAgentInDatabase.IconImageCid == nil && agentIdentity.IconImageCid != nil) ||
		(slackAgentInDatabase.IconImageCid != nil && agentIdentity.IconImageCid != nil &&
			*slackAgentInDatabase.IconImageCid != *agentIdentity.IconImageCid) {
		slackAgentInDatabase.IconImageCid = agentIdentity.IconImageCid
		err = s.slackAgentRepository.UpdateIconImageCid(ctx,
			collectionAddress,
			collectionTokenId,
			agentIdentity.IconImageCid,
		)
		if err != nil {
			return nil, err
		}
	}

	return slackAgentInDatabase, nil
}
