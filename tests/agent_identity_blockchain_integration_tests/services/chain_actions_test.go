package services_test

import (
	"context"
	"math/big"

	"github.com/6022-labs/agentic-orchestrator/tests/agent_identity_blockchain_integration_tests/fixtures"
	"github.com/ethereum/go-ethereum/common"
)

func (f *chainFixture) must(err error, action string) {
	f.t.Helper()
	if err != nil {
		f.t.Fatalf("failed to %s: %v", action, err)
	}
}

func (f *chainFixture) transferAgent(tokenId int64, to common.Address) {
	f.must(fixtures.TransferAgent(context.Background(), f.httpClient, f.anvilAccountSettings,
		f.stack.Collection, big.NewInt(tokenId), to), "transfer the agent")
}

func (f *chainFixture) setAgentAttribute(tokenId int64, key, value string) {
	f.must(fixtures.SetAgentAttribute(context.Background(), f.httpClient, f.anvilAccountSettings,
		f.stack.Collection, big.NewInt(tokenId), key, value), "set the agent attribute")
}

func (f *chainFixture) setAgentImage(tokenId int64, key, value string) {
	f.must(fixtures.SetAgentImage(context.Background(), f.httpClient, f.anvilAccountSettings,
		f.stack.Collection, big.NewInt(tokenId), key, value), "set the agent image")
}

func (f *chainFixture) removeAgentImage(tokenId int64, key string) {
	f.must(fixtures.RemoveAgentImage(context.Background(), f.httpClient, f.anvilAccountSettings,
		f.stack.Collection, big.NewInt(tokenId), key), "remove the agent image")
}

func (f *chainFixture) addAgentAddress(tokenId int64, addressType, value string) {
	f.must(fixtures.AddAgentAddress(context.Background(), f.httpClient, f.anvilAccountSettings,
		f.stack.Collection, big.NewInt(tokenId), addressType, value), "add the agent address")
}

func (f *chainFixture) removeAgentAddress(tokenId int64, addressType, value string) {
	f.must(fixtures.RemoveAgentAddress(context.Background(), f.httpClient, f.anvilAccountSettings,
		f.stack.Collection, big.NewInt(tokenId), addressType, value), "remove the agent address")
}

func (f *chainFixture) createMintProposal(agentName string) {
	f.must(fixtures.CreateMintProposal(context.Background(), f.httpClient, f.anvilAccountSettings,
		f.stack.Collection, agentName), "create the mint proposal")
}

func (f *chainFixture) refuseMintProposal(proposalId int64) {
	f.must(fixtures.RefuseMintProposal(context.Background(), f.httpClient, f.anvilAccountSettings,
		f.stack.Collection, big.NewInt(proposalId)), "refuse the mint proposal")
}
