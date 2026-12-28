package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_agent_identity/mappers"
	common_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
)

// AgentDirectory reads agents from the identity domain, in process.
type AgentDirectory struct {
	getAgent                  use_cases.GetAgentInterface
	getMintedAgentByEnsDomain use_cases.GetMintedAgentByEnsDomainInterface
	mapper                    mappers.AgentMapper
}

func NewAgentDirectory(
	getAgent use_cases.GetAgentInterface,
	getMintedAgentByEnsDomain use_cases.GetMintedAgentByEnsDomainInterface,
) *AgentDirectory {
	return &AgentDirectory{
		getAgent:                  getAgent,
		getMintedAgentByEnsDomain: getMintedAgentByEnsDomain,
	}
}

func (d *AgentDirectory) GetAgent(
	ctx context.Context,
	collectionAddress string,
	collectionTokenId uint64,
) (*models.RegistryAgent, error) {
	response, err := d.getAgent.Get(
		ctx,
		d.mapper.ToAgentByCollectionTokenIdRequest(collectionAddress, collectionTokenId),
	)
	if d.isNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, d.hideType(err)
	}

	return d.mapper.ToRegistryAgent(response), nil
}

func (d *AgentDirectory) GetMintedAgentByEnsDomain(
	ctx context.Context,
	ensDomain string,
) (*models.RegistryAgent, error) {
	response, err := d.getMintedAgentByEnsDomain.Get(ctx, d.mapper.ToGetAgentByEnsDomainRequest(ensDomain))
	if d.isNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, d.hideType(err)
	}

	return d.mapper.ToRegistryAgent(response), nil
}

func (d *AgentDirectory) isNotFound(err error) bool {
	var notFoundError *common_errors.NotFoundError
	return errors.As(err, &notFoundError)
}

// hideType keeps an identity validation error from reading as one of the swarm's own.
func (d *AgentDirectory) hideType(err error) error {
	return fmt.Errorf("agent identity failed: %v", err)
}
