package requests

import (
	"strings"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases/requests"
)

// CommandRequest is bound to strings fiber reuses after the request, so each To… copies what it keeps.
type CommandRequest struct {
	ChannelID string `form:"channel_id"`
	Text      string `form:"text"`
	UserID    string `form:"user_id"`
}

func (r *CommandRequest) ToListAgentInChannelRequest() *requests.ListAgentInChannelRequest {
	return &requests.ListAgentInChannelRequest{
		ChannelID: strings.Clone(r.ChannelID),
	}
}

func (r *CommandRequest) ToAddAgentToChannelRequest() *requests.AddAgentToChannelRequest {
	request := &requests.AddAgentToChannelRequest{ChannelID: strings.Clone(r.ChannelID)}
	request.TryParse(strings.Clone(r.Text))
	return request
}

func (r *CommandRequest) ToRemoveAgentFromChannelRequest() *requests.RemoveAgentFromChannelRequest {
	request := &requests.RemoveAgentFromChannelRequest{ChannelID: strings.Clone(r.ChannelID)}
	request.TryParse(strings.Clone(r.Text))
	return request
}

func (r *CommandRequest) ToVerifyWalletOwnershipRequest() *requests.VerifyWalletOwnershipRequest {
	// Usage hint: [no extra parameters for now]
	return &requests.VerifyWalletOwnershipRequest{
		UserId: strings.Clone(r.UserID),
	}
}

func (r *CommandRequest) ToPairSlackUserToHumanAgentRequest() *requests.PairSlackUserToHumanAgentRequest {
	request := &requests.PairSlackUserToHumanAgentRequest{RequesterSlackUserId: strings.Clone(r.UserID)}
	request.TryParse(strings.Clone(r.Text))
	return request
}
