//! `platinum_score.py`: the health dashboard that scores the unit's projects
//! by the deficits their own audits find.

use crate::py::{fs, text};
use crate::tools::outln;

/// The interpreter the original starts its helper scripts with, which is
/// `sys.executable`.
const PYTHON: &str = "/usr/local/bin/python3";

/// `get_projects`: the unit's projects beside the toolbox.
pub fn get_projects() -> Vec<fs::PyPath> {
    let parent_dir = fs::PyPath::new(&crate::tools::tools_root()).parent().parent();
    let mut projects = Vec::new();
    if let Ok(entries) = parent_dir.iterdir() {
        for d in entries {
            if d.is_dir() && d.name().starts_with("UKSFTA-")
                && d.join(".hemtt").join("project.toml").exists() {
                projects.push(d);
            }
        }
    }
    projects
}

/// `calculate_score`: the project's score, with every deduction it earned.
pub fn calculate_score(project_path: &str) -> (i64, Vec<String>) {
    let project = fs::PyPath::new(project_path);
    let mut score = 100;
    let mut deductions: Vec<String> = Vec::new();

    // The audits run as their own scripts, from the current folder, which is
    // how the original starts them.
    let audit = |script: &str| {
        let cmd = vec![
            PYTHON.to_string(),
            script.to_string(),
            project.as_str().to_string(),
        ];
        let refs: Vec<&str> = cmd.iter().map(String::as_str).collect();
        crate::py::proc::run_capture(&refs, None, None, true)
            .map(|o| o.stdout)
            .unwrap_or_default()
    };

    // 1. The forensic audit of the model geometry.
    let res_lods = audit("tools/asset_auditor.py");
    if res_lods.contains("MISSING GEOMETRY") {
        score -= 20;
        deductions.push("Missing Geometry LODs (-20)".to_string());
    }
    if res_lods.contains("External Leaks Detected") {
        score -= 15;
        deductions.push("External VFS Path Leaks (-15)".to_string());
    }

    // 2. The key audit.
    let res_keys = audit("tools/key_auditor.py");
    if res_keys.contains("Missing official UKSFTA public key") {
        score -= 25;
        deductions.push("Missing Unit Public Key (-25)".to_string());
    }

    // 3. The performance audit.
    let res_perf = audit("tools/weight_reporter.py");
    if res_perf.contains("High-Poly Warning") {
        score -= 10;
        deductions.push("High-Poly Bottlenecks (-10)".to_string());
    }
    if res_perf.contains("Large Texture Warning") {
        score -= 10;
        deductions.push("Oversized Texture Bottlenecks (-10)".to_string());
    }

    (score.max(0), deductions)
}

/// The tool's entry point; returns the process exit status.
pub fn run(_argv: &[String]) -> i32 {
    let projects = get_projects();
    let mut results: Vec<(String, i64, Vec<String>)> = Vec::new();

    outln("\n🏆  [Strategic Command] Platinum Health Dashboard");
    outln(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    for p in &projects {
        let (score, issues) = calculate_score(p.as_str());
        results.push((p.name(), score, issues));
    }

    // The worst project prints first, as the original sorts them.
    results.sort_by(|a, b| a.1.cmp(&b.1).then(a.0.cmp(&b.0)));
    for (name, score, issues) in &results {
        outln(&format!(
            "  {} | Score: {score}% | {}",
            crate::py::pynum::pad(name.clone(), 20, true, ' '),
            text::py_repr_list(issues)
        ));
    }

    outln(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n");
    0
}
