package mysql

import (
	"context"
	"fmt"
	"time"
)

// Install installs MySQL through the GitOps repository and Argo CD. A declared
// repository and a running Argo CD are required before any resource is written.
// An already installed StatefulSet is adopted as it is: no volume, no secret
// and no namespace is deleted.
func Install(ctx context.Context, opts Options, args []string) int {
	e := newEnv(ctx, opts)
	ctxName, ok := e.moduleContext()
	if !ok {
		return 2
	}
	if !e.requireGitOps(ctxName) {
		return 1
	}
	if !e.kube.DevzoneContextSet(e.ctx, ctxName) {
		e.fail("cannot set the devzone context on %s", ctxName)
		return 1
	}
	e.line("▶ MySQL on cluster %s (namespace %s)…", ctxName, ns)
	if err := e.mysqlSecret(); err != nil {
		e.fail("%v", err)
		return 1
	}
	claim, code := e.claimChoose(ns)
	if code != 0 {
		return code
	}
	if code := e.applyApplication(claim); code != 0 {
		return code
	}
	if err := e.waitRollout(ctxName, ns); err != nil {
		e.fail("%v", err)
		return 1
	}
	if err := e.mysqlSecret(); err != nil {
		e.fail("%v", err)
		return 1
	}
	e.relayStart(ctxName, ns)
	e.line("✔ MySQL ready: 127.0.0.1:%s in the container", setting("MYSQL_PORT", "3306"))
	e.regenerate()
	return 0
}

// installClaim rewrites the Application on the requested PVC, keeping its
// data, then waits for the replacement StatefulSet to become ready.
func (e *env) installClaim(ctxName, namespace, claim string) int {
	if !e.requireGitOps(ctxName) {
		return 1
	}
	if !e.kube.DevzoneContextSet(e.ctx, ctxName) {
		e.fail("cannot set the devzone context on %s", ctxName)
		return 1
	}
	e.line("▶ MySQL on cluster %s (namespace %s, volume %s-mysql-0)…", ctxName, namespace, claim)
	if err := e.mysqlSecret(); err != nil {
		e.fail("%v", err)
		return 1
	}
	res, err := e.k("delete", "statefulset", "mysql", "--ignore-not-found")
	if err != nil {
		e.fail("%v", err)
		return 1
	}
	_ = res
	if code := e.applyApplication(claim); code != 0 {
		return code
	}
	if err := e.waitRollout(ctxName, namespace); err != nil {
		e.fail("%v", err)
		return 1
	}
	if err := e.mysqlSecret(); err != nil {
		e.fail("%v", err)
		return 1
	}
	e.relayStart(ctxName, namespace)
	e.line("✔ MySQL ready: 127.0.0.1:%s in the container", setting("MYSQL_PORT", "3306"))
	e.regenerate()
	return 0
}

// waitRollout polls the StatefulSet created by Argo CD until it is ready.
func (e *env) waitRollout(ctxName, namespace string) error {
	wait := setting("MYSQL_ATTENTE", "300")
	seconds := 0
	for seconds < atoi(wait) {
		res, err := e.k("rollout", "status", "statefulset/mysql", "--timeout=10s")
		if err == nil && res.Code == 0 {
			return nil
		}
		e.timing.sleep(5 * time.Second)
		seconds += 5
	}
	if e.opts.Err != nil {
		fmt.Fprintf(e.opts.Err, "devzone : catalog mysql : not ready after %ss: kubectl --context %s -n %s describe pod mysql-0\n", wait, ctxName, namespace)
	}
	return fmt.Errorf("mysql not ready")
}

// atoi parses a decimal timeout, defaulting to zero when it is not a number.
func atoi(value string) int {
	n := 0
	for _, r := range value {
		if r < '0' || r > '9' {
			return 0
		}
		n = n*10 + int(r-'0')
	}
	return n
}
