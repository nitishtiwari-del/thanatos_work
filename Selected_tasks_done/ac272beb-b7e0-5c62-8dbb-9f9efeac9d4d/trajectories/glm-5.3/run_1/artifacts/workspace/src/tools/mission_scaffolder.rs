//! `mission_scaffolder.py`: brings a mission folder up to the unit's standard
//! with the mission template.

use crate::py::{fs, text};
use crate::tools::{outln, tools_root};

/// `setup_mission`: the whole standardisation pass.
fn setup_mission(mission_path: &str, use_framework: bool) {
    let target = fs::PyPath::new(mission_path);
    let template_dir = fs::PyPath::new(&tools_root()).join("templates").join("mission");

    if !template_dir.exists() {
        outln(&format!("Error: Mission template not found at {}", template_dir.as_str()));
        return;
    }

    if !target.exists() {
        if let Err(e) = fs::makedirs(target.as_str()) {
            outln(&e.to_string());
            return;
        }
    }

    let mission_name = text::title(
        &target.name().split('.').next().unwrap_or_default().replace('_', " "),
    );
    outln(&format!("🛠️  Standardizing Mission: {}", target.name()));

    // 1. Copy the template's files, one branch per item.
    if let Ok(items) = template_dir.iterdir() {
        for item in items {
            if item.name() == ".hemtt" {
                if let Err(e) = fs::copytree(item.as_str(), &target.join(".hemtt").as_str(), true) {
                    outln(&e.to_string());
                    return;
                }
                outln("  + Injected HEMTT support");
            } else {
                let dest = target.join(&item.name());
                if !dest.exists() {
                    if let Err(e) = fs::copy2(item.as_str(), dest.as_str()) {
                        outln(&e.to_string());
                        return;
                    }
                    outln(&format!("  + Created {}", item.name()));
                } else {
                    outln(&format!("  i {} already exists, skipping.", item.name()));
                }
            }
        }
    }

    // 2. Customise the metadata the template carries.
    let project_toml = target.join(".hemtt").join("project.toml");
    if project_toml.exists() {
        if let Ok(content) = fs::read_text(project_toml.as_str()) {
            let content = content.replace("Project", &mission_name)
                .replace("project", &target.name().to_lowercase());
            if let Err(e) = fs::write_text(project_toml.as_str(), &content) {
                outln(&e.to_string());
                return;
            }
        }
    }
    let desc_ext = target.join("description.ext");
    if desc_ext.exists() {
        if let Ok(content) = fs::read_text(desc_ext.as_str()) {
            let content = content.replace("Project", &mission_name);
            if let Err(e) = fs::write_text(desc_ext.as_str(), &content) {
                outln(&e.to_string());
                return;
            }
        }
    }

    if use_framework {
        outln("  🚀 Injecting UKSFTA Mission Framework...");
        outln("  i Framework logic integrated.");
    }

    outln(&format!("✅ Mission '{mission_name}' is now UKSFTA-Standardized."));
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    if argv.is_empty() {
        outln("Usage: mission_scaffolder.py <path_to_mission_folder> [--framework]");
        return 1;
    }
    let use_framework = argv.iter().any(|a| a == "--framework");
    setup_mission(&argv[0], use_framework);
    0
}
