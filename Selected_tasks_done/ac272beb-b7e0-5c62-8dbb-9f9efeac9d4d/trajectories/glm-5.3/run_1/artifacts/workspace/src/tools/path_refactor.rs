//! `path_refactor.py`: rewrites a tag, in every spelling it appears in, to a
//! new prefix, in text and binary sources alike.

use crate::py::{fs, text};
use crate::tools::outln;

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    if argv.len() < 3 {
        outln("Usage: path_refactor.py <project_path> <old_string> <new_string>");
        return 1;
    }
    refactor_paths(&argv[0], &argv[1], &argv[2]);
    0
}

/// `refactor_paths`: the byte-level rewrite the tool and the import wizard
/// both use.
pub fn refactor_paths(project_path: &str, old_tag: &str, new_prefix: &str) {
    let project = fs::PyPath::new(project_path);
    outln(&format!("\n[*] Global Deep Refactor: {}", project.name()));
    outln(&format!("[*] Targeting: {old_tag} -> {new_prefix}"));
    outln(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    let exts = [".cpp", ".hpp", ".sqf", ".rvmat", ".ext", ".cfg", ".p3d", ".wrp"];
    let mut count = 0;

    // The tag in every casing it may appear in, without repeats.
    let mut variations = vec![old_tag.to_string()];
    for v in [old_tag.to_lowercase(), old_tag.to_uppercase(), text::capitalize(old_tag)] {
        if !variations.contains(&v) {
            variations.push(v);
        }
    }
    let mut search_bytes = variations.iter().map(|v| v.as_bytes().to_vec()).collect::<Vec<_>>();
    search_bytes.sort();
    let replace_byte = new_prefix.as_bytes();

    for item in fs::walk(project_path) {
        if item.root.contains(".git") || item.root.contains(".hemttout") {
            continue;
        }
        for f in &item.files {
            let path = fs::PyPath::new(&fs::join(&item.root, f));
            if !exts.contains(&path.suffix().to_lowercase().as_str()) {
                continue;
            }
            let result = (|| -> Result<bool, String> {
                let mut content = fs::read_bytes(path.as_str()).map_err(|e| e.to_string())?;
                let original = content.clone();
                for s_byte in &search_bytes {
                    content = replace_bytes(&content, s_byte, replace_byte);
                }
                if content != original {
                    fs::write_bytes(path.as_str(), &content).map_err(|e| e.to_string())?;
                    return Ok(true);
                }
                Ok(false)
            })();
            match result {
                Ok(true) => {
                    if let Ok(relative) = path.relative_to(&project) {
                        outln(&format!("  ✅ Refactored: {}", relative.as_str()));
                    }
                    count += 1;
                }
                Ok(false) => {}
                Err(e) => outln(&format!("  ❌ Error processing {f}: {e}")),
            }
        }
    }

    outln(&format!("\n✨ Deep Refactor complete. Updated {count} files."));
}

/// `bytes.replace(old, new)`.
fn replace_bytes(content: &[u8], old: &[u8], new: &[u8]) -> Vec<u8> {
    if old.is_empty() {
        return content.to_vec();
    }
    let mut out = Vec::with_capacity(content.len());
    let mut i = 0;
    while i < content.len() {
        if content.len() - i >= old.len() && &content[i..i + old.len()] == old {
            out.extend_from_slice(new);
            i += old.len();
        } else {
            out.push(content[i]);
            i += 1;
        }
    }
    out
}
