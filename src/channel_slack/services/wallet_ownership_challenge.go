package services

import (
	"context"
	"fmt"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
	runtime_common_interfaces "github.com/6022-labs/agentic-orchestrator/src/runtime_common/services/interfaces"
	"github.com/google/uuid"
)

const (
	WALLET_OWNERSHIP_CHALLENGE_EXPIRATION    = 5 * 60 // 5 minutes in seconds
	WALLET_OWNERSHIP_CHALLENGE_PATH_TEMPLATE = "wallet_ownership_challenge:%s"
)

type WalletOwnershipChallenge struct {
	cacheStorage runtime_common_interfaces.CacheStorageInterface
}

func NewWalletOwnershipChallenge(
	cacheStorage runtime_common_interfaces.CacheStorageInterface,
) *WalletOwnershipChallenge {
	return &WalletOwnershipChallenge{
		cacheStorage: cacheStorage,
	}
}

func (w *WalletOwnershipChallenge) IssueChallenge(ctx context.Context, userId string) (*uuid.UUID, error) {
	nonce := uuid.New()

	duration := time.Duration(WALLET_OWNERSHIP_CHALLENGE_EXPIRATION) * time.Second

	err := w.cacheStorage.Store(ctx,
		fmt.Sprintf(WALLET_OWNERSHIP_CHALLENGE_PATH_TEMPLATE, nonce.String()),
		userId,
		&duration,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to store challenge for nonce %s: %w", nonce.String(), err)
	}

	return &nonce, nil
}

func (w *WalletOwnershipChallenge) ConsumeChallenge(ctx context.Context, nonce *uuid.UUID) (*string, error) {
	if nonce == nil {
		return nil, fmt.Errorf("nonce cannot be nil")
	}

	userId, err := w.cacheStorage.Read(ctx, fmt.Sprintf(WALLET_OWNERSHIP_CHALLENGE_PATH_TEMPLATE, nonce.String()))
	if err != nil {
		return nil, fmt.Errorf("failed to read challenge for nonce %s: %w", nonce.String(), err)
	}
	if userId == nil {
		return nil, errors.NewValidationError("challenge", "not found or expired")
	}

	return userId, nil
}
