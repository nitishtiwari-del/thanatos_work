//! `vfs_sanitizer.py`: collapses recursive VFS paths in the project's config
//! and script sources.

use crate::py::{fs, pyregex};
use crate::tools::outln;

/// One substitution pass, done like the original's `re.sub`.
fn sub(re: &pyregex::PyRe, repl: &str, content: &str) -> String {
    re.sub(repl, content, None)
}

/// Collapses the `z\z\z\` and `addons\word\addons` repetitions of a path.
fn sanitize_content(content: &str, z_re: &pyregex::PyRe, addons_re: &pyregex::PyRe) -> String {
    // 1. Collapse repeated `z\` prefixes.
    let content = sub(z_re, "z\\\\", content);
    // 2. Remove redundant `addons\word\addons` nesting, four times over.
    let mut content = content;
    for _ in 0..4 {
        content = sub(addons_re, "addons", &content);
    }
    // 3. A literal replacement of the doubled backslashes that remain.
    content.replace("\\\\", "\\")
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    if argv.is_empty() {
        outln("Usage: vfs_sanitizer.py <project_path>");
        return 1;
    }
    let project_path = &argv[0];
    let icase = pyregex::Flags { ignore_case: true, ..pyregex::Flags::default() };
    let z_re = pyregex::compile(r"(\\?z\\)+", icase).expect("static pattern");
    let addons_re =
        pyregex::compile(r"addons\\[a-zA-Z0-9_]+\\addons", icase).expect("static pattern");

    outln(&format!("\n✨ [VFS Sanitizer] Repairing: {}", fs::PyPath::new(project_path).name()));
    outln(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    let exts = [".cpp", ".hpp", ".sqf", ".rvmat", ".ext", ".cfg"];
    let mut count = 0;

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
                let data = fs::read_bytes(path.as_str()).map_err(|e| e.to_string())?;
                let content = match String::from_utf8(data.clone()) {
                    Ok(text) => text,
                    // `latin-1` decodes any byte sequence.
                    Err(_) => data.iter().map(|&b| b as char).collect(),
                };
                let new_content = sanitize_content(&content, &z_re, &addons_re);
                if new_content != content {
                    fs::write_text(path.as_str(), &new_content).map_err(|e| e.to_string())?;
                    return Ok(true);
                }
                Ok(false)
            })();
            match result {
                Ok(true) => {
                    let relative = path
                        .relative_to(&fs::PyPath::new(project_path))
                        .map_err(|e| e.to_string()).ok();
                    if let Some(relative) = relative {
                        outln(&format!("  ✅ Repaired: {}", relative.as_str()));
                    }
                    count += 1;
                }
                Ok(false) => {}
                Err(e) => outln(&format!("  ❌ Error processing {f}: {e}")),
            }
        }
    }

    outln(&format!("\n✨ Sanitization complete. Fixed {count} files."));
    0
}
