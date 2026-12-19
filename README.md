# Regesto

**Your agents consult a local knowledge base of plain Markdown files that you own.**

> *[Regèsto](https://it.wikipedia.org/wiki/Regesto)* (Latin *regĕsta*, “carried back”): an
> archivist’s register of an archive too large to read end to end—one short entry per
> document, recording its date, source, and subject.

Agents forget, compress, and rewrite their own memory. Regesto keeps what you want
preserved—decisions, preferences, conventions, environment facts—as one durable claim per
file.

Before an agent acts, the claims that matter for the project at hand are already in front
of it. Regesto is not only for code: anything a recorded claim could settle belongs in it,
from how a project is built to how this machine is set up.

## How it works

**1. Facts get in.** A claim can reach the base in four ways:

- tell a connected agent to remember something, and its `regesto-write` skill records it
  through a validated path;
- write one yourself with `regesto write`;
- let `regesto harvest` pick up what your agents write to their own native memory;
- run `regesto promote` on an exported conversation from a client that cannot reach your
  files.

**2. Regesto reconciles them.** `regesto cycle` normalizes new captures, finds the claim a
new one contradicts, marks the old one `superseded` instead of deleting it, rebuilds the
index and topic pages, and commits a clean pass. `regesto lint` reports contradictions and
schema breaks on demand.

**3. Agents consult them.** On most clients a session-start hook injects the slice of the
base that matches the current project, so an agent does not have to remember to look.
Mid-task it can search with `regesto search` or `regesto mcp`. Amp, Antigravity, Claude
Code, Codex, Copilot, Cursor, Hermes, OpenCode, and Pi are built in; any other client connects through
skills, MCP, or conversation exports.

**4. You keep them.** The base is a folder of Markdown you own and version in Git. It
stays greppable without Regesto installed, and any file-sync tool can carry it to another
machine.

## What a fact looks like

```markdown
---
id: dec-sessions-not-jwt
title: Sessions are server-side
type: decision
scope: project:aurora
subject: auth
relation: session-transport
status: active
source: human
---

Session state lives server-side. The cookie contains only an opaque identifier.

**Why:** revocation has to be immediate.
```

The `subject` and `relation` identify what the claim is about. If that decision changes,
Regesto can find the previous claim by that exact pair instead of by fuzzy similarity. It
then marks the old claim `superseded`, so the history stays visible and the two claims do
not silently contradict each other.

## How the base is laid out

```
INDEX.md                           generated manifest and controlled vocabulary
knowledge/facts/global/            claims that apply everywhere
knowledge/facts/projects/<name>/   claims scoped to one project, by canonical name
knowledge/topics/                  generated pages linking related claims
inbox/<agent>@<machine>/           raw captures awaiting normalization
adapters/                          per-agent glue: skills, hooks, instructions
archive/                           immutable raw sources
```

[SCHEMA.md](SCHEMA.md) is the full contract: what a claim is, the four claim types, and how
supersession works.

## How a folder gets its project name

Regesto names the project of the folder an agent works in, and uses that name to load the
right facts and to file new ones. Inside a git repository it takes the name of the `origin`
remote, so every clone and worktree of `aurora` is `aurora` wherever it lives. A folder with
no remote is named after itself. Run `regesto project -v` in a folder to see its name and
where it came from.

When a name comes out wrong, set it under `[projects]` in `config.toml`:

```toml
[projects]
# Rename: anything named aurora-2 is filed under aurora.
"aurora-2" = "aurora"
# One folder, by its full path.
"/home/me/work/scratch" = "beacon"
# * matches any one folder; the value * uses the name of the folder it matched.
"/home/me/work/*/agent" = "*"
```

The last form suits a workspace that keeps each project in one folder, with its
repositories and a folder that has no git remote, such as one where an agent runs for the
whole project. One line names `/home/me/work/aurora/agent` as `aurora`, and the same for
every other project, while the repositories keep the names their remotes give them. The
matched folder still goes through the renames above. Full paths and patterns win over the
remote.

## Quick start

This path covers the seven built-in integrations named above. For another client, skip
to [Connect another agent](#connect-another-agent).

### 1. Install Regesto

```bash
brew install prof18/tap/regesto
```

You can also use `go install github.com/prof18/regesto/cmd/regesto@latest` or download a
binary from [GitHub Releases](https://github.com/prof18/regesto/releases).

### 2. Create a knowledge base

```bash
regesto init --dir ~/regesto-kb --examples
cd ~/regesto-kb
```

This creates a local folder containing your facts, configuration, agent adapters, and
helper commands. The folder name and location are up to you. Remove `--examples` if you
want to start empty.

During initialization, Regesto detects supported agents installed on this machine and
adds them to `config.toml`. Check that the list matches the agents you want to connect:

```toml
integrations = ["antigravity", "claude", "codex", "copilot", "cursor", "hermes"]
```

Keep only the integrations you use. Detection only fills in the first version of this
list, and you can edit it at any time.

### 3. Connect the agents

```bash
regesto install --dry-run
regesto install
regesto doctor
```

The dry run shows planned changes and summarizes files already up to date. Installation
adds the appropriate skills and instructions, registers supported hooks, and backs up host
files before editing them. It is safe to run again.

`doctor` is read-only. It reports what is installed, what needs attention, and the exact
remediation for manual steps.

### 4. Start a new agent session

Open a new session from one of your projects so the agent reloads its hooks, skills, and
instructions. Then try:

> Remember that Regesto releases are built and signed on the release Mac.

The installed `regesto-write` skill records the fact through Regesto's validated write
path. In a future session, the agent can find that decision before acting.

That is the complete manual workflow. Automatic harvesting and multi-machine sync are
optional.

## What each built-in integration does

| Agent | How it consults Regesto | Setup notes |
|---|---|---|
| Amp | An auto-discovered plugin injects relevant context, hidden, on the first prompt of each thread | [Amp setup](docs/setup-amp.md) |
| Antigravity | A first-invocation hook injects relevant context as JSON steps before the first model call of each conversation | [Antigravity setup](docs/setup-antigravity.md) |
| Claude Code | A session-start hook injects relevant context automatically | [Claude Code setup](docs/setup-claude-code.md) |
| Hermes | A first-turn hook injects relevant context when its hook registration is current | [Hermes setup](docs/setup-hermes.md) |
| Copilot | A session-start hook injects relevant context as JSON before the first turn; the same install covers Copilot in VS Code | [Copilot setup](docs/setup-copilot.md) |
| Cursor | A sessionStart hook injects relevant context as JSON; the same install covers Cursor IDE and Cursor CLI | [Cursor setup](docs/setup-cursor.md) |
| Codex | Persistent instructions tell it when to search; skills provide the search and write procedures | [Codex setup](docs/setup-codex.md) |
| OpenCode | An auto-discovered plugin injects relevant context on the first message of each session | [OpenCode setup](docs/setup-opencode.md) |
| Pi | An auto-discovered extension injects relevant context on the first prompt of each session | [Pi setup](docs/setup-pi.md) |

Amp, Antigravity, Claude, Copilot, Cursor, Hermes, OpenCode, and Pi can enforce consultation at
their supported hook boundaries. Codex has no equivalent built-in startup hook, so its
consultation is instruction-driven. The [integration matrix](docs/agent-integration.md)
contains the exact capability reference.

## Connect another agent

Choose the first option your client supports:

| Client capability | Use |
|---|---|
| Local skills or a persistent instructions file | Configure a custom integration with the `generic` profile |
| Local stdio MCP servers | Launch `regesto mcp` from the client |
| Neither | Export the conversation and run `regesto promote` |

[Connect any agent to Regesto](docs/setup-other-agents.md) walks through each path. The
custom-agent section is intentionally more detailed because Regesto cannot safely guess
an unknown client's paths, memory format, or hook protocol.

## Optional: capture agent memory automatically

Direct writes are the safest way to preserve important facts. Regesto can also watch the
native memory of configured agents and turn new material into canonical facts:

```bash
regesto schedule install
regesto schedule status
```

The scheduled workflow runs two operations:

- `regesto harvest` copies new native-memory changes into `inbox/`;
- `regesto cycle` normalizes captures, resolves contradictions, rebuilds indexes, and
  commits a clean pass.

The first harvest only notes the memory your agents already have; it collects what changes
after that. To bring in that existing memory as well, answer yes when `regesto init` offers
it, or run `regesto harvest --backfill` once. It lands in `inbox/` like any other capture,
and the next `regesto cycle` turns it into facts.

Harvest reads Claude Code, Codex, and Hermes memory. Amp, Antigravity, Copilot, OpenCode, and
Pi keep no memory files, so harvest has nothing to collect from them.

On macOS, `schedule install` uses launchd. On other systems, schedule `regesto harvest`
and `regesto cycle` with your preferred job runner.

### Cycle health and external alerts

When a cycle is failing, `regesto context` on the machine that runs it puts the failure
reason and start time at the top of agent context. It also tells the agent to treat
generated indexes as stale. Amp, Antigravity, Claude, Copilot, Hermes, OpenCode, and Pi receive
that warning through their context hooks. Codex has no startup hook, so use `regesto
context` or `regesto schedule status` when diagnosing its instance.

Regesto does not send desktop notifications itself. A CLI cannot provide a consistent
click action across macOS, Linux, and other environments. If you want an external alert,
configure the executable or CLI you already use:

```toml
[notify]
command = "/absolute/path/to/my-notifier --fixed-option"
renag_hours = "24"
```

`notify.command` is whitespace-separated: the executable path and each fixed argument
must not contain spaces. Shell syntax, or a path with spaces, requires a wrapper script
at a whitespace-free path; the command is not run through a shell.

Regesto executes the command directly when the cycle starts failing, recovers, or reaches
the reminder interval. It appends the notification title and message as the final two
arguments and also sets these environment variables:

- `REGESTO_NOTIFY_KEY` — currently `cycle`;
- `REGESTO_NOTIFY_STATE` — `failing` or `ok`;
- `REGESTO_NOTIFY_TITLE`;
- `REGESTO_NOTIFY_MESSAGE`.

The command is optional; without it, cycle health still appears in agent context on the
cycle machine and in `regesto schedule status`. Set `on = "off"` to temporarily disable a
configured command, or `renag_hours = "0"` to report state transitions without reminders.
Because the command is not run through a shell, put pipelines, redirections, quoting, or
other shell behavior inside that wrapper script.

## More than one machine

Regesto has no sync server. Put the knowledge-base folder in a file-sync tool that keeps
a full local copy on each machine, and exclude `.state/` and `.git` from syncing.

Each machine harvests its own agents. Only one machine should run `regesto cycle` and own
the Git repository. See [multi-machine setup](docs/setup-sync.md) for the safe order and
failure modes.

## Everyday commands

Run commands from the knowledge-base directory, or pass
`--config /absolute/path/to/config.toml` after `regesto`.

| Command | Purpose |
|---|---|
| `regesto search` | Search facts by text, subject, relation, or scope |
| `regesto write` | Validate and record one structured fact |
| `regesto doctor` | Diagnose integration setup without changing files |
| `regesto install` | Install or refresh configured agent integrations |
| `regesto harvest` | Capture changes from configured agent memory |
| `regesto cycle` | Normalize captures, reconcile facts, rebuild indexes, and commit |
| `regesto promote` | Extract facts from an exported conversation |
| `regesto lint` | Validate the knowledge base and report contradictions |
| `regesto config` | Show the resolved instance configuration |

Use `regesto <command> --help` for the complete options.

## Updating and removing Regesto

After updating the binary, refresh the engine-owned files in the knowledge base:

```bash
cd ~/regesto-kb
regesto upgrade --dry-run
regesto upgrade
```

Regesto leaves files you changed alone and reports them. `--force` overwrites customized
engine-owned files only after backing them up.

To remove scheduled jobs, run `regesto schedule uninstall`. To disconnect an agent,
inspect `regesto install --dry-run --json`, then remove only the reported Regesto links,
hook entries, and the marked `regesto:section:start` / `:end` block from the agent's
instructions. Regesto does not remove host-owned configuration automatically.

## Documentation

- [Connect any agent](docs/setup-other-agents.md) — custom local agents, MCP clients, and
  conversation exports.
- [Integration matrix](docs/agent-integration.md) — exact capabilities and built-in
  profile metadata.
- [Multi-machine setup](docs/setup-sync.md) — sync rules and adding another machine.
- [Schema](SCHEMA.md) — what a fact is and how supersession works.
- [Design](DESIGN.md) — architecture and tradeoffs.
- [Contributing](CONTRIBUTING.md) — development workflow and compatibility rules.

## Requirements

Go 1.26 is required to build from source. Most commands are portable; the built-in
scheduler currently targets macOS launchd.

## License

MIT.
