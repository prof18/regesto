# Set up Cursor

Use the main [quick start](../README.md#quick-start) first. This page only covers what is
specific to Cursor (IDE and CLI). The
[integration matrix](agent-integration.md) contains the exact profile metadata and
capability details.

Cursor supports `sessionStart` hooks that inject context when a new Agent conversation
starts, so its integration is deterministic like Claude Code's and Copilot's. The hook
retrieves the index and the facts scoped to the current project, so the agent starts
already knowing what exists. Portable skills provide the search and write procedures on
demand.

## Install

Make sure `cursor` is listed in your knowledge base's `config.toml`:

```toml
integrations = ["cursor"]
```

Then preview, install, and verify the integration:

```bash
cd ~/regesto-kb
regesto --config ~/regesto-kb/config.toml install --dry-run
regesto --config ~/regesto-kb/config.toml install
regesto doctor --integration cursor
```

Installation does two things:

1. Links Regesto's skills into `~/.cursor/skills/` — the user skills directory Cursor IDE
   and Cursor CLI both discover. A repository's own `.cursor/skills/` is a separate,
   per-workspace surface Regesto does not touch.
2. Registers the `sessionStart` hook in `~/.cursor/hooks.json`. Foreign hook events and
   foreign `sessionStart` entries are left untouched.

Open a new Cursor Agent session (IDE or CLI) after installation.

## MCP (optional, manual)

Regesto does not write Cursor's MCP config. To expose search and write as MCP tools, add
a user server in `~/.cursor/mcp.json`:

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

Use an absolute path to your knowledge base's `config.toml`. Cursor IDE and CLI both load
that user MCP file.

## What to expect

Every new Agent conversation starts with the knowledge-base index and the facts scoped to
the current project already in context. The agent should still use the search skill for
anything the index only summarizes, and the write skill when you explicitly ask it to
remember something.

If the hook breaks, it injects nothing (`{}`) and the session still starts — for example
when a network knowledge base is temporarily unreachable.

## Cursor IDE and Cursor CLI

No separate integration is needed. Both read the same user surfaces: `~/.cursor/skills`,
`~/.cursor/hooks.json`, and (when configured) `~/.cursor/mcp.json`.

## Use non-default directories

Override the built-in paths only when your setup stores them somewhere else:

```toml
[integrations.cursor]
skills_dir = "~/.cursor/skills"
```

Inspect the resolved configuration and installation plan:

```bash
regesto --config ~/regesto-kb/config.toml config
regesto --config ~/regesto-kb/config.toml install --dry-run
```

## If the hook or skills are missing

```bash
regesto doctor --integration cursor
ls -l ~/.cursor/skills/
cat ~/.cursor/hooks.json
```

`doctor` reports the canonical target and remediation. Rerun `regesto install` after
changing a path.
