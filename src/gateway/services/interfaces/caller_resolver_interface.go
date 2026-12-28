package interfaces

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/gateway/models/enums"
)

// CallerCredentials is what a request's caller presented to prove who they are.
type CallerCredentials struct {
	Method string
	Path   string
	Query  string
	Body   []byte
	// Channel is set on that channel's webhook only: a channel proves itself there and nowhere else, wallets the reverse.
	Channel enums.BridgePlatform
	// Header reads a request header, empty when absent.
	Header func(name string) string
}

// ResolvedCaller is a proven caller: a wallet address, or "channel:<platform>" for a chat platform.
type ResolvedCaller struct {
	Id string
	// Method labels the auth metric.
	Method string
}

// CallerResolverInterface proves a caller from one kind of credential.
// Each kind provides its own into the "caller_resolvers" dig group.
type CallerResolverInterface interface {
	// Priority orders the resolvers, lowest first; the first one to resolve a caller wins.
	Priority() int
	// Resolve returns nil when its credential is absent, or an error saying why it was refused.
	Resolve(ctx context.Context, credentials *CallerCredentials) (*ResolvedCaller, error)
}
