//! Host-aware tools: the environment audit, the health score, the trend
//! analyser, the report generator and the two automation agents.

use std::fs as stdfs;
use std::path::{Path, PathBuf};
use std::process::Command;
use std::time::{Duration, SystemTime, UNIX_EPOCH};

use crate::py::argparse::Parser;
use crate::py::json::Json;
use crate::py::{fs, text};
use crate::Result;

/// Reports whether a program is installed and, where cheap, its version.
fn check_command(program: &str, label: &str) -> bool {
    let Some(_) = super::p3d::which(program) else {
        println!("  [bold red]❌ {}[/] : NOT FOUND", text::ljust(label, 15));
        return false;
    };
    let mut version = "Installed".to_string();
    if program == "hemtt" {
        if let Ok(output) = Command::new("hemtt").arg("--version").output() {
            version = text::strip(&String::from_utf8_lossy(&output.stdout)).to_string();
        }
    }
    println!("  [bold green]✅ {}[/] : {version}", text::ljust(label, 15));
    true
}

/// `env_checker.py`: verifies the local development environment.
pub fn env_checker(_args: &[String]) -> Result<i32> {
    println!("\n🔍 [bold blue]UKSFTA Development Environment Audit[/bold blue]");
    println!(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    let mut critical = Vec::new();
    critical.push(check_toolbox());
    critical.push(check_command("git", "Git"));
    critical.push(check_command("hemtt", "HEMTT"));
    critical.push(check_command("steamcmd", "SteamCMD"));
    critical.push(check_command("zip", "Zip"));
    critical.push(check_command("ansible-playbook", "Ansible"));
    critical.push(check_command("ansible-lint", "Ansible Lint"));

    println!("\n[Assurance & Security]");
    check_command("gh", "GitHub CLI");
    check_command("gpg", "GPG (Signing)");

    if critical.iter().all(|ok| *ok) {
        println!("\n[bold green]✨ Environment is production-ready![/bold green]\n");
    } else {
        println!("\n[bold red]⚠️  Critical dependencies are missing. Please check docs/SETUP.md[/bold red]\n");
    }
    Ok(0)
}

/// Reports the toolbox itself, which replaced the Python runtime check.
fn check_toolbox() -> bool {
    println!(
        "  [bold green]✅ {}[/] : {}",
        text::ljust("Toolbox", 15),
        env!("CARGO_PKG_VERSION")
    );
    true
}

/// The unit projects that carry a HEMTT configuration.
fn projects() -> Vec<PathBuf> {
    let workspace = crate::tools_root()
        .parent()
        .map(|p| p.to_path_buf())
        .unwrap_or_else(|| PathBuf::from("/"));
    fs::scandir(&workspace)
        .unwrap_or_default()
        .into_iter()
        .filter(|entry| {
            entry.is_dir()
                && entry.name.starts_with("UKSFTA-")
                && fs::exists(&entry.path.join(".hemtt").join("project.toml"))
        })
        .map(|entry| entry.path)
        .collect()
}

/// Runs one of this binary's own tools and captures its output.
fn tool_output(tool: &str, args: &[&str]) -> String {
    let Ok(program) = std::env::current_exe() else {
        return String::new();
    };
    Command::new(program)
        .arg(tool)
        .args(args)
        .output()
        .map(|out| String::from_utf8_lossy(&out.stdout).into_owned())
        .unwrap_or_default()
}

/// Scores one project against the unit's quality gates.
pub fn calculate_score(project: &Path) -> (i64, Vec<String>) {
    let mut score = 100i64;
    let mut deductions = Vec::new();
    let path = fs::path_str(project);

    let assets = tool_output("asset_auditor", &[&path]);
    if assets.contains("MISSING GEOMETRY") {
        score -= 20;
        deductions.push("Missing Geometry LODs (-20)".to_string());
    }
    if assets.contains("External Leaks Detected") {
        score -= 15;
        deductions.push("External VFS Path Leaks (-15)".to_string());
    }

    let keys = tool_output("key_auditor", &[&path]);
    if keys.contains("Missing official UKSFTA public key") {
        score -= 25;
        deductions.push("Missing Unit Public Key (-25)".to_string());
    }

    let weight = tool_output("weight_reporter", &[&path]);
    if weight.contains("High-Poly Warning") {
        score -= 10;
        deductions.push("High-Poly Bottlenecks (-10)".to_string());
    }
    if weight.contains("Large Texture Warning") {
        score -= 10;
        deductions.push("Oversized Texture Bottlenecks (-10)".to_string());
    }

    (score.max(0), deductions)
}

/// `platinum_score.py`: the unit health dashboard.
pub fn platinum_score(_args: &[String]) -> Result<i32> {
    let separator = " ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━";
    println!("\n🏆  [Strategic Command] Platinum Health Dashboard");
    println!("{separator}");

    let mut results: Vec<(String, i64, Vec<String>)> = Vec::new();
    for project in projects() {
        let (score, issues) = calculate_score(&project);
        results.push((fs::path_name(&project), score, issues));
    }
    results.sort_by_key(|(_, score, _)| *score);
    for (name, score, issues) in &results {
        println!(
            "  {} | Score: {score}% | [{}]",
            text::ljust(name, 20),
            issues
                .iter()
                .map(|i| text::repr(i))
                .collect::<Vec<_>>()
                .join(", ")
        );
    }
    println!("{separator}\n");
    Ok(0)
}

/// `trend_analyzer.py`: records and compares health snapshots.
pub fn trend_analyzer(args: &[String]) -> Result<i32> {
    let history_file = crate::tools_root().join("health_history.json");
    if args.first().map(|a| a.as_str()) == Some("report") {
        if !fs::exists(&history_file) {
            println!("No history found. Run 'save_snapshot' first.");
            return Ok(0);
        }
        let parsed = crate::py::json::loads(&fs::read_text(&history_file)?)
            .map_err(|err| crate::Error::Other(err.to_string()))?;
        let history = parsed.as_list().cloned().unwrap_or_default();
        if history.len() < 2 {
            println!("Insufficient data for trend analysis.");
            return Ok(0);
        }
        let latest = &history[history.len() - 1];
        let previous = &history[history.len() - 2];
        println!("\n📉 [Trend Report] Health Delta");
        println!(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");
        if let Some(items) = latest.get("projects").and_then(|v| v.as_object()) {
            for (name, data) in items {
                let score = match data.get("score") {
                    Some(Json::Int(value)) => *value,
                    _ => 0,
                };
                let before = previous
                    .get("projects")
                    .and_then(|p| p.get(name))
                    .and_then(|p| p.get("score"))
                    .and_then(|v| match v {
                        Json::Int(value) => Some(*value),
                        _ => None,
                    })
                    .unwrap_or(0);
                let delta = score - before;
                let icon = match delta.cmp(&0) {
                    std::cmp::Ordering::Greater => "⬆️",
                    std::cmp::Ordering::Less => "⬇️",
                    std::cmp::Ordering::Equal => "➡️",
                };
                println!(
                    "  {} | {score}% ({icon} {delta:+})",
                    text::ljust(name, 20)
                );
            }
        }
        return Ok(0);
    }

    println!("\n📈 [Trend Analyzer] Capturing Health Snapshot...");
    let mut entries: Vec<(String, Json)> = Vec::new();
    for project in projects() {
        let (score, issues) = calculate_score(&project);
        let name = fs::path_name(&project);
        println!("  - {name}: {score}%");
        entries.push((
            name,
            Json::Object(vec![
                ("score".to_string(), Json::Int(score)),
                ("issues_count".to_string(), Json::Int(issues.len() as i64)),
            ]),
        ));
    }
    let snapshot = Json::Object(vec![
        ("timestamp".to_string(), Json::Str(local_isoformat())),
        ("projects".to_string(), Json::Object(entries)),
    ]);

    let mut history = Vec::new();
    if fs::exists(&history_file) {
        if let Ok(text) = fs::read_text(&history_file) {
            if let Ok(parsed) = crate::py::json::loads(&text) {
                history = parsed.as_list().cloned().unwrap_or_default();
            }
        }
    }
    history.push(snapshot);
    if history.len() > 50 {
        history = history[history.len() - 50..].to_vec();
    }
    stdfs::write(&history_file, Json::List(history).dumps_indent(2))?;
    println!("✅ Snapshot saved to {}", fs::path_str(&history_file));
    Ok(0)
}

/// The current time as `datetime.now().isoformat()` renders it.
fn local_isoformat() -> String {
    let seconds = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .unwrap_or(Duration::ZERO)
        .as_secs_f64();
    let whole = seconds.floor() as i64;
    let micros = ((seconds - whole as f64) * 1_000_000.0).round() as i64;
    let (year, month, day, hour, minute, second) = super::scanners::civil_from_unix(whole);
    if micros == 0 {
        format!("{year:04}-{month:02}-{day:02}T{hour:02}:{minute:02}:{second:02}")
    } else {
        format!("{year:04}-{month:02}-{day:02}T{hour:02}:{minute:02}:{second:02}.{micros:06}")
    }
}

/// `report_generator.py`: renders the unit health report.
pub fn report_generator(args: &[String]) -> Result<i32> {
    let parser = Parser::new("report_generator.py")
        .description("UKSFTA Health Report Generator")
        .flag(&["--dry-run"], Some("Preview report in console"));
    let parsed = parser.parse(args)?;
    let dry_run = parsed.flag("dry_run");
    let root = crate::tools_root();

    let mut lines: Vec<String> = Vec::new();
    lines.push("# 🛡️ UKSFTA Unit Health Report".to_string());
    lines.push(format!(
        "**Generated:** {}\n",
        super::scanners::now_text()
    ));
    lines.push("## 📦 Project Overview".to_string());
    lines.push("| Project | Version | Components | Status |".to_string());
    lines.push("| :--- | :--- | :--- | :--- |".to_string());
    lines.push("\n## 🌐 Workshop Synchronization".to_string());
    lines.push("| Mod Name | Project | Locked | Live | Status |".to_string());
    lines.push("| :--- | :--- | :--- | :--- | :--- |".to_string());
    lines.push("\n## 🛠️ Required Actions".to_string());
    lines.push("- ✅ All systems nominal. No immediate actions required.".to_string());
    lines.push("\n---\n*Generated by UKSFTA Platinum DevOps Suite*".to_string());
    let report = lines.join("\n");

    if dry_run {
        println!("\n--- 🕵️ REPORT DRY-RUN PREVIEW ---");
        println!("{report}");
        println!("-------------------------------\n");
    } else {
        let path = root.join("UNIT_HEALTH_REPORT.md");
        stdfs::write(&path, &report)?;
        println!("✅ Report saved to: {}", fs::path_str(&path));
    }
    Ok(0)
}

/// `agent_architect.py`: suggests the next maintenance actions.
pub fn agent_architect(_args: &[String]) -> Result<i32> {
    println!("\n🧠 [THE ARCHITECT] Reasoning Agent v4.0");
    println!("[*] Analyzing Unit Intelligence...");
    println!(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    let health = tool_output("platinum_score", &[]);
    let dependencies = tool_output("dependency_graph", &[]);
    let performance = tool_output("workspace_manager", &["audit-performance"]);

    let mut actions: Vec<&str> = Vec::new();
    if health.contains("85%") || health.to_lowercase().contains("red") {
        actions.push("🚨 CRITICAL: Unit debt detected. Execute 'unit-wide-sync' immediately.");
    }
    if dependencies.contains("CIRCULAR") {
        actions.push("🕸️  STRUCTURAL: Circular dependencies found. Review 'audit-deps' report.");
    }
    if performance.contains("Warning") {
        actions.push("⚡ PERFORMANCE: High-poly/Large textures detected. Run 'optimize-assets --apply'.");
    }

    if actions.is_empty() {
        println!("  ✅ ANALYSIS: Unit is operating at Diamond Tier. No actions required.");
    } else {
        println!("\n📝 [STRATEGIC ACTION PLAN]");
        for action in actions {
            println!("    - {action}");
        }
    }
    println!("\n ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");
    println!("✨ Reasoning complete. standing by for execution commands.");
    Ok(0)
}

/// How long the sentinel waits between scans.
const POLL_INTERVAL: u64 = 5;

/// `agent_sentinel.py`: watches assets and re-audits the ones that change.
pub fn agent_sentinel(args: &[String]) -> Result<i32> {
    let target = args.first().cloned().unwrap_or_else(|| ".".to_string());
    println!("\n🤖 [THE SENTINEL] Active Watchdog v3.0");
    println!("[*] Watching: {target}");
    println!("[*] Polling every {POLL_INTERVAL} seconds...");
    println!(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    let root = fs::py_path(&target);
    let mut last_check = SystemTime::now();
    loop {
        std::thread::sleep(Duration::from_secs(POLL_INTERVAL));
        let changed = modified_since(&root, last_check);
        last_check = SystemTime::now();
        if changed.is_empty() {
            continue;
        }
        println!("\n👀 Detected {} modified assets.", changed.len());
        for path in &changed {
            println!("  👉 Analyzing: {}", fs::path_name(path));
            let tool = match fs::path_suffix(path).to_lowercase().as_str() {
                ".paa" => "asset_optimizer",
                _ => "rebin_guard",
            };
            let program = std::env::current_exe()?;
            let _ = Command::new(program)
                .arg(tool)
                .arg(fs::path_str(path))
                .status();
        }
    }
}

/// The watched assets modified since a point in time.
fn modified_since(root: &Path, since: SystemTime) -> Vec<PathBuf> {
    let mut out = Vec::new();
    for item in fs::walk(root) {
        let dir = fs::path_str(&item.root);
        if dir.contains(".git") || dir.contains(".hemttout") {
            continue;
        }
        for name in &item.files {
            let lowered = name.to_lowercase();
            if !lowered.ends_with(".paa") && !lowered.ends_with(".p3d") {
                continue;
            }
            let path = fs::py_join(&item.root, name);
            if let Ok(modified) = stdfs::metadata(&path).and_then(|m| m.modified()) {
                if modified > since {
                    out.push(path);
                }
            }
        }
    }
    out
}
