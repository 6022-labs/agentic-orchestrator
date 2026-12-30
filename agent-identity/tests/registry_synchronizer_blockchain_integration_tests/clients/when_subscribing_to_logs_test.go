package clients_test

import (
	"context"
	"io"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_common/abi"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer_blockchain/clients"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer_blockchain/settings"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/tests/common_tests"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/tests/common_tests/container_builders"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/tests/registry_synchronizer_blockchain_integration_tests/fixtures"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/stretchr/testify/assert"
)

const (
	logTimeout = 30 * time.Second
	// logSettleWindow is the wait that shows no other log comes.
	logSettleWindow = 2 * time.Second
)

type WhenSubscribingToLogsTestingSuite struct {
	anvilAccountSettings container_builders.AnvilAccountSettings
	rpcNodeSettings      *settings.RpcNodeSettings
	sut                  *clients.SubscriptionClient
}

func WhenSubscribingToLogsBeforeEach(_ *testing.T) *WhenSubscribingToLogsTestingSuite {
	anvilAccountSettings := container_builders.GetAnvilContainerBuilder().Create()
	rpcNodeSettings := &settings.RpcNodeSettings{
		WsUrl:                       anvilAccountSettings.WsUrl,
		RequestTimeoutSeconds:       10,
		MaxAddressesPerSubscription: 1,
	}

	return &WhenSubscribingToLogsTestingSuite{
		anvilAccountSettings: anvilAccountSettings,
		rpcNodeSettings:      rpcNodeSettings,
		sut:                  clients.NewSubscriptionClient(rpcNodeSettings),
	}
}

func (s *WhenSubscribingToLogsTestingSuite) subscribe(ctx context.Context) error {
	subscription, err := s.sut.SubscribeFilterLogs(ctx, ethereum.FilterQuery{}, make(chan types.Log))
	if err == nil {
		subscription.Unsubscribe()
	}
	return err
}

func (s *WhenSubscribingToLogsTestingSuite) createCollections(t *testing.T) (*ethclient.Client, []common.Address) {
	client, err := ethclient.Dial(s.anvilAccountSettings.HttpUrl)
	if err != nil {
		t.Fatalf("failed to dial anvil: %v", err)
	}
	t.Cleanup(client.Close)

	stack, err := fixtures.DeployAgentStack(context.Background(), client, s.anvilAccountSettings)
	if err != nil {
		t.Fatalf("failed to deploy the contracts: %v", err)
	}
	other, err := fixtures.CreateCollection(
		context.Background(), client, s.anvilAccountSettings, stack.Manager, stack.Creator, "other-collection",
	)
	if err != nil {
		t.Fatalf("failed to create the collection: %v", err)
	}
	return client, []common.Address{stack.Collection, other}
}

func (s *WhenSubscribingToLogsTestingSuite) mint(t *testing.T, client *ethclient.Client, collection common.Address) {
	if err := fixtures.MintAgent(
		context.Background(), client, s.anvilAccountSettings, collection, "agent", common_tests.RandomEthAddress(),
	); err != nil {
		t.Fatalf("failed to mint the agent: %v", err)
	}
}

func (s *WhenSubscribingToLogsTestingSuite) subscribeToMints(
	t *testing.T,
	addresses []common.Address,
) (<-chan types.Log, ethereum.Subscription) {
	collectionAbi, err := abi.AgentCollectionV1MetaData.GetAbi()
	if err != nil {
		t.Fatalf("failed to read the collection abi: %v", err)
	}

	logs := make(chan types.Log)
	subscription, err := s.sut.SubscribeFilterLogs(context.Background(), ethereum.FilterQuery{
		Addresses: addresses,
		Topics:    [][]common.Hash{{collectionAbi.Events["Minted"].ID}},
	}, logs)
	if err != nil {
		t.Fatalf("failed to subscribe: %v", err)
	}
	t.Cleanup(subscription.Unsubscribe)
	return logs, subscription
}

// receive returns the emitters of count logs, plus any late extra.
func (s *WhenSubscribingToLogsTestingSuite) receive(logs <-chan types.Log, count int) []common.Address {
	var emitters []common.Address
	timeout := time.After(logTimeout)
	for len(emitters) < count {
		select {
		case log := <-logs:
			emitters = append(emitters, log.Address)
		case <-timeout:
			return emitters
		}
	}

	settled := time.After(logSettleWindow)
	for {
		select {
		case log := <-logs:
			emitters = append(emitters, log.Address)
		case <-settled:
			return emitters
		}
	}
}

// droppableProxy forwards tcp connections to the node until drop closes them or mute hides the requests from it.
type droppableProxy struct {
	listener net.Listener
	target   string
	muted    atomic.Bool

	mu    sync.Mutex
	conns []net.Conn
}

func newDroppableProxy(t *testing.T, target string) *droppableProxy {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to open the proxy: %v", err)
	}

	proxy := &droppableProxy{listener: listener, target: target}
	go proxy.serve()
	t.Cleanup(func() {
		_ = listener.Close()
		proxy.drop()
	})
	return proxy
}

func (p *droppableProxy) serve() {
	for {
		inbound, err := p.listener.Accept()
		if err != nil {
			return
		}
		outbound, err := net.Dial("tcp", p.target)
		if err != nil {
			_ = inbound.Close()
			continue
		}
		p.mu.Lock()
		p.conns = append(p.conns, inbound, outbound)
		p.mu.Unlock()
		go func() { _, _ = io.Copy(&mutableWriter{Writer: outbound, muted: &p.muted}, inbound) }()
		go func() { _, _ = io.Copy(inbound, outbound) }()
	}
}

type mutableWriter struct {
	io.Writer
	muted *atomic.Bool
}

func (w *mutableWriter) Write(data []byte) (int, error) {
	if w.muted.Load() {
		return len(data), nil
	}
	return w.Writer.Write(data)
}

func (p *droppableProxy) mute() {
	p.muted.Store(true)
}

func (p *droppableProxy) drop() {
	p.mu.Lock()
	defer p.mu.Unlock()

	for _, conn := range p.conns {
		_ = conn.Close()
	}
	p.conns = nil
}

func TestWhenSubscribingToLogs(t *testing.T) {
	t.Parallel()

	t.Run("Given the context is cancelled", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		t.Run("Should return the context error", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToLogsBeforeEach(t)

			assert.ErrorIs(t, suite.subscribe(ctx), context.Canceled)
		})
	})

	t.Run("Given the dial takes longer than the request timeout", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a deadline exceeded error", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToLogsBeforeEach(t)
			suite.rpcNodeSettings.RequestTimeoutSeconds = 0

			assert.ErrorIs(t, suite.subscribe(context.Background()), context.DeadlineExceeded)
		})
	})

	t.Run("Given nothing listens on the ws url", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToLogsBeforeEach(t)
			suite.rpcNodeSettings.WsUrl = "ws://127.0.0.1:1"

			err := suite.subscribe(context.Background())

			assert.ErrorContains(t, err, "failed to open the ws rpc connection")
		})

		t.Run("Should dial again at the next call", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToLogsBeforeEach(t)
			nodeUrl := suite.rpcNodeSettings.WsUrl
			suite.rpcNodeSettings.WsUrl = "ws://127.0.0.1:1"
			assert.ErrorContains(t, suite.subscribe(context.Background()), "failed to open the ws rpc connection")
			suite.rpcNodeSettings.WsUrl = nodeUrl

			assert.NoError(t, suite.subscribe(context.Background()))
		})
	})

	t.Run("Given the node stops answering", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a deadline exceeded error", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToLogsBeforeEach(t)
			suite.rpcNodeSettings.RequestTimeoutSeconds = 1
			proxy := newDroppableProxy(t, strings.TrimPrefix(suite.rpcNodeSettings.WsUrl, "ws://"))
			suite.rpcNodeSettings.WsUrl = "ws://" + proxy.listener.Addr().String()
			assert.NoError(t, suite.subscribe(context.Background()))
			proxy.mute()

			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			assert.ErrorIs(t, suite.subscribe(ctx), context.DeadlineExceeded)
			assert.NoError(t, ctx.Err())
		})
	})

	t.Run("Given the connection dropped", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reconnect", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToLogsBeforeEach(t)
			suite.rpcNodeSettings.RequestTimeoutSeconds = 1
			proxy := newDroppableProxy(t, strings.TrimPrefix(suite.rpcNodeSettings.WsUrl, "ws://"))
			suite.rpcNodeSettings.WsUrl = "ws://" + proxy.listener.Addr().String()
			assert.NoError(t, suite.subscribe(context.Background()))
			proxy.drop()

			// The call that notices the drop may fail; a later one must not.
			assert.Eventually(t, func() bool {
				return suite.subscribe(context.Background()) == nil
			}, 10*time.Second, 50*time.Millisecond)
		})
	})

	t.Run("Given the node answers", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep the connection usable after the dial", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToLogsBeforeEach(t)
			assert.NoError(t, suite.subscribe(context.Background()))

			assert.NoError(t, suite.subscribe(context.Background()))
		})

		t.Run("Should keep the subscription open past the request timeout", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToLogsBeforeEach(t)
			suite.rpcNodeSettings.RequestTimeoutSeconds = 1

			subscription, err := suite.sut.SubscribeFilterLogs(
				context.Background(),
				ethereum.FilterQuery{},
				make(chan types.Log),
			)
			if !assert.NoError(t, err) {
				return
			}
			defer subscription.Unsubscribe()

			select {
			case err := <-subscription.Err():
				t.Fatalf("the subscription ended: %v", err)
			case <-time.After(2 * time.Second):
			}
		})
	})

	t.Run("Given more addresses than one subscription accepts", func(t *testing.T) {
		t.Parallel()

		t.Run("Should deliver the logs of every address", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToLogsBeforeEach(t)
			client, collections := suite.createCollections(t)
			logs, _ := suite.subscribeToMints(t, collections)

			suite.mint(t, client, collections[0])
			suite.mint(t, client, collections[1])

			assert.ElementsMatch(t, collections, suite.receive(logs, 2))
		})

		t.Run("Should stop delivering once unsubscribed", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToLogsBeforeEach(t)
			client, collections := suite.createCollections(t)
			logs, subscription := suite.subscribeToMints(t, collections)

			subscription.Unsubscribe()
			suite.mint(t, client, collections[0])
			suite.mint(t, client, collections[1])

			assert.Empty(t, suite.receive(logs, 0))
		})

		t.Run("Should report a dropped connection", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToLogsBeforeEach(t)
			proxy := newDroppableProxy(t, strings.TrimPrefix(suite.rpcNodeSettings.WsUrl, "ws://"))
			suite.rpcNodeSettings.WsUrl = "ws://" + proxy.listener.Addr().String()
			_, subscription := suite.subscribeToMints(t, []common.Address{
				common_tests.RandomEthAddress(),
				common_tests.RandomEthAddress(),
			})

			proxy.drop()

			select {
			case err := <-subscription.Err():
				assert.ErrorContains(t, err, "close 1006")
			case <-time.After(logTimeout):
				t.Fatal("timed out waiting for the subscription error")
			}
		})
	})

	// Only separate subscriptions deliver a log twice.
	t.Run("Given the same address in two batches", func(t *testing.T) {
		t.Parallel()

		t.Run("Should deliver its log once per batch", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToLogsBeforeEach(t)
			client, collections := suite.createCollections(t)
			collection := collections[0]
			logs, _ := suite.subscribeToMints(t, []common.Address{collection, collection})

			suite.mint(t, client, collection)

			assert.Equal(t, []common.Address{collection, collection}, suite.receive(logs, 2))
		})
	})
}
