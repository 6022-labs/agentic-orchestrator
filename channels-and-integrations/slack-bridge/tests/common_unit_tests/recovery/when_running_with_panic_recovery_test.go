package recovery_test

import (
	"errors"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/channels-and-integrations/slack-bridge/src/common/recovery"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

type WhenRunningWithPanicRecoveryTestingSuite struct {
	sut  *recovery.PanicRecoverer
	logs *observer.ObservedLogs
}

func WhenRunningWithPanicRecoveryBeforeEach(_ *testing.T) *WhenRunningWithPanicRecoveryTestingSuite {
	core, logs := observer.New(zapcore.ErrorLevel)
	return &WhenRunningWithPanicRecoveryTestingSuite{
		sut:  recovery.NewPanicRecoverer(zap.New(core)),
		logs: logs,
	}
}

func TestWhenRunningWithPanicRecovery(t *testing.T) {
	t.Parallel()

	t.Run("Given the function panics", func(t *testing.T) {
		t.Parallel()

		run := func() error { panic("boom") }

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenRunningWithPanicRecoveryBeforeEach(t)

			err := suite.sut.Run("Task", run)

			assert.EqualError(t, err, "panicked: boom")
		})

		t.Run("Should log the panic with its fields and stack", func(t *testing.T) {
			t.Parallel()

			suite := WhenRunningWithPanicRecoveryBeforeEach(t)

			_ = suite.sut.Run("Task", run, zap.String("id", "42"))

			entries := suite.logs.FilterMessage("Task panicked").All()
			require.Len(t, entries, 1)
			fields := entries[0].ContextMap()
			assert.Equal(t, "boom", fields["panic"])
			assert.Equal(t, "42", fields["id"])
			assert.NotEmpty(t, fields["stack"])
		})
	})

	t.Run("Given the function fails", func(t *testing.T) {
		t.Parallel()

		expected := errors.New("failed")

		t.Run("Should return its error without logging", func(t *testing.T) {
			t.Parallel()

			suite := WhenRunningWithPanicRecoveryBeforeEach(t)

			err := suite.sut.Run("Task", func() error { return expected })

			assert.Same(t, expected, err)
			assert.Zero(t, suite.logs.Len())
		})
	})

	t.Run("Given the function succeeds", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return no error", func(t *testing.T) {
			t.Parallel()

			suite := WhenRunningWithPanicRecoveryBeforeEach(t)

			err := suite.sut.Run("Task", func() error { return nil })

			assert.NoError(t, err)
			assert.Zero(t, suite.logs.Len())
		})
	})
}
