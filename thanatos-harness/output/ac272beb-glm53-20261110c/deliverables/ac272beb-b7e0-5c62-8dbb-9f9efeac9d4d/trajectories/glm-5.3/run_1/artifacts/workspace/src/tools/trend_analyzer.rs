//! `trend_analyzer.py`: the health history, snapshot by snapshot, with the
//! delta the latest two snapshots carry.

use crate::py::{fs, json, pytime};
use crate::tools::{outln, tools_root};
use crate::tools::platinum_score::{calculate_score, get_projects};

/// Where the snapshots are kept, beside the toolbox's data files.
fn history_file() -> fs::PyPath {
    fs::PyPath::new(&tools_root()).join("health_history.json")
}

/// `save_snapshot`: the projects' scores, appended to the history.
fn save_snapshot() {
    let projects = get_projects();
    let mut snapshot = json::Value::obj(vec![(
        "timestamp",
        json::Value::s(&pytime::DateTime::now().isoformat(false)),
    )]);
    let mut project_entries: Vec<(String, json::Value)> = Vec::new();

    outln("\n📈 [Trend Analyzer] Capturing Health Snapshot...");

    for p in &projects {
        let (score, issues) = calculate_score(p.as_str());
        project_entries.push((
            p.name(),
            json::Value::obj(vec![
                ("score", json::Value::i(score)),
                ("issues_count", json::Value::i(issues.len() as i64)),
            ]),
        ));
        outln(&format!("  - {}: {score}%", p.name()));
    }
    snapshot.obj_set("projects", json::Value::Object(project_entries));

    // The history is read best effort, as the original's `try` does.
    let mut history = match fs::read_text(history_file().as_str()) {
        Ok(content) => json::loads(&content)
            .ok()
            .and_then(|v| v.as_array().cloned())
            .unwrap_or_default(),
        Err(_) => Vec::new(),
    };
    history.push(snapshot);

    // The last fifty snapshots are what the file keeps.
    if history.len() > 50 {
        history = history[history.len() - 50..].to_vec();
    }

    let history_value = json::Value::arr(history);
    match fs::write_text(history_file().as_str(), &json::dumps_indent(&history_value, 2)) {
        Ok(()) => outln(&format!("✅ Snapshot saved to {}", history_file().as_str())),
        Err(e) => outln(&e.to_string()),
    }
}

/// `report_trends`: the latest snapshot against the one before it.
fn report_trends() {
    if !history_file().exists() {
        outln("No history found. Run 'save_snapshot' first.");
        return;
    }
    let Ok(content) = fs::read_text(history_file().as_str()) else {
        crate::tools::crash("Expecting value: line 1 column 1 (char 0)");
    };
    let Ok(history) = json::loads(&content) else {
        crate::tools::crash("Expecting value: line 1 column 1 (char 0)");
    };
    let Some(entries) = history.as_array() else {
        crate::tools::crash("Expecting value: line 1 column 1 (char 0)");
    };

    if entries.len() < 2 {
        outln("Insufficient data for trend analysis.");
        return;
    }

    let latest = &entries[entries.len() - 1];
    let previous = &entries[entries.len() - 2];

    outln("\n📉 [Trend Report] Health Delta");
    outln(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    let empty_projects = json::Value::Object(vec![]);
    let latest_projects = latest.get("projects").unwrap_or(&empty_projects);
    let previous_projects = previous.get("projects").unwrap_or(&empty_projects);
    if let Some(items) = latest_projects.as_object() {
        for (proj_name, data) in items {
            let score = data.get("score").and_then(|v| v.as_i64()).unwrap_or(0);
            let prev_score = previous_projects
                .get(proj_name)
                .and_then(|v| v.get("score"))
                .and_then(|v| v.as_i64())
                .unwrap_or(0);
            let delta = score - prev_score;

            let icon = if delta > 0 {
                "⬆️"
            } else if delta < 0 {
                "⬇️"
            } else {
                "➡️"
            };
            // The delta prints with its sign, as the original formats it.
            outln(&format!(
                "  {} | {score}% ({icon} {}{})",
                crate::py::pynum::pad(proj_name.clone(), 20, true, ' '),
                if delta >= 0 { "+" } else { "-" },
                delta.abs()
            ));
        }
    }
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    if argv.first().map(String::as_str) == Some("report") {
        report_trends();
    } else {
        save_snapshot();
    }
    0
}
