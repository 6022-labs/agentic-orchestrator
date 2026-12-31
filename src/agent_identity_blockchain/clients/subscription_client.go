package clients

import (
	"context"
	"fmt"
	"sync"
	"time"

	runtime_common_settings "github.com/6022-labs/agentic-orchestrator/src/runtime_common/settings"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/event"
	"github.com/samber/lo"
)

// SubscriptionClient dials the ws node on first use, so an unreachable node never stops the host from starting.
// Once dialed, the ethclient reconnects by itself at the call that follows a dropped connection.
type SubscriptionClient struct {
	rpcNodeSettings *runtime_common_settings.RpcNodeSettings

	mu     sync.Mutex
	client *ethclient.Client
}

func NewSubscriptionClient(rpcNodeSettings *runtime_common_settings.RpcNodeSettings) *SubscriptionClient {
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

	// No address means every contract, which still takes one subscription.
	if len(query.Addresses) <= c.rpcNodeSettings.MaxAddressesPerSubscription {
		return c.subscribe(ctx, client, query, logs)
	}
	return c.subscribeByBatch(ctx, client, query, logs)
}

// subscribeByBatch opens one subscription per batch; if one fails, all end.
func (c *SubscriptionClient) subscribeByBatch(
	ctx context.Context,
	client *ethclient.Client,
	query ethereum.FilterQuery,
	logs chan<- types.Log,
) (ethereum.Subscription, error) {
	var subscriptions []event.Subscription
	for _, batch := range lo.Chunk(query.Addresses, c.rpcNodeSettings.MaxAddressesPerSubscription) {
		query.Addresses = batch
		subscription, err := c.subscribe(ctx, client, query, logs)
		if err != nil {
			for _, opened := range subscriptions {
				opened.Unsubscribe()
			}
			return nil, err
		}
		subscriptions = append(subscriptions, subscription)
	}

	return event.JoinSubscriptions(subscriptions...), nil
}

// subscribe times out the request only, not the subscription it opens.
func (c *SubscriptionClient) subscribe(
	ctx context.Context,
	client *ethclient.Client,
	query ethereum.FilterQuery,
	logs chan<- types.Log,
) (ethereum.Subscription, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Duration(c.rpcNodeSettings.RequestTimeoutSeconds)*time.Second)
	defer cancel()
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
