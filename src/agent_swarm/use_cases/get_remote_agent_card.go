package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/responses"
	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
)

type GetRemoteAgentCardInterface interface {
	Get(ctx context.Context, request *requests.GetRemoteAgentCardRequest) (*responses.RemoteAgentCardResponse, error)
}

type GetRemoteAgentCard struct {
	remoteAgentCardResolver interfaces.RemoteAgentCardResolverInterface
}

func NewGetRemoteAgentCard(remoteAgentCardResolver interfaces.RemoteAgentCardResolverInterface) *GetRemoteAgentCard {
	return &GetRemoteAgentCard{remoteAgentCardResolver: remoteAgentCardResolver}
}

func (uc *GetRemoteAgentCard) Get(
	ctx context.Context,
	request *requests.GetRemoteAgentCardRequest,
) (*responses.RemoteAgentCardResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}

	card, err := uc.remoteAgentCardResolver.ResolveCard(ctx, request.EnsDomain)
	if err != nil {
		return nil, errors.NewUnavailableError("agent_node_unreachable", "failed to reach agent node", err)
	}
	return responses.RemoteAgentCardResponseFromModel(card), nil
}
