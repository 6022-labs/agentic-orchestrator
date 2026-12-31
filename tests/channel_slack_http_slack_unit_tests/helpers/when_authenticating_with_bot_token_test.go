package helpers_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/helpers"
	"github.com/stretchr/testify/assert"
)

func TestWhenAuthenticatingWithBotToken(t *testing.T) {
	t.Parallel()

	t.Run("Given a request to Slack", func(t *testing.T) {
		t.Parallel()

		t.Run("Should send the bot token as a bearer credential", func(t *testing.T) {
			t.Parallel()

			request := &http.Request{Header: http.Header{}}

			err := helpers.WithBotToken("xoxb-token")(context.Background(), request)

			assert.NoError(t, err)
			assert.Equal(t, "Bearer xoxb-token", request.Header.Get("Authorization"))
		})
	})
}
