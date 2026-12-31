package services

import (
	"bytes"
	"context"
	"net/http"

	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/clients"
)

type SlackWebhookForwarder struct {
	client clients.ClientWithResponsesInterface
}

func NewSlackWebhookForwarder(client clients.ClientWithResponsesInterface) *SlackWebhookForwarder {
	return &SlackWebhookForwarder{client: client}
}

func (f *SlackWebhookForwarder) Platform() enums.BridgePlatform {
	return enums.BridgePlatformSlack
}

func (f *SlackWebhookForwarder) Forward(
	ctx context.Context,
	webhook *interfaces.ChannelWebhook,
) (*interfaces.ChannelWebhookReply, error) {
	body := bytes.NewReader(webhook.Body)

	switch webhook.Path {
	case "events":
		rsp, err := f.client.PostChannelsSlackWebhooksEventsWithBodyWithResponse(ctx, webhook.ContentType, body)
		if err != nil {
			return nil, f.runtimeUnavailable(err)
		}
		return f.toReply(rsp.HTTPResponse, rsp.Body), nil
	case "commands/add-agent-to-channel":
		rsp, err := f.client.PostChannelsSlackWebhooksCommandsAddAgentToChannelWithBodyWithResponse(
			ctx,
			webhook.ContentType,
			body,
		)
		if err != nil {
			return nil, f.runtimeUnavailable(err)
		}
		return f.toReply(rsp.HTTPResponse, rsp.Body), nil
	case "commands/list-agents-in-channel":
		rsp, err := f.client.PostChannelsSlackWebhooksCommandsListAgentsInChannelWithBodyWithResponse(
			ctx,
			webhook.ContentType,
			body,
		)
		if err != nil {
			return nil, f.runtimeUnavailable(err)
		}
		return f.toReply(rsp.HTTPResponse, rsp.Body), nil
	case "commands/remove-agent-from-channel":
		rsp, err := f.client.PostChannelsSlackWebhooksCommandsRemoveAgentFromChannelWithBodyWithResponse(
			ctx,
			webhook.ContentType,
			body,
		)
		if err != nil {
			return nil, f.runtimeUnavailable(err)
		}
		return f.toReply(rsp.HTTPResponse, rsp.Body), nil
	case "commands/verify-wallet-ownership":
		rsp, err := f.client.PostChannelsSlackWebhooksCommandsVerifyWalletOwnershipWithBodyWithResponse(
			ctx,
			webhook.ContentType,
			body,
		)
		if err != nil {
			return nil, f.runtimeUnavailable(err)
		}
		return f.toReply(rsp.HTTPResponse, rsp.Body), nil
	case "commands/pair-slack-user-to-human-agent":
		rsp, err := f.client.PostChannelsSlackWebhooksCommandsPairSlackUserToHumanAgentWithBodyWithResponse(
			ctx,
			webhook.ContentType,
			body,
		)
		if err != nil {
			return nil, f.runtimeUnavailable(err)
		}
		return f.toReply(rsp.HTTPResponse, rsp.Body), nil
	default:
		return nil, errors.NewNotFoundError("channel_webhook_not_found", "no such channel webhook")
	}
}

func (f *SlackWebhookForwarder) toReply(response *http.Response, body []byte) *interfaces.ChannelWebhookReply {
	return &interfaces.ChannelWebhookReply{
		StatusCode:  response.StatusCode,
		ContentType: response.Header.Get("Content-Type"),
		Body:        body,
	}
}

func (f *SlackWebhookForwarder) runtimeUnavailable(cause error) error {
	return errors.NewUnavailableError("runtime_unavailable", "the runtime is unavailable", cause)
}
