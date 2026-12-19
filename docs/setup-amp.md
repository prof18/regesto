# Set up Amp

Use the main [quick start](../README.md#quick-start) first. This page only covers what is
specific to Amp (`amp`, the CLI, and the Amp app's local runners). The
[integration matrix](agent-integration.md) contains the exact profile metadata and
capability details.

Amp loads plugins that can add text to a prompt, so its integration is deterministic like
Claude Code's. On the first prompt of each thread, the Regesto plugin retrieves the index
and the facts scoped to the thread's folder, so the agent starts already knowing what
exists. Portable skills provide the search and write procedures on demand.

The plugin runs where the thread runs. Threads on your own computer, from the CLI or a
runner, get the context. Threads on Amp's cloud orbs do not, because the knowledge base is
not on the orb.

## Install

Make sure `amp` is listed in your knowledge base's `config.toml`:

```toml
integrations = ["amp"]
```

Then preview, install, and verify the integration:

```bash
cd ~/regesto-kb
regesto --config ~/regesto-kb/config.toml install --dry-run
regesto --config ~/regesto-kb/config.toml install
regesto doctor --integration amp
```

Installation does three things:

1. Links Regesto's skills into the shared `~/.agents/skills/`, which Amp reads in every
   thread.
2. Adds a marked knowledge-base section to `~/.config/amp/AGENTS.md`, the personal guidance
   file Amp includes in every thread. Regesto creates the file when it does not exist and
   preserves foreign content when it does.
3. Links the Regesto plugin into `~/.config/amp/plugins/`, the directory Amp loads system
   plugins from. Regesto edits no settings file, because the linked file is the whole
   registration.

New threads pick up the plugin. In an open session, run `thread: reload configuration`
from the command palette.

## What to expect

The first prompt of every thread carries the knowledge-base index and the facts scoped to
the thread's folder. The plugin adds them to that prompt as hidden text: the model sees
them, the thread view does not show them. The first prompt is the one with no assistant
reply before it, so reloading the plugin in the middle of a thread does not add them again.

On a runner that serves several folders, each folder runs its own plugin process, and each
thread gets the facts of the folder it was started in.

The agent should still use the search skill for anything the index only summarizes, and the
write skill when you explicitly ask it to remember something.

If the plugin breaks, it adds nothing and the prompt still proceeds. A launcher that hangs
is stopped after ten seconds.

## Use non-default directories

Override the built-in paths only when your setup stores them somewhere else:

```toml
[integrations.amp]
skills_dir = "~/.agents/skills"
instructions_file = "~/.config/amp/AGENTS.md"
```

Inspect the resolved configuration and installation plan:

```bash
regesto --config ~/regesto-kb/config.toml config
regesto --config ~/regesto-kb/config.toml install --dry-run
```

## If the plugin, skills, or instructions are missing

```bash
regesto doctor --integration amp
amp plugins list
ls -l ~/.config/amp/plugins/
```

`doctor` reports the canonical target and remediation. Rerun `regesto install` after
changing a path.

## Harvest

Amp keeps threads on its server, so there is no native memory to harvest. Save anything
worth keeping with the write skill, or promote an exported thread (`amp threads markdown`)
with `regesto promote`.
