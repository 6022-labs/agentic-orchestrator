package use_cases

import (
	"context"
	"fmt"
	"strings"

	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/common/helpers"
	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/gateway/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/requests"
	"github.com/samber/lo"
	"go.uber.org/dig"
)

type VerifyWalletForBridgeInterface interface {
	Verify(ctx context.Context, request *requests.VerifyWalletForBridgeRequest) error
}

type VerifyWalletForBridge struct {
	gatewayMetrics         metrics_interfaces.GatewayMetricsInterface
	signatureVerifier      interfaces.SignatureVerifierInterface
	walletOwnershipLinkers []interfaces.WalletOwnershipLinkerInterface
}

type VerifyWalletForBridgeParams struct {
	dig.In

	GatewayMetrics         metrics_interfaces.GatewayMetricsInterface
	SignatureVerifier      interfaces.SignatureVerifierInterface
	WalletOwnershipLinkers []interfaces.WalletOwnershipLinkerInterface `group:"wallet_ownership_linkers"`
}

func NewVerifyWalletForBridge(params VerifyWalletForBridgeParams) *VerifyWalletForBridge {
	return &VerifyWalletForBridge{
		gatewayMetrics:         params.GatewayMetrics,
		signatureVerifier:      params.SignatureVerifier,
		walletOwnershipLinkers: params.WalletOwnershipLinkers,
	}
}

func (uc *VerifyWalletForBridge) Verify(
	ctx context.Context,
	request *requests.VerifyWalletForBridgeRequest,
) (err error) {
	defer func() { uc.gatewayMetrics.RecordWalletVerification(ctx, err) }()

	if err := request.ValidateAndSanitize(); err != nil {
		return err
	}
	callerId, err := helpers.RequireCallerId(ctx)
	if err != nil {
		return err
	}

	recovered, err := uc.signatureVerifier.Recover(request.Challenge, request.Signature)
	if err != nil || strings.ToLower(recovered.Hex()) != callerId {
		return errors.NewValidationError("signature", "invalid signature")
	}

	walletOwnershipLinker, found := lo.Find(
		uc.walletOwnershipLinkers,
		func(linker interfaces.WalletOwnershipLinkerInterface) bool {
			return linker.Platform() == request.Platform
		},
	)
	if !found {
		return fmt.Errorf("unsupported platform: %s", request.Platform)
	}

	return walletOwnershipLinker.Link(ctx, request.Challenge, callerId)
}
