package checks

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
)

// ciDNSService is the daemon service of the GitHub Actions runner. The service
// and its configuration folder are system paths of the CI, not a devzone
// runtime choice, so the name lives in this single constant.
const ciDNSService = "docker"

// defaultCIDNSDaemon is the daemon configuration file of a runner, the same
// path the shell script used.
const defaultCIDNSDaemon = "/etc/" + ciDNSService + "/daemon.json"

// ciDNSAddresses are the public DNS servers added to the runner daemon.
var ciDNSAddresses = []string{"1.1.1.1", "8.8.8.8"}

// ciDNSRefusal is the exact message the shell script printed outside CI.
const ciDNSRefusal = "ci-dns.sh: reserved for GitHub Actions (CI and GITHUB_ACTIONS must be true)"

// CIDNSOptions carries the inputs of the CI DNS setup.
type CIDNSOptions struct {
	Runner     exec.Runner
	DaemonPath string
}

// CIDNSReport is the result of the CI DNS setup.
type CIDNSReport struct {
	DaemonPath string
}

// normalizeCIDNSOptions fills the defaults of an options value.
func normalizeCIDNSOptions(opts CIDNSOptions) CIDNSOptions {
	if opts.Runner == nil {
		opts.Runner = exec.ExecRunner{}
	}
	if opts.DaemonPath == "" {
		opts.DaemonPath = defaultCIDNSDaemon
	}
	return opts
}

// ciDNSServiceTitle returns the service name with a capital first letter, as
// the historical message of the script spelled it.
func ciDNSServiceTitle() string {
	return strings.ToUpper(ciDNSService[:1]) + ciDNSService[1:]
}

// readCIDNSDaemon reads the daemon configuration and reports whether it was
// missing. An empty file counts as missing, as the shell test did.
func readCIDNSDaemon(path string) (map[string]json.RawMessage, bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return map[string]json.RawMessage{}, true, nil
		}
		return nil, false, fmt.Errorf("read %s: %w", path, err)
	}
	if len(data) == 0 {
		return map[string]json.RawMessage{}, true, nil
	}
	config := map[string]json.RawMessage{}
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, false, fmt.Errorf("read %s: %w", path, err)
	}
	if config == nil {
		config = map[string]json.RawMessage{}
	}
	return config, false, nil
}

// writeCIDNSDaemon writes the configuration, creating the folder; when the
// runner cannot write the system path, the sudo commands go through the Runner.
func writeCIDNSDaemon(ctx context.Context, r exec.Runner, path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		if _, err := r.Run(ctx, "sudo", []string{"mkdir", "-p", dir}, exec.Opts{}); err != nil {
			return err
		}
	}
	if err := os.WriteFile(path, data, 0o644); err == nil {
		return nil
	}
	tmp, err := os.CreateTemp("", "ci-dns-*.json")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	res, err := r.Run(ctx, "sudo", []string{"cp", name, path}, exec.Opts{})
	if err != nil {
		return err
	}
	if res.Code != 0 {
		return fmt.Errorf("sudo cp %s: exit code %d", path, res.Code)
	}
	return nil
}

// restartCIDNSDaemon restarts the runner daemon through the Runner.
func restartCIDNSDaemon(ctx context.Context, r exec.Runner) error {
	res, err := r.Run(ctx, "sudo", []string{"systemctl", "restart", ciDNSService}, exec.Opts{})
	if err != nil {
		return err
	}
	if res.Code != 0 {
		return fmt.Errorf("systemctl restart %s: exit code %d", ciDNSService, res.Code)
	}
	return nil
}

// waitCIDNSDaemon waits at most 20 seconds for the daemon to answer its info
// command, as the shell loop did.
func waitCIDNSDaemon(ctx context.Context, r exec.Runner) error {
	for i := 0; i < 20; i++ {
		res, err := r.Run(ctx, ciDNSService, []string{"info"}, exec.Opts{})
		if err == nil && res.Code == 0 {
			return nil
		}
		time.Sleep(time.Second)
	}
	return fmt.Errorf("ci-dns.sh: %s did not respond after 20 s", ciDNSServiceTitle())
}

// CheckCIDNS merges the public DNS into the runner daemon configuration and
// restarts the daemon, refusing outside GitHub Actions.
func CheckCIDNS(opts CIDNSOptions) (CIDNSReport, error) {
	opts = normalizeCIDNSOptions(opts)
	if os.Getenv("CI") != "true" || os.Getenv("GITHUB_ACTIONS") != "true" {
		return CIDNSReport{}, errors.New(ciDNSRefusal)
	}
	config, _, err := readCIDNSDaemon(opts.DaemonPath)
	if err != nil {
		return CIDNSReport{}, err
	}
	dns, err := json.Marshal(ciDNSAddresses)
	if err != nil {
		return CIDNSReport{}, err
	}
	config["dns"] = dns
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return CIDNSReport{}, err
	}
	data = append(data, '\n')
	ctx := context.Background()
	if err := writeCIDNSDaemon(ctx, opts.Runner, opts.DaemonPath, data); err != nil {
		return CIDNSReport{}, err
	}
	if err := restartCIDNSDaemon(ctx, opts.Runner); err != nil {
		return CIDNSReport{}, err
	}
	if err := waitCIDNSDaemon(ctx, opts.Runner); err != nil {
		return CIDNSReport{}, err
	}
	return CIDNSReport{DaemonPath: opts.DaemonPath}, nil
}

// RunCIDNS runs the CI DNS setup and returns its exit code.
func RunCIDNS(opts CIDNSOptions, out, errOut io.Writer) int {
	_, err := CheckCIDNS(opts)
	if err != nil {
		if errOut != nil {
			fmt.Fprintln(errOut, err)
		}
		return 1
	}
	return 0
}
