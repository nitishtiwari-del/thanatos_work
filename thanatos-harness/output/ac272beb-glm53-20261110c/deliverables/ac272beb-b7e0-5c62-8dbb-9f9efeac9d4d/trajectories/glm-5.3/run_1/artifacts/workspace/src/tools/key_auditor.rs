//! `key_auditor.py`: verifies the unit's own signing keys are present and
//! reports any other key it finds.

use crate::py::fs;
use crate::tools::outln;

/// The keys the unit itself publishes.
const OFFICIAL_KEYS: [&str; 2] = ["uksfta.bikey", "uksfta_v1.bikey"];

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    if argv.is_empty() {
        outln("Usage: audit_keys.py <project_path>");
        return 1;
    }
    audit_project_keys(&argv[0]);
    0
}

/// Reports the project's keys.
fn audit_project_keys(project_path: &str) {
    let root = fs::PyPath::new(project_path);
    outln(&format!("🔑 Auditing Keys for: {}", root.name()));

    let keys_dir = root.join("keys");
    if !keys_dir.exists() {
        outln("  i No keys directory found.");
        return;
    }

    let mut rogue_keys = Vec::new();
    let mut found_official = false;

    for key in keys_dir.glob("*.bikey") {
        if OFFICIAL_KEYS.contains(&key.name().to_lowercase().as_str()) {
            found_official = true;
        } else {
            rogue_keys.push(key.name());
        }
    }

    if !found_official {
        outln("  [bold red]❌ CRITICAL[/] : Missing official UKSFTA public key!");
    } else {
        outln("  [bold green]✅ OK[/] : Official UKSFTA key found.");
    }

    if !rogue_keys.is_empty() {
        outln("  [bold yellow]⚠️  WARNING[/] : Rogue public keys detected (remove these!):");
        for r in &rogue_keys {
            outln(&format!("     - {r}"));
        }
    }
}
