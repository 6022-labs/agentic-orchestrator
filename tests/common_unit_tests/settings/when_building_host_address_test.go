package settings_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/common/settings"
	"github.com/stretchr/testify/assert"
)

func TestWhenBuildingHostAddress(t *testing.T) {
	t.Parallel()

	t.Run("Given no listen address", func(t *testing.T) {
		t.Parallel()

		hostSettings := settings.HostSettings{ListenAddress: "", ApiPort: 5001}

		t.Run("Should listen on all interfaces", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, ":5001", hostSettings.Address())
		})
	})

	t.Run("Given an IPv4 listen address", func(t *testing.T) {
		t.Parallel()

		hostSettings := settings.HostSettings{ListenAddress: "127.0.0.1", ApiPort: 5001}

		t.Run("Should join it with the port", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, "127.0.0.1:5001", hostSettings.Address())
		})
	})

	t.Run("Given an IPv6 listen address", func(t *testing.T) {
		t.Parallel()

		hostSettings := settings.HostSettings{ListenAddress: "::", ApiPort: 5001}

		t.Run("Should bracket it", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, "[::]:5001", hostSettings.Address())
		})
	})

	t.Run("Given a bracketed IPv6 listen address", func(t *testing.T) {
		t.Parallel()

		hostSettings := settings.HostSettings{ListenAddress: "[::1]", ApiPort: 5001}

		t.Run("Should keep one pair of brackets", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, "[::1]:5001", hostSettings.Address())
		})
	})
}
