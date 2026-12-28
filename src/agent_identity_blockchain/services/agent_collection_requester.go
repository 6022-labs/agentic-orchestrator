package services

import (
	"context"
	"fmt"
	"math/big"
	"strings"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	agent_identity_abi "github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/abi"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/mappers"
	runtime_common_settings "github.com/6022-labs/agentic-orchestrator/src/runtime_common/settings"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
	"github.com/samber/lo"
	"go.uber.org/dig"
)

type AgentCollectionRequester struct {
	AbstractRpcRequester

	contractAbi *abi.ABI
	filterer    *agent_identity_abi.AgentCollectionV1Filterer
	mapper      mappers.AgentCollectionMapper
}

type NewAgentCollectionRequesterParams struct {
	dig.In

	RpcNodeSettings *runtime_common_settings.RpcNodeSettings
	Client          *ethclient.Client `name:"http"`
}

func NewAgentCollectionRequester(
	params NewAgentCollectionRequesterParams,
) (*AgentCollectionRequester, error) {
	contractAbi, err := agent_identity_abi.AgentCollectionV1MetaData.GetAbi()
	if err != nil {
		return nil, fmt.Errorf("failed to parse agent collection ABI: %w", err)
	}

	filterer, err := agent_identity_abi.NewAgentCollectionV1Filterer(common.Address{}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create agent collection filterer: %w", err)
	}

	return &AgentCollectionRequester{
		AbstractRpcRequester: AbstractRpcRequester{client: params.Client, rpcNodeSettings: params.RpcNodeSettings},
		contractAbi:          contractAbi,
		filterer:             filterer,
	}, nil
}

func (a *AgentCollectionRequester) GetAgentOwner(
	ctx context.Context,
	collectionAddress common.Address,
	collectionTokenId big.Int,
) (*common.Address, error) {
	agentCollection, err := agent_identity_abi.NewAgentCollectionV1(collectionAddress, a.client)
	if err != nil {
		return nil, err
	}

	var owner common.Address
	err = a.retryRpc(ctx, func() error {
		owner, err = agentCollection.OwnerOf(&bind.CallOpts{Context: ctx}, &collectionTokenId)
		return err
	})
	if err != nil {
		return nil, err
	}

	return &owner, nil
}

func (a *AgentCollectionRequester) GetAgentInformation(
	ctx context.Context,
	collectionAddress common.Address,
	collectionTokenId big.Int,
) (*interfaces.AgentInformation, error) {
	agentCollection, err := agent_identity_abi.NewAgentCollectionV1(collectionAddress, a.client)
	if err != nil {
		return nil, err
	}

	var info agent_identity_abi.AgentInformation
	err = a.retryRpc(ctx, func() error {
		info, err = agentCollection.InformationOf(&bind.CallOpts{Context: ctx}, &collectionTokenId)
		return err
	})
	if err != nil {
		return nil, err
	}

	return a.mapper.ToAgentInformation(&info), nil
}

func (a *AgentCollectionRequester) GetMintProposal(
	ctx context.Context,
	collectionAddress common.Address,
	proposalId *big.Int,
	atBlock uint64,
) (*interfaces.MintProposal, error) {
	agentCollection, err := agent_identity_abi.NewAgentCollectionV1(collectionAddress, a.client)
	if err != nil {
		return nil, err
	}

	mintProposals, err := a.getMintProposals(ctx, agentCollection, collectionAddress, atBlock)
	if err != nil {
		return nil, fmt.Errorf("failed to get mint proposals: %w", err)
	}

	mintProposal, found := lo.Find(mintProposals, func(mintProposal *agent_identity_abi.MintProposal) bool {
		return mintProposal.Id.Cmp(proposalId) == 0
	})
	if !found {
		return nil, fmt.Errorf("mint proposal with ID %s not found", proposalId.String())
	}

	return a.mapper.ToMintProposal(mintProposal), nil
}

func (a *AgentCollectionRequester) getMintProposals(
	ctx context.Context,
	agentCollection *agent_identity_abi.AgentCollectionV1,
	agentCollectionAddress common.Address,
	atBlock uint64,
) ([]*agent_identity_abi.MintProposal, error) {
	blockBigInt := new(big.Int).SetUint64(atBlock)
	blockHex := fmt.Sprintf("0x%x", atBlock)

	var mintProposalLength *big.Int
	err := a.retryRpc(ctx, func() error {
		var err error
		mintProposalLength, err = agentCollection.MintProposalsLength(
			&bind.CallOpts{Context: ctx, BlockNumber: blockBigInt},
		)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get mint proposal length: %w", err)
	}

	agentCollectionABI := a.contractAbi

	batch := make([]rpc.BatchElem, 0, mintProposalLength.Int64())
	results := make([]hexutil.Bytes, mintProposalLength.Int64())

	for i := uint64(0); i < mintProposalLength.Uint64(); i++ {
		data, err := agentCollectionABI.Pack("mintProposal", big.NewInt(int64(i)))
		if err != nil {
			return nil, fmt.Errorf("failed to pack mintProposal call: %w", err)
		}

		msg := map[string]interface{}{
			"to":   strings.ToLower(agentCollectionAddress.Hex()),
			"data": "0x" + common.Bytes2Hex(data),
		}

		batch = append(batch, rpc.BatchElem{
			Method: "eth_call",
			Args:   []interface{}{msg, blockHex},
			Result: &results[i],
		})
	}

	err = a.retryRpc(ctx, func() error {
		if err := a.client.Client().BatchCallContext(ctx, batch); err != nil {
			return err
		}
		for _, elem := range batch {
			if elem.Error != nil {
				return elem.Error
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to batch call mint proposals: %w", err)
	}

	mintProposals := make([]*agent_identity_abi.MintProposal, 0, mintProposalLength.Int64())
	for _, result := range results {
		if result == nil {
			continue
		}

		unpacked, err := agentCollectionABI.Unpack("mintProposal", result)
		if err != nil {
			return nil, fmt.Errorf("failed to unpack mintProposal result: %w", err)
		}
		mintProposal := *abi.ConvertType(unpacked[0], new(agent_identity_abi.MintProposal)).(*agent_identity_abi.MintProposal)

		mintProposals = append(mintProposals, &mintProposal)
	}

	return mintProposals, nil
}

func (a *AgentCollectionRequester) GetAgentCollectionV1MintedEvent(
	ctx context.Context,
	from, to uint64,
	fromAddresses []common.Address,
) ([]*interfaces.MintedEvent, error) {
	logs, err := a.filterEventLogs(ctx, from, to, fromAddresses, a.contractAbi, "Minted")
	if err != nil {
		return nil, err
	}

	events := make([]*interfaces.MintedEvent, 0, len(logs))
	for _, log := range logs {
		event, err := a.filterer.ParseMinted(log)
		if err != nil {
			return nil, fmt.Errorf("failed to parse Minted log: %w", err)
		}
		events = append(events, a.mapper.ToMintedEvent(event))
	}

	return events, nil
}

func (a *AgentCollectionRequester) GetAgentCollectionV1TransferEvent(
	ctx context.Context,
	from, to uint64,
	fromAddresses []common.Address,
) ([]*interfaces.TransferEvent, error) {
	logs, err := a.filterEventLogs(ctx, from, to, fromAddresses, a.contractAbi, "Transfer")
	if err != nil {
		return nil, err
	}

	events := make([]*interfaces.TransferEvent, 0, len(logs))
	for _, log := range logs {
		event, err := a.filterer.ParseTransfer(log)
		if err != nil {
			return nil, fmt.Errorf("failed to parse Transfer log: %w", err)
		}
		events = append(events, a.mapper.ToTransferEvent(event))
	}

	return events, nil
}

func (a *AgentCollectionRequester) GetAgentCollectionV1AgentImageUpdatedEvent(
	ctx context.Context,
	from, to uint64,
	fromAddresses []common.Address,
) ([]*interfaces.AgentImageUpdatedEvent, error) {
	logs, err := a.filterEventLogs(ctx, from, to, fromAddresses, a.contractAbi, "AgentImageUpdated")
	if err != nil {
		return nil, err
	}

	events := make([]*interfaces.AgentImageUpdatedEvent, 0, len(logs))
	for _, log := range logs {
		event, err := a.filterer.ParseAgentImageUpdated(log)
		if err != nil {
			return nil, fmt.Errorf("failed to parse AgentImageUpdated log: %w", err)
		}
		events = append(events, a.mapper.ToAgentImageUpdatedEvent(event))
	}

	return events, nil
}

func (a *AgentCollectionRequester) GetAgentCollectionV1AgentImageRemovedEvent(
	ctx context.Context,
	from, to uint64,
	fromAddresses []common.Address,
) ([]*interfaces.AgentImageRemovedEvent, error) {
	logs, err := a.filterEventLogs(ctx, from, to, fromAddresses, a.contractAbi, "AgentImageRemoved")
	if err != nil {
		return nil, err
	}

	events := make([]*interfaces.AgentImageRemovedEvent, 0, len(logs))
	for _, log := range logs {
		event, err := a.filterer.ParseAgentImageRemoved(log)
		if err != nil {
			return nil, fmt.Errorf("failed to parse AgentImageRemoved log: %w", err)
		}
		events = append(events, a.mapper.ToAgentImageRemovedEvent(event))
	}

	return events, nil
}

func (a *AgentCollectionRequester) GetAgentCollectionV1AgentAttributeUpdatedEvent(
	ctx context.Context,
	from, to uint64,
	fromAddresses []common.Address,
) ([]*interfaces.AgentAttributeUpdatedEvent, error) {
	logs, err := a.filterEventLogs(ctx, from, to, fromAddresses, a.contractAbi, "AgentAttributeUpdated")
	if err != nil {
		return nil, err
	}

	events := make([]*interfaces.AgentAttributeUpdatedEvent, 0, len(logs))
	for _, log := range logs {
		event, err := a.filterer.ParseAgentAttributeUpdated(log)
		if err != nil {
			return nil, fmt.Errorf("failed to parse AgentAttributeUpdated log: %w", err)
		}
		events = append(events, a.mapper.ToAgentAttributeUpdatedEvent(event))
	}

	return events, nil
}

func (a *AgentCollectionRequester) GetAgentCollectionV1MintProposalCreatedEvent(
	ctx context.Context,
	from, to uint64,
	fromAddresses []common.Address,
) ([]*interfaces.MintProposalCreatedEvent, error) {
	logs, err := a.filterEventLogs(ctx, from, to, fromAddresses, a.contractAbi, "MintProposalCreated")
	if err != nil {
		return nil, err
	}

	events := make([]*interfaces.MintProposalCreatedEvent, 0, len(logs))
	for _, log := range logs {
		event, err := a.filterer.ParseMintProposalCreated(log)
		if err != nil {
			return nil, fmt.Errorf("failed to parse MintProposalCreated log: %w", err)
		}
		events = append(events, a.mapper.ToMintProposalCreatedEvent(event))
	}

	return events, nil
}

func (a *AgentCollectionRequester) GetAgentCollectionV1MintProposalRemovedEvent(
	ctx context.Context,
	from, to uint64,
	fromAddresses []common.Address,
) ([]*interfaces.MintProposalRemovedEvent, error) {
	logs, err := a.filterEventLogs(ctx, from, to, fromAddresses, a.contractAbi, "MintProposalRemoved")
	if err != nil {
		return nil, err
	}

	events := make([]*interfaces.MintProposalRemovedEvent, 0, len(logs))
	for _, log := range logs {
		event, err := a.filterer.ParseMintProposalRemoved(log)
		if err != nil {
			return nil, fmt.Errorf("failed to parse MintProposalRemoved log: %w", err)
		}
		events = append(events, a.mapper.ToMintProposalRemovedEvent(event))
	}

	return events, nil
}

func (a *AgentCollectionRequester) GetAgentCollectionV1AgentAddressAddedEvent(
	ctx context.Context,
	from, to uint64,
	fromAddresses []common.Address,
) ([]*interfaces.AgentAddressAddedEvent, error) {
	logs, err := a.filterEventLogs(ctx, from, to, fromAddresses, a.contractAbi, "AgentAddressAdded")
	if err != nil {
		return nil, err
	}

	events := make([]*interfaces.AgentAddressAddedEvent, 0, len(logs))
	for _, log := range logs {
		event, err := a.filterer.ParseAgentAddressAdded(log)
		if err != nil {
			return nil, fmt.Errorf("failed to parse AgentAddressAdded log: %w", err)
		}
		events = append(events, a.mapper.ToAgentAddressAddedEvent(event))
	}

	return events, nil
}

func (a *AgentCollectionRequester) GetAgentCollectionV1AgentAddressRemovedEvent(
	ctx context.Context,
	from, to uint64,
	fromAddresses []common.Address,
) ([]*interfaces.AgentAddressRemovedEvent, error) {
	logs, err := a.filterEventLogs(ctx, from, to, fromAddresses, a.contractAbi, "AgentAddressRemoved")
	if err != nil {
		return nil, err
	}

	events := make([]*interfaces.AgentAddressRemovedEvent, 0, len(logs))
	for _, log := range logs {
		event, err := a.filterer.ParseAgentAddressRemoved(log)
		if err != nil {
			return nil, fmt.Errorf("failed to parse AgentAddressRemoved log: %w", err)
		}
		events = append(events, a.mapper.ToAgentAddressRemovedEvent(event))
	}

	return events, nil
}
