//! `import_wizard.py`: ingests an external addon into the project, renaming
//! its files to the unit's standard on the way.

use crate::py::{fs, pyregex, text};
use crate::tools::{crash, outln};

/// `get_current_project_root`: the nearest ancestor holding a HEMTT project
/// or a mod sources list.
fn get_current_project_root() -> Option<fs::PyPath> {
    let cwd = fs::getcwd();
    let mut current = fs::PyPath::new(&cwd);
    loop {
        if current.join(".hemtt/project.toml").exists()
            || current.join("mod_sources.txt").exists()
        {
            return Some(current);
        }
        if current == current.parent() {
            return None;
        }
        current = current.parent();
    }
}

/// `get_vfs_project_name`: the project's VFS name, from HEMTT or its folder.
fn get_vfs_project_name(project_root: &fs::PyPath) -> String {
    let project_toml = project_root.join(".hemtt").join("project.toml");
    if project_toml.exists() {
        if let Ok(content) = fs::read_text(project_toml.as_str()) {
            if let Some(m) = pyregex::compile(r#"prefix = "([^"]+)""#, pyregex::Flags::default())
                .expect("static pattern")
                .search(&content)
            {
                if let Some(prefix) = m.group(1) {
                    return prefix.to_string();
                }
            }
        }
    }
    let mut name = project_root.name().to_lowercase();
    if let Some(stripped) = name.strip_prefix("uksfta-") {
        name = stripped.to_string();
    }
    name.replace('-', "_")
}

/// `sanitize_name`: a file name in lower snake case.
fn sanitize_name(name: &str) -> String {
    let (base, ext) = fs::splitext(name);
    let mut clean = base.to_lowercase().replace(' ', "_").replace('-', "_");
    clean = pyregex::compile(r"_+", pyregex::Flags::default())
        .expect("static pattern")
        .sub("_", &clean, None);
    let clean = clean.trim_matches('_').to_string();
    format!("{clean}{}", ext.to_lowercase())
}

/// `recursive_sanitize`: renames every file and folder under `directory`.
///
/// The original passes the bare new name to `os.rename`, which resolves it
/// against the working directory, so each renamed item lands there; the port
/// keeps that behaviour.
fn recursive_sanitize(directory: &str) {
    outln(&format!("[*] Sanitizing filesystem in: {directory}"));
    for item in &fs::walk_bottom_up(directory) {
        for f in &item.files {
            let old_path = fs::PyPath::new(&fs::join(&item.root, f));
            let new_name = sanitize_name(f);
            let new_path = fs::PyPath::new(&fs::join(&item.root, &new_name));
            if old_path != new_path {
                if let Err(e) = fs::rename(&old_path.as_str(), &new_name) {
                    crash(&e.to_string());
                }
            }
        }
        for d in &item.dirs {
            let old_path = fs::PyPath::new(&fs::join(&item.root, d));
            let new_name = sanitize_name(d);
            let new_path = fs::PyPath::new(&fs::join(&item.root, &new_name));
            // Directories are renamed in place, with the full new path.
            if old_path != new_path {
                if let Err(e) = fs::rename(old_path.as_str(), new_path.as_str()) {
                    crash(&e.to_string());
                }
            }
        }
    }
}

/// `generate_config_boilerplate`: the addon's config.cpp skeleton.
fn generate_config_boilerplate(directory: &str, addon_name: &str, vfs_project: &str) {
    outln(&format!("[*] Generating config.cpp boilerplate for {addon_name}..."));
    let p3ds = fs::PyPath::new(directory).rglob("*.p3d");

    let mut v_weapons = vec![
        format!(
            "    class UKSFTA_{vfs_project}_{addon_name}_Vest_Base: Vest_Camo_Base {{ scope = 0; displayName = \"UKSFTA {addon_name} Base\"; }};"
        ),
        format!(
            "    class UKSFTA_{vfs_project}_{addon_name}_Helmet_Base: H_HelmetB {{ scope = 0; displayName = \"UKSFTA {addon_name} Base\"; }};"
        ),
    ];
    let mut v_vehicles = vec![format!(
        "    class UKSFTA_{vfs_project}_{addon_name}_Uniform_Base: B_Soldier_F {{ scope = 0; displayName = \"UKSFTA {addon_name} Base\"; }};"
    )];

    for p in &p3ds {
        let category = super::asset_classifier::classify_asset(p.as_str());
        let name = text::capitalize(&p.stem());
        let vfs_path = format!("z\\uksfta\\addons\\{vfs_project}\\{addon_name}\\models\\{}", p.name());

        if category == "Vest" {
            v_weapons.push(format!(
                "    class UKSFTA_{vfs_project}_{name}: UKSFTA_{vfs_project}_{addon_name}_Vest_Base {{ scope = 2; displayName = \"UKSFTA {addon_name} {name}\"; model = \"{vfs_path}\"; }};"
            ));
        } else if category == "Helmet" {
            v_weapons.push(format!(
                "    class UKSFTA_{vfs_project}_{name}: UKSFTA_{vfs_project}_{addon_name}_Helmet_Base {{ scope = 2; displayName = \"UKSFTA {addon_name} {name}\"; model = \"{vfs_path}\"; }};"
            ));
        } else if category == "Uniform" {
            v_vehicles.push(format!(
                "    class UKSFTA_{vfs_project}_{name}_Soldier: UKSFTA_{vfs_project}_{addon_name}_Uniform_Base {{ scope = 2; displayName = \"UKSFTA {addon_name} {name}\"; model = \"{vfs_path}\"; }};"
            ));
        }
    }

    let mut config = String::new();
    config.push_str("class CfgPatches {\n");
    config.push_str(&format!(
        "    class UKSFTA_{vfs_project}_{addon_name} {{\n"
    ));
    config.push_str("        units[] = {};\n");
    config.push_str("        weapons[] = {};\n");
    config.push_str("        requiredVersion = 0.1;\n");
    config.push_str("        requiredAddons[] = {\"A3_Characters_F\", \"A3_Data_F\", \"UKSFTA_Mods_Main\"};\n");
    config.push_str("        author = \"UKSF Taskforce Alpha Team\";\n");
    config.push_str("    };\n");
    config.push_str("};\n\n");
    config.push_str("class CfgWeapons {\n");
    config.push_str("    class Vest_Camo_Base;\n");
    config.push_str("    class H_HelmetB;\n");
    config.push_str(&format!("{}\n", v_weapons.join("\n")));
    config.push_str("};\n\n");
    config.push_str("class CfgVehicles {\n");
    config.push_str("    class B_Soldier_F;\n");
    config.push_str(&format!("{}\n", v_vehicles.join("\n")));
    config.push_str("};\n");

    let target = fs::PyPath::new(directory).join("config.cpp");
    if let Err(e) = fs::write_text(target.as_str(), &format!("{}\n", config.trim())) {
        crash(&e.to_string());
    }
}

/// `run_wizard`: the whole ingestion workflow.
fn run_wizard(input_dir: &str, addon_name: &str, old_prefix: &str) {
    outln(&format!("\n🧙 [Import Wizard] Ingesting: {addon_name}"));
    outln(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    let Some(project_root) = get_current_project_root() else {
        outln("❌ Error: Not inside a UKSFTA project directory.");
        std::process::exit(1);
    };

    let target_addons = project_root.join("addons");
    if let Err(e) = fs::makedirs(&target_addons.as_str()) {
        crash(&e.to_string());
    }

    let target_dir = target_addons.join(addon_name);
    if target_dir.exists() {
        if let Err(e) = fs::rmtree(target_dir.as_str()) {
            crash(&e.to_string());
        }
    }
    if let Err(e) = fs::copytree(input_dir, target_dir.as_str(), false) {
        crash(&e.to_string());
    }

    recursive_sanitize(target_dir.as_str());
    let vfs_project = get_vfs_project_name(&project_root);
    let vfs_prefix = format!("z\\uksfta\\addons\\{vfs_project}\\{addon_name}");
    if let Err(e) = fs::write_text(
        &target_dir.join("$PBOPREFIX$").as_str(),
        &format!("{vfs_prefix}\n"),
    ) {
        crash(&e.to_string());
    }

    super::p3d_debinarizer::run_debinarizer(
        target_dir.as_str(),
        None,
        false,
        false,
        true,
        Some((old_prefix, &vfs_prefix)),
    );
    super::path_refactor::refactor_paths(target_dir.as_str(), old_prefix, &vfs_prefix);
    generate_config_boilerplate(target_dir.as_str(), addon_name, &vfs_project);

    outln(&format!("\n✨ Ingestion Complete: {}", target_dir.as_str()));
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    if argv.len() < 3 {
        outln("Usage: import_wizard.py <source_dir> <new_addon_name> <old_vfs_prefix>");
        return 1;
    }
    run_wizard(&argv[0], &argv[1], &argv[2]);
    0
}
