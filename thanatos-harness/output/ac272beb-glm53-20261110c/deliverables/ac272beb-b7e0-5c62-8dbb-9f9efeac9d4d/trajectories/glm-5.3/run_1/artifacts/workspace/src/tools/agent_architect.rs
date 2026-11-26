//! `agent_architect.py`: the reasoning agent that reads the unit's own
//! audits and turns their findings into an action plan.
//!
//! The original's string literals carry the line breaks they were written
//! with, which Python 3.12 does not parse; the breaks the strings carry are
//! what this port prints.

use crate::py::proc;
use crate::tools::outln;

/// The interpreter the original starts its helper scripts with, which is
/// `sys.executable`.
const PYTHON: &str = "/usr/local/bin/python3";

/// `run_tool`: one of the toolbox's scripts, its stdout captured.
fn run_tool(cmd: &[&str]) -> String {
    let argv: Vec<String> = std::iter::once(PYTHON.to_string())
        .chain(cmd.iter().map(|s| s.to_string()))
        .collect();
    let refs: Vec<&str> = argv.iter().map(String::as_str).collect();
    proc::run_capture(&refs, None, None, true)
        .map(|o| o.stdout)
        .unwrap_or_default()
}

/// `analyze_unit`: the unit's audits, distilled into the actions they call
/// for.
fn analyze_unit() {
    outln("\n🧠 [THE ARCHITECT] Reasoning Agent v4.0");
    outln("[*] Analyzing Unit Intelligence...");
    outln(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");
    let health_data = run_tool(&["tools/platinum_score.py"]);
    let dep_data = run_tool(&["tools/dependency_graph.py"]);
    let perf_data = run_tool(&["tools/workspace_manager.py", "audit-performance"]);

    let mut actions: Vec<String> = Vec::new();
    if health_data.contains("85%") || health_data.to_lowercase().contains("red") {
        actions.push("🚨 CRITICAL: Unit debt detected. Execute 'unit-wide-sync' immediately.".to_string());
    }
    if dep_data.contains("CIRCULAR") {
        actions.push("🕸️  STRUCTURAL: Circular dependencies found. Review 'audit-deps' report.".to_string());
    }
    if perf_data.contains("Warning") {
        actions.push("⚡ PERFORMANCE: High-poly/Large textures detected. Run 'optimize-assets --apply'.".to_string());
    }
    if actions.is_empty() {
        outln("  ✅ ANALYSIS: Unit is operating at Diamond Tier. No actions required.");
    } else {
        outln("\n📝 [STRATEGIC ACTION PLAN]");
        for a in &actions {
            outln(&format!("    - {a}"));
        }
    }
    outln("\n ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");
    outln("✨ Reasoning complete. standing by for execution commands.");
}

/// The tool's entry point; returns the process exit status.
pub fn run(_argv: &[String]) -> i32 {
    analyze_unit();
    0
}
