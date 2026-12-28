package requests

import (
	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/models/enums"
)

type HandleChannelWebhookRequest struct {
	Channel     enums.BridgePlatform
	WebhookPath string
	Method      string
	Path        string
	Query       string
	ContentType string
	Body        []byte
	Header      func(name string) string
}

func (r *HandleChannelWebhookRequest) Validate() error {
	if !enums.GetAllBridgePlatforms().Contains(r.Channel) {
		return errors.NewNotFoundError("channel_webhook_not_found", "no such channel webhook")
	}
	return nil
}
