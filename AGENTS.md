# AGENTS.md

This repository is the regesto engine: the Go CLI, the adapters and the files it copies into knowledge-base instances. [CONTRIBUTING.md](CONTRIBUTING.md) is the full contributor guide; this file lists what an agent must not miss.

## Gate

Before handing off, all three must come back clean:

```bash
gofmt -l . && go vet ./... && go test ./...
```

If you changed how an instance is scaffolded or installed, also build the engine and drive a fresh instance with it, as CONTRIBUTING.md's "Before you open a pull request" shows. That check catches the engine/instance bugs the unit tests miss.

## Gotchas

- `SCHEMA.md` is a contract with data already on other people's disks. Changing it needs a `schema_version` bump and a migration note in the same change; only adding an optional field needs the bump alone.
- `adapters/`, `bin/` and `SCHEMA.md` are copied into instances, and `regesto upgrade` replaces only the copies a user never edited. Write them as if some users have forked their copy.
- The engine holds no path, machine, user or project name: every location comes from the instance's `config.toml`. Examples in docs and tests use the invented *aurora* and *beacon* projects.
- Tests run against temporary instances and never touch a real knowledge base or an agent's real configuration.
- Releases: add a `## <version>` section to `CHANGELOG.md` first, written for users; `scripts/release.sh` refuses a version without one. `scripts/publish-release.sh` creates the GitHub release and updates the Homebrew tap: run it only when asked.
- Commit subjects use conventional prefixes (`feat:`, `fix:`, `docs:`).
