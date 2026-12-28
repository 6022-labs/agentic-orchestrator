package services_test

import (
	"context"
	"testing"

	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/gateway/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	metrics_mocks "github.com/6022-labs/agentic-orchestrator/tests/gateway_mocks/metrics_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/gateway_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenAuthenticatingCallerTestingSuite struct {
	sut *services.CallerAuthenticator

	mockGatewayMetrics *metrics_mocks.MockGatewayMetricsInterface
	mockFirstResolver  *interfaces_mocks.MockCallerResolverInterface
	mockSecondResolver *interfaces_mocks.MockCallerResolverInterface
}

func WhenAuthenticatingCallerBeforeEach(t *testing.T) *WhenAuthenticatingCallerTestingSuite {
	mockController := gomock.NewController(t)

	mockGatewayMetrics := metrics_mocks.NewMockGatewayMetricsInterface(mockController)
	mockFirstResolver := interfaces_mocks.NewMockCallerResolverInterface(mockController)
	mockSecondResolver := interfaces_mocks.NewMockCallerResolverInterface(mockController)
	mockFirstResolver.EXPECT().Priority().Return(10).AnyTimes()
	mockSecondResolver.EXPECT().Priority().Return(20).AnyTimes()

	// Registered out of order: the authenticator sorts them by priority.
	sut := services.NewCallerAuthenticator(services.CallerAuthenticatorParams{
		Logger:          zap.NewNop(),
		GatewayMetrics:  mockGatewayMetrics,
		CallerResolvers: []interfaces.CallerResolverInterface{mockSecondResolver, mockFirstResolver},
	})

	return &WhenAuthenticatingCallerTestingSuite{
		sut:                sut,
		mockGatewayMetrics: mockGatewayMetrics,
		mockFirstResolver:  mockFirstResolver,
		mockSecondResolver: mockSecondResolver,
	}
}

func TestWhenAuthenticatingCaller(t *testing.T) {
	t.Parallel()

	credentials := &interfaces.CallerCredentials{Method: "GET", Path: "/agents"}

	t.Run("Given no resolver proves the caller", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenAuthenticatingCallerTestingSuite) {
			suite.mockFirstResolver.EXPECT().Resolve(gomock.Any(), credentials).Return(nil, nil).Times(1)
			suite.mockSecondResolver.EXPECT().Resolve(gomock.Any(), credentials).Return(nil, nil).Times(1)
			suite.mockGatewayMetrics.EXPECT().
				RecordAuth(gomock.Any(), metrics_interfaces.AuthMethodNone, false).
				Times(1)
		}

		t.Run("Should return an unauthorized error", func(t *testing.T) {
			t.Parallel()
			suite := WhenAuthenticatingCallerBeforeEach(t)
			initSuite(suite)

			caller, err := suite.sut.Authenticate(context.Background(), credentials)

			var unauthorizedErr *cb_errors.UnauthorizedError
			assert.ErrorAs(t, err, &unauthorizedErr)
			assert.Equal(t, "unauthorized", unauthorizedErr.Code)
			assert.Nil(t, caller)
		})
	})

	t.Run("Given every resolver refuses its credential", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenAuthenticatingCallerTestingSuite) {
			suite.mockFirstResolver.EXPECT().Resolve(gomock.Any(), credentials).Return(nil, assert.AnError).Times(1)
			suite.mockSecondResolver.EXPECT().Resolve(gomock.Any(), credentials).Return(nil, assert.AnError).Times(1)
			suite.mockGatewayMetrics.EXPECT().
				RecordAuth(gomock.Any(), metrics_interfaces.AuthMethodNone, false).
				Times(1)
		}

		t.Run("Should return an unauthorized error", func(t *testing.T) {
			t.Parallel()
			suite := WhenAuthenticatingCallerBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Authenticate(context.Background(), credentials)

			var unauthorizedErr *cb_errors.UnauthorizedError
			assert.ErrorAs(t, err, &unauthorizedErr)
			assert.Equal(t, "unauthorized", unauthorizedErr.Code)
		})
	})

	t.Run("Given the first resolver refuses its credential", func(t *testing.T) {
		t.Parallel()

		resolved := &interfaces.ResolvedCaller{Id: "0xabc", Method: metrics_interfaces.AuthMethodSignature}
		initSuite := func(suite *WhenAuthenticatingCallerTestingSuite) {
			suite.mockFirstResolver.EXPECT().Resolve(gomock.Any(), credentials).Return(nil, assert.AnError).Times(1)
			suite.mockSecondResolver.EXPECT().Resolve(gomock.Any(), credentials).Return(resolved, nil).Times(1)
			suite.mockGatewayMetrics.EXPECT().
				RecordAuth(gomock.Any(), metrics_interfaces.AuthMethodSignature, true).
				Times(1)
		}

		t.Run("Should fall through to the next resolver", func(t *testing.T) {
			t.Parallel()
			suite := WhenAuthenticatingCallerBeforeEach(t)
			initSuite(suite)

			caller, err := suite.sut.Authenticate(context.Background(), credentials)

			assert.NoError(t, err)
			assert.Equal(t, resolved, caller)
		})
	})

	t.Run("Given both resolvers prove a caller", func(t *testing.T) {
		t.Parallel()

		resolved := &interfaces.ResolvedCaller{Id: "0xabc", Method: metrics_interfaces.AuthMethodJwt}
		initSuite := func(suite *WhenAuthenticatingCallerTestingSuite) {
			suite.mockFirstResolver.EXPECT().Resolve(gomock.Any(), credentials).Return(resolved, nil).Times(1)
			suite.mockGatewayMetrics.EXPECT().
				RecordAuth(gomock.Any(), metrics_interfaces.AuthMethodJwt, true).
				Times(1)
		}

		t.Run("Should return the caller of the lowest priority", func(t *testing.T) {
			t.Parallel()
			suite := WhenAuthenticatingCallerBeforeEach(t)
			initSuite(suite)

			caller, err := suite.sut.Authenticate(context.Background(), credentials)

			assert.NoError(t, err)
			assert.Equal(t, resolved, caller)
		})
	})
}
