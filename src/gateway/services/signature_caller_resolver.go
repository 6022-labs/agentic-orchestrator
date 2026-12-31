package services

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/gateway/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/settings"
)

const (
	signedRequestTimestampHeader = "X-Agentic-Orchestrator-Timestamp"
	signedRequestNonceHeader     = "X-Agentic-Orchestrator-Nonce"
	signedRequestSignatureHeader = "X-Agentic-Orchestrator-Signature"

	signedRequestNonceCachePathTemplate = "auth/signed-requests/%s/%s"
	signatureCallerResolverPriority     = 20
)

// SignatureCallerResolver proves a wallet by the signature it put on this very request; each nonce works once.
type SignatureCallerResolver struct {
	siweSettings                *settings.SiweSettings
	signedRequestMessageBuilder interfaces.SignedRequestMessageBuilderInterface
	signatureVerifier           interfaces.SignatureVerifierInterface
	cacheStorage                interfaces.CacheStorageInterface
}

func NewSignatureCallerResolver(
	siweSettings *settings.SiweSettings,
	signedRequestMessageBuilder interfaces.SignedRequestMessageBuilderInterface,
	signatureVerifier interfaces.SignatureVerifierInterface,
	cacheStorage interfaces.CacheStorageInterface,
) *SignatureCallerResolver {
	return &SignatureCallerResolver{
		siweSettings:                siweSettings,
		signedRequestMessageBuilder: signedRequestMessageBuilder,
		signatureVerifier:           signatureVerifier,
		cacheStorage:                cacheStorage,
	}
}

func (r *SignatureCallerResolver) Priority() int {
	return signatureCallerResolverPriority
}

func (r *SignatureCallerResolver) Resolve(
	ctx context.Context,
	credentials *interfaces.CallerCredentials,
) (*interfaces.ResolvedCaller, error) {
	if credentials.Channel != "" || credentials.Header(signedRequestSignatureHeader) == "" {
		return nil, nil
	}

	signed := &signedRequestCredentials{
		Timestamp: credentials.Header(signedRequestTimestampHeader),
		Nonce:     credentials.Header(signedRequestNonceHeader),
		Signature: credentials.Header(signedRequestSignatureHeader),
	}
	if err := signed.validateAndSanitize(); err != nil {
		return nil, err
	}

	timestamp, _ := strconv.ParseInt(signed.Timestamp, 10, 64)
	maxAge := time.Duration(r.siweSettings.SignedRequestMaxAgeSeconds) * time.Second
	if age := time.Since(time.Unix(timestamp, 0)); age > maxAge || age < -maxAge {
		return nil, errors.NewUnauthorizedError(
			"signed_request_expired",
			"the request timestamp is outside the allowed window",
		)
	}

	message := r.signedRequestMessageBuilder.Build(
		credentials.Method,
		credentials.Path,
		credentials.Query,
		timestamp,
		signed.Nonce,
		credentials.Body,
	)
	wallet, err := r.signatureVerifier.Recover(message, signed.Signature)
	if err != nil {
		return nil, errors.NewUnauthorizedError("signature_invalid", "the signature can't be recovered")
	}

	// Kept twice the window so a nonce outlives every timestamp that could still pass.
	stored, err := r.cacheStorage.StoreIfAbsent(
		ctx,
		fmt.Sprintf(signedRequestNonceCachePathTemplate, strings.ToLower(wallet.Hex()), signed.Nonce),
		signed.Timestamp,
		2*maxAge,
	)
	if err != nil {
		return nil, err
	}
	if !stored {
		return nil, errors.NewUnauthorizedError("nonce_already_used", "this nonce was already used")
	}

	return &interfaces.ResolvedCaller{Id: wallet.Hex(), Method: metrics_interfaces.AuthMethodSignature}, nil
}
