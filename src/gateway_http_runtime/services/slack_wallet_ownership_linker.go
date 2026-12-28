package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/clients"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/helpers"
)

type SlackWalletOwnershipLinker struct {
	client clients.ClientWithResponsesInterface
}

func NewSlackWalletOwnershipLinker(client clients.ClientWithResponsesInterface) *SlackWalletOwnershipLinker {
	return &SlackWalletOwnershipLinker{client: client}
}

func (l *SlackWalletOwnershipLinker) Platform() enums.BridgePlatform {
	return enums.BridgePlatformSlack
}

func (l *SlackWalletOwnershipLinker) Link(ctx context.Context, challenge string, walletAddress string) error {
	body, err := json.Marshal(clients.RequestsSetWalletOwnershipToSlackUserRequest{
		Challenge:     &challenge,
		WalletAddress: &walletAddress,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	rsp, err := l.client.PostChannelsSlackWalletOwnershipWithBodyWithResponse(
		ctx,
		jsonContentType,
		bytes.NewReader(body),
	)
	if err != nil {
		return l.runtimeUnavailable(err)
	}
	// The runtime only mounts the channels it has enabled.
	if rsp.StatusCode() == http.StatusNotFound {
		return errors.NewNotFoundError("channel_disabled", "the slack channel is not enabled")
	}
	if rsp.StatusCode() == http.StatusBadRequest {
		return helpers.ToValidationError(rsp.Body)
	}
	if rsp.StatusCode() != http.StatusNoContent {
		return l.runtimeUnavailable(helpers.UnexpectedStatusError(rsp.StatusCode(), rsp.Body))
	}

	return nil
}

func (l *SlackWalletOwnershipLinker) runtimeUnavailable(cause error) error {
	return errors.NewUnavailableError("runtime_unavailable", "the runtime is unavailable", cause)
}
