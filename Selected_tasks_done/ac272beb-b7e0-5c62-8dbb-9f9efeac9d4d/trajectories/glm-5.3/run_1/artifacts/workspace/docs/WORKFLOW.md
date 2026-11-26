# Production Workflow

This is the standard "Runbook" for the UKSFTA mod lifecycle.

## 1. Scaffolding a New Project

Never create a mod folder manually. Use the scaffold tool to ensure VFS compliance:

```bash
# Standard mod (models/textures)
./new_project.sh UKSFTA-MyMod standard

# Logic mod (CBA-macros/Functions)
./new_project.sh UKSFTA-MyScript cba
```

## 2. Dependency Management

Always keep Workshop dependencies synchronized. This process automatically purges illegal signing keys:

```bash
uksft-tools workspace_manager sync
```

## 3. The Build-Audit Loop

Before pushing any code, run the full validation and build suite:

1. **Lint:** `uksft-tools workspace_manager test` (Runs SQFLint, hemtt check, and Custom Validators).
2. **Build:** `uksft-tools workspace_manager build`.
3. **Audit:** `uksft-tools workspace_manager audit-build` (Verified PBO headers and leak protection).

## 4. Final Release & Publication

1. **Package:** `uksft-tools workspace_manager release` (Creates ZIPs with hardened metadata).
2. **Preview:** `uksft-tools workspace_manager publish --dry-run` (Visual mock of the Steam Workshop page).
3. **Push:** `uksft-tools workspace_manager publish` (Uploads to Steam).
