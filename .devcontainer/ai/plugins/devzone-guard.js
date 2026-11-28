// Guard for opencode 1.x: checks every shell tool call in devzone (Kubernetes-first).
// The call goes to the Go guard through DEVZONE_BIN or the devzone on PATH.
// Only the exact `devzone-guard/1 allow` line with exit code 0 permits a call.
// A missing, old, failing or timed-out guard refuses the call.
import { spawnSync } from "node:child_process"

const allowLine = "devzone-guard/1 allow"
const refusal = "devzone guard unavailable: command refused"

// guardFailure builds the refusal error, using the guard's own stderr when it
// has text so the agent sees why the call was blocked.
function guardFailure(result) {
  const stderr = String(result.stderr || "").trim()
  return new Error(stderr || refusal)
}

// checkCall sends one tool call to the guard and throws unless the guard
// announces protocol 1 on stdout and exits with status 0. Every other outcome
// is a refusal, including a spawn error or a timeout.
export function checkCall(tool, args, cwd) {
  const result = spawnSync(process.env.DEVZONE_BIN || "devzone", ["ai", "guard", "--protocol", "1"], {
    input: JSON.stringify({ tool, args, cwd }),
    encoding: "utf8",
    timeout: 3000,
  })
  const stdout = String(result.stdout || "").replace(/\r?\n$/, "")
  if (result.error || result.status !== 0 || stdout !== allowLine) {
    throw guardFailure(result)
  }
}

// DevzoneGarde registers the guard before each opencode 1.x tool execution.
export const DevzoneGarde = async (ctx) => {
  const cwd = ctx?.directory || ctx?.location?.directory || process.cwd()
  return {
    "tool.execute.before": async (input, output) => {
      checkCall(input.tool, output.args, cwd)
    },
  }
}
