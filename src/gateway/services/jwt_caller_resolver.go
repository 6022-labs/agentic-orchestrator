package services

import (
	"context"
	"strings"

	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/gateway/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/ethereum/go-ethereum/common"
)

const (
	authorizationHeader       = "Authorization"
	jwtCallerResolverPriority = 10
)

// JwtCallerResolver proves a wallet by the bearer JWT it signed in with.
type JwtCallerResolver struct {
	jwtManager interfaces.JwtManagerInterface
}

func NewJwtCallerResolver(jwtManager interfaces.JwtManagerInterface) *JwtCallerResolver {
	return &JwtCallerResolver{jwtManager: jwtManager}
}

func (r *JwtCallerResolver) Priority() int {
	return jwtCallerResolverPriority
}

func (r *JwtCallerResolver) Resolve(
	ctx context.Context,
	credentials *interfaces.CallerCredentials,
) (*interfaces.ResolvedCaller, error) {
	if credentials.Channel != "" {
		return nil, nil
	}
	scheme, token, found := strings.Cut(credentials.Header(authorizationHeader), " ")
	if !found || !strings.EqualFold(scheme, "bearer") || strings.TrimSpace(token) == "" {
		return nil, nil
	}

	wallet, err := r.jwtManager.VerifyJwtToken(ctx, token)
	if err != nil {
		return nil, err
	}

	return &interfaces.ResolvedCaller{
		Id:     common.HexToAddress(wallet).Hex(),
		Method: metrics_interfaces.AuthMethodJwt,
	}, nil
}
