package collector

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/Gentleelephant/global-support/region-adapter/internal/client"
	"github.com/stretchr/testify/require"
)

func TestDefaultMetricGroupsAgainstPrometheus(t *testing.T) {
	baseURL := os.Getenv("REGION_ADAPTER_TEST_PROMETHEUS_URL")
	if baseURL == "" {
		t.Skip("REGION_ADAPTER_TEST_PROMETHEUS_URL is not set")
	}

	queryClient := client.New(baseURL, 30*time.Second)
	for _, group := range DefaultMetricGroups() {
		group := group
		t.Run(group.Name, func(t *testing.T) {
			for _, query := range group.Queries {
				query := query
				t.Run(query.Name, func(t *testing.T) {
					ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
					defer cancel()
					_, err := queryClient.Query(ctx, query.Expr)
					require.NoError(t, err)
				})
			}
		})
	}
}
