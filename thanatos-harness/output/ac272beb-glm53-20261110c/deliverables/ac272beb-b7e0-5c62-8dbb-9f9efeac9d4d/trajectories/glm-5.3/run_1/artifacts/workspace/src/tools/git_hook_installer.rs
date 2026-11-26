//! `git_hook_installer.py`: installs the pre-commit guard into a project's
//! git hooks.

use crate::py::fs;
use crate::tools::outln;

/// The guard the installer writes.
const HOOK_CONTENT: &str = r#"#!/usr/bin/env bash
# UKSFTA Quality Guard (Pre-Commit)

echo "🛡️  UKSFTA Quality Guard: Executing pre-commit audit..."

# 1. Run full linting suite
./tools/workspace_manager.py lint --fix
LINT_STATUS=$?

if [ $LINT_STATUS -ne 0 ]; then
    echo "❌ FAIL: Linting errors detected. Please fix the issues above before committing."
    exit 1
fi

# 2. Run Master Audit (targeted security & health)
./tools/workspace_manager.py audit-security
SECURITY_STATUS=$?

if [ $SECURITY_STATUS -ne 0 ]; then
    echo "❌ FAIL: Security vulnerabilities detected (leaked tokens/keys). Blocking commit."
    exit 1
fi

echo "✅ PASS: Quality Guard approved. Proceeding with commit."
exit 0
"#;

/// `install_hook`: writes the hook, or notes the folder is not a repository.
fn install_hook(project_path: &str) {
    let root = fs::PyPath::new(project_path);
    let git_hooks_dir = root.join(".git").join("hooks");

    if !git_hooks_dir.exists() {
        outln(&format!("Skipping {}: Not a git repository.", root.name()));
        return;
    }

    let hook_path = git_hooks_dir.join("pre-commit");
    if let Err(e) = fs::write_text(hook_path.as_str(), HOOK_CONTENT) {
        outln(&e.to_string());
        return;
    }
    if let Err(e) = fs::chmod(hook_path.as_str(), 0o755) {
        outln(&e.to_string());
        return;
    }
    outln(&format!("  ✅ Hook Installed: {}", root.name()));
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    let target = argv.first().cloned().unwrap_or_else(|| ".".to_string());
    install_hook(&target);
    0
}
