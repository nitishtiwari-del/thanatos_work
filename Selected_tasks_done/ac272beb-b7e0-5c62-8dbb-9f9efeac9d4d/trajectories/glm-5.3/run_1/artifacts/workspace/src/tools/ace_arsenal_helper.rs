//! `ace_arsenal_helper.py`: the variant groups a config's class hierarchy
//! carries, turned into an ACE Arsenal config.
//!
//! The original's string literals carry the line breaks they were written
//! with, which Python 3.12 does not parse; the breaks the strings carry are
//! what this port prints.

use crate::py::{fs, pyregex};
use crate::tools::outln;

/// The bases the arsenal builds its own groups from, which it leaves alone.
const IGNORE_BASES: &[&str] = &[
    "Vest_Camo_Base", "H_HelmetB", "B_Soldier_F", "Uniform_Base", "ItemCore", "VestItem",
];

/// `generate_ace_config`: the config's classes, grouped by their parent.
fn generate_ace_config(config_path: &str) {
    let path = fs::PyPath::new(config_path);
    if !path.exists() {
        outln(&format!("❌ File not found: {config_path}"));
        return;
    }

    outln(&format!("\n🎒 [ACE Arsenal Helper] Processing: {}", path.name()));
    outln(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    // The original opens with `errors='ignore'`, which drops broken bytes.
    let content = match fs::read_text_ignore(path.as_str()) {
        Ok(c) => c,
        Err(e) => {
            outln(&format!("❌ Error reading file: {e}"));
            return;
        }
    };

    // Every `class Child : Parent` the config declares.
    let class_re = pyregex::compile(
        r"class\s+([a-zA-Z0-9_]+)\s*:\s*([a-zA-Z0-9_]+)",
        pyregex::Flags { ignore_case: true, ..pyregex::Flags::default() },
    )
    .expect("static pattern");
    // The parents keep the order the config first names them in.
    let mut hierarchy: Vec<(String, Vec<String>)> = Vec::new();
    for m in class_re.find_iter(&content) {
        if let (Some(child), Some(parent)) = (m.group(1), m.group(2)) {
            match hierarchy.iter_mut().find(|(p, _)| p == parent) {
                Some((_, children)) => children.push(child.to_string()),
                None => hierarchy.push((parent.to_string(), vec![child.to_string()])),
            }
        }
    }

    // The groups with more than one variant, which is what the arsenal shows.
    let mut ace_groups: Vec<(String, String, Vec<String>)> = Vec::new();
    for (parent, children) in &hierarchy {
        if IGNORE_BASES.contains(&parent.as_str()) {
            continue;
        }
        if children.len() > 1 {
            ace_groups.push((format!("Group_{parent}"), parent.clone(), children.clone()));
        }
    }
    if ace_groups.is_empty() {
        outln("  ℹ️  No variant groups detected.");
        return;
    }

    // The config the groups render to.
    let mut output = vec!["\nclass ACE_Arsenal_Config {".to_string()];
    for (name, base, variants) in &ace_groups {
        output.push(format!("    class {name} {{"));
        output.push(format!("        base = \"{base}\";"));
        let variants_str = variants
            .iter()
            .map(|v| format!("\"{v}\""))
            .collect::<Vec<_>>()
            .join(", ");
        output.push(format!("        variants[] = {{{variants_str}}};"));
        output.push("    };".to_string());
    }
    output.push("};\n".to_string());

    outln(&output.join("\n"));
    outln(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");
    outln(&format!("✨ ACE Extended Arsenal config generated for {} groups.", ace_groups.len()));
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    if argv.is_empty() {
        outln("Usage: ace_arsenal_helper.py <config.cpp>");
        return 1;
    }
    generate_ace_config(&argv[0]);
    0
}
