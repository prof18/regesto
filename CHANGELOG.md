# Changelog

What changed, for the people using it. Each release's section is what the release
publishes as its notes — the local release scripts read it from here and refuse to prepare
or publish a version that has no section, so this file cannot fall behind.

## 0.8.6

**Amp is a built-in integration.** `regesto install` links portable skills into the shared
`~/.agents/skills`, adds a knowledge-base section to `~/.config/amp/AGENTS.md`, and links a
plugin into `~/.config/amp/plugins/`. On the first prompt of each Amp thread, the plugin
adds the knowledge-base context for the thread's folder, hidden from the thread view. This
covers threads from the CLI and from a local runner that serves several folders; threads
on Amp's cloud orbs do not get it. See [Amp setup](docs/setup-amp.md).

## 0.8.5

**A `[projects]` path can name many folders at once.** In a full path under `[projects]` in
`config.toml`, `*` now matches any one folder, and the value `*` uses the name of the folder
it matched. One line such as `"/home/me/work/*/agent" = "*"` names the `agent` folder of
every project in a workspace that keeps one folder per project, where that folder has no
git remote and would otherwise be filed under its own name. See
[How a folder gets its project name](README.md#how-a-folder-gets-its-project-name).

## 0.8.4

**Cursor is a built-in integration.** `regesto install` can link portable skills into
`~/.cursor/skills` and register a `sessionStart` hook in `~/.cursor/hooks.json` that
injects knowledge-base context as JSON `additional_context`. The same install covers
Cursor IDE and Cursor CLI. MCP stays a manual client step — see
[Cursor setup](docs/setup-cursor.md).

## 0.8.3

**`regesto upgrade` no longer leaves backups inside the skill folders.** Since 0.8.2, updating
a skill copy saved a `SKILL.md.regesto-backup.<timestamp>` file next to it. The next upgrade
then removed that file as stale, so `regesto upgrade --dry-run` never came back clean.
Regesto still makes the backup while it writes the new copy, and now deletes it once the
write has finished. Backups of your own files, such as `AGENTS.md` and hook configs, are
kept as before. The next upgrade removes any backups that 0.8.2 left behind.

## 0.8.2

**Fact writes and `regesto install` work on filesystems without hard links.** Regesto
published a new fact or rendered skill through a same-directory hard link, so a concurrent
create could never replace an existing file. SMB/CIFS mounts, and some NFS and FAT volumes,
reject hard links with "operation not supported". On those, install and fact writes failed
even though ordinary file creates worked.

Publication now tries each of these in turn:

1. Regesto makes a hard link, as before, where the filesystem supports one.
2. Otherwise it reserves the destination with an exclusive create, then renames the finished
   temporary file over that reservation.
3. If the client rejects rename as well, Regesto copies the file instead. Some SMB clients do
   reject rename, and a failed rename can delete the destination. A new file is copied into
   the reserved file. An install update is copied into the existing file, or into a fresh
   exclusive create.

When it creates a file, the copy still never overwrites another writer's file, but it is
not atomic. Readers can see a partial file, and an interrupted copy can leave a stub that
later creates refuse until you delete it. Local disks that support hard links behave as before.

**Every other write into your knowledge base stops depending on rename.** These steps all
ended in a bare rename:

- editing a fact through `regesto lint` or `regesto cycle`
- writing the manifest during `init` and `upgrade`
- adding an integration to `config.toml`
- saving harvest's per-machine baseline
- recording whether the last scheduled pass failed

On a share whose client rejects rename and deletes the destination when it fails, each of
these could lose the file it was writing. A field update could lose the fact it was editing.
They all use the same fallback now.

When the fallback replaces an executable, such as a `bin/` command or the engine copy in your
knowledge base, it never writes into the old file. Rewriting a running binary or shell script
in place would corrupt it, so Regesto removes the old name and publishes the new content as a
fresh file.

**Moving a file between directories works on those shares too.** Three steps move an existing
file: resolving a sync conflict, moving a fact out of an alias project directory, and
archiving a capture the normalizer has processed. They now try rename first. If the share
rejects it, they copy the file into its new directory with an exclusive create and then
remove the original. If the original cannot be removed, they delete the copy again, so one
fact never lives under two paths. An archive name that another writer already holds is
refused, and nothing overwrites it.

Three related fixes came with this:

- When a newer conflict copy wins, lint now archives a copy of the displaced content before
  it publishes the winner. The fact stays at its own path even if the step fails halfway.
- Two conflict copies of the same fact in one pass used to get the same archive name, and the
  second overwrote the first. Each now gets its own name.
- A scope move that cannot finish now puts the fact back byte for byte. Before, the fact was
  left rewritten but unmoved, a lint error that no repair retried. `regesto cycle` aborts on
  any lint error, so one failed move stopped every later pass until someone moved the file by
  hand.

## 0.8.1

**`regesto upgrade` now refreshes an engine copied into your knowledge base.** The
`bin/regesto-*` commands prefer `<knowledge base>/bin/regesto` over the engine on your PATH,
but outside a source checkout nothing ever updated that copy. After an upgrade to 0.8.0 it
could be an older engine that rejects the new profile field, so every `bin/regesto-*` command
failed with `unknown field "previous_targets"`. Upgrade now replaces that copy with the
engine running the upgrade. It doesn't create one where there was none, and it leaves
symlinks and source checkouts alone.

**The write skill now tells agents to drop `--dir` for global facts.** The writer rejects
`--dir` on a global claim, and agents copying the example command kept hitting that error.

Run `regesto upgrade` after installing to pick up both.

## 0.8.0

**Upgrade every synced machine's engine before any of them runs `regesto upgrade`.**
This version adds a field to the integration profiles in your knowledge base, and 0.7.1
refuses to load profiles it does not recognise. If a knowledge base syncs between machines,
install 0.8.0 on all of them first, then run `regesto upgrade` on one of them.

**Codex, Copilot, OpenCode, and pi now share one copy of the skills.** All four read the
shared `~/.agents/skills` folder as well as their own, so each Regesto skill used to load
twice in them. Regesto now links the skills into `~/.agents/skills` only. `regesto upgrade`
removes the links it left in `~/.codex/skills`, `~/.copilot/skills`,
`~/.config/opencode/skills`, and `~/.pi/agent/skills`, and only links that point at this
knowledge base's own skill copies; anything else in those folders stays. Claude Code,
Antigravity, and Hermes keep their own skills folders. If you set `skills_dir` for one of
the four to avoid duplicates, you can drop that override now.

**Every agent now gets the same skill text.** Claude Code's search skill no longer runs the
search before it loads; it calls the search command with your actual query, like every
other agent. The old shortcut put Claude-only syntax into folders other agents read, and
invoking it without a query printed the whole index. The
`OPENCODE_DISABLE_CLAUDE_CODE_SKILLS` advice from 0.7.0 no longer applies: when OpenCode
sees a Regesto skill twice, both copies are identical.

After upgrading, start new sessions in your agents so they reload their skills.

## 0.7.1

**The OpenCode plugin now works with OpenCode 2.** OpenCode 2 replaced its plugin API,
and plugins written for OpenCode 1 do not load there, so OpenCode 2 sessions started
without the knowledge-base context. The linked launcher now serves both generations from
one file: OpenCode 2 appends the index and the facts scoped to your repository to the
first message of each session, while OpenCode 1 (1.18.29 or newer) keeps the previous
behavior. Existing installs only need `regesto upgrade` after installing this version,
then a restart of OpenCode.

## 0.7.0

**New built-in integration: the Pi coding agent.** pi auto-discovers an extension Regesto
links into `~/.pi/agent/extensions/`, and that extension injects the knowledge-base index
and the facts scoped to the working directory as a persistent message on the first prompt
of every session — the same deterministic consultation Claude Code gets, with no settings
file edited. The integration also links the portable skills into `~/.pi/agent/skills` and
creates `~/.pi/agent/AGENTS.md` with the marked knowledge-base section. pi keeps no
markdown memory, so harvesting is unchanged. On machines where the shared
`~/.agents/skills` already carries Regesto skills, override `skills_dir` for pi so it does
not load two copies of the same names.

**New built-in integration: OpenCode.** OpenCode auto-discovers a plugin Regesto links
into `~/.config/opencode/plugins/`, and that plugin injects the knowledge-base index and
the facts scoped to the current repository on the first message of every session — the
same deterministic consultation Claude Code gets, with no settings file edited. The
integration also links the portable skills into `~/.config/opencode/skills` and creates
`~/.config/opencode/AGENTS.md` with the marked knowledge-base section. OpenCode keeps no
markdown memory, so harvesting is unchanged. On machines that also run the Claude
integration, set `OPENCODE_DISABLE_CLAUDE_CODE_SKILLS=1` so OpenCode does not load the
duplicate Claude-variant skills from `~/.claude/skills`.

## 0.6.0

**You can now import the memory your agents already have.** Until now the first harvest
only noted existing memory as a starting point and collected what changed after it, so
anything written before Regesto never reached the knowledge base. Run
`regesto harvest --backfill` once to copy that memory into `inbox/`, or name agents to
limit it, for example `regesto harvest --backfill claude`. The notes wait in the inbox
until the next `regesto cycle` turns them into facts, so you can look through them first.
Running it again does not import the same files twice. Scheduled harvests never import on
their own.

`regesto init` now offers the import right after you pick your agents, showing how many
memory files each one has. Harvest reads Claude Code, Codex, and Hermes memory; Copilot and
Antigravity keep no memory files.

On a machine that was already harvesting, the import can include notes an earlier harvest
collected. The normalizer skips facts it already has, so expect a longer first cycle rather
than duplicate facts.

## 0.5.0

**Two new built-in integrations: GitHub Copilot CLI and Antigravity CLI.** Both inject
relevant context through a hook at the start of a conversation, like Claude Code, and get
the search and write skills. The Copilot install also covers Copilot in VS Code, which
reads the same skills, instructions, and hooks. See
[Copilot setup](docs/setup-copilot.md) and [Antigravity setup](docs/setup-antigravity.md).

**Choosing agents no longer means editing `config.toml` by hand.** `regesto init` now
shows a checklist of the agents it detected, so you can pick which ones to connect. Pass
`--integrations claude,codex` to skip the checklist (for example in scripts). On an
existing knowledge base, `regesto integrations add <id>` and
`regesto integrations remove <id>` change the list and leave your comments in
`config.toml` alone. Run `regesto integrations` without ids to get the checklist. The
command only edits the config: run `regesto install` afterwards.

**Output uses plain words.** Help, errors, and reports say "knowledge base", "agents",
and "notes" instead of internal terms. `init` ends with a short summary and numbered next
steps. `doctor` starts with one merged "What to do" list. `install` and `upgrade` group
their changes by agent. Newly generated `config.toml` files have shorter comments that
say when a setting is worth changing. JSON and key=value output have not changed.

**Inbox processing picks its default agent from what you connected.** It uses Claude
Code (Sonnet, low effort) and Codex (Luna, high effort) when either is connected. If
neither is, it falls back to Copilot, Antigravity, or Hermes, preferring connected ones
over ones that are only installed. A normalize command you set yourself still wins, and it
can now take the prompt as a `{prompt}` argument, for CLIs that don't read it from stdin.

## 0.4.2

The command-line output is easier to scan. The main help now groups commands by purpose,
and command help works without an existing instance. Install,
lint, normalize, schedule, and related reports now use clearer headings, spacing, and
summaries; healthy details are condensed unless they need attention.

`regesto doctor` now opens with a readable status summary and remediation steps. Use
`regesto doctor --verbose` when you need healthy artifacts and the full trust rules as
well. Machine-readable JSON and MCP output remain unchanged, so existing automation can
continue to consume the same reports.

## 0.4.1

**macOS release binaries are now Developer ID signed and notarized.** Background jobs
installed with `regesto schedule install` can therefore be attributed to the identified
developer instead of appearing in System Settings as items from an unidentified developer.

Release preparation now runs on the signing Mac and stops with reviewable archives and
checksums before any publication. Publishing remains an explicit second command and then
starts the Homebrew tap's existing secret-free updater. Apple signing certificates and
notarization credentials are never copied into GitHub Actions. Linux binaries and the
installation commands are unchanged.

## 0.4.0

**Integrations are now capability-driven instead of hardcoded to Claude Code and
Codex.** A declarative profile describes detection, skills, instructions, hooks,
native-memory sources, and default trust. Built-in profiles cover Claude Code,
Codex, Hermes, and a generic local integration; additional local profiles can be
added without changing the engine. Configuration now uses `integrations = [...]` and
per-integration override sections; old single-user instances are updated manually rather
than carrying an automatic migration layer.

`regesto install` now plans and applies those profiles through the Go engine. Its
versioned JSON dry-run reports canonical targets, ownership, current and intended
state, backups, and the exact action before anything is written. Shared skill or
instruction targets are reconciled once, generated artifacts carry ownership
markers, hooks are registered through declared protocols, and symlink or path
escapes are refused.

**Every integration gets portable Regesto skills.** Claude keeps its tailored
variant while Codex, Hermes, and generic integrations receive the same search,
write, and promote workflows through stable instance shims. Instruction blocks
use bounded markers, preserve host-owned text, and can be installed into more than
one declared target without duplicating content.

Native Markdown memory can now be harvested from every declared source with a
separate persisted baseline. Overlapping declarations deduplicate publication,
untrusted sources remain quarantined, and all reads
and writes stay within descriptor-verified roots. No proprietary cloud-memory
connector or network transport was added.

**A local stdio MCP server exposes Regesto resources and tools.** `regesto mcp`
implements the 2025-06-18 initialize lifecycle, tools, resources, bounded JSON-RPC
framing, and clean EOF shutdown using the same validation and trust rules as the
CLI. It listens on no socket and writes only protocol messages to stdout.

`regesto doctor [--integration ID] [--json]` provides deterministic, read-only
diagnostics for detection, installed artifacts, capabilities, memory, and trust,
with concrete remediation. The documentation now includes a profile-derived
capability matrix and setup recipes for Claude Code, Codex, Hermes, generic local
tools, and MCP clients.

**Cycle alert delivery is now explicit and portable.** Regesto no longer posts built-in
desktop notifications through macOS `osascript` or Linux `notify-send`; the former opens
Script Editor when clicked and neither backend can offer one coherent CLI interaction.
External alerts are sent only when `[notify].command` names a user-chosen executable. The
existing argument and `REGESTO_NOTIFY_*` environment contract is unchanged. Independently
of that optional delivery, the current failure reason and age now appear at the top of
agent context, so an agent is warned before relying on stale generated indexes.

**If you are upgrading an existing 0.3.x instance, configure `[notify].command` if you
want external alerts.** With no command, desktop alerts stop after the upgrade; see the
[README alert configuration](README.md#cycle-health-and-external-alerts) for the small
configuration block.

The release gate now builds the engine away from its knowledge-base instance and
drives init, inert install dry-run, install, doctor, lint, upgrade, and an MCP
handshake inside a disposable HOME.

## 0.3.1

**Scheduled cycles can now find normalisers installed outside macOS's system paths.**
LaunchAgents do not read shell startup files and launchd gives them only
`/usr/bin:/bin:/usr/sbin:/sbin` by default. A normal terminal could therefore run
`claude` and `codex` while the hourly cycle could find neither—common on Apple Silicon,
where Homebrew installs them under `/opt/homebrew/bin`. Harvesting and linting kept
running, but raw captures stayed in the inbox instead of becoming facts.

`regesto schedule install` now gives both jobs a deterministic `PATH`. It includes the
directories of the configured normaliser and notifier commands found during installation,
then stable user, Homebrew and system locations. It deliberately does not copy the entire
interactive `PATH`, which can contain temporary agent-session or version-manager directories
that disappear while the LaunchAgent keeps running. The same environment also covers
interpreters such as `node`; hardcoding only the path to `claude` or `codex` would not.

Installations with an uncommon tool location can add it without replacing the safe defaults:

```toml
[schedule]
extra_path = "~/.local/share/mise/shims"
```

New schedules get the fix automatically. After upgrading an existing installation, run
`regesto --config /path/to/regesto-kb/config.toml schedule install` once to rewrite and
reload its current jobs. No fact format or schema changed.

## 0.3.0

**The cycle now tells you when it has stopped working.** It aborts on the first validation
error and commits nothing, which is the right call — applying half a reconciliation is worse
than applying none. But it runs unattended, so until now the only trace of a failure was an
exit code and a line in `.state/<machine>/logs/`, and nothing about the knowledge base looks
wrong from the outside while it is broken. Meanwhile every hour adds facts that are written
but never committed, reconciliations that never apply, and an `INDEX.md` that agents keep
reading as current.

A failing cycle now sends a notification naming the file that broke it, and another when it
recovers. While it stays broken you get one reminder a day, not one an hour — an alert that
fires every hour is an alert you mute, and a muted channel loses the next real failure too.
A working pass says nothing at all.

macOS uses `osascript` and Linux `notify-send`, so this works without installing anything.
To send alerts somewhere else — a phone, a chat channel — point `[notify].command` at any
program and it receives the title and message as its last two arguments, plus
`$REGESTO_NOTIFY_TITLE`, `$REGESTO_NOTIFY_MESSAGE`, `$REGESTO_NOTIFY_STATE` and
`$REGESTO_NOTIFY_KEY` in its environment:

```toml
[notify]
on = "off"                     # default is on wherever a notifier exists
command = "~/bin/my-notifier"  # receives: <title> <message>
renag_hours = "24"             # 0 to report each transition once and never nag
```

**`regesto schedule status` now reports whether the cycle is working, not just whether it is
installed.** It prints how long ago the last clean pass was, or how long it has been failing.
This is the half the cycle cannot report on itself: a job that never fires — unloaded, or
holding a path to an engine that has moved — never reports a failure either, and a stale
last-clean-pass is the only evidence of it. It also warns when notifications are turned off,
so a silent instance is never silently silent.

**The failure message now names a file.** `regesto cycle` used to end with `2 validation
error(s); nothing applied, nothing committed`; it now appends the first error and the path
it came from. A count alone cannot be acted on from a log line or a notification.

**A quarantined capture now says why it was quarantined.** The note read `quarantined —
reachable by third parties`, which states a conclusion the engine has not reached: all it
knows is that the source is not listed in `[trusted_sources]`. Whether the channel really is
reachable by anyone else is a question only you can answer, and asserting it sends people
looking for a breach instead of at the one line of config that resolves it. It now names the
source and the setting: `quarantined — hermes@studio is not in [trusted_sources], so its
captures are left raw for a human to promote`.

Nothing about the file format changed, and no existing configuration becomes invalid.
Notifications are on by default — if you would rather they were not, set `[notify].on =
"off"`. `regesto upgrade` refreshes the affected files as usual.

## 0.2.3

**The instructions agents load described a knowledge base for code.** Every surface that
tells an agent what belongs here framed the subject as architecture, conventions and
tooling: the section installed into `CLAUDE.md` / `AGENTS.md`, the `SessionStart` payload,
the `regesto-search` and `regesto-write` skills, `SCHEMA.md`, and the prompts that extract
facts from native memory and from transcripts.

An agent reading that literally never searches for a tax record, a device inventory or a
travel claim, and never files one either — however plainly the knowledge base itself says
those belong. The payload was the clearest case: it printed "consult it before decisions
about architecture, conventions, preferences, or past work" directly above a list of facts
about residency and medical history.

All of it now says what it always meant. Consult the knowledge base before any answer or
decision a recorded claim could settle, technical or not. Record decisions and why,
conventions, repeated corrections, preferences, and non-obvious facts about the
environment, the tooling, or your own life and admin.

The bar for recording is unchanged — durable, non-obvious, costly to rediscover. What
changed is that "is this about code?" is no longer part of it. The old "don't record
anything derivable from reading the code" test became "derivable from a source already at
hand", which is a question you can actually answer about a fact that has no code.

Nothing about behaviour, configuration or the file format changed. `regesto upgrade`
refreshes the affected files and reinstalls the adapters in the same run, so the new text
reaches every agent without a separate step.

## 0.2.2

**`regesto init` no longer hardcodes `agents = ["claude", "codex"]`.** It now detects which
known agents are actually installed on this machine — the same check `bin/regesto-install`
already made before installing — and writes only those. A machine with just Claude Code
gets `agents = ["claude"]`; one with neither gets an empty list and a printed reason,
instead of a config file asserting two agents that were never there.

`regesto upgrade` uses the same detection to flag an agent that showed up on the machine
after the instance was created but is still missing from `agents` — a note only, since
config.toml is the one file the engine never writes to on its own.

**Several install-flow docs bugs, found by running the README against a real, empty
`$HOME`.** Most subcommands beyond the six with a `bin/regesto-*` shim resolve their
instance from the working directory or from beside the engine binary — neither of which
helps once the engine is installed via Homebrew and invoked from an arbitrary shell. The
Quickstart and setup docs now say so, and their examples `cd` into the instance first. Also
fixed: the hourly scheduled job was called "lint" in one place when it actually runs
`cycle`; there was no Uninstalling section; and `regesto-kb` now reads as this guide's
suggested folder name, not a required one.

## 0.2.1

**Skills pointed agents at a binary that was not there.** The `regesto-write` skill told
agents to run `<instance>/bin/regesto` to look up a fact's scope and the machine's name.
That path only exists where the instance is also an engine checkout — so wherever regesto
was installed from a release, agents could not run it and fell back to guessing those two
values. A guessed scope files a fact where the session hook will never find it; a guessed
source crosses the human/agent trust boundary. Neither shows up as an error.

Fixed by giving the skills the stable entry points the other subcommands already had:

- **New:** `bin/regesto-project` and `bin/regesto-config`. Existing instances get them on
  their next `regesto upgrade`.

**Your sync client's conflict naming is now a setting.** `regesto cycle` resolves the copies
a sync client leaves when two machines edit one fact. It only recognised Syncthing's naming;
now it takes a pattern, so a knowledge base replicated some other way still gets its
conflicts resolved automatically.

```toml
[sync]
conflict_pattern = " \(.*conflicted copy.*\)"
```

The default is unchanged, so Syncthing users need do nothing.

## 0.2.0

**`regesto upgrade` finishes the job.** It used to refresh the files inside an instance and
then tell you to run `bin/regesto-install` yourself. Since agents load *rendered* copies of
the skills, an upgrade had until then changed nothing any agent could see — a new skill in a
release sat in the instance, invisible, and the symptom was a feature appearing not to
exist.

It now re-renders the skills, relinks them into every agent, refreshes the instructions
section and the hook, and repoints the scheduled jobs when they name an engine that no
longer serves the instance.

**Files a release retires are removed** — but only where the copy on disk is byte for byte
what the engine recorded writing. Edit one and it becomes yours: kept, reported, and no
longer tracked. Anything with no recorded hash is never touched. `--force` removes an edited
one, backing it up beside itself first.

Note the ordering: this behaviour lives in the binary, so `regesto upgrade` on an older
engine still behaves the old way. Update the binary first, then upgrade the instance.

## 0.1.1

First release with downloadable binaries, for macOS and Linux on both architectures, plus
`checksums.txt`. The engine is identical to 0.1.0.

## 0.1.0

First release. `regesto` with `search`, `index`, `context`, `config`, `project`, `harvest`,
`normalize`, `lint`, `promote`, `cycle`, `schedule`, `init` and `upgrade`.

Consultation is hook-enforced on Claude Code and skill-driven elsewhere. Facts are plain
markdown, one claim per file, and nothing is ever deleted.

Installable with `go install` only — the release carries no binaries, because the workflow
that builds them failed after tagging. Use 0.1.1 or later.
