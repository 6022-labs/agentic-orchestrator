package services_test

import (
	"context"
	"testing"

	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/gateway/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/6022-labs/agentic-orchestrator/tests/gateway_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenResolvingCallerByJwtTestingSuite struct {
	sut *services.JwtCallerResolver

	mockJwtManager *interfaces_mocks.MockJwtManagerInterface
}

func WhenResolvingCallerByJwtBeforeEach(t *testing.T) *WhenResolvingCallerByJwtTestingSuite {
	mockController := gomock.NewController(t)

	mockJwtManager := interfaces_mocks.NewMockJwtManagerInterface(mockController)

	return &WhenResolvingCallerByJwtTestingSuite{
		sut:            services.NewJwtCallerResolver(mockJwtManager),
		mockJwtManager: mockJwtManager,
	}
}

func generateJwtCredentials(authorization string) *interfaces.CallerCredentials {
	return &interfaces.CallerCredentials{
		Header: func(name string) string {
			if name == "Authorization" {
				return authorization
			}
			return ""
		},
	}
}

func TestWhenResolvingCallerByJwt(t *testing.T) {
	t.Parallel()

	t.Run("Given the credentials are on a channel webhook", func(t *testing.T) {
		t.Parallel()

		t.Run("Should resolve no caller", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerByJwtBeforeEach(t)
			credentials := generateJwtCredentials("Bearer token")
			credentials.Channel = enums.BridgePlatformSlack

			caller, err := suite.sut.Resolve(context.Background(), credentials)

			assert.NoError(t, err)
			assert.Nil(t, caller)
		})
	})

	t.Run("Given no authorization header", func(t *testing.T) {
		t.Parallel()

		t.Run("Should resolve no caller", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerByJwtBeforeEach(t)

			caller, err := suite.sut.Resolve(context.Background(), generateJwtCredentials(""))

			assert.NoError(t, err)
			assert.Nil(t, caller)
		})
	})

	t.Run("Given an authorization header that is not a bearer token", func(t *testing.T) {
		t.Parallel()

		t.Run("Should resolve no caller", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerByJwtBeforeEach(t)

			caller, err := suite.sut.Resolve(context.Background(), generateJwtCredentials("Basic dXNlcjpwYXNz"))

			assert.NoError(t, err)
			assert.Nil(t, caller)
		})
	})

	t.Run("Given a bearer scheme without a token", func(t *testing.T) {
		t.Parallel()

		t.Run("Should resolve no caller", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerByJwtBeforeEach(t)

			caller, err := suite.sut.Resolve(context.Background(), generateJwtCredentials("Bearer  "))

			assert.NoError(t, err)
			assert.Nil(t, caller)
		})
	})

	t.Run("Given the token is refused", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenResolvingCallerByJwtTestingSuite) {
			suite.mockJwtManager.EXPECT().
				VerifyJwtToken(gomock.Any(), "bad-token").
				Return("", assert.AnError).
				Times(1)
		}

		t.Run("Should return the error", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerByJwtBeforeEach(t)
			initSuite(suite)

			caller, err := suite.sut.Resolve(context.Background(), generateJwtCredentials("Bearer bad-token"))

			assert.ErrorIs(t, err, assert.AnError)
			assert.Nil(t, caller)
		})
	})

	t.Run("Given a valid token", func(t *testing.T) {
		t.Parallel()

		wallet := common_tests.RandomEthAddress()
		initSuite := func(suite *WhenResolvingCallerByJwtTestingSuite) {
			suite.mockJwtManager.EXPECT().
				VerifyJwtToken(gomock.Any(), "good-token").
				Return(wallet.Hex(), nil).
				Times(1)
		}

		t.Run("Should return the wallet labelled as a jwt caller", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerByJwtBeforeEach(t)
			initSuite(suite)

			caller, err := suite.sut.Resolve(context.Background(), generateJwtCredentials("bearer good-token"))

			assert.NoError(t, err)
			if assert.NotNil(t, caller) {
				assert.Equal(t, wallet.Hex(), caller.Id)
				assert.Equal(t, metrics_interfaces.AuthMethodJwt, caller.Method)
			}
		})
	})
}
