# UKSFTA Internal Tools

This directory holds the data files the UKSFTA automation pipeline reads at
runtime. The logic itself lives in the `uksft-tools` Rust binary built from the
repository root, where every former script is a sub-command named after it.

## Core Tools

| Sub-command | Purpose |
| :--- | :--- |
| `workspace_manager` | Central hub for multi-project sync, audit, and status. |
| `mod_integrity_checker` | Deep inspection of PBO headers and structure. |
| `manage_mods` | Workshop dependency manager and key purger. |
| `fix_timestamps` | Normalizes `meta.cpp` metadata and Win32 timestamps. |
| `release` | Orchestrates versioning, building, and Steam uploading. |

## Validation Suite

These checks are run automatically by `uksft-tools workspace_manager lint` and
GitHub Actions:

- `config_style_checker`: Enforces standard formatting in `.cpp` files.
- `sqf_validator`: Catch basic syntax and bracket errors in SQF.
- `stringtable_validator`: Validates XML structure and `AFM` naming conventions.
- `return_checker`: Verifies SQF return types match documentation blocks.
- `search_unused_privates`: Identifies local variables not declared as private.

## Data Files

- `workshop_tags.txt`: the Steam Workshop tag vocabulary.

## Usage

Build and install the toolbox once, then call any tool by name:

```bash
cargo install --path . --root "$HOME/.local" --locked
export UKSFTA_TOOLS_ROOT="$(pwd)"
uksft-tools workspace_manager [status|update|build|release|lint|audit-*|generate-*]
```

`UKSFTA_TOOLS_ROOT` points at the checkout that carries the data files
(`VERSION`, `templates/`, `remote/`, `tools/`); it defaults to the working
directory.
