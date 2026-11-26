//! Localization tools: the stringtable validator and fixer, the key auditor
//! and the orphaned-key vacuum.

use std::collections::BTreeSet;
use std::fs as stdfs;
use std::path::Path;

use crate::py::argparse::{Nargs, Parser, Value};
use crate::py::xml::{self, Element};
use crate::py::{fs, re, text};
use crate::{Error, Result};

/// The project prefix every stringtable identifier must carry.
const PROJECT_NAME: &str = "AFM";

/// Rewrites references to a renamed identifier across the project sources.
fn fix_source_code(root_dir: &Path, old_id: &str, new_id: &str) -> usize {
    let extensions = [".cpp", ".hpp", ".sqf", ".ext"];
    let mut count = 0;
    for path in fs::rglob(root_dir, "*") {
        if !extensions.contains(&fs::path_suffix(&path).as_str()) {
            continue;
        }
        let shown = fs::path_str(&path);
        if shown.contains(".git") || shown.contains(".hemtt") {
            continue;
        }
        let Ok(content) = fs::read_text_lossy(&path) else {
            continue;
        };
        if content.contains(old_id) && stdfs::write(&path, content.replace(old_id, new_id)).is_ok()
        {
            count += 1;
        }
    }
    count
}

/// Navigates to a nested child by index path.
fn child_mut<'a>(element: &'a mut Element, path: &[usize]) -> &'a mut Element {
    let mut current = element;
    for index in path {
        current = &mut current.children[*index];
    }
    current
}

/// Read-only form of [`child_mut`].
fn child_ref<'a>(element: &'a Element, path: &[usize]) -> &'a Element {
    let mut current = element;
    for index in path {
        current = &current.children[*index];
    }
    current
}

/// Character-wise slicing, since the original sliced Python strings.
fn slice_from(text: &str, start: usize) -> String {
    text.chars().skip(start).collect()
}

/// Validates one stringtable, optionally repairing it, and returns the number
/// of problems found.
fn check_and_fix_stringtable(filepath: &str, fix_mode: bool) -> Result<i64> {
    let Ok(source) = stdfs::read(Path::new(filepath)) else {
        println!("  ERROR: Failed to parse {filepath}.");
        return Ok(1);
    };
    let Ok(mut root) = xml::parse_bytes(&source, true) else {
        println!("  ERROR: Failed to parse {filepath}.");
        return Ok(1);
    };

    let mut errors = 0i64;
    let mut modified = false;

    let component_name = fs::basename(&fs::dirname(filepath));
    let expected_package = text::title(&component_name.replace('_', " ")).replace(' ', "_");

    if root.get("name") != Some(PROJECT_NAME) {
        println!(
            "  ERROR: Invalid Project name '{}'.",
            root.get("name").unwrap_or("None")
        );
        errors += 1;
        if fix_mode {
            root.set("name", PROJECT_NAME);
            modified = true;
            println!("    ✅ Fixed Project Name.");
        }
    }

    let Some(package_index) = root.children.iter().position(|c| c.name() == Some("Package")) else {
        println!("  ERROR: Missing Package tag.");
        return Ok(errors + 1);
    };

    let package_name = root.children[package_index].get("name").map(str::to_string);
    if package_name.as_deref() != Some(expected_package.as_str()) {
        println!(
            "  ERROR: Package '{}' mismatch. Expected '{expected_package}'.",
            package_name.clone().unwrap_or_else(|| "None".to_string())
        );
        errors += 1;
        if fix_mode {
            root.children[package_index].set("name", &expected_package);
            modified = true;
            println!("    ✅ Fixed Package Name to {expected_package}.");
        }
    }

    let package = &root.children[package_index];
    let mut key_paths: Vec<Vec<usize>> = package
        .children
        .iter()
        .enumerate()
        .filter(|(_, c)| c.name() == Some("Key"))
        .map(|(i, _)| vec![package_index, i])
        .collect();
    for (container_index, container) in package.children.iter().enumerate() {
        if container.name() != Some("Container") {
            continue;
        }
        for (key_index, key) in container.children.iter().enumerate() {
            if key.name() == Some("Key") {
                key_paths.push(vec![package_index, container_index, key_index]);
            }
        }
    }

    let expected_prefix = format!("STR_{PROJECT_NAME}_{expected_package}_");
    for path in &key_paths {
        let old_id = match child_mut(&mut root, path).get("ID") {
            Some(id) => id.to_string(),
            None => {
                return Err(Error::Other(format!(
                    "{filepath}: a Key element has no ID attribute"
                )))
            }
        };

        if !old_id.starts_with(&expected_prefix) {
            println!("  ERROR: Invalid ID '{old_id}'.");
            errors += 1;
            if fix_mode {
                let clean_name = match old_id.strip_prefix("STR_") {
                    Some(rest) => rest.to_string(),
                    None => old_id.clone(),
                };
                let component_lower = component_name.to_lowercase();
                let clean_lower = clean_name.to_lowercase();
                let suffix = if clean_lower.starts_with(&component_lower) {
                    slice_from(&clean_name, component_lower.chars().count())
                        .trim_start_matches('_')
                        .to_string()
                } else {
                    let Some(package_name) = package_name.clone() else {
                        return Err(Error::Other(format!(
                            "{filepath}: the Package element has no name attribute"
                        )));
                    };
                    if clean_lower.starts_with(&package_name.to_lowercase()) {
                        slice_from(&clean_name, package_name.chars().count())
                            .trim_start_matches('_')
                            .to_string()
                    } else {
                        clean_name.clone()
                    }
                };
                let new_id = format!("{expected_prefix}{suffix}");
                child_mut(&mut root, path).set("ID", &new_id);
                modified = true;
                let repo_root = Path::new(filepath)
                    .parent()
                    .and_then(|p| p.parent())
                    .and_then(|p| p.parent())
                    .map(|p| p.to_path_buf())
                    .unwrap_or_else(|| Path::new(".").to_path_buf());
                let repo_root = fs::py_path(&fs::path_str(&repo_root));
                let refs = fix_source_code(&repo_root, &old_id, &new_id);
                println!("    ✅ Renamed to {new_id} (Updated {refs} files)");
            }
        }

        let key = child_mut(&mut root, path);
        if key.find("Original").is_some() {
            println!(
                "  ERROR: Key '{}' has Original tag.",
                key.get("ID").unwrap_or("None")
            );
            errors += 1;
            if fix_mode {
                key.remove_child("Original");
                modified = true;
                println!("    ✅ Removed Original tag.");
            }
        }

        let key = child_mut(&mut root, path);
        let first_is_english = key
            .children
            .first()
            .map(|c| c.name() == Some("English"))
            .unwrap_or(true);
        if !first_is_english {
            println!(
                "  ERROR: Key '{}' English not first.",
                key.get("ID").unwrap_or("None")
            );
            errors += 1;
            if fix_mode && key.move_child_to_front("English") {
                modified = true;
                println!("    ✅ Reordered English to top.");
            }
        }
    }

    if modified {
        stdfs::write(filepath, xml::write_document(&root))?;
        println!("  💾 Saved changes to {filepath}");
    }
    Ok(errors)
}

/// `stringtable_validator.py`: validates and optionally repairs stringtables.
pub fn stringtable_validator(args: &[String]) -> Result<i32> {
    let parser = Parser::new("stringtable_validator.py")
        .flag(&["--fix"], Some("Automatically fix issues"))
        .positional("target", Nargs::Optional, Some("Target directory"))
        .default(Value::Str(".".to_string()));
    let parsed = parser.parse(args)?;

    println!("Validating Stringtables");
    println!("-----------------------");

    let target = parsed.str_or_empty("target");
    let fix_mode = parsed.flag("fix");
    let mut bad = 0i64;
    for item in fs::walk(Path::new(&target)) {
        if !item.files.iter().any(|f| f == "stringtable.xml") {
            continue;
        }
        let path = fs::join(&fs::path_str(&item.root), "stringtable.xml");
        println!("\nChecking {path}...");
        bad += check_and_fix_stringtable(&path, fix_mode)?;
    }

    if bad == 0 {
        println!("\n✅ All Stringtables Validated.");
    } else {
        println!("\n❌ Found {bad} remaining errors.");
        if !fix_mode {
            println!("Run with --fix to resolve automatically.");
        }
    }
    Ok(0)
}

/// `string_auditor.py`: compares stringtable keys against code usage.
pub fn string_auditor(args: &[String]) -> Result<i32> {
    let Some(project) = args.first() else {
        println!("Usage: string_auditor.py <project_path>");
        return Ok(1);
    };
    println!("🌍 Auditing Localization for: {}", fs::basename(project));

    let root = fs::py_path(project);
    let mut st_path = fs::py_join(&fs::py_join(&fs::py_join(&root, "addons"), "main"), "stringtable.xml");
    if !fs::exists(&st_path) {
        let candidates = fs::glob(&root, "addons/*/stringtable.xml");
        let Some(first) = candidates.into_iter().next() else {
            println!("  No stringtable.xml found.");
            return Ok(0);
        };
        st_path = first;
    }

    let mut xml_keys: BTreeSet<String> = BTreeSet::new();
    let parsed = stdfs::read(&st_path)
        .map_err(|err| err.to_string())
        .and_then(|source| xml::parse_bytes(&source, false).map_err(|err| err.to_string()));
    match parsed {
        Ok(tree) => {
            for key in tree.iter_tag("Key") {
                match key.get("ID") {
                    Some(id) => {
                        xml_keys.insert(id.to_lowercase());
                    }
                    None => {
                        println!(
                            "  ❌ Error parsing XML: 'NoneType' object has no attribute 'lower'"
                        );
                        return Ok(0);
                    }
                }
            }
        }
        Err(message) => {
            println!("  ❌ Error parsing XML: {message}");
            return Ok(0);
        }
    }

    let mut code_keys: BTreeSet<String> = BTreeSet::new();
    let extensions = [".cpp", ".hpp", ".sqf"];
    let pattern = re::compile(r"STR_[a-zA-Z0-9_]+");
    for item in fs::walk(&root) {
        let dir = fs::path_str(&item.root);
        if dir.contains(".git") || dir.contains(".hemttout") {
            continue;
        }
        for name in item.files {
            if !extensions.contains(&fs::suffix_of(&name).to_lowercase().as_str()) {
                continue;
            }
            let content = fs::read_text_lossy(&fs::py_join(&item.root, &name))?;
            for found in re::findall(&pattern, &content) {
                code_keys.insert(found.to_lowercase());
            }
        }
    }

    let missing: Vec<&String> = code_keys.difference(&xml_keys).collect();
    let unused: Vec<&String> = xml_keys.difference(&code_keys).collect();

    if !missing.is_empty() {
        println!(
            "  ❌ {} keys used in code but MISSING in stringtable:",
            missing.len()
        );
        for key in &missing {
            println!("     - {}", key.to_uppercase());
        }
    }
    if !unused.is_empty() {
        println!(
            "  ⚠️ {} keys exist in stringtable but are UNUSED in code:",
            unused.len()
        );
        for key in &unused {
            println!("     - {}", key.to_uppercase());
        }
    }
    if missing.is_empty() && unused.is_empty() {
        println!("  ✅ Localization is 100% synchronized.");
    }
    Ok(0)
}

/// `string_cleaner.py`: purges stringtable keys that the code never uses.
pub fn string_cleaner(args: &[String]) -> Result<i32> {
    let Some(project) = args.first() else {
        println!("Usage: string_cleaner.py <project_path>");
        return Ok(1);
    };
    let root = fs::py_path(project);
    println!("🧹 Vacuuming Strings for: {}", fs::path_name(&root));

    let st_path = fs::py_join(
        &fs::py_join(&fs::py_join(&root, "addons"), "main"),
        "stringtable.xml",
    );
    if !fs::exists(&st_path) {
        println!("  i No stringtable.xml found in addons/main/");
        return Ok(0);
    }

    let mut used: BTreeSet<String> = BTreeSet::new();
    let extensions = [".sqf", ".cpp", ".hpp"];
    let pattern = re::compile(r"STR_[A-Za-z0-9_]+");
    for path in fs::rglob(&root, "*") {
        let shown = fs::path_str(&path);
        if !extensions.contains(&fs::path_suffix(&path).to_lowercase().as_str())
            || shown.contains(".git")
            || shown.contains(".hemttout")
        {
            continue;
        }
        let Ok(content) = fs::read_text_lossy(&path) else {
            continue;
        };
        for found in re::findall(&pattern, &content) {
            used.insert(found);
        }
    }

    let parsed = stdfs::read(&st_path)
        .map_err(|err| err.to_string())
        .and_then(|source| xml::parse_bytes(&source, false).map_err(|err| err.to_string()));
    let mut tree = match parsed {
        Ok(tree) => tree,
        Err(message) => {
            println!("  ❌ Error processing XML: {message}");
            return Ok(0);
        }
    };

    let mut key_count = 0usize;
    let mut removed_count = 0usize;
    if let Err(message) = strip_unused_keys(&mut tree, &used, &mut key_count, &mut removed_count) {
        println!("  ❌ Error processing XML: {message}");
        return Ok(0);
    }

    if removed_count > 0 {
        stdfs::write(&st_path, xml::write_document(&tree))?;
        println!(
            "  ✅ Removed {removed_count} orphaned keys (Total keys: {})",
            key_count - removed_count
        );
    } else {
        println!("  ✅ All {key_count} keys are in active use.");
    }
    Ok(0)
}

/// Index paths of every descendant carrying the given tag, in document order.
fn descendant_paths(element: &Element, tag: &str, prefix: &[usize]) -> Vec<Vec<usize>> {
    let mut out = Vec::new();
    for (index, child) in element.children.iter().enumerate() {
        let mut path = prefix.to_vec();
        path.push(index);
        if child.name() == Some(tag) {
            out.push(path.clone());
        }
        out.extend(descendant_paths(child, tag, &path));
    }
    out
}

/// Removes unused keys from every `Container` below a `Package`, counting the
/// keys it inspects. A key nested deeper than a direct child reproduces the
/// `list.remove` failure the original ran into.
fn strip_unused_keys(
    root: &mut Element,
    used: &BTreeSet<String>,
    key_count: &mut usize,
    removed_count: &mut usize,
) -> std::result::Result<(), String> {
    let mut doomed: Vec<Vec<usize>> = Vec::new();
    let package_paths = descendant_paths(root, "Package", &[]);
    for package_path in package_paths {
        let package = child_ref(root, &package_path);
        for container_path in descendant_paths(package, "Container", &package_path) {
            let container = child_ref(root, &container_path);
            for key_path in descendant_paths(container, "Key", &container_path) {
                *key_count += 1;
                let key = child_ref(root, &key_path);
                let keep = key.get("ID").map(|id| used.contains(id)).unwrap_or(false);
                if keep {
                    continue;
                }
                if key_path.len() != container_path.len() + 1 {
                    return Err("list.remove(x): x not in list".to_string());
                }
                *removed_count += 1;
                doomed.push(key_path);
            }
        }
    }
    doomed.sort();
    for path in doomed.into_iter().rev() {
        let (parent_path, index) = path.split_at(path.len() - 1);
        child_mut(root, parent_path).children.remove(index[0]);
    }
    Ok(())
}
