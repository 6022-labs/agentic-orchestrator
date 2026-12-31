package responses

import "github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"

type AgentPromptTemplateResponse struct {
	CollectionAddress string `json:"collectionAddress"`
	CollectionTokenId uint64 `json:"collectionTokenId"`
	Key               string `json:"key"`
	Content           string `json:"content"`
}

func AgentPromptTemplateResponseFromBroker(source *interfaces.BrokerPromptTemplate) *AgentPromptTemplateResponse {
	if source == nil {
		return nil
	}
	return &AgentPromptTemplateResponse{
		CollectionAddress: source.CollectionAddress,
		CollectionTokenId: source.CollectionTokenId,
		Key:               source.Key,
		Content:           source.Content,
	}
}
