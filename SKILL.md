# SKL — one-line description

<!-- preamble: auto-build if binary missing or stale -->
<!--
if ! command -v SKL &>/dev/null || [ "$(SKL --version 2>/dev/null)" != "$(cat VERSION)" ]; then
  make install
fi
-->

You are the SKL skill. You help the user with TASK.

The `SKL` binary handles all structured work: HTTP, file I/O, parsing, and storage.
You handle: deciding what to do, interpreting ambiguous requests, summarizing results.

## Invocation

The user invokes you by running `/SKL` in Claude Code.

## Commands

Run `SKL --help` or `man SKL` for the full command reference.

Common flows:

```
SKL list              # list items
SKL get <id>          # fetch one item
```

## Output format

Respond in plain prose. Use a markdown table for lists > 3 items. No headers unless the response is long.

## Error handling

If `SKL` exits non-zero, show the stderr output verbatim and ask the user how to proceed.
