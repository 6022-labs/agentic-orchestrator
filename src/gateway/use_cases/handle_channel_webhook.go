package use_cases

import (
	"context"
	"fmt"

	"github.com/6022-labs/agentic-orchestrator/src/common/helpers"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/responses"
	"github.com/samber/lo"
	"go.uber.org/dig"
)

type HandleChannelWebhookInterface interface {
	Handle(
		ctx context.Context,
		request *requests.HandleChannelWebhookRequest,
	) (*responses.ChannelWebhookResponse, error)
}

type HandleChannelWebhook struct {
	callerAuthenticator      interfaces.CallerAuthenticatorInterface
	channelWebhookForwarders []interfaces.ChannelWebhookForwarderInterface
}

type HandleChannelWebhookParams struct {
	dig.In

	CallerAuthenticator      interfaces.CallerAuthenticatorInterface
	ChannelWebhookForwarders []interfaces.ChannelWebhookForwarderInterface `group:"channel_webhook_forwarders"`
}

func NewHandleChannelWebhook(params HandleChannelWebhookParams) *HandleChannelWebhook {
	return &HandleChannelWebhook{
		callerAuthenticator:      params.CallerAuthenticator,
		channelWebhookForwarders: params.ChannelWebhookForwarders,
	}
}

func (uc *HandleChannelWebhook) Handle(
	ctx context.Context,
	request *requests.HandleChannelWebhookRequest,
) (*responses.ChannelWebhookResponse, error) {
	if err := request.Validate(); err != nil {
		return nil, err
	}

	caller, err := uc.callerAuthenticator.Authenticate(ctx, &interfaces.CallerCredentials{
		Method:  request.Method,
		Path:    request.Path,
		Query:   request.Query,
		Body:    request.Body,
		Channel: request.Channel,
		Header:  request.Header,
	})
	if err != nil {
		return nil, err
	}

	channelWebhookForwarder, found := lo.Find(
		uc.channelWebhookForwarders,
		func(forwarder interfaces.ChannelWebhookForwarderInterface) bool {
			return forwarder.Platform() == request.Channel
		},
	)
	if !found {
		return nil, fmt.Errorf("unsupported channel: %s", request.Channel)
	}

	reply, err := channelWebhookForwarder.Forward(
		helpers.ContextWithCallerId(ctx, caller.Id),
		&interfaces.ChannelWebhook{
			Path:        request.WebhookPath,
			ContentType: request.ContentType,
			Body:        request.Body,
		},
	)
	if err != nil {
		return nil, err
	}

	return &responses.ChannelWebhookResponse{
		StatusCode:  reply.StatusCode,
		ContentType: reply.ContentType,
		Body:        reply.Body,
	}, nil
}
