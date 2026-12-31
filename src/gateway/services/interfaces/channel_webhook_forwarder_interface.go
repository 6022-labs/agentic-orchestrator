package interfaces

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/gateway/models/enums"
)

// ChannelWebhook is an authenticated call from a chat platform, passed on untouched.
type ChannelWebhook struct {
	Path        string
	ContentType string
	Body        []byte
}

// ChannelWebhookReply is returned to the platform as is: each one reads its own reply format.
type ChannelWebhookReply struct {
	StatusCode  int
	ContentType string
	Body        []byte
}

// ChannelWebhookForwarderInterface hands one chat platform's webhooks to the runtime.
// Each platform provides its own into the "channel_webhook_forwarders" dig group.
type ChannelWebhookForwarderInterface interface {
	Platform() enums.BridgePlatform
	// Forward fails NotFound on a webhook the platform doesn't have, Unavailable when the runtime can't be reached.
	// Any status the runtime answers is a reply.
	Forward(ctx context.Context, webhook *ChannelWebhook) (*ChannelWebhookReply, error)
}
