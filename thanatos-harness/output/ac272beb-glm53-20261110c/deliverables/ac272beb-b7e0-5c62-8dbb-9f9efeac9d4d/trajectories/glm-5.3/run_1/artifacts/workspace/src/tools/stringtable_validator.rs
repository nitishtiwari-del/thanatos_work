//! `stringtable_validator.py`: validates `stringtable.xml` files against the
//! unit's naming standard and, with `--fix`, rewrites the IDs, the tags and
//! the source files that referenced them.

use crate::py::arg::{Nargs, Outcome, Parser};
use crate::py::{fs, text, xml};
use crate::tools::{crash, outln};

const PROJECT_NAME: &str = "AFM";

/// Refactors code references when an ID changes, returning how many files
/// changed.
fn fix_source_code(root_dir: &str, old_id: &str, new_id: &str) -> usize {
    let mut count = 0;
    for path in rglob_star(root_dir) {
        let suffix = fs::splitext(&path).1;
        // `Path.suffix` is compared verbatim, so the extension's case counts.
        if !matches!(suffix.as_str(), ".cpp" | ".hpp" | ".sqf" | ".ext") {
            continue;
        }
        if path.contains(".git") || path.contains(".hemtt") {
            continue;
        }
        let Ok(content) = fs::read_text_ignore(&path) else {
            // The original ignores files it cannot read.
            continue;
        };
        if content.contains(old_id) {
            let new_content = content.replace(old_id, new_id);
            if fs::write_text(&path, &new_content).is_ok() {
                count += 1;
            }
        }
    }
    count
}

/// `Path(root).rglob("*")`: every path below `root`, in pathlib's order.
fn rglob_star(root: &str) -> Vec<String> {
    fs::PyPath::new(root)
        .rglob("*")
        .iter()
        .map(|p| p.as_str().to_string())
        .collect()
}

/// Validates one stringtable, fixing it when `fix_mode` is set; returns the
/// number of errors found.
fn check_and_fix_stringtable(filepath: &str, fix_mode: bool) -> usize {
    let text = fs::read_text(filepath).unwrap_or_default();
    let mut root = match xml::fromstring(&text, true) {
        Ok(root) => root,
        Err(_) => {
            outln(&format!("  ERROR: Failed to parse {filepath}."));
            return 1;
        }
    };

    let mut errors = 0usize;
    let mut modified = false;

    let component_name = fs::basename(&fs::dirname(filepath));
    let expected_package = text::title(&component_name.replace('_', " ")).replace(' ', "_");

    // 1. The project name.
    if root.get("name") != Some(PROJECT_NAME) {
        let current = root.get("name").unwrap_or("").to_string();
        outln(&format!("  ERROR: Invalid Project name '{current}'."));
        errors += 1;
        if fix_mode {
            root.set("name", PROJECT_NAME);
            modified = true;
            outln("    ✅ Fixed Project Name.");
        }
    }

    // 2. The package name.
    let Some(package_path) = root.findall_paths("Package", false).first().cloned() else {
        outln("  ERROR: Missing Package tag.");
        return errors + 1;
    };
    let pkg_name = root.at_path_mut(&package_path).get("name").unwrap_or("").to_string();
    if pkg_name != expected_package {
        outln(&format!(
            "  ERROR: Package '{pkg_name}' mismatch. Expected '{expected_package}'."
        ));
        errors += 1;
        if fix_mode {
            root.at_path_mut(&package_path).set("name", &expected_package);
            modified = true;
            outln(&format!("    ✅ Fixed Package Name to {expected_package}."));
        }
    }

    // 3. Every key of the package and of its containers.
    let mut key_paths: Vec<Vec<usize>> = root
        .at_path_mut(&package_path)
        .children
        .iter()
        .enumerate()
        .filter(|(_, c)| c.tag == "Key")
        .map(|(i, _)| [package_path.as_slice(), &[i]].concat())
        .collect();
    for (i, child) in root.at_path_mut(&package_path).children.iter().enumerate() {
        if child.tag != "Container" {
            continue;
        }
        key_paths.extend(
            child
                .children
                .iter()
                .enumerate()
                .filter(|(_, c)| c.tag == "Key")
                .map(|(k, _)| [package_path.as_slice(), &[i, k]].concat()),
        );
    }

    let expected_prefix = format!("STR_{PROJECT_NAME}_{expected_package}_");
    for key_path in &key_paths {
        // Each check reads the key as the previous fix left it, since fixing
        // the Original tag also changes what counts as the first entry.
        let old_id = root.at_path_mut(key_path).get("ID").unwrap_or("").to_string();

        // 3a. The ID's prefix.
        if !old_id.starts_with(&expected_prefix) {
            outln(&format!("  ERROR: Invalid ID '{old_id}'."));
            errors += 1;
            if fix_mode {
                let mut clean_name = old_id.clone();
                if let Some(stripped) = clean_name.strip_prefix("STR_") {
                    clean_name = stripped.to_string();
                }
                let comp_lower = component_name.to_lowercase();
                let clean_lower = clean_name.to_lowercase();
                let suffix = if clean_lower.starts_with(&comp_lower) {
                    clean_name[comp_lower.len()..].trim_start_matches('_').to_string()
                } else if clean_lower.starts_with(&pkg_name.to_lowercase()) {
                    clean_name[pkg_name.len()..].trim_start_matches('_').to_string()
                } else {
                    clean_name
                };
                let new_id = format!("{expected_prefix}{suffix}");
                let key = root.at_path_mut(key_path);
                key.set("ID", &new_id);
                modified = true;
                let repo_root = fs::PyPath::new(filepath).parent().parent().parent();
                let refs = fix_source_code(repo_root.as_str(), &old_id, &new_id);
                outln(&format!("    ✅ Renamed to {new_id} (Updated {refs} files)"));
            }
        }

        // 3b. The deprecated Original tag.
        let has_original = root
            .at_path_mut(key_path)
            .children
            .iter()
            .any(|c| c.tag == "Original");
        if has_original {
            let id = root.at_path_mut(key_path).get("ID").unwrap_or("").to_string();
            outln(&format!("  ERROR: Key '{id}' has Original tag."));
            errors += 1;
            if fix_mode {
                root.at_path_mut(key_path).remove_first("Original");
                modified = true;
                outln("    ✅ Removed Original tag.");
            }
        }

        // 3c. English must be the first entry.
        let first_is_english = root
            .at_path_mut(key_path)
            .children
            .first()
            .is_some_and(|c| c.tag == "English");
        if !first_is_english {
            let id = root.at_path_mut(key_path).get("ID").unwrap_or("").to_string();
            outln(&format!("  ERROR: Key '{id}' English not first."));
            errors += 1;
            if fix_mode {
                if root.at_path_mut(key_path).children.iter().any(|c| c.tag == "English") {
                    let key = root.at_path_mut(key_path);
                    if let Some(eng) = key.remove_tag("English") {
                        key.insert_front(eng);
                    }
                    modified = true;
                    outln("    ✅ Reordered English to top.");
                }
            }
        }
    }

    if modified {
        let rendered = xml::write_with_declaration(&root);
        if let Err(e) = fs::write_text(filepath, &rendered) {
            crash(&e.to_string());
        }
        outln(&format!("  💾 Saved changes to {filepath}"));
    }
    errors
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    let mut parser = Parser::new("stringtable_validator.py", None, true);
    parser.add_store_true(&["--fix"], Some("Automatically fix issues"));
    parser.add_positional("target", Nargs::Optional, None, Some("."), Some("Target directory"));
    let args = match parser.parse(argv) {
        Outcome::Parsed(a) => a,
        Outcome::Exit(code) => return code,
    };
    let target = args.str("target").unwrap_or(".").to_string();

    outln("Validating Stringtables");
    outln("-----------------------");

    let mut bad_count = 0usize;
    for item in fs::walk(&target) {
        if item.files.iter().any(|f| f == "stringtable.xml") {
            let path = fs::join(&item.root, "stringtable.xml");
            outln(&format!("\nChecking {path}..."));
            bad_count += check_and_fix_stringtable(&path, args.flag("fix"));
        }
    }

    if bad_count == 0 {
        outln("\n✅ All Stringtables Validated.");
    } else {
        outln(&format!("\n❌ Found {bad_count} remaining errors."));
        if !args.flag("fix") {
            outln("Run with --fix to resolve automatically.");
        }
    }
    0
}
