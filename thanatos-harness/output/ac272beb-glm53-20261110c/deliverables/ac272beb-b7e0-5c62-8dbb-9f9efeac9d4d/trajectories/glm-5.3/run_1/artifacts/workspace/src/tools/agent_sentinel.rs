//! `agent_sentinel.py`: the watchdog that re-audits every asset the unit
//! changes, as it changes.
//!
//! The original's string literals carry the line breaks they were written
//! with, which Python 3.12 does not parse; the breaks the strings carry are
//! what this port prints.

use crate::py::{fs, proc};
use crate::tools::outln;

/// The interpreter the original starts its helper scripts with, which is
/// `sys.executable`.
const PYTHON: &str = "/usr/local/bin/python3";

/// The assets the watchdog cares about.
const WATCH_EXTENSIONS: &[&str] = &[".paa", ".p3d"];

/// How long the watchdog waits between checks, in the original's seconds.
const POLL_INTERVAL: std::time::Duration = std::time::Duration::from_secs(5);

/// `get_modified_files`: the assets changed since the last check.
fn get_modified_files(root_dir: &str, last_check_secs: f64) -> Vec<fs::PyPath> {
    let mut modified = Vec::new();
    for item in fs::walk(root_dir) {
        // The build's own folders are not the mod's assets; the original
        // checks for them as substrings of the root's path.
        if item.root.contains(".git") || item.root.contains(".hemttout") {
            continue;
        }
        for f in &item.files {
            let path = fs::PyPath::new(&fs::join(&item.root, f));
            if WATCH_EXTENSIONS.contains(&fs::splitext(&path.name()).1.to_lowercase().as_str()) {
                // An asset that disappears mid-check is skipped, as the
                // original's `try` does.
                if let Ok(mtime) = fs::mtime(path.as_str()) {
                    if mtime > last_check_secs {
                        modified.push(path);
                    }
                }
            }
        }
    }
    modified
}

/// `agent_loop`: the watch itself, until it is interrupted.
fn agent_loop(target_dir: &str) {
    outln("\n🤖 [THE SENTINEL] Active Watchdog v3.0");
    outln(&format!("[*] Watching: {target_dir}"));
    outln("[*] Polling every 5 seconds...");
    outln(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");
    let mut last_check = now_secs();
    loop {
        std::thread::sleep(POLL_INTERVAL);
        let new_changes = get_modified_files(target_dir, last_check);
        last_check = now_secs();
        if new_changes.is_empty() {
            continue;
        }
        outln(&format!("\n👀 Detected {} modified assets.", new_changes.len()));
        for f in &new_changes {
            outln(&format!("  👉 Analyzing: {}", f.name()));
            let script = if fs::splitext(&f.name()).1.to_lowercase() == ".paa" {
                "tools/asset_optimizer.py"
            } else {
                "tools/rebin_guard.py"
            };
            // The audit's own output is left to speak for itself.
            let cmd = vec![PYTHON.to_string(), script.to_string(), f.as_str().to_string()];
            let refs: Vec<&str> = cmd.iter().map(String::as_str).collect();
            let _ = proc::run_inherit(&refs, None, false);
        }
    }
}

/// The seconds the clock reads now.
fn now_secs() -> f64 {
    std::time::SystemTime::now()
        .duration_since(std::time::UNIX_EPOCH)
        .map(|d| d.as_secs_f64())
        .unwrap_or(0.0)
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    let target = argv.first().cloned().unwrap_or_else(|| ".".to_string());
    agent_loop(&target);
    0
}
