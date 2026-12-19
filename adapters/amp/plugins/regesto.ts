// Amp plugin launcher. Amp auto-discovers this file from
// ~/.config/amp/plugins/; `regesto-install` links it there instead of editing
// a settings file. Payload construction stays here, but parsing and context
// framing are owned by `regesto hook claude-session-start-v1`, not this
// plugin: Amp needs exactly that protocol's contract — a JSON payload naming
// the working directory in, plain-text context out — so it reuses it.
//
// Amp runs plugins with Bun, one plugin process per workspace folder. The
// linked launcher must load standalone, with no node_modules beside it, so it
// imports no host package and every host type below is structural.
import { spawn } from "node:child_process"
import { realpathSync } from "node:fs"
import path from "node:path"
import { fileURLToPath } from "node:url"

export const description = "Adds the Regesto knowledge-base claims for this folder's project to the first message of each thread."

// The instance is wherever this file really lives, three levels up — the same
// self-locating rule the bin/ shims use, so no instance path is baked in and
// the deployed symlink may be moved with the knowledge base. REGESTO_KB_ROOT
// still wins, for testing against another instance.
function kbRoot(): string {
  const override = process.env.REGESTO_KB_ROOT
  if (override) {
    return override
  }
  const self = realpathSync(fileURLToPath(import.meta.url))
  return path.resolve(path.dirname(self), "..", "..", "..")
}

// launch runs the protocol launcher without blocking the plugin's event loop
// and never rejects: every failure resolves to "" so the hook degrades to
// injecting nothing. A wedged launcher is killed after ten seconds, so it can
// delay a thread's first message by at most that much.
function launch(payload: string): Promise<string> {
  return new Promise((resolve) => {
    let child
    try {
      child = spawn(path.join(kbRoot(), "bin", "regesto-hook"), ["claude-session-start-v1"], {
        stdio: ["pipe", "pipe", "ignore"],
      })
    } catch {
      resolve("")
      return
    }
    let stdout = ""
    let settled = false
    const finish = (result: string) => {
      if (!settled) {
        settled = true
        clearTimeout(timer)
        resolve(result)
      }
    }
    const timer = setTimeout(() => {
      child.kill("SIGKILL")
      finish("")
    }, 10_000)
    child.stdout.setEncoding("utf8")
    child.stdout.on("data", (chunk: string) => {
      stdout += chunk
    })
    child.on("error", () => finish(""))
    child.on("close", (code: number | null) => finish(code === 0 ? stdout.trim() : ""))
    child.stdin.on("error", () => {})
    child.stdin.end(payload)
  })
}

type Message = { role: string }
type AgentStartContext = {
  system: { workspaceRoot: { toString(): string } | null }
  thread: { messages(options: { full: boolean; from: "start"; limit: number }): Promise<Message[]> }
}
type PluginAPI = {
  on(
    event: "agent.start",
    handler: (event: unknown, ctx: AgentStartContext) => Promise<{ message?: { content: string; display?: boolean } }>,
  ): unknown
}

// The thread's folder is the plugin process's workspace root: a runner that
// serves many folders starts one plugin process per folder. process.cwd() is
// the plugin's own directory, not the thread's, so it is never used.
function threadDirectory(ctx: AgentStartContext): string | undefined {
  const root = ctx.system.workspaceRoot?.toString()
  if (!root || !root.startsWith("file:")) {
    return undefined
  }
  return fileURLToPath(root)
}

// A thread's first prompt is the only one with no assistant reply before it.
// Reading the transcript, rather than remembering thread ids in memory, keeps
// one injection per thread across plugin restarts and Amp reloads.
async function isFirstPrompt(ctx: AgentStartContext): Promise<boolean> {
  const messages = await ctx.thread.messages({ full: true, from: "start", limit: 2 })
  return !messages.some((message) => message.role === "assistant")
}

export default function (amp: PluginAPI) {
  // agent.start appends the context to the user's first message, hidden from
  // the UI; later turns already see it in history. Never fail a turn on a
  // broken launcher — every layer of this design degrades gracefully, and a
  // thrown error would surface on the thread.
  amp.on("agent.start", async (_event, ctx) => {
    try {
      if (!(await isFirstPrompt(ctx))) {
        return {}
      }
      const dir = threadDirectory(ctx)
      if (!dir) {
        return {}
      }
      const context = await launch(JSON.stringify({ cwd: dir }))
      return context ? { message: { content: context, display: false } } : {}
    } catch {
      return {}
    }
  })
}
