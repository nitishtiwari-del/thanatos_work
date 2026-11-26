# UKSFTA Internal Tools

This directory holds the data files the toolbox's tools read (`workshop_tags.txt`)
and documents the tools themselves, which ship as the single Rust binary
`uksft-tools` built from this repository.

Every tool keeps the command line of the Python script it replaces, run as
`uksft-tools <tool> [arguments]` where `<tool>` is the script's file name
without `.py`.

## Core Tools

| Tool | Purpose |
| :--- | :--- |
| `workspace_manager` | Central hub for multi-project sync, audit, and status. |
| `mod_integrity_checker` | Deep inspection of PBO headers and structure. |
| `manage_mods` | Workshop dependency manager and key purger. |
| `fix_timestamps` | Normalizes `meta.cpp` metadata and Win32 timestamps. |
| `release` | Orchestrates versioning, building, and Steam uploading. |

## Validation Suite

These tools are run automatically by `workspace_manager` and GitHub Actions:

- `config_style_checker`: Enforces standard formatting in `.cpp` files.
- `sqf_validator`: Catch basic syntax and bracket errors in SQF.
- `stringtable_validator`: Validates XML structure and `AFM` naming conventions.
- `return_checker`: Verifies SQF return types match documentation blocks.
- `search_unused_privates`: Identifies local variables not declared as private.

## Usage

Build the binary once, then run any tool by name:

```bash
cargo build --release --offline
target/release/uksft-tools <tool> [arguments]
```

Most tools are designed to be run via the **Workspace Manager**:

```bash
uksft-tools workspace_manager [status|update|gh-runs|generate-catalog|build|release|audit-security|audit-performance|audit-assets|audit-signatures|audit-keys|audit-deps|audit-strings|audit-mission|audit-updates|apply-updates|generate-manifest|generate-preset|generate-report|generate-vscode|generate-changelog|fix-syntax|check-env|self-update|help|lint|harvest-terrain]
```

The tools find the repository's data files (`VERSION`, `templates/`, `remote/`,
`tools/workshop_tags.txt`, ...) through the `UKSFTA_TOOLS_ROOT` environment
variable, which names the folder they live in.
