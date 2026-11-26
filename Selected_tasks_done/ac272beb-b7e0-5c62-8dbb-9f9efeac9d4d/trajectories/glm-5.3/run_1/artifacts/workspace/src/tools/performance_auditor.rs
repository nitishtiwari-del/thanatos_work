//! `performance_auditor.py`: flags textures that are too large or named
//! without the usual Arma suffix.

use crate::py::{fs, pynum};
use crate::tools::outln;

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    if argv.is_empty() {
        outln("Usage: performance_auditor.py <project_path>");
        return 1;
    }
    audit_project_performance(&argv[0]);
    0
}

/// Reports the textures the project should optimise.
fn audit_project_performance(project_path: &str) {
    let root = fs::PyPath::new(project_path);
    outln(&format!("⚡ Performance Audit: {}", root.name()));

    let mut issues: Vec<String> = Vec::new();

    for paa in root.rglob("*.paa") {
        if paa.as_str().contains(".hemttout") {
            continue;
        }
        let size_mb = fs::getsize(paa.as_str()).unwrap_or(0) as f64 / (1024.0 * 1024.0);

        if size_mb > 10.0 {
            issues.push(format!(
                "[bold yellow]⚠️  OVERSIZED[/] : {} ({} MB)",
                paa.name(),
                pynum::format_fixed(size_mb, 2)
            ));
        }

        let stem = paa.stem().to_lowercase();
        if !["ca", "co", "no", "smdi", "nohq", "as", "ads"]
            .iter()
            .any(|x| stem.contains(&format!("_{x}")))
        {
            issues.push(format!(
                "[dim]ℹ️  NAMING   [/] : {} (Missing Arma suffix like _co or _ca)",
                paa.name()
            ));
        }
    }

    if !issues.is_empty() {
        issues.sort();
        for i in &issues {
            outln(&format!("  {i}"));
        }
    } else {
        outln("  ✅ No critical asset performance issues found.");
    }
}
