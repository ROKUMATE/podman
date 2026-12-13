//go:build !remote && linux

package generate

import (
	"testing"

	"github.com/opencontainers/runtime-tools/generate"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.podman.io/common/pkg/config"
	"go.podman.io/podman/v6/pkg/specgen"
)

func TestSecurityConfigureGeneratorCapsLabel(t *testing.T) {
	tests := []struct {
		name   string
		label  string
		capAdd []string
		want   []string
	}{
		{"label only", "chown,kill", nil, []string{"CAP_CHOWN", "CAP_KILL"}},
		{"cap-add extends the label", "chown,kill", []string{"NET_ADMIN"}, []string{"CAP_CHOWN", "CAP_KILL", "CAP_NET_ADMIN"}},
		{"cap-add already in the label", "chown,kill", []string{"kill"}, []string{"CAP_CHOWN", "CAP_KILL"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rtc, err := config.Default()
			require.NoError(t, err)
			g, err := generate.New("linux")
			require.NoError(t, err)

			s := specgen.NewSpecGenerator("alpine", false)
			s.Labels = map[string]string{"io.containers.capabilities": tt.label}
			s.CapAdd = tt.capAdd
			s.SeccompProfilePath = "unconfined"

			require.NoError(t, securityConfigureGenerator(s, &g, nil, rtc))
			assert.ElementsMatch(t, tt.want, g.Config.Process.Capabilities.Bounding)
			assert.ElementsMatch(t, tt.want, g.Config.Process.Capabilities.Effective)
		})
	}
}
