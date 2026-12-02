package command

import (
	"io"
	"os"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/domain/ai/guard"
)

// runAIGuard runs the shared tool-call guard in the host program, using the
// process streams so the hook installed on the workstation gets the same
// protocol replies as the pod, without touching the disk or the network.
func runAIGuard(args []string, out, errOut io.Writer) int {
	return guard.RunArgs(args, os.Stdin, out, errOut, guard.HostAllowed())
}
