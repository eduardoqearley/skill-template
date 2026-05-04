# Skill Architecture

Design principles for Claude Code skills in this system. Every skill follows this template.

## Philosophy

The binary handles all deterministic work. Claude handles judgment and ambiguity.

- Go binary: auth, HTTP, file I/O, parsing, storage
- Claude skill: intent resolution, result summarization, error triage
- Never call AI for something a fast binary can do

## Project Layout

```
SKL/
├── VERSION                   # semver, single line
├── CHANGELOG.md
├── Makefile                  # canonical targets (see below)
├── go.mod
├── SKILL.md                  # Claude skill definition → ~/.claude/skills/SKL/
├── cmd/
│   └── SKL/
│       └── main.go           # CLI entrypoint, embeds VERSION via ldflags
├── internal/
│   ├── config/config.go      # loads ~/.config/SKL/config.yaml
│   ├── db/db.go              # SQLite via modernc.org/sqlite (no CGO)
│   └── log/log.go            # rotating file logger
├── config/
│   └── defaults.yaml         # documented default config, not loaded at runtime
└── man/
    └── SKL.1                 # man page → /usr/local/share/man/man1/
```

## Naming

- 3-letter binary alias: `veb`, `soc`, `fin`, etc.
- Binary installs to `/usr/local/bin/SKL`
- Config at `~/.config/SKL/config.yaml`
- DB at `~/.local/share/SKL/SKL.db`
- Logs at `~/.local/share/SKL/logs/SKL.log`

## Makefile Targets

| Target | Action |
|---|---|
| `build` | Compile binary to `dist/SKL` with VERSION embedded |
| `install` | Build + copy to `/usr/local/bin`, install man page |
| `install-skill` | Copy `SKILL.md` to `~/.claude/skills/SKL/` |
| `clean` | Remove `dist/` |
| `bump-patch` | Increment patch version in `VERSION` |
| `bump-minor` | Increment minor version |
| `bump-major` | Increment major version |
| `release` | Build, commit dist, tag with vVERSION |

## Storage

SQLite via `modernc.org/sqlite` (pure Go, no CGO dependency). Schema migrations run at startup via an idempotent `schema_migrations` table.

## Logging

- Max 10MB per file, 3 rotating backups (`SKL.log`, `SKL.log.1`, `SKL.log.2`, `SKL.log.3`)
- Rotation checked at startup
- Format: `YYYY/MM/DD HH:MM:SS LEVEL  message`

## Config

User config at `~/.config/SKL/config.yaml`. All keys are optional — the binary applies defaults if the file is absent. Documented keys live in `config/defaults.yaml` (comments only, not loaded at runtime).

Never hardcode credentials, paths, or endpoints. All must be config-driven.

## SKILL.md Preamble

Every `SKILL.md` opens with an auto-build comment block. Claude runs this before executing any command:

```
if ! command -v SKL &>/dev/null || [ "$(SKL --version)" != "$(cat VERSION)" ]; then
  make install
fi
```

This guarantees the installed binary matches the repo version without manual intervention.

## Starting a New Skill

```bash
cp -r code/skill-template code/myskill
# replace SKL everywhere with your 3-letter code
# update go.mod module path
# implement cmd/SKL/main.go subcommands
# fill in SKILL.md intent and flows
# fill in man/SKL.1
make install install-skill
```
