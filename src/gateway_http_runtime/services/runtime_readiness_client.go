package services

import (
	"context"
	"net/http"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/clients"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/helpers"
)

// readinessTimeout keeps probes of a stuck runtime from piling up.
const readinessTimeout = 2 * time.Second

type RuntimeReadinessClient struct {
	client clients.ClientWithResponsesInterface
}

func NewRuntimeReadinessClient(client clients.ClientWithResponsesInterface) *RuntimeReadinessClient {
	return &RuntimeReadinessClient{client: client}
}

func (c *RuntimeReadinessClient) Check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, readinessTimeout)
	defer cancel()

	rsp, err := c.client.GetReadyWithResponse(ctx)
	if err != nil {
		return c.runtimeUnavailable(err)
	}
	if rsp.StatusCode() != http.StatusNoContent {
		return c.runtimeUnavailable(helpers.UnexpectedStatusError(rsp.StatusCode(), rsp.Body))
	}
	return nil
}

func (c *RuntimeReadinessClient) runtimeUnavailable(cause error) error {
	return errors.NewUnavailableError("runtime_unavailable", "the runtime is unavailable", cause)
}
