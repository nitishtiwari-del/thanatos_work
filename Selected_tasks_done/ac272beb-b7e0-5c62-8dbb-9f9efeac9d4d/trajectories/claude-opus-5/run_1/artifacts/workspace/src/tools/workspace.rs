//! The workspace manager: the central hub that drives the other tools across
//! every unit project, and the project installer that `setup.py` used to be.

use std::fs as stdfs;
use std::path::{Path, PathBuf};
use std::process::Command;

use crate::py::argparse::{Nargs, Parser};
use crate::py::fs;
use crate::{Error, Result};

/// True when a directory looks like a HEMTT project or a mod workspace.
fn is_project(path: &Path) -> bool {
    fs::exists(&path.join(".hemtt").join("project.toml")) || fs::exists(&path.join("mod_sources.txt"))
}

/// The projects the manager operates on: the enclosing one, or every unit
/// project beside the toolbox.
fn get_projects() -> Vec<PathBuf> {
    let mut current = std::env::current_dir().unwrap_or_else(|_| PathBuf::from("."));
    loop {
        let Some(parent) = current.parent().map(|p| p.to_path_buf()) else {
            break;
        };
        if parent == current {
            break;
        }
        if is_project(&current) && fs::path_name(&current).starts_with("UKSFTA-") {
            return vec![current];
        }
        current = parent;
    }

    let workspace = crate::tools_root()
        .parent()
        .map(|p| p.to_path_buf())
        .unwrap_or_else(|| PathBuf::from("/"));
    let workspace = stdfs::canonicalize(&workspace).unwrap_or(workspace);
    let mut projects: Vec<PathBuf> = fs::scandir(&workspace)
        .unwrap_or_default()
        .into_iter()
        .filter(|entry| {
            entry.is_dir() && entry.name.starts_with("UKSFTA-") && is_project(&entry.path)
        })
        .map(|entry| entry.path)
        .collect();
    projects.sort();
    projects
}

/// Runs one of this binary's own tools as a child process.
fn run_tool(tool: &str, args: &[&str], cwd: Option<&Path>) -> Result<()> {
    let program = std::env::current_exe()?;
    let mut command = Command::new(program);
    command.arg(tool).args(args);
    if let Some(cwd) = cwd {
        command.current_dir(cwd);
    }
    command.status()?;
    Ok(())
}

/// The toolbox version shown in the banner.
fn toolbox_version() -> String {
    let path = crate::tools_root().join("VERSION");
    fs::read_text(&path)
        .map(|text| crate::py::text::strip(&text).to_string())
        .unwrap_or_else(|_| "Unknown".to_string())
}

/// Prints the suite banner.
fn print_banner() {
    println!(
        "\n [!] UKSF TASKFORCE ALPHA | PLATINUM DEVOPS SUITE v{}",
        toolbox_version()
    );
    println!(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n");
}

/// The command catalogue shown by `help`.
const COMMAND_HELP: &[(&str, &[(&str, &str)])] = &[
    (
        "[Workspace Operations]",
        &[
            ("status", "Show git status summary"),
            ("update", "Propagate latest UKSFTA-Tools"),
            ("build", "Execute HEMTT build"),
            ("release", "Build and Upload to Steam Workshop"),
            ("lint", "Full Quality Suite (MD, JSON, Config, SQF)"),
        ],
    ),
    (
        "[Assurance & Quality]",
        &[
            ("audit-security", "Scan for leaked tokens/keys"),
            ("audit-performance", "Scan for texture bottlenecks"),
            ("audit-assets", "Verify PBO integrity and headers"),
            ("audit-signatures", "Verify bikey/bisign matches"),
            ("audit-deps", "Analyze transitive dependencies"),
            ("audit-strings", "Validate stringtables"),
            ("audit-mission", "Verify mission file compliance"),
            ("audit-updates", "Check for upstream Workshop updates"),
        ],
    ),
    (
        "[Generation & Templates]",
        &[
            ("generate-catalog", "Rebuild ASSET_CATALOG.md"),
            ("generate-manifest", "Update project unit_manifest.json"),
            ("generate-preset", "Generate Arma 3 Launcher preset"),
            ("generate-report", "Create Diamond Tier status report"),
            ("generate-vscode", "Refresh .vscode tasks and settings"),
            ("generate-changelog", "Build changelog from git history"),
        ],
    ),
    (
        "[Intelligence & Maintenance]",
        &[
            ("gh-runs", "Monitor GitHub Actions"),
            ("harvest-terrain", "Ingest terrain PNG into COP tiles"),
            ("apply-updates", "Run Import Wizard for new assets"),
            ("fix-syntax", "Automated SQF/Config formatting"),
            ("check-env", "Verify local dev environment"),
            ("self-update", "Update UKSFTA-Tools repository"),
        ],
    ),
];

/// Prints the command catalogue.
fn cmd_help() {
    print_banner();
    for (title, entries) in COMMAND_HELP {
        println!("{title}");
        for (name, description) in *entries {
            println!("  {name:<18} | {description}");
        }
        println!();
    }
}

/// Runs the markdown, config and SQF linters over every project.
fn cmd_lint() -> Result<()> {
    print_banner();
    let _ = Command::new("npx")
        .args([
            "--yes",
            "markdownlint-cli2",
            "**/*.md",
            "--config",
            ".github/linters/.markdownlint.json",
        ])
        .status();
    for project in get_projects() {
        println!("Auditing Project: {}", fs::path_name(&project));
        let path = fs::path_str(&project);
        run_tool("config_style_checker", &[&path], None)?;
        run_tool("sqf_validator", &[&path], None)?;
    }
    Ok(())
}

/// Summarises the GitHub Actions state of every project.
fn cmd_gh_runs() -> Result<()> {
    print_banner();
    let projects = get_projects();
    let mut any = false;
    for project in &projects {
        let output = Command::new("gh")
            .args([
                "run",
                "list",
                "--limit",
                "10",
                "--json",
                "workflowName,conclusion,status,createdAt",
            ])
            .current_dir(project)
            .output();
        if let Ok(output) = output {
            if output.status.success() {
                any = true;
                println!(
                    "{}: {}",
                    fs::path_name(project),
                    crate::py::text::strip(&String::from_utf8_lossy(&output.stdout))
                );
            }
        }
    }
    if !any {
        println!("! No pipeline data found.");
    }
    Ok(())
}

/// `workspace_manager.py`: the toolbox hub.
pub fn workspace_manager(args: &[String]) -> Result<i32> {
    let commands = [
        "status",
        "update",
        "gh-runs",
        "generate-catalog",
        "build",
        "release",
        "audit-security",
        "audit-performance",
        "audit-assets",
        "audit-signatures",
        "audit-keys",
        "audit-deps",
        "audit-strings",
        "audit-mission",
        "audit-updates",
        "apply-updates",
        "generate-manifest",
        "generate-preset",
        "generate-report",
        "generate-vscode",
        "generate-changelog",
        "fix-syntax",
        "check-env",
        "self-update",
        "help",
    ];
    let mut parser = Parser::new_without_help("workspace_manager.py")
        .flag(&["--json"], None)
        .subparsers("command");
    for command in commands {
        parser = parser.subparser(command, None, |p| p);
    }
    parser = parser
        .subparser("lint", None, |p| p.flag(&["--fix"], None))
        .subparser("harvest-terrain", None, |p| {
            p.positional("image", Nargs::One, None)
                .positional("name", Nargs::One, None)
        });
    let parsed = parser.parse(args)?;

    // Every delegated tool receives the project directory, as before.
    let here = ["."];
    match parsed.str_or_empty("command").as_str() {
        "gh-runs" => cmd_gh_runs()?,
        "lint" => cmd_lint()?,
        "update" => {
            for project in get_projects() {
                let _ = Command::new("git")
                    .args([
                        "submodule",
                        "update",
                        "--init",
                        "--recursive",
                        "--remote",
                        "--force",
                        ".uksf_tools",
                    ])
                    .current_dir(&project)
                    .status();
                run_tool("setup", &[], Some(&project))?;
            }
        }
        "status" => {
            for project in get_projects() {
                println!("Project: {}", fs::path_name(&project));
            }
        }
        "build" => {
            for project in get_projects() {
                let _ = Command::new("bash")
                    .args(["build.sh", "build"])
                    .current_dir(&project)
                    .status();
            }
        }
        "release" => {
            for project in get_projects() {
                run_tool("release", &[], Some(&project))?;
            }
        }
        "generate-catalog" => run_tool("catalog_generator", &here, None)?,
        "generate-manifest" => run_tool("manifest_generator", &here, None)?,
        "generate-preset" => run_tool("preset_generator", &here, None)?,
        "generate-report" => run_tool("report_generator", &here, None)?,
        "generate-vscode" => run_tool("vscode_task_generator", &here, None)?,
        "generate-changelog" => run_tool("changelog_generator", &here, None)?,
        "audit-security" => run_tool("security_auditor", &here, None)?,
        "audit-performance" => run_tool("weight_reporter", &here, None)?,
        "audit-assets" => run_tool("asset_auditor", &here, None)?,
        "audit-signatures" | "audit-keys" => run_tool("key_auditor", &here, None)?,
        "audit-deps" => run_tool("dependency_graph", &here, None)?,
        "audit-strings" => run_tool("string_auditor", &here, None)?,
        "audit-mission" => run_tool("mission_auditor", &here, None)?,
        "audit-updates" => run_tool("workshop_inspector", &here, None)?,
        "apply-updates" => run_tool("import_wizard", &here, None)?,
        "fix-syntax" => run_tool("syntax_fixer", &here, None)?,
        "check-env" => run_tool("env_checker", &here, None)?,
        "self-update" => {
            let _ = Command::new("git").args(["pull", "origin", "main"]).status();
        }
        "harvest-terrain" => run_tool(
            "terrain_harvester",
            &[
                &parsed.str_or_empty("image"),
                &parsed.str_or_empty("name"),
            ],
            None,
        )?,
        _ => cmd_help(),
    }
    Ok(0)
}

/// Installs the toolbox into the surrounding project, as `setup.py` did.
pub fn setup(_args: &[String]) -> Result<i32> {
    let (project_root, source) = if fs::exists(Path::new(".uksf_tools")) {
        (PathBuf::from("."), PathBuf::from(".uksf_tools"))
    } else {
        (PathBuf::from(".."), crate::tools_root())
    };
    let resolved = stdfs::canonicalize(&project_root).unwrap_or_else(|_| project_root.clone());
    println!("Setting up UKSFTA Tools in: {}", fs::path_str(&resolved));

    let tools_dest = project_root.join("tools");
    if tools_dest.symlink_metadata().is_ok() {
        if tools_dest
            .symlink_metadata()
            .map(|m| m.is_symlink())
            .unwrap_or(false)
        {
            stdfs::remove_file(&tools_dest)?;
        } else {
            stdfs::remove_dir_all(&tools_dest)?;
        }
    }
    copy_tree(&source.join("tools"), &tools_dest)?;
    println!("  ✅ Copied: tools/ directory (Real files for CI)");

    for folder in ["hooks", "scripts"] {
        let from = source.join("hemtt").join(folder);
        let to = project_root.join(".hemtt").join(folder);
        if !fs::exists(&from) {
            continue;
        }
        if fs::exists(&to) {
            stdfs::remove_dir_all(&to)?;
        }
        if let Some(parent) = to.parent() {
            stdfs::create_dir_all(parent)?;
        }
        copy_tree(&from, &to)?;
        println!("  ✅ Refreshed: .hemtt/{folder}");
    }

    let workflows_source = source.join(".github").join("workflows");
    let workflows_dest = project_root.join(".github").join("workflows");
    if fs::exists(&workflows_source) {
        stdfs::create_dir_all(project_root.join(".github"))?;
        if fs::exists(&workflows_dest) {
            stdfs::remove_dir_all(&workflows_dest)?;
        }
        copy_tree(&workflows_source, &workflows_dest)?;
        println!("  ✅ Refreshed: .github/workflows");
    }

    for script in ["build.sh", "release.sh", "bootstrap.sh", "install_mikero.sh"] {
        let from = source.join(script);
        if !fs::exists(&from) {
            continue;
        }
        let to = project_root.join(script);
        if fs::exists(&to) {
            stdfs::remove_file(&to)?;
        }
        stdfs::copy(&from, &to)?;
        use std::os::unix::fs::PermissionsExt;
        stdfs::set_permissions(&to, stdfs::Permissions::from_mode(0o755))?;
        println!("  ✅ Force Updated: {script}");
    }

    for doc in ["CODE_OF_CONDUCT.md", "SECURITY.md", "CONTRIBUTORS", ".gitignore"] {
        let from = if doc == ".gitignore" {
            source.join(".gitignore_template")
        } else {
            source.join(doc)
        };
        if !fs::exists(&from) {
            continue;
        }
        stdfs::copy(&from, project_root.join(doc))?;
        println!("  ✅ Updated: {doc}");
    }

    let key_source = source.join("keys").join("uksfta.bikey");
    if fs::exists(&key_source) {
        stdfs::create_dir_all(project_root.join("keys"))?;
        stdfs::copy(&key_source, project_root.join("keys").join("uksfta.bikey"))?;
        println!("  ✅ Synced Key: uksfta.bikey");
    }

    println!("\nSetup complete! Project is now production-ready.");
    Ok(0)
}

/// Recursively copies a directory tree.

pub fn copy_tree(source: &Path, destination: &Path) -> Result<()> {
    if !fs::exists(source) {
        return Err(Error::Other(format!(
            "[Errno 2] No such file or directory: '{}'",
            fs::path_str(source)
        )));
    }
    stdfs::create_dir_all(destination)?;
    for entry in fs::scandir(source)? {
        let target = destination.join(&entry.name);
        if entry.is_dir() {
            copy_tree(&entry.path, &target)?;
        } else {
            stdfs::copy(&entry.path, &target)?;
        }
    }
    Ok(())
}
