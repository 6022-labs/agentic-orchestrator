package clients

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer_blockchain/settings"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

// SubscriptionClient dials the ws node on first use, so an unreachable node never stops the host from starting.
// Once dialed, the ethclient reconnects by itself at the call that follows a dropped connection.
type SubscriptionClient struct {
	rpcNodeSettings *settings.RpcNodeSettings

	mu     sync.Mutex
	client *ethclient.Client
}

func NewSubscriptionClient(rpcNodeSettings *settings.RpcNodeSettings) *SubscriptionClient {
	return &SubscriptionClient{rpcNodeSettings: rpcNodeSettings}
}

func (c *SubscriptionClient) BlockNumber(ctx context.Context) (uint64, error) {
	client, err := c.dialed(ctx)
	if err != nil {
		return 0, err
	}

	ctx, cancel := context.WithTimeout(ctx, time.Duration(c.rpcNodeSettings.RequestTimeoutSeconds)*time.Second)
	defer cancel()
	return client.BlockNumber(ctx)
}

func (c *SubscriptionClient) FilterLogs(ctx context.Context, query ethereum.FilterQuery) ([]types.Log, error) {
	client, err := c.dialed(ctx)
	if err != nil {
		return nil, err
	}
	return client.FilterLogs(ctx, query)
}

func (c *SubscriptionClient) SubscribeFilterLogs(
	ctx context.Context,
	query ethereum.FilterQuery,
	logs chan<- types.Log,
) (ethereum.Subscription, error) {
	client, err := c.dialed(ctx)
	if err != nil {
		return nil, err
	}
	return client.SubscribeFilterLogs(ctx, query, logs)
}

func (c *SubscriptionClient) dialed(ctx context.Context) (*ethclient.Client, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.client != nil {
		return c.client, nil
	}

	client, err := c.dial(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to open the ws rpc connection: %w", err)
	}
	c.client = client
	return client, nil
}

// dial returns as soon as ctx ends: the websocket handshake itself only notices a deadline, not a cancellation.
func (c *SubscriptionClient) dial(ctx context.Context) (*ethclient.Client, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Duration(c.rpcNodeSettings.RequestTimeoutSeconds)*time.Second)
	defer cancel()

	type dialResult struct {
		client *ethclient.Client
		err    error
	}
	dialed := make(chan dialResult, 1)
	go func() {
		client, err := ethclient.DialContext(ctx, c.rpcNodeSettings.WsUrl)
		dialed <- dialResult{client: client, err: err}
	}()

	select {
	case result := <-dialed:
		return result.client, result.err
	case <-ctx.Done():
		go func() {
			if result := <-dialed; result.client != nil {
				result.client.Close()
			}
		}()
		return nil, ctx.Err()
	}
}
