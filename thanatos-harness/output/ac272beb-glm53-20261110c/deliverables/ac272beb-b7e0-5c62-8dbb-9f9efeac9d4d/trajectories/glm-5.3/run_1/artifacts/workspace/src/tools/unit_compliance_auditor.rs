//! `unit_compliance_auditor.py`: scores how close each unit project is to the
//! standard project layout.

use crate::py::{fs, pynum};
use crate::tools::{outln, tools_root};

const CORE_FILES: [&str; 11] = [
    "build.sh",
    "release.sh",
    "bootstrap.sh",
    "VERSION",
    "mod.cpp",
    "meta.cpp",
    ".hemtt/project.toml",
    "CODE_OF_CONDUCT.md",
    "SECURITY.md",
    "CONTRIBUTORS",
    ".gitignore",
];
const CORE_DIRS: [&str; 4] = [".hemtt/hooks", ".hemtt/scripts", "tools", "addons/main"];

/// One project's compliance score and what it lacks.
fn audit_project(proj_path: &fs::PyPath) -> (f64, Vec<String>, Vec<String>) {
    let mut present: Vec<String> = Vec::new();
    let mut missing: Vec<String> = Vec::new();
    for f in CORE_FILES {
        if proj_path.join(f).exists() {
            present.push(f.to_string());
        } else {
            missing.push(f.to_string());
        }
    }
    for d in CORE_DIRS {
        let candidate = proj_path.join(d);
        if candidate.is_dir() || candidate.is_symlink() {
            present.push(d.to_string());
        } else {
            missing.push(d.to_string());
        }
    }
    let total = (CORE_FILES.len() + CORE_DIRS.len()) as f64;
    let score = (present.len() as f64 / total) * 100.0;
    (score, present, missing)
}

/// The tool's entry point; returns the process exit status.
pub fn run(_argv: &[String]) -> i32 {
    let parent = fs::resolve(&fs::dirname(&tools_root()));
    let mut projects = Vec::new();
    if let Ok(entries) = fs::PyPath::new(&parent).iterdir() {
        for d in entries {
            if d.is_dir() && d.name().starts_with("UKSFTA-") {
                projects.push(d);
            }
        }
    }
    projects.sort();

    outln("\n🛡️  [Unit Intelligence] Diamond Standard Compliance Audit");
    outln(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    let mut results: Vec<(String, f64, Vec<String>)> = Vec::new();
    for p in &projects {
        let (score, _present, missing) = audit_project(p);
        results.push((p.name(), score, missing));
    }
    let mut sorted = results;
    sorted.sort_by(|a, b| b.1.partial_cmp(&a.1).unwrap_or(std::cmp::Ordering::Equal));
    for (name, score, missing) in &sorted {
        let first: Vec<String> = missing.iter().take(3).cloned().collect();
        outln(&format!(
            "  {} | {}% | Missing: {}",
            pynum::pad(name.clone(), 25, true, ' '),
            pynum::pad(pynum::format_fixed(*score, 0), 3, false, ' '),
            crate::py::text::py_repr_list(&first)
        ));
    }
    outln(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n");
    0
}
