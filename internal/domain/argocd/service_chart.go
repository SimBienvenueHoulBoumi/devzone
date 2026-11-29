package argocd

import (
	"fmt"
)

// serviceCharts is the single source of truth mapping a service name to the
// chart directory under charts/ that carries it. A service absent here has no
// chart to deploy and is refused instead of falling back to a default chart.
// chart folder names, not namespaces: the texts match by chance
var serviceCharts = map[string]string{
	"postgres": "devzone-postgres",
	"mysql":    "devzone-mysql",
	"gitlab":   "devzone-gitlab",
}

// ServiceCharts returns a copy of the service to chart table, so callers can
// inspect every declared chart name without mutating the single source.
func ServiceCharts() map[string]string {
	out := make(map[string]string, len(serviceCharts))
	for svc, chart := range serviceCharts {
		out[svc] = chart
	}
	return out
}

// ChartForService returns the chart name declared for svc, or a clear error
// naming the service when no chart is declared for it. There is no default
// chart name.
func ChartForService(svc string) (string, error) {
	chart, ok := serviceCharts[svc]
	if !ok {
		return "", fmt.Errorf("no chart declared for service %s", svc)
	}
	return chart, nil
}
