package helpers

import (
	"context"
	"net/http"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/clients"
)

// WithBotToken authenticates every call as the Slack app's bot.
func WithBotToken(botToken string) clients.RequestEditorFn {
	return func(_ context.Context, request *http.Request) error {
		request.Header.Set("Authorization", "Bearer "+botToken)
		return nil
	}
}
