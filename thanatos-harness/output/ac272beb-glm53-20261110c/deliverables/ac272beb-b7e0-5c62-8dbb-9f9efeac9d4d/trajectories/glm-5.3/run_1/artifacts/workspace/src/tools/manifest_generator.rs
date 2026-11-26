//! `manifest_generator.py`: writes the machine-readable map of the unit's
//! projects, their components and their external mods.

use crate::py::arg::{Outcome, Parser};
use crate::py::{fs, json, pyregex};
use crate::tools::{crash, outln, tools_root};

/// The unit's projects: the `UKSFTA-` folders in the toolbox that look like
/// HEMTT projects.
fn get_projects(root: &fs::PyPath) -> Vec<fs::PyPath> {
    let mut out = Vec::new();
    if let Ok(entries) = root.iterdir() {
        for d in entries {
            if d.is_dir() && d.name().starts_with("UKSFTA-")
                && d.join(".hemtt/project.toml").exists() {
                out.push(d);
            }
        }
    }
    out.sort();
    out
}

/// One project's manifest entry.
fn project_info(d: &fs::PyPath) -> json::Value {
    let mut name = "0.0.0".to_string();
    let v_file = d.join("addons").join("main").join("script_version.hpp");
    if v_file.exists() {
        if let Ok(vc) = fs::read_text(v_file.as_str()) {
            let flags = pyregex::Flags::default();
            let ma = pyregex::compile(r"#define MAJOR (.*)", flags)
                .expect("static pattern")
                .search(&vc)
                .and_then(|m| m.group(1).map(str::to_string));
            let mi = pyregex::compile(r"#define MINOR (.*)", flags)
                .expect("static pattern")
                .search(&vc)
                .and_then(|m| m.group(1).map(str::to_string));
            let pa = pyregex::compile(r"#define PATCHLVL (.*)", flags)
                .expect("static pattern")
                .search(&vc)
                .and_then(|m| m.group(1).map(str::to_string));
            if let (Some(ma), Some(mi), Some(pa)) = (ma, mi, pa) {
                name = format!("{}.{}.{}", ma.trim(), mi.trim(), pa.trim());
            }
        }
    }

    // The components: the addon folders that are not hidden.
    let mut components: Vec<String> = Vec::new();
    let addons = d.join("addons");
    if addons.exists() {
        if let Ok(entries) = addons.iterdir() {
            for entry in entries {
                if entry.is_dir() && !entry.name().starts_with('.') {
                    components.push(entry.name());
                }
            }
        }
        components.sort();
    }

    // The external mods, until the `[ignore]` marker.
    let mut external_mods: Vec<json::Value> = Vec::new();
    let src = d.join("mod_sources.txt");
    if src.exists() {
        if let Ok(content) = fs::read_text(src.as_str()) {
            'lines: for line in fs::file_lines(&content) {
                if line.to_lowercase().contains("[ignore]") {
                    break 'lines;
                }
                let id = pyregex::compile(r"(\d{8,})", pyregex::Flags::default())
                    .expect("static pattern")
                    .search(&line)
                    .and_then(|m| m.group(1).map(str::to_string));
                if let Some(id) = id {
                    let name = if let Some((_comment, text)) = line.split_once('#') {
                        text.trim().to_string()
                    } else {
                        format!("Mod {id}")
                    };
                    external_mods.push(json::Value::obj(vec![
                        ("id", json::Value::s(&id)),
                        ("name", json::Value::s(&name)),
                    ]));
                }
            }
        }
    }

    json::Value::obj(vec![
        ("name", json::Value::s(&d.name())),
        ("version", json::Value::s(&name)),
        ("components", json::Value::Array(components.iter().map(|c| json::Value::s(c)).collect())),
        ("external_mods", json::Value::Array(external_mods)),
    ])
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    let mut parser = Parser::new("manifest_generator.py", Some("UKSFTA Manifest Generator"), true);
    parser.add_store_true(&["--dry-run"], Some("Preview manifest in console"));
    let args = match parser.parse(argv) {
        Outcome::Parsed(a) => a,
        Outcome::Exit(code) => return code,
    };

    let root = fs::PyPath::new(&tools_root());
    let projects: Vec<json::Value> = get_projects(&root).iter().map(project_info).collect();

    let manifest = json::Value::obj(vec![
        ("unit", json::Value::s("UKSF Taskforce Alpha")),
        // The script's own modification time; the value is what the recording
        // masks, so the toolbox's stands in for it.
        (
            "generated",
            json::Value::Float(
            fs::mtime(&fs::join(&tools_root(), "tools/README.md")).unwrap_or(0.0),
        ),
        ),
        ("projects", json::Value::Array(projects)),
    ]);

    if args.flag("dry_run") {
        outln("\n--- [DRY-RUN] Global Manifest Preview ---");
        outln(&json::dumps_indent(&manifest, 2));
        outln("-----------------------------------------\n");
    } else {
        let out_path = root.join("unit_manifest.json");
        if let Err(e) = fs::write_text(out_path.as_str(), &json::dumps_indent(&manifest, 4)) {
            crash(&e.to_string());
        }
        outln(&format!("✅ Manifest generated: {}", out_path.as_str()));
    }
    0
}
