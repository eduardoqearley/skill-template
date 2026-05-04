# skill-template

Canonical template for Claude Code skills. Copy this, replace `SKL` with your 3-letter binary name, and implement.

## Quick Start

Add the `new-skill` function to your shell:

```bash
new-skill() {
  local name="${1:?usage: new-skill <3-letter-code> [github-owner]}"
  local owner="${2:-OWNER}"
  local upper=$(echo "$name" | tr '[:lower:]' '[:upper:]')
  local template="/path/to/skill-template"
  local dest="/path/to/code/$name"

  [[ -d "$dest" ]] && { echo "error: $dest already exists"; return 1; }

  cp -r "$template" "$dest"
  mv "$dest/cmd/SKL" "$dest/cmd/$upper"
  mv "$dest/man/SKL.1" "$dest/man/${upper}.1"
  find "$dest" -type f | while read -r f; do
    sed -i '' "s/SKL/$upper/g; s/OWNER/$owner/g" "$f"
  done

  echo "Scaffolded $dest"
  echo "Next: cd $dest && make install install-skill"
}
```

Then scaffold a new skill:

```bash
new-skill fin edwardearley   # creates code/fin/, replaces SKL→FIN and OWNER→edwardearley
cd code/fin
make install          # build + install binary + man page
make install-skill    # install SKILL.md to ~/.claude/skills/FIN/
```

## Architecture

See [ARCHITECTURE.md](ARCHITECTURE.md) for the full design spec.

## Structure

```
cmd/SKL/main.go         CLI entrypoint
internal/config/        config loader (~/.config/SKL/config.yaml)
internal/db/            SQLite storage (~/.local/share/SKL/SKL.db)
internal/log/           rotating file logger
config/defaults.yaml    documented config keys
man/SKL.1               man page
SKILL.md                Claude skill definition
```

## Makefile

```
make build              compile to dist/SKL
make install            build + install binary and man page
make install-skill      install SKILL.md to ~/.claude/skills/
make bump-patch         bump patch version
make bump-minor         bump minor version
make release            tag and commit dist
```

## Requirements

- Go 1.23+
- No CGO — uses `modernc.org/sqlite`
