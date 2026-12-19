# Agent integration matrix

This is the advanced capability reference. For normal setup, use the
[main quick start](../README.md#quick-start) or
[custom-agent guide](setup-other-agents.md#custom-local-integration).

Regesto integrates by capability, not by product identity. A profile declares what a host
can expose: detection signals, Agent Skills targets and variant, always-loaded instructions,
hook protocol and safe registrar, native-memory sources, exclusions, and default trust. A
host gets deterministic consultation only when its declared hook injects Regesto context;
installing the same skills under a different product name does not create that guarantee.

## Built-in profile metadata

This table is checked against `adapters/profiles/*.json` in the test suite. Paths remain
home-relative here because profiles are machine-independent; `regesto config` and `regesto
doctor` show their resolved local values.

<!-- regesto:profile-matrix:start -->
| Profile | Display name | Detection | Skills | Instructions | Hooks | Memory | Exclusions | Default trust |
|---|---|---|---|---|---|---|---|---|
| `amp` | Amp | paths=`~/.config/amp`; commands=`amp` | variant=`portable`; targets=`~/.agents/skills` | targets=`~/.config/amp/AGENTS.md`; create=`true` | `claude-session-start-v1` / `amp-plugin-file-v1` / `~/.config/amp/plugins/regesto.ts` | `none` | none | `supervised` |
| `antigravity` | Antigravity CLI | paths=`~/.gemini/antigravity-cli`; commands=`agy` | variant=`portable`; targets=`~/.gemini/antigravity-cli/skills` | targets=`~/.gemini/GEMINI.md`; create=`true` | `antigravity-pre-invocation-v1` / `antigravity-hooks-json-v1` / `~/.gemini/config/hooks.json` | `none` | none | `supervised` |
| `claude` | Claude Code | paths=`~/.claude`; commands=`claude` | variant=`portable`; targets=`~/.claude/skills` | targets=`~/.claude/CLAUDE.md`; create=`false` | `claude-session-start-v1` / `claude-settings-json-v1` / `~/.claude/settings.json` | `markdown-glob-v1` / `~/.claude/projects/*/memory` | none | `supervised` |
| `codex` | Codex | paths=`~/.codex`; commands=`codex` | variant=`portable`; targets=`~/.agents/skills`; previous=`~/.codex/skills` | targets=`~/.codex/AGENTS.md`; create=`false` | none | `markdown-glob-v1` / `~/.codex/memories` | `raw_memories.md` | `supervised` |
| `copilot` | GitHub Copilot CLI | paths=`~/.copilot`; commands=`copilot` | variant=`portable`; targets=`~/.agents/skills`; previous=`~/.copilot/skills` | targets=`~/.copilot/instructions/regesto.instructions.md`; create=`true` | `copilot-session-start-v1` / `copilot-hooks-json-v1` / `~/.copilot/hooks/regesto.json` | `none` | none | `supervised` |
| `cursor` | Cursor | paths=`~/.cursor`; commands=`agent` | variant=`portable`; targets=`~/.cursor/skills` | targets=none; create=`false` | `cursor-session-start-v1` / `cursor-hooks-json-v1` / `~/.cursor/hooks.json` | `none` | none | `supervised` |
| `generic` | Generic integration | paths=none; commands=none | variant=`portable`; targets=none | targets=none; create=`false` | `none` / `none` | `none` | none | `quarantine` |
| `hermes` | Hermes | paths=`~/.hermes`; commands=`hermes` | variant=`portable`; targets=`~/.hermes/skills` | targets=`~/.hermes/SOUL.md`; create=`false` | `hermes-pre-llm-v1` / `hermes-config-yaml-v1` / `~/.hermes/config.yaml` | `markdown-glob-v1` / `~/.hermes/memories` | none | `quarantine` |
| `opencode` | OpenCode | paths=`~/.config/opencode`; commands=`opencode` | variant=`portable`; targets=`~/.agents/skills`; previous=`~/.config/opencode/skills` | targets=`~/.config/opencode/AGENTS.md`; create=`true` | `opencode-chat-message-v1` / `opencode-plugin-file-v1` / `~/.config/opencode/plugins/regesto.ts` | `none` | none | `supervised` |
| `pi` | Pi coding agent | paths=`~/.pi`; commands=`pi` | variant=`portable`; targets=`~/.agents/skills`; previous=`~/.pi/agent/skills` | targets=`~/.pi/agent/AGENTS.md`; create=`true` | `pi-before-agent-start-v1` / `pi-extension-file-v1` / `~/.pi/agent/extensions/regesto.ts` | `none` | none | `supervised` |
<!-- regesto:profile-matrix:end -->

`codex` has no hook entry in its profile. `generic` explicitly declares `none` hook and
memory capabilities so absence remains visible. Codex also excludes `raw_memories.md` from
harvest; exclusions and all raw profile fields are available in the profile JSON.

Amp, Codex, Copilot, OpenCode, and pi all read the shared `~/.agents/skills` directory as
well as their own, so their profiles install there and one copy of each skill serves all
five.
Claude Code, Antigravity, and Cursor do not read it, and Hermes reads it only when added
to its `skills.external_dirs`, so those keep their own directories.

Their `previous` targets are where earlier versions linked the skills. Every install
removes Regesto's links from those directories, and it removes only links that point at
this knowledge base's own skill copies.

Every built-in integration installs the same skill text. A machine that links
`~/.claude/skills` to `~/.agents/skills` therefore shares one copy across all of them, and
no host loads a Regesto skill twice — except OpenCode, where those stay separate
directories (see below).

Six profiles declare `memory: none`, because harvest reads markdown and their sessions
are in another format:

| Profile | Native session store |
|---|---|
| `amp` | threads stored by Amp's server, not on disk |
| `copilot` | SQLite |
| `antigravity` | JSONL plus SQLite under `~/.gemini/antigravity-cli/brain/` |
| `opencode` | structured JSON under `~/.local/share/opencode` |
| `pi` | structured files under `~/.pi/agent/sessions/` |

Amp, Copilot, Antigravity, OpenCode, and pi get an instructions file Regesto creates
(`create: true`), because none of them ships one. Amp, Copilot, OpenCode, and pi take the shared `~/.agents/skills`; Antigravity keeps
its own global `~/.gemini/antigravity-cli/skills`. The rest is per host:

- **Copilot** registers its hook in a Regesto-owned file,
  `~/.copilot/hooks/regesto.json`, which both Copilot CLI and Copilot in VS Code read.
- **Antigravity** registers under the `regesto` name in `~/.gemini/config/hooks.json`,
  inside a host-owned customization directory. The merge preserves hooks registered under
  other names. Regesto does not install into a repository's `.agents/skills/`, which is a
  per-workspace surface. These integrations are machine-global, and the hook resolves
  per-repo scope from the payload's `workspacePaths`.
- **OpenCode** and **pi** register by presence rather than by settings. OpenCode
  auto-discovers `~/.config/opencode/plugins/` and pi auto-discovers
  `~/.pi/agent/extensions/`, so Regesto links a launcher into each, and the linked file
  locates the instance itself. Pi also auto-discovers `~/.pi/agent/skills`, and OpenCode
  loads `~/.claude/skills` and `~/.config/opencode/skills` for Claude Code compatibility.
- **Amp** registers by presence too: it auto-discovers system plugins in
  `~/.config/amp/plugins/` and runs them with Bun, one plugin process per workspace
  folder. The launcher's `agent.start` handler adds the context, hidden, to the first
  prompt of each thread: the one with no assistant reply before it in the transcript, so
  a plugin reload never injects twice. It reads the thread's folder from the plugin's
  `workspaceRoot` (on a runner that serves many folders, each folder has its own plugin
  process) and speaks the `claude-session-start-v1` protocol, whose JSON `cwd` payload and
  plain-text output are exactly what Amp needs.
- **OpenCode**'s single launcher speaks both host APIs without host-package imports:
  OpenCode 2 reads its `setup()` and registers the prompt-admission hook, while OpenCode 1
  (1.18.29 or newer) calls its `server()` for the `chat.message` hook. Where
  `~/.claude/skills` is a separate directory, OpenCode sees the Regesto skill names twice.
  Every integration installs the same text, so whichever copy it serves is identical.

## Behavior and evidence

| Integration | Consultation path | Guarantee | Evidence in this repository |
|---|---|---|---|
| Antigravity CLI | first `PreInvocation` per conversation injects JSON `injectSteps` | deterministic on the first model call when registration is current | protocol, merge, fail-open, and installer contract tests; live-host verification is release evidence |
| Claude Code | `SessionStart` injects context | deterministic at the declared hook event | protocol, merge, fail-open, and installer contract tests; live-host verification is release evidence |
| Copilot CLI | `SessionStart` injects JSON `additionalContext` | deterministic at the declared hook event | protocol, merge, fail-open, and installer contract tests; live-host verification is release evidence |
| Cursor | `sessionStart` injects JSON `additional_context` | deterministic at the declared hook event | protocol, merge, fail-open, and installer contract tests; live-host verification is release evidence |
| Hermes | first `pre_llm_call` per session injects JSON context | deterministic on the first turn when registration is current | protocol, session-bound, YAML recipe, allowlist, and installer contract tests; live-host verification is release evidence |
| OpenCode | first user message per session injects context through the Regesto plugin | deterministic on the first turn of each session when the plugin link is current | protocol, link, fail-open, and installer contract tests; live-host verification is release evidence |
| Pi | first `before_agent_start` per session injects a persistent custom message | deterministic on the first turn of each session when the extension link is current | protocol, link, fail-open, and installer contract tests; live-host verification is release evidence |
| Amp | first prompt of each thread gets hidden context through the Regesto plugin's `agent.start` handler | deterministic on the first turn of each thread when the plugin link is current | link and installer contract tests; the protocol's own tests; live-host verification is release evidence |
| Codex | always-loaded instructions plus portable skills | advisory, not enforced | renderer and installer contract tests |
| Generic/custom | whichever declared targets and supported protocol the instance profile supplies | determined by declared capabilities | profile validation, renderer, and installer contract tests |

“Tested” here means automated fixtures cover the protocol and registration boundary. A
dated live-host result is separate: those release records belong in the validation ledger,
not in this matrix.

## Configure an unknown local host

The guided onboarding procedure is in
[Connect any agent to Regesto](setup-other-agents.md#custom-local-integration). For a
one-off local host, you do not need a built-in preset or any Go changes. The standalone
reference configuration is:

```toml
integrations = ["my-agent"]

[integrations.my-agent]
profile = "generic"
skills_dir = "~/.my-agent/skills"
instructions_file = "~/.my-agent/AGENTS.md"
trust = "quarantine"
```

If the host has a markdown memory directory, declare it explicitly:

```toml
memory_kind = "markdown-glob-v1"
memory_location = "~/.my-agent/memory"
```

Then inspect, install, and diagnose without opening a product-specific page:

```bash
regesto --config ~/regesto-kb/config.toml install --dry-run
regesto --config ~/regesto-kb/config.toml install
regesto --config ~/regesto-kb/config.toml doctor --integration my-agent
```

The generic profile never creates a host-owned instructions file and never guesses a hook
format. This `config.toml`-only setup is the normal path.

For a reusable preset or a compatible host hook, copy the instance file
`~/regesto-kb/adapters/profiles/generic.json` to
`~/regesto-kb/adapters/profiles/<id>.json`, then change its `id` to the filename ID.
Replace the `none` hook with a supported `protocol`, the `manual` registrar, and the host
settings path. Use an automatic registrar only when Regesto has a preservation-safe
implementation for that settings format. The install plan then prints the exact event
and command instead of rewriting an unfamiliar file.

## Hosts without local integration files

Use the local stdio MCP server when a client supports MCP. MCP addresses the instance
directly, so an MCP-only client does not need to appear in `integrations`:

```json
{
  "mcpServers": {
    "regesto": {
      "command": "regesto",
      "args": ["--config", "/Users/you/regesto-kb/config.toml", "mcp"]
    }
  }
}
```

If the client does not inherit your shell `PATH`, replace `regesto` with the output of
`command -v regesto`. The knowledge-base path must be absolute because MCP clients may not
expand `~`. The equivalent shell command is
`regesto --config ~/regesto-kb/config.toml mcp`. The server exposes search,
exact fact reads, project resolution, validated writes, the generated index, and fact
resources over stdin/stdout only. It writes diagnostics to stderr and opens no network
listener. MCP makes the tools available, but the client still needs persistent
instructions if consultation must be habitual rather than requested.

If a host supports neither local skills/instructions nor local MCP, export the
conversation and run `regesto promote <export>` from the knowledge-base directory. Regesto
never treats a silently skipped capability as an installation success: `regesto doctor`
reports `unsupported` for an intentionally absent capability, `manual` for a safe human
step, and `warning` or `error` when remediation is required.
