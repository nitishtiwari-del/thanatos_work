//! `string_auditor.py`: compares the stringtable's keys with the ones the
//! source code uses and reports both directions of the mismatch.

use std::collections::HashSet;

use crate::py::{fs, pyregex, xml};
use crate::tools::outln;

/// Every `STR_...` key the code under `project_path` uses.
fn code_keys(project_path: &str) -> HashSet<String> {
    let mut keys = HashSet::new();
    let pattern = pyregex::compile(r"STR_[a-zA-Z0-9_]+", pyregex::Flags::default())
        .expect("static pattern");
    for item in fs::walk(project_path) {
        if item.root.contains(".git") || item.root.contains(".hemttout") {
            continue;
        }
        for f in &item.files {
            if !matches!(fs::splitext(f).1.to_lowercase().as_str(), ".cpp" | ".hpp" | ".sqf") {
                continue;
            }
            let path = fs::join(&item.root, f);
            // `read_text(errors='ignore')`: unreadable files stop the tool.
            let content = fs::read_text_ignore(&path).unwrap_or_default();
            for m in pattern.findall(&content) {
                keys.insert(m.to_lowercase());
            }
        }
    }
    keys
}

/// The keys of the project's stringtable.
fn xml_keys(st_path: &str) -> Result<HashSet<String>, String> {
    let text = fs::read_text(st_path).map_err(|e| e.to_string())?;
    let root = xml::fromstring(&text, false).map_err(|e| e.to_string())?;
    let mut keys = HashSet::new();
    for key in root.findall_recursive("Key") {
        // A missing ID stops with the same AttributeError the original reports.
        let Some(id) = key.get("ID") else {
            return Err("'NoneType' object has no attribute 'lower'".to_string());
        };
        keys.insert(id.to_lowercase());
    }
    Ok(keys)
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    if argv.is_empty() {
        outln("Usage: string_auditor.py <project_path>");
        return 1;
    }
    audit_strings(&argv[0]);
    0
}

/// Reports the stringtable keys the code never uses, and vice versa.
fn audit_strings(project_path: &str) {
    outln(&format!(
        "🌍 Auditing Localization for: {}",
        fs::basename(project_path)
    ));

    // The main addon's table, or the first one there is.
    let mut st_path = fs::join_all(&[project_path, "addons", "main", "stringtable.xml"]);
    if !fs::exists(&st_path) {
        let found = fs::PyPath::new(project_path).glob("addons/*/stringtable.xml");
        let Some(first) = found.first() else {
            outln("  No stringtable.xml found.");
            return;
        };
        st_path = first.as_str().to_string();
    }

    let xml_keys = match xml_keys(&st_path) {
        Ok(keys) => keys,
        Err(e) => {
            outln(&format!("  ❌ Error parsing XML: {e}"));
            return;
        }
    };
    let code_keys = code_keys(project_path);

    let missing: Vec<String> = code_keys.difference(&xml_keys).cloned().collect();
    let unused: Vec<String> = xml_keys.difference(&code_keys).cloned().collect();

    if !missing.is_empty() {
        outln(&format!(
            "  ❌ {} keys used in code but MISSING in stringtable:",
            missing.len()
        ));
        let mut sorted = missing.clone();
        sorted.sort();
        for k in &sorted {
            outln(&format!("     - {}", k.to_uppercase()));
        }
    }
    if !unused.is_empty() {
        outln(&format!(
            "  ⚠️ {} keys exist in stringtable but are UNUSED in code:",
            unused.len()
        ));
        let mut sorted = unused.clone();
        sorted.sort();
        for k in &sorted {
            outln(&format!("     - {}", k.to_uppercase()));
        }
    }
    if missing.is_empty() && unused.is_empty() {
        outln("  ✅ Localization is 100% synchronized.");
    }
}
