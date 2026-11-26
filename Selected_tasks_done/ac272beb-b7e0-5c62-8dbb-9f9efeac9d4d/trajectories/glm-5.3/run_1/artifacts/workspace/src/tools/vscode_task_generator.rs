//! `vscode_task_generator.py`: writes the `.vscode/tasks.json` of one-click
//! project actions.

use crate::py::{fs, json};
use crate::tools::outln;

/// `TASKS`: the task list the generator writes, in the original's order.
fn tasks() -> json::Value {
    let entry = |label: &str, command: &str, group: Option<(&str, bool)>| {
        let mut entries = vec![
            ("label", json::Value::s(label)),
            ("type", json::Value::s("shell")),
            ("command", json::Value::s(command)),
        ];
        entries.push(match group {
            Some((kind, default)) => (
                "group",
                json::Value::obj(vec![
                    ("kind", json::Value::s(kind)),
                    ("isDefault", json::Value::Bool(default)),
                ]),
            ),
            None => ("problemMatcher", json::Value::Array(Vec::new())),
        });
        if group.is_some() {
            entries.push(("problemMatcher", json::Value::Array(Vec::new())));
        }
        json::Value::obj(entries)
    };

    json::Value::obj(vec![
        ("version", json::Value::s("2.0.0")),
        (
            "tasks",
            json::Value::arr(vec![
                entry(
                    "🛡️  UKSF: Run Master Audit",
                    "python3 .uksf_tools/tools/workspace_manager.py audit",
                    Some(("test", true)),
                ),
                entry("🏗️  UKSF: Build Project", "bash build.sh build", Some(("build", true))),
                entry("🔄  UKSF: Sync Mods", "python3 .uksf_tools/tools/manage_mods.py sync", None),
                entry("🧹  UKSF: Fix Syntax", "python3 .uksf_tools/tools/syntax_fixer.py .", None),
                entry("📊  UKSF: Size Report", "python3 .uksf_tools/tools/size_reporter.py", None),
            ]),
        ),
    ])
}

/// `generate_vscode_config`: writes the tasks of the project at `project_path`.
fn generate_vscode_config(project_path: &str) {
    let vscode_dir = fs::PyPath::new(project_path).join(".vscode");
    if let Err(e) = fs::makedirs(vscode_dir.as_str()) {
        outln(&e.to_string());
        return;
    }

    let tasks_file = vscode_dir.join("tasks.json");
    let rendered = json::dumps_indent(&tasks(), 4);
    if let Err(e) = fs::write_text(tasks_file.as_str(), &rendered) {
        outln(&e.to_string());
        return;
    }
    outln(&format!("  ✅ Generated .vscode/tasks.json in: {project_path}"));
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    let target = argv.first().cloned().unwrap_or_else(|| ".".to_string());
    generate_vscode_config(&target);
    0
}
