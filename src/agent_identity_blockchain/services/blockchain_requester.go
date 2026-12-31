package services

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/clients"
	runtime_common_settings "github.com/6022-labs/agentic-orchestrator/src/runtime_common/settings"
	"github.com/ethereum/go-ethereum/ethclient"
	"go.uber.org/dig"
)

type BlockchainRequester struct {
	AbstractRpcRequester
	subscriptionClient clients.SubscriptionClientInterface
}

type NewBlockchainRequesterParams struct {
	dig.In

	RpcNodeSettings    *runtime_common_settings.RpcNodeSettings
	Client             *ethclient.Client `name:"http"`
	SubscriptionClient clients.SubscriptionClientInterface
}

func NewBlockchainRequester(
	params NewBlockchainRequesterParams,
) *BlockchainRequester {
	return &BlockchainRequester{
		AbstractRpcRequester: AbstractRpcRequester{client: params.Client, rpcNodeSettings: params.RpcNodeSettings},
		subscriptionClient:   params.SubscriptionClient,
	}
}

func (r *BlockchainRequester) GetLatestBlockNumber(ctx context.Context) (*uint64, error) {
	return r.blockNumber(ctx, r.client)
}

func (r *BlockchainRequester) GetLiveBlockNumber(ctx context.Context) (*uint64, error) {
	return r.blockNumber(ctx, r.subscriptionClient)
}

func (r *BlockchainRequester) blockNumber(
	ctx context.Context,
	client clients.SubscriptionClientInterface,
) (*uint64, error) {
	var blockNumber uint64
	err := r.retryRpc(ctx, func() error {
		var err error
		blockNumber, err = client.BlockNumber(ctx)
		return err
	})
	if err != nil {
		return nil, err
	}

	return &blockNumber, nil
}
