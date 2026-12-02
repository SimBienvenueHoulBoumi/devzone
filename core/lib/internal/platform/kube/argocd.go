package kube

import (
	"context"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
)

// ArgoCDActive reports whether Argo CD is running in the services cluster:
// its namespace exists there. Service installers share this cluster-based
// check, so a local state file or a local folder can never stand in for the
// cluster.
func (k Kube) ArgoCDActive(ctx context.Context, contextName string) bool {
	res, err := k.AccountAdmin(ctx, contextName, "get", "namespace", config.NamespaceArgoCD)
	return err == nil && res.Code == 0
}
