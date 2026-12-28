package interfaces

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/gateway/models/enums"
)

// WalletOwnershipLinkerInterface links a proven wallet to the user of one chat platform who asked for the challenge.
// Each platform provides its own into the "wallet_ownership_linkers" dig group.
type WalletOwnershipLinkerInterface interface {
	Platform() enums.BridgePlatform
	Link(ctx context.Context, challenge string, walletAddress string) error
}
