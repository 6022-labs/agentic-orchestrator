package agent_identity_mvc

import (
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/common/mvc"
	"github.com/gofiber/fiber/v3"
)

const (
	LIST_AGENTS_ENDPOINT = "/agents"
	GET_AGENT_ENDPOINT   = "/agent/:agentCollectionAddress/:agentCollectionTokenId"
)

type AgentController struct {
	errorWriter *mvc.ErrorWriter
	getAgent    use_cases.GetAgentInterface
	listAgents  use_cases.ListAgentsInterface
}

func NewAgentController(
	errorWriter *mvc.ErrorWriter,
	getAgent use_cases.GetAgentInterface,
	listAgents use_cases.ListAgentsInterface,
) *AgentController {
	return &AgentController{
		errorWriter: errorWriter,
		getAgent:    getAgent,
		listAgents:  listAgents,
	}
}

func (controller *AgentController) InitRoutes(app fiber.Router) {
	app.Get(GET_AGENT_ENDPOINT, controller.GetAgent)
	app.Get(LIST_AGENTS_ENDPOINT, controller.ListAgents)
}

// GetAgent godoc
// @Summary      Get agent
// @Description  Retrieves details of a specific agent by collection address and token ID
// @Tags         Agent
// @Produce      json
// @Param        agentCollectionAddress path string true "Agent collection address"
// @Param        agentCollectionTokenId path int true "Agent collection token ID"
// @Success      200 {object} responses.AgentResponse
// @Failure      400 {object} errors.ValidationError
// @Failure      400 {object} errors.BadRequestError "invalid_params"
// @Failure      404 {object} errors.NotFoundError "agent_not_found"
// @Failure      500 {object} errors.InternalError "internal_error"
// @Router       /agent/{agentCollectionAddress}/{agentCollectionTokenId} [get]
func (controller *AgentController) GetAgent(c fiber.Ctx) error {
	request := new(requests.AgentByCollectionTokenIdRequest)
	if err := c.Bind().URI(request); err != nil {
		return controller.errorWriter.Write(c, apperrors.NewBadRequestError("invalid_params", err.Error()))
	}

	response, err := controller.getAgent.Get(c.Context(), request)
	if err != nil {
		return controller.errorWriter.Write(c, err)
	}

	return c.JSON(response)
}

// ListAgents godoc
// @Summary      List agents
// @Description  Retrieves a paginated list of agents with optional filtering
// @Tags         Agent
// @Produce      json
// @Param        page query int false "Page number"
// @Param        elementsPerPage query int false "Elements per page"
// @Param        sortDirection query string false "Sort direction (asc, desc)"
// @Param        sortBy query string false "Sort by field"
// @Param        isMinted query bool false "Filter on mint state (true = minted only, false = proposals only)"
// @Success      200 {object} responses.ListAgentsResponse
// @Failure      400 {object} errors.BadRequestError "invalid_query"
// @Failure      500 {object} errors.InternalError "internal_error"
// @Router       /agents [get]
func (controller *AgentController) ListAgents(c fiber.Ctx) error {
	request := new(requests.ListAgentsRequest)
	if err := c.Bind().Query(request); err != nil {
		return controller.errorWriter.Write(c, apperrors.NewBadRequestError("invalid_query", err.Error()))
	}

	resp, err := controller.listAgents.List(c.Context(), request)
	if err != nil {
		return controller.errorWriter.Write(c, err)
	}

	return c.JSON(resp)
}
