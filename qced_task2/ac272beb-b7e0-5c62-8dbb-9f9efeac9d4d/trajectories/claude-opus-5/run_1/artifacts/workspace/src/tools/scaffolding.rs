//! Scaffolding writers: the asset import wizard, the mission scaffolder, the
//! git hook installer and the VS Code task generator.

use std::fs as stdfs;
use std::os::unix::fs::PermissionsExt;
use std::path::{Path, PathBuf};

use crate::py::json::Json;
use crate::py::{fs, re, text};
use crate::Result;

/// Copies a file with its permissions, like `shutil.copy2`.
fn copy2(source: &Path, destination: &Path) -> Result<()> {
    stdfs::copy(source, destination)?;
    let mode = stdfs::metadata(source)?.permissions().mode();
    stdfs::set_permissions(destination, stdfs::Permissions::from_mode(mode))?;
    Ok(())
}

/// Recursively copies a directory tree, like `shutil.copytree`.
fn copytree(source: &Path, destination: &Path) -> Result<()> {
    stdfs::create_dir_all(destination)?;
    let mode = stdfs::metadata(source)?.permissions().mode();
    stdfs::set_permissions(destination, stdfs::Permissions::from_mode(mode))?;
    for entry in fs::scandir(source)? {
        let target = destination.join(&entry.name);
        if entry.path.symlink_metadata()?.is_symlink() {
            let link = stdfs::read_link(&entry.path)?;
            std::os::unix::fs::symlink(link, &target)?;
        } else if entry.is_dir() {
            copytree(&entry.path, &target)?;
        } else {
            copy2(&entry.path, &target)?;
        }
    }
    Ok(())
}

/// Walks up from the working directory to the enclosing UKSFTA project.
fn current_project_root() -> Option<PathBuf> {
    let mut current = std::env::current_dir().ok()?;
    loop {
        if fs::exists(&current.join(".hemtt").join("project.toml"))
            || fs::exists(&current.join("mod_sources.txt"))
        {
            return Some(current);
        }
        let parent = current.parent()?.to_path_buf();
        if parent == current {
            return None;
        }
        current = parent;
    }
}

/// The HEMTT prefix of a project, falling back to its directory name.
fn vfs_project_name(project_root: &Path) -> String {
    let project_toml = project_root.join(".hemtt").join("project.toml");
    if fs::exists(&project_toml) {
        if let Ok(content) = fs::read_text(&project_toml) {
            if let Some(found) = re::search(&re::compile(r#"prefix = "([^"]+)""#), &content) {
                return found.get(1).map(|m| m.as_str().to_string()).unwrap_or_default();
            }
        }
    }
    let mut name = fs::path_name(project_root).to_lowercase();
    if name.starts_with("uksfta-") {
        name = name.replacen("uksfta-", "", 1);
    }
    name.replace('-', "_")
}

/// Converts a file name to lower snake case.
fn sanitize_name(name: &str) -> String {
    let (base, extension) = fs::splitext(name);
    let clean = base.to_lowercase().replace(' ', "_").replace('-', "_");
    let collapsed = re::sub_literal(&re::compile(r"_+"), &clean, "_");
    format!(
        "{}{}",
        collapsed.trim_matches('_'),
        extension.to_lowercase()
    )
}

/// Renames every file and folder of a tree to snake case.
///
/// Files are renamed with the bare target name, which is how the original
/// behaved: a renamed file lands in the working directory.
fn recursive_sanitize(directory: &Path) -> Result<()> {
    println!("[*] Sanitizing filesystem in: {}", fs::path_str(directory));
    let mut items = fs::walk(directory);
    items.reverse();
    for item in items {
        for name in &item.files {
            let old_path = fs::py_join(&item.root, name);
            let new_name = sanitize_name(name);
            let new_path = fs::py_join(&item.root, &new_name);
            if old_path != new_path {
                stdfs::rename(&old_path, Path::new(&new_name))?;
            }
        }
        for name in &item.dirs {
            let old_path = fs::py_join(&item.root, name);
            let new_path = fs::py_join(&item.root, &sanitize_name(name));
            if old_path != new_path {
                stdfs::rename(&old_path, &new_path)?;
            }
        }
    }
    Ok(())
}

/// Writes a starter `config.cpp` describing the ingested models.
fn generate_config_boilerplate(directory: &Path, addon_name: &str, vfs_project: &str) -> Result<()> {
    println!("[*] Generating config.cpp boilerplate for {addon_name}...");
    let p3ds = fs::rglob(directory, "*.p3d");

    let mut weapons = vec![
        format!("    class UKSFTA_{vfs_project}_{addon_name}_Vest_Base: Vest_Camo_Base {{ scope = 0; displayName = \"UKSFTA {addon_name} Base\"; }};"),
        format!("    class UKSFTA_{vfs_project}_{addon_name}_Helmet_Base: H_HelmetB {{ scope = 0; displayName = \"UKSFTA {addon_name} Base\"; }};"),
    ];
    let mut vehicles = vec![format!(
        "    class UKSFTA_{vfs_project}_{addon_name}_Uniform_Base: B_Soldier_F {{ scope = 0; displayName = \"UKSFTA {addon_name} Base\"; }};"
    )];

    for p3d in &p3ds {
        let category = crate::tools::p3d::classify_asset(p3d);
        let name = text::capitalize(&fs::path_stem(p3d));
        let file_name = fs::path_name(p3d);
        let vfs_path =
            format!("z\\uksfta\\addons\\{vfs_project}\\{addon_name}\\models\\{file_name}");
        match category.as_str() {
            "Vest" => weapons.push(format!(
                "    class UKSFTA_{vfs_project}_{name}: UKSFTA_{vfs_project}_{addon_name}_Vest_Base {{ scope = 2; displayName = \"UKSFTA {addon_name} {name}\"; model = \"{vfs_path}\"; }};"
            )),
            "Helmet" => weapons.push(format!(
                "    class UKSFTA_{vfs_project}_{name}: UKSFTA_{vfs_project}_{addon_name}_Helmet_Base {{ scope = 2; displayName = \"UKSFTA {addon_name} {name}\"; model = \"{vfs_path}\"; }};"
            )),
            "Uniform" => vehicles.push(format!(
                "    class UKSFTA_{vfs_project}_{name}_Soldier: UKSFTA_{vfs_project}_{addon_name}_Uniform_Base {{ scope = 2; displayName = \"UKSFTA {addon_name} {name}\"; model = \"{vfs_path}\"; }};"
            )),
            _ => {}
        }
    }

    let config = format!(
        "class CfgPatches {{\n    class UKSFTA_{vfs_project}_{addon_name} {{\n        units[] = {{}};\n        weapons[] = {{}};\n        requiredVersion = 0.1;\n        requiredAddons[] = {{\"A3_Characters_F\", \"A3_Data_F\", \"UKSFTA_Mods_Main\"}};\n        author = \"UKSF Taskforce Alpha Team\";\n    }};\n}};\n\nclass CfgWeapons {{\n    class Vest_Camo_Base;\n    class H_HelmetB;\n{}\n}};\n\nclass CfgVehicles {{\n    class B_Soldier_F;\n{}\n}};\n",
        weapons.join("\n"),
        vehicles.join("\n")
    );
    stdfs::write(
        directory.join("config.cpp"),
        format!("{}\n", text::strip(&config)),
    )?;
    Ok(())
}

/// `import_wizard.py`: ingests an external asset folder into the project.
pub fn import_wizard(args: &[String]) -> Result<i32> {
    if args.len() < 3 {
        println!("Usage: import_wizard.py <source_dir> <new_addon_name> <old_vfs_prefix>");
        return Ok(1);
    }
    let (input_dir, addon_name, old_prefix) = (&args[0], &args[1], &args[2]);

    println!("\n🧙 [Import Wizard] Ingesting: {addon_name}");
    println!(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    let Some(project_root) = current_project_root() else {
        println!("❌ Error: Not inside a UKSFTA project directory.");
        return Ok(1);
    };

    let target_addons = project_root.join("addons");
    stdfs::create_dir_all(&target_addons)?;
    let target_dir = target_addons.join(addon_name);
    if fs::exists(&target_dir) {
        stdfs::remove_dir_all(&target_dir)?;
    }
    copytree(Path::new(input_dir), &target_dir)?;

    recursive_sanitize(&target_dir)?;
    let vfs_project = vfs_project_name(&project_root);
    let vfs_prefix = format!("z\\uksfta\\addons\\{vfs_project}\\{addon_name}");
    stdfs::write(target_dir.join("$PBOPREFIX$"), format!("{vfs_prefix}\n"))?;

    if crate::tools::p3d::debinarizer_binary().is_none() {
        println!("[Error] P3D Debinarizer binary not found in bin/linux-x64/ or PATH.");
    }
    crate::tools::rewriters::path_refactor(&[
        fs::path_str(&target_dir),
        old_prefix.clone(),
        vfs_prefix.clone(),
    ])?;
    generate_config_boilerplate(&target_dir, addon_name, &vfs_project)?;

    println!("\n✨ Ingestion Complete: {}", fs::path_str(&target_dir));
    Ok(0)
}

/// `mission_scaffolder.py`: standardises a mission folder from the template.
pub fn mission_scaffolder(args: &[String]) -> Result<i32> {
    let Some(mission_path) = args.first() else {
        println!("Usage: mission_scaffolder.py <path_to_mission_folder> [--framework]");
        return Ok(1);
    };
    let use_framework = args.iter().any(|a| a == "--framework");

    let target = fs::py_path(mission_path);
    let template_dir = crate::tools_root().join("templates").join("mission");
    if !fs::exists(&template_dir) {
        println!(
            "Error: Mission template not found at {}",
            fs::path_str(&template_dir)
        );
        return Ok(0);
    }
    if !fs::exists(&target) {
        stdfs::create_dir_all(&target)?;
    }

    let target_name = fs::path_name(&target);
    let mission_name = text::title(
        &target_name
            .split('.')
            .next()
            .unwrap_or("")
            .replace('_', " "),
    );
    println!("🛠️  Standardizing Mission: {target_name}");

    for entry in fs::scandir(&template_dir)? {
        if entry.name == ".hemtt" {
            copytree(&entry.path, &target.join(".hemtt"))?;
            println!("  + Injected HEMTT support");
        } else {
            let destination = fs::py_join(&target, &entry.name);
            if fs::exists(&destination) {
                println!("  i {} already exists, skipping.", entry.name);
            } else {
                copy2(&entry.path, &destination)?;
                println!("  + Created {}", entry.name);
            }
        }
    }

    let project_toml = fs::py_join(&fs::py_join(&target, ".hemtt"), "project.toml");
    if fs::exists(&project_toml) {
        let content = fs::read_text(&project_toml)?
            .replace("Project", &mission_name)
            .replace("project", &target_name.to_lowercase());
        stdfs::write(&project_toml, content)?;
    }

    let description = fs::py_join(&target, "description.ext");
    if fs::exists(&description) {
        let content = fs::read_text(&description)?.replace("Project", &mission_name);
        stdfs::write(&description, content)?;
    }

    if use_framework {
        println!("  🚀 Injecting UKSFTA Mission Framework...");
        println!("  i Framework logic integrated.");
    }

    println!("✅ Mission '{mission_name}' is now UKSFTA-Standardized.");
    Ok(0)
}

/// The pre-commit guard the installer writes.
const HOOK_CONTENT: &str = r#"#!/usr/bin/env bash
# UKSFTA Quality Guard (Pre-Commit)

echo "🛡️  UKSFTA Quality Guard: Executing pre-commit audit..."

# 1. Run full linting suite
./tools/workspace_manager.py lint --fix
LINT_STATUS=$?

if [ $LINT_STATUS -ne 0 ]; then
    echo "❌ FAIL: Linting errors detected. Please fix the issues above before committing."
    exit 1
fi

# 2. Run Master Audit (targeted security & health)
./tools/workspace_manager.py audit-security
SECURITY_STATUS=$?

if [ $SECURITY_STATUS -ne 0 ]; then
    echo "❌ FAIL: Security vulnerabilities detected (leaked tokens/keys). Blocking commit."
    exit 1
fi

echo "✅ PASS: Quality Guard approved. Proceeding with commit."
exit 0
"#;

/// `git_hook_installer.py`: installs the pre-commit quality guard.
pub fn git_hook_installer(args: &[String]) -> Result<i32> {
    let target = args.first().cloned().unwrap_or_else(|| ".".to_string());
    let root = fs::py_path(&target);
    let hooks_dir = fs::py_join(&fs::py_join(&root, ".git"), "hooks");
    if !fs::exists(&hooks_dir) {
        println!(
            "Skipping {}: Not a git repository.",
            fs::path_name(&root)
        );
        return Ok(0);
    }
    let hook_path = hooks_dir.join("pre-commit");
    stdfs::write(&hook_path, HOOK_CONTENT)?;
    stdfs::set_permissions(&hook_path, stdfs::Permissions::from_mode(0o755))?;
    println!("  ✅ Hook Installed: {}", fs::path_name(&root));
    Ok(0)
}

/// Builds one VS Code task entry.
fn task(label: &str, command: &str, group: Option<(&str, bool)>) -> Json {
    let mut fields = vec![
        ("label".to_string(), Json::Str(label.to_string())),
        ("type".to_string(), Json::Str("shell".to_string())),
        ("command".to_string(), Json::Str(command.to_string())),
    ];
    if let Some((kind, is_default)) = group {
        fields.push((
            "group".to_string(),
            Json::Object(vec![
                ("kind".to_string(), Json::Str(kind.to_string())),
                ("isDefault".to_string(), Json::Bool(is_default)),
            ]),
        ));
    }
    fields.push(("problemMatcher".to_string(), Json::List(Vec::new())));
    Json::Object(fields)
}

/// `vscode_task_generator.py`: writes `.vscode/tasks.json`.
pub fn vscode_task_generator(args: &[String]) -> Result<i32> {
    let target = args.first().cloned().unwrap_or_else(|| ".".to_string());
    let root = fs::py_path(&target);
    let vscode_dir = fs::py_join(&root, ".vscode");
    stdfs::create_dir_all(&vscode_dir)?;

    let tasks = Json::Object(vec![
        ("version".to_string(), Json::Str("2.0.0".to_string())),
        (
            "tasks".to_string(),
            Json::List(vec![
                task(
                    "🛡️  UKSF: Run Master Audit",
                    "python3 .uksf_tools/tools/workspace_manager.py audit",
                    Some(("test", true)),
                ),
                task(
                    "🏗️  UKSF: Build Project",
                    "bash build.sh build",
                    Some(("build", true)),
                ),
                task(
                    "🔄  UKSF: Sync Mods",
                    "python3 .uksf_tools/tools/manage_mods.py sync",
                    None,
                ),
                task(
                    "🧹  UKSF: Fix Syntax",
                    "python3 .uksf_tools/tools/syntax_fixer.py .",
                    None,
                ),
                task(
                    "📊  UKSF: Size Report",
                    "python3 .uksf_tools/tools/size_reporter.py",
                    None,
                ),
            ]),
        ),
    ]);

    stdfs::write(vscode_dir.join("tasks.json"), tasks.dumps_indent(4))?;
    println!("  ✅ Generated .vscode/tasks.json in: {target}");
    Ok(0)
}
