package factories

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_blockchain/clients"
	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/runtime_common/metrics/interfaces"
	runtime_common_settings "github.com/6022-labs/agentic-orchestrator/src/runtime_common/settings"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_common/transports"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	metricnoop "go.opentelemetry.io/otel/metric/noop"
)

func NewEthClient(
	rpcNodeSettings *runtime_common_settings.RpcNodeSettings,
	blockchainSettings *runtime_common_settings.BlockchainSettings,
	blockchainRpcMetrics metrics_interfaces.BlockchainRpcMetricsInterface,
) (clients.EthClientInterface, error) {
	rpcRoundTripper, err := transports.NewRpcRoundTripper(
		http.DefaultTransport,
		rpcNodeSettings.HttpUrl,
		blockchainRpcMetrics,
		strconv.FormatInt(blockchainSettings.ChainId, 10),
	)
	if err != nil {
		return nil, err
	}

	rpcClient, err := rpc.DialOptions(
		context.Background(),
		rpcRoundTripper.Origin(),
		rpc.WithHTTPClient(&http.Client{
			Timeout: time.Duration(rpcNodeSettings.RequestTimeoutSeconds) * time.Second,
			Transport: otelhttp.NewTransport(
				rpcRoundTripper,
				otelhttp.WithMeterProvider(metricnoop.NewMeterProvider()),
			),
		}),
	)
	if err != nil {
		return nil, err
	}

	return ethclient.NewClient(rpcClient), nil
}
