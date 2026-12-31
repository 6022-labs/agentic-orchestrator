package orchestrator_gateway_mvc

import (
	_ "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/common/mvc"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases"
	_ "github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/responses"
	"github.com/gofiber/fiber/v3"
)

const (
	LIST_AGENT_COLLECTIONS_ENDPOINT = "/agent-collections"
)

type AgentCollectionController struct {
	errorWriter          *mvc.ErrorWriter
	listAgentCollections use_cases.ListAgentCollectionsInterface
}

func NewAgentCollectionController(
	errorWriter *mvc.ErrorWriter,
	listAgentCollections use_cases.ListAgentCollectionsInterface,
) *AgentCollectionController {
	return &AgentCollectionController{
		errorWriter:          errorWriter,
		listAgentCollections: listAgentCollections,
	}
}

func (controller *AgentCollectionController) InitAuthenticatedRoutes(app fiber.Router) {
	// Just to satisfy the interface
}

func (controller *AgentCollectionController) InitUnauthenticatedRoutes(app fiber.Router) {
	app.Get(LIST_AGENT_COLLECTIONS_ENDPOINT, controller.ListAgentCollections)
}

// ListAgentCollections godoc
// @Summary      List agent collections
// @Description  Retrieves all available agent collections
// @Tags         agent-collections
// @Produce      json
// @Success      200 {array} responses.AgentCollectionResponse
// @Failure      502 {object} errors.UnavailableError "agent_registry_unavailable"
// @Router       /agent-collections [get]
func (controller *AgentCollectionController) ListAgentCollections(c fiber.Ctx) error {
	collections, err := controller.listAgentCollections.List(c.Context())
	if err != nil {
		return controller.errorWriter.Write(c, err)
	}

	return c.JSON(collections)
}
