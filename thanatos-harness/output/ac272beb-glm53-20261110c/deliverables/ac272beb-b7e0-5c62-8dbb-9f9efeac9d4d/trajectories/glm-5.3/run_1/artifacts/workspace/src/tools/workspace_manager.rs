//! `workspace_manager.py`: the umbrella the unit's projects are driven from,
//! running the toolbox's own tools over every project of the workspace.

use crate::py::arg::{Nargs, Outcome, Parser, SubCommand};
use crate::py::{fs, proc};
use crate::tools::{crash, tools_root};

/// The interpreter the original starts its helper scripts with, which is
/// `sys.executable`.
const PYTHON: &str = "/usr/local/bin/python3";

/// `is_project`: a folder the toolbox recognises as a unit project.
fn is_project(path: &fs::PyPath) -> bool {
    path.join(".hemtt").join("project.toml").exists() || path.join("mod_sources.txt").exists()
}

/// `get_projects`: the project the current folder belongs to, or every
/// project beside the toolbox.
fn get_projects() -> Vec<fs::PyPath> {
    let mut current = fs::PyPath::new(&fs::getcwd());
    loop {
        if is_project(&current) && current.name().starts_with("UKSFTA-") {
            return vec![current];
        }
        let parent = current.parent();
        if parent == current {
            break;
        }
        current = parent;
    }
    let parent_dir = fs::PyPath::new(&tools_root()).parent().resolve();
    let mut projects = Vec::new();
    if parent_dir.exists() {
        if let Ok(entries) = parent_dir.iterdir() {
            for d in entries {
                if d.is_dir() && d.name().starts_with("UKSFTA-") && is_project(&d) {
                    projects.push(d);
                }
            }
        }
    }
    projects.sort_by(|a, b| a.as_str().cmp(b.as_str()));
    projects
}

/// `print_banner`, whose `Text` the plain-text path never defines: the run
/// stops the way the original's does.
fn print_banner_missing_text() -> ! {
    crash("NameError: name 'Text' is not defined")
}

/// Runs one of the toolbox's own scripts with the interpreter the original
/// uses, from the current folder.
fn run_tool(script: &str, arg: &str) {
    let cmd = vec![PYTHON.to_string(), script.to_string(), arg.to_string()];
    let refs: Vec<&str> = cmd.iter().map(String::as_str).collect();
    // The original leaves the child's own status and output to speak.
    let _ = proc::run_inherit(&refs, None, false);
}

/// Runs one of the toolbox's own scripts from a project folder.
fn run_tool_in(script: &str, project: &fs::PyPath) {
    let cmd = vec![PYTHON.to_string(), script.to_string()];
    let refs: Vec<&str> = cmd.iter().map(String::as_str).collect();
    let _ = proc::run_inherit(&refs, Some(project.as_str()), false);
}

/// `main`: the command line, and what each command does.
pub fn run(argv: &[String]) -> i32 {
    let mut parser = Parser::new(
        "workspace_manager.py",
        Some("UKSF Taskforce Alpha Manager"),
        false,
    );
    parser.add_store_true(&["--json"], None);
    let action = parser.add_subparsers(Some("command"));

    // The commands the original registers first, in its own order.
    for cmd in [
        "status", "update", "gh-runs", "generate-catalog", "build", "release",
        "audit-security", "audit-performance", "audit-assets", "audit-signatures",
        "audit-keys", "audit-deps", "audit-strings", "audit-mission", "audit-updates",
        "apply-updates", "generate-manifest", "generate-preset", "generate-report",
        "generate-vscode", "generate-changelog", "fix-syntax", "check-env", "self-update",
        "help",
    ] {
        action.subparsers.push(SubCommand {
            name: cmd.to_string(),
            help: None,
            parser: Parser::new("", None, true),
        });
    }

    let mut lint = Parser::new("", None, true);
    lint.add_store_true(&["--fix"], None);
    action.subparsers.push(SubCommand {
        name: "lint".to_string(),
        help: None,
        parser: lint,
    });

    let mut harvest = Parser::new("", None, true);
    harvest.add_positional("image", Nargs::One, None, None, None);
    harvest.add_positional("name", Nargs::One, None, None, None);
    action.subparsers.push(SubCommand {
        name: "harvest-terrain".to_string(),
        help: None,
        parser: harvest,
    });

    let args = match parser.parse(argv) {
        Outcome::Parsed(a) => a,
        Outcome::Exit(code) => return code,
    };
    let command = args.str("command").unwrap_or("").to_string();

    let projects = get_projects();
    match command.as_str() {
        "status" => {
            for p in &projects {
                crate::tools::outln(&format!("Project: {}", p.name()));
            }
        }
        "update" => {
            for p in &projects {
                let submodule = vec![
                    "git".to_string(),
                    "submodule".to_string(),
                    "update".to_string(),
                    "--init".to_string(),
                    "--recursive".to_string(),
                    "--remote".to_string(),
                    "--force".to_string(),
                    ".uksf_tools".to_string(),
                ];
                let refs: Vec<&str> = submodule.iter().map(String::as_str).collect();
                let _ = proc::run_inherit(&refs, Some(p.as_str()), false);
                let setup = vec![
                    PYTHON.to_string(),
                    p.join(".uksf_tools/setup.py").as_str().to_string(),
                ];
                let refs: Vec<&str> = setup.iter().map(String::as_str).collect();
                let _ = proc::run_inherit(&refs, Some(p.as_str()), false);
            }
        }
        "build" => {
            for p in &projects {
                let cmd = vec!["bash".to_string(), "build.sh".to_string(), "build".to_string()];
                let refs: Vec<&str> = cmd.iter().map(String::as_str).collect();
                let _ = proc::run_inherit(&refs, Some(p.as_str()), false);
            }
        }
        "release" => {
            for p in &projects {
                run_tool_in("tools/release.py", p);
            }
        }
        "generate-catalog" => run_tool("tools/catalog_generator.py", "."),
        "generate-manifest" => run_tool("tools/manifest_generator.py", "."),
        "generate-preset" => run_tool("tools/preset_generator.py", "."),
        "generate-report" => run_tool("tools/report_generator.py", "."),
        "generate-vscode" => run_tool("tools/vscode_task_generator.py", "."),
        "generate-changelog" => run_tool("tools/changelog_generator.py", "."),
        "audit-security" => run_tool("tools/security_auditor.py", "."),
        "audit-performance" => run_tool("tools/weight_reporter.py", "."),
        "audit-assets" => run_tool("tools/asset_auditor.py", "."),
        "audit-signatures" | "audit-keys" => run_tool("tools/key_auditor.py", "."),
        "audit-deps" => run_tool("tools/dependency_graph.py", "."),
        "audit-strings" => run_tool("tools/string_auditor.py", "."),
        "audit-mission" => run_tool("tools/mission_auditor.py", "."),
        "audit-updates" => run_tool("tools/workshop_inspector.py", "."),
        "apply-updates" => run_tool("tools/import_wizard.py", "."),
        "fix-syntax" => run_tool("tools/syntax_fixer.py", "."),
        "check-env" => run_tool("tools/env_checker.py", "."),
        "self-update" => {
            let cmd = vec![
                "git".to_string(),
                "pull".to_string(),
                "origin".to_string(),
                "main".to_string(),
            ];
            let refs: Vec<&str> = cmd.iter().map(String::as_str).collect();
            let _ = proc::run_inherit(&refs, None, false);
        }
        "harvest-terrain" => {
            let image = args.str("image").unwrap_or("").to_string();
            let name = args.str("name").unwrap_or("").to_string();
            let cmd = vec![
                PYTHON.to_string(),
                "tools/terrain_harvester.py".to_string(),
                image,
                name,
            ];
            let refs: Vec<&str> = cmd.iter().map(String::as_str).collect();
            let _ = proc::run_inherit(&refs, None, false);
        }
        "lint" => {
            // The banner the original prints first is what stops the run.
            print_banner_missing_text();
        }
        "gh-runs" => {
            // `cmd_gh_runs` prints the banner first, which stops the run.
            print_banner_missing_text();
        }
        "help" => {
            print_banner_missing_text();
        }
        _ => {
            // Every unregistered command reaches `cmd_help`, whose banner
            // stops the run the same way.
            print_banner_missing_text();
        }
    }
    0
}
