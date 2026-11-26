//! `string_cleaner.py`: removes the stringtable keys no source file uses.

use std::collections::HashSet;

use crate::py::{fs, pyregex, xml};
use crate::tools::outln;

/// Every `STR_...` key the project's sources reference, as written.
fn used_keys(root: &str) -> HashSet<String> {
    let mut keys = HashSet::new();
    let pattern = pyregex::compile(r"STR_[A-Za-z0-9_]+", pyregex::Flags::default())
        .expect("static pattern");
    for path in fs::PyPath::new(root)
        .rglob("*")
        .iter()
        .map(|p| p.as_str().to_string())
    {
        if !matches!(fs::splitext(&path).1.to_lowercase().as_str(), ".sqf" | ".cpp" | ".hpp") {
            continue;
        }
        if path.contains(".git") || path.contains(".hemttout") {
            continue;
        }
        // `read_text(errors='ignore')`: unreadable files are skipped.
        let Ok(content) = fs::read_text_ignore(&path) else {
            continue;
        };
        for m in pattern.findall(&content) {
            keys.insert(m);
        }
    }
    keys
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    if argv.is_empty() {
        outln("Usage: string_cleaner.py <project_path>");
        return 1;
    }
    clean_project_strings(&argv[0]);
    0
}

/// Removes every key of every container that no source file references.
fn clean_project_strings(project_path: &str) {
    let root_name = fs::PyPath::new(project_path).name();
    outln(&format!("🧹 Vacuuming Strings for: {root_name}"));

    let st_path = fs::join_all(&[project_path, "addons", "main", "stringtable.xml"]);
    if !fs::exists(&st_path) {
        outln("  i No stringtable.xml found in addons/main/");
        return;
    }

    let used = used_keys(project_path);

    let result = purge_unused(&st_path, &used);
    match result {
        Ok((total, removed)) => {
            if removed > 0 {
                outln(&format!(
                    "  ✅ Removed {removed} orphaned keys (Total keys: {})",
                    total - removed
                ));
            } else {
                outln(&format!("  ✅ All {total} keys are in active use."));
            }
        }
        Err(e) => outln(&format!("  ❌ Error processing XML: {e}")),
    }
}

/// Removes the unused keys, returning the total and removed counts.
fn purge_unused(st_path: &str, used: &HashSet<String>) -> Result<(usize, usize), String> {
    let text = fs::read_text(st_path).map_err(|e| e.to_string())?;
    let mut root = xml::fromstring(&text, false).map_err(|e| e.to_string())?;

    let mut key_count = 0usize;
    let mut removed_count = 0usize;
    // `.//Package` then `.//Container` then `.//Key`, each recursive.
    for package_path in root.findall_paths("Package", true) {
        for container_path in package_container_paths(&root, &package_path) {
            let container = root.at_path_mut(&container_path);
            let key_paths: Vec<Vec<usize>> = container
                .children
                .iter()
                .enumerate()
                .filter(|(_, c)| c.tag == "Key")
                .map(|(i, _)| [container_path.as_slice(), &[i]].concat())
                .collect();
            // The IDs are read in document order; the keys that go are then
            // removed from the end backwards, so the indices stay valid.
            let mut ids: Vec<String> = Vec::new();
            for key_path in &key_paths {
                ids.push(root.at_path_mut(key_path).get("ID").unwrap_or("").to_string());
            }
            key_count += ids.len();
            for (i, id) in ids.iter().enumerate().rev() {
                if !used.contains(id) {
                    remove_at_path(&mut root, &key_paths[i]);
                    removed_count += 1;
                }
            }
        }
    }

    if removed_count > 0 {
        let rendered = xml::write_with_declaration(&root);
        fs::write_text(st_path, &rendered).map_err(|e| e.to_string())?;
    }
    Ok((key_count, removed_count))
}

/// The `.//Container` paths of a package.
fn package_container_paths(root: &xml::Element, package_path: &[usize]) -> Vec<Vec<usize>> {
    let package = root.at_path(package_path);
    let mut out = Vec::new();
    let mut prefix = package_path.to_vec();
    collect_containers(package, &mut prefix, &mut out);
    out
}

/// Recursive worker for [`package_container_paths`].
fn collect_containers(node: &xml::Element, prefix: &mut Vec<usize>, out: &mut Vec<Vec<usize>>) {
    for (i, child) in node.children.iter().enumerate() {
        prefix.push(i);
        if child.tag == "Container" {
            out.push(prefix.clone());
        }
        collect_containers(&node.children[i], prefix, out);
        prefix.pop();
    }
}

/// Removes the element at an index path, shifting the siblings after it.
fn remove_at_path(root: &mut xml::Element, path: &[usize]) {
    let (last, parents) = path.split_last().expect("non-empty path");
    let parent = root.at_path_mut(parents);
    parent.children.remove(*last);
}
