package services

import (
	"fmt"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/settings"
	runtime_common_settings "github.com/6022-labs/agentic-orchestrator/src/runtime_common/settings"
	"go.uber.org/zap"
)

type DecentralizedDomainNameBuilder struct {
	logger                                  *zap.Logger
	blockchainSettings                      *runtime_common_settings.BlockchainSettings
	decentralizedDomainNameProviderSettings *settings.DecentralizedDomainNameProviderSettings
}

func NewDecentralizedDomainNameBuilder(
	logger *zap.Logger,
	blockchainSettings *runtime_common_settings.BlockchainSettings,
	decentralizedDomainNameProviderSettings *settings.DecentralizedDomainNameProviderSettings,
) *DecentralizedDomainNameBuilder {
	return &DecentralizedDomainNameBuilder{
		logger:                                  logger,
		blockchainSettings:                      blockchainSettings,
		decentralizedDomainNameProviderSettings: decentralizedDomainNameProviderSettings,
	}
}

func (b *DecentralizedDomainNameBuilder) BuildDomainName(agentName, collectionName string) string {
	domainName := fmt.Sprintf(
		"%s.%s.%d.6022.%s",
		agentName,
		collectionName,
		b.blockchainSettings.ChainId,
		b.decentralizedDomainNameProviderSettings.DomainExtension,
	)

	b.logger.Debug(
		"Built domain name",
		zap.String("agentName", agentName),
		zap.String("collectionName", collectionName),
		zap.String("domainName", domainName),
	)

	return domainName
}
