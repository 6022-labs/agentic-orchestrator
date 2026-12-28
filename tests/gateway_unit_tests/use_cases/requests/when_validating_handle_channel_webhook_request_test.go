package requests_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/requests"
	"github.com/stretchr/testify/assert"
)

func WhenValidatingHandleChannelWebhookRequestBeforeEach() *requests.HandleChannelWebhookRequest {
	return &requests.HandleChannelWebhookRequest{
		Channel:     enums.BridgePlatformSlack,
		WebhookPath: "events",
		Method:      "POST",
	}
}

func TestWhenValidatingHandleChannelWebhookRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given an unknown channel", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a not found error", func(t *testing.T) {
			t.Parallel()
			request := WhenValidatingHandleChannelWebhookRequestBeforeEach()
			request.Channel = enums.BridgePlatform("discord")

			var notFoundErr *errors.NotFoundError
			assert.ErrorAs(t, request.Validate(), &notFoundErr)
			assert.Equal(t, "channel_webhook_not_found", notFoundErr.Code)
		})
	})

	t.Run("Given a known channel", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return no error", func(t *testing.T) {
			t.Parallel()
			request := WhenValidatingHandleChannelWebhookRequestBeforeEach()

			assert.NoError(t, request.Validate())
		})
	})
}
