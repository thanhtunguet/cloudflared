package v3

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"
)

func TestMetricsReuseWithinEachRegistry(t *testing.T) {
	t.Parallel()

	firstRegistry := prometheus.NewRegistry()
	first := NewMetrics(firstRegistry)
	first.IncrementFlows(0)
	second := NewMetrics(firstRegistry)
	second.IncrementFlows(0)

	families, err := firstRegistry.Gather()
	require.NoError(t, err)
	for _, family := range families {
		if family.GetName() == "cloudflared_udp_active_flows" {
			require.Equal(t, float64(2), family.Metric[0].Gauge.GetValue())
			secondRegistry := prometheus.NewRegistry()
			NewMetrics(secondRegistry).IncrementFlows(0)
			other, err := secondRegistry.Gather()
			require.NoError(t, err)
			require.NotEmpty(t, other)
			return
		}
	}
	t.Fatal("active flows metric missing")
}
