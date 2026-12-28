package services

import (
	"context"
	"fmt"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	agent_identity_abi "github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/abi"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/mappers"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/settings"
	runtime_common_settings "github.com/6022-labs/agentic-orchestrator/src/runtime_common/settings"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"go.uber.org/dig"
)

type AgentCollectionsManagerRequester struct {
	AbstractRpcRequester

	contractAbi                     *abi.ABI
	filterer                        *agent_identity_abi.AgentCollectionsManagerFilterer
	agentCollectionsManagerSettings *settings.AgentCollectionsManagerSettings
	mapper                          mappers.AgentCollectionMapper
}

type NewAgentCollectionsManagerRequesterParams struct {
	dig.In

	RpcNodeSettings                 *runtime_common_settings.RpcNodeSettings
	Client                          *ethclient.Client `name:"http"`
	AgentCollectionsManagerSettings *settings.AgentCollectionsManagerSettings
}

func NewAgentCollectionsManagerRequester(
	params NewAgentCollectionsManagerRequesterParams,
) (*AgentCollectionsManagerRequester, error) {
	contractAbi, err := agent_identity_abi.AgentCollectionsManagerMetaData.GetAbi()
	if err != nil {
		return nil, fmt.Errorf("failed to parse agent collections manager ABI: %w", err)
	}

	filterer, err := agent_identity_abi.NewAgentCollectionsManagerFilterer(common.Address{}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create agent collections manager filterer: %w", err)
	}

	return &AgentCollectionsManagerRequester{
		AbstractRpcRequester: AbstractRpcRequester{
			client:          params.Client,
			rpcNodeSettings: params.RpcNodeSettings,
		},
		contractAbi:                     contractAbi,
		filterer:                        filterer,
		agentCollectionsManagerSettings: params.AgentCollectionsManagerSettings,
	}, nil
}

func (a *AgentCollectionsManagerRequester) GetAgentCollectionsManagerCollectionCreatedEvent(
	ctx context.Context,
	from, to uint64,
) ([]*interfaces.CollectionCreatedEvent, error) {
	logs, err := a.filterEventLogs(ctx,
		from,
		to,
		[]common.Address{a.agentCollectionsManagerSettings.SmartContractAddress},
		a.contractAbi,
		"CollectionCreated",
	)
	if err != nil {
		return nil, err
	}

	events := make([]*interfaces.CollectionCreatedEvent, 0, len(logs))
	for _, log := range logs {
		event, err := a.filterer.ParseCollectionCreated(log)
		if err != nil {
			return nil, fmt.Errorf("failed to parse CollectionCreated log: %w", err)
		}
		events = append(events, a.mapper.ToCollectionCreatedEvent(event))
	}

	return events, nil
}
