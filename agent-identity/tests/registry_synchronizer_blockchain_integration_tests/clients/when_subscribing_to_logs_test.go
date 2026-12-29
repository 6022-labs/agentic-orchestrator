package clients_test

import (
	"context"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer_blockchain/clients"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer_blockchain/settings"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/tests/common_tests/container_builders"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/stretchr/testify/assert"
)

type WhenSubscribingToLogsTestingSuite struct {
	rpcNodeSettings *settings.RpcNodeSettings
	sut             *clients.SubscriptionClient
}

func WhenSubscribingToLogsBeforeEach(_ *testing.T) *WhenSubscribingToLogsTestingSuite {
	rpcNodeSettings := &settings.RpcNodeSettings{
		WsUrl:                 container_builders.GetAnvilContainerBuilder().Create().WsUrl,
		RequestTimeoutSeconds: 10,
	}

	return &WhenSubscribingToLogsTestingSuite{
		rpcNodeSettings: rpcNodeSettings,
		sut:             clients.NewSubscriptionClient(rpcNodeSettings),
	}
}

func (s *WhenSubscribingToLogsTestingSuite) subscribe(ctx context.Context) error {
	subscription, err := s.sut.SubscribeFilterLogs(ctx, ethereum.FilterQuery{}, make(chan types.Log))
	if err == nil {
		subscription.Unsubscribe()
	}
	return err
}

// droppableProxy forwards tcp connections to the node until drop closes them.
type droppableProxy struct {
	listener net.Listener
	target   string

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
		go func() { _, _ = io.Copy(outbound, inbound) }()
		go func() { _, _ = io.Copy(inbound, outbound) }()
	}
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

	t.Run("Given the connection dropped", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reconnect", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToLogsBeforeEach(t)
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
	})
}
