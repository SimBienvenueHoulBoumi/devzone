# Workstation control without VS Code

.DEFAULT_GOAL := help
.PHONY: help hors-conteneur test-fonctionnel test-cli desinstaller uninstall secrets-app

# These commands control the container from the host: run in the container
# (which uses the host Docker, #291), they would create a second devzone next
# to the first, without fixing anything. In the container: /.dockerenv, or folder /workspaces/devzone
hors-conteneur:
	@if [ -f /.dockerenv ] || [ "$(CURDIR)" = /workspaces/devzone ]; then \
		echo "✖ make $(MAKECMDGOALS): run it on your machine (Mac or PC terminal), not in the devzone pod." >&2; \
		echo "  Here in the pod: devzone (state, modules), and the tools directly." >&2; \
		exit 1; fi

help: ## Lists the commands
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  make %-16s %s\n", $$1, $$2}'

.DEFAULT:
	@echo "✖ make $@ does not exist (make up, shell, stop, down, rebuild and status were removed): use devzone workspace start|shell|stop|status" >&2; exit 1

test-fonctionnel: hors-conteneur ## Functional tests: isolated devzone, built then removed (5 to 10 min)
	@go run github.com/SimBienvenueHoulBoumi/devzone-core/lib/cmd/devzone-pod-test

test-cli: hors-conteneur ## CLI tests in a real terminal: isolated devzone, then removed (10 to 15 min)
	@go run github.com/SimBienvenueHoulBoumi/devzone-core/lib/cmd/devzone-cli-test

desinstaller: hors-conteneur ## Removes Kubernetes objects of this devzone instance, after confirmation
	@bash "$$(go list -m -f '{{.Dir}}' github.com/SimBienvenueHoulBoumi/devzone-core)/lib/manage/devzone" uninstall

uninstall: hors-conteneur ## Removes Kubernetes objects of this devzone instance, after confirmation (alias of the remove target)
	@bash "$$(go list -m -f '{{.Dir}}' github.com/SimBienvenueHoulBoumi/devzone-core)/lib/manage/devzone" uninstall

# Writes the four repowarden secrets of devzone-core from the App's private key.
# Existing secrets are kept; FORCE=1 rewrites them; PEM=<file> picks the key
# (default: the newest .pem of ~/Downloads). The App ID defaults to the public one.
secrets-app: ## Pose les secrets repowarden de devzone-core (existants conservés ; FORCE=1, PEM=<fichier>)
	@go run github.com/SimBienvenueHoulBoumi/devzone-core/lib/cmd/devzone-app-secrets $(if $(FORCE),-force) $(if $(PEM),-pem "$(PEM)")
