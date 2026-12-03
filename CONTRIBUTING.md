# Contributing to devzone

## Prerequisites

- The library `devzone-core` is a private Go module, declared in `go.mod`. Your GitHub account needs read access to `SimBienvenueHoulBoumi/devzone-core`.
- Tell Go to fetch it directly, not through the public proxy: `go env -w GOPRIVATE=github.com/SimBienvenueHoulBoumi/devzone-core`. Git must be able to clone it (`gh auth login` or SSH).

## Languages

- The **code** is in English: identifiers, file names, comments, tests, messages and CLI commands.
- The **documentation** is in English too: README, `https://github.com/SimBienvenueHoulBoumi/devzone-core/blob/v0.1.8/lib/manage/docs/` and this file.

## Progressive switch by batch (#502)

All tracked code files are written in English. The Go checks `go run ./cmd/devzone-checks english`, `go run ./cmd/devzone-checks layout` and `go run ./cmd/devzone-checks names` scan them on every run: the English scan includes comments and test names (data and documentation are excluded by path), the layout scan applies the 250-line ceiling, and the names scan checks file and folder names.

## devzone charts

Each devzone service has a chart `charts/devzone-<service>`: folder name, `Chart.yaml`, common values and labels are fixed by the convention in [https://github.com/SimBienvenueHoulBoumi/devzone-core/blob/v0.1.8/lib/manage/docs/reference.md](https://github.com/SimBienvenueHoulBoumi/devzone-core/blob/v0.1.8/lib/manage/docs/reference.md#devzone-chart-convention).
The check `devzone-checks charts` verifies it.

## Shell script variables

In shell scripts, a variable followed by a non-ASCII character is written `${NAME}` (on macOS, `$NAME…` reads the character as part of the name). The check `cd core && go run ./lib/cmd/devzone-checks/... utf8` verifies it (#591).
