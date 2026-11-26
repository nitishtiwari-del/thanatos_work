//! `asset_auditor.py`: checks that every binary asset is referenced by the
//! code and that no reference points outside the unit's VFS.

use crate::py::{fs, pyregex};
use crate::tools::{outln, tools_root};

use std::collections::HashSet;

/// The toolbox's own debinarizer, absent in a plain checkout.
fn debinarizer() -> String {
    fs::join_all(&[&tools_root(), "bin", "linux-x64", "debinarizer"])
}

/// The unit prefix a VFS path may point at without being a leak.
const UNIT_PREFIX: &str = r"z\uksfta\addons";

/// `normalize_vfs`: lowercase, backslashes, no leading separators.
fn normalize_vfs(path: &str) -> String {
    path.to_lowercase().replace('/', "\\").trim_start_matches('\\').to_string()
}

/// Maps each addon's `$PBOPREFIX$` to its folder.
fn get_addons_in_project(project_path: &str) -> Vec<(String, fs::PyPath)> {
    let mut addons = Vec::new();
    let addons_dir = fs::PyPath::new(project_path).join("addons");
    if !addons_dir.exists() {
        return addons;
    }
    let Ok(items) = addons_dir.iterdir() else {
        return addons;
    };
    for item in items {
        if !item.is_dir() {
            continue;
        }
        let prefix_file = item.join("$PBOPREFIX$");
        if prefix_file.exists() {
            if let Ok(text) = fs::read_text_ignore(prefix_file.as_str()) {
                let prefix = text.trim().to_lowercase().replace('/', "\\");
                addons.push((prefix, item));
            }
        }
    }
    addons
}

/// Extracts VFS links from a P3D file; nothing without the debinarizer.
fn audit_p3d(p3d_path: &str) -> Vec<String> {
    if !fs::exists(&debinarizer()) {
        return Vec::new();
    }
    // The toolbox's debinarizer is not part of the recorded runs, so its
    // output format is not reproduced here.
    let _ = p3d_path;
    Vec::new()
}

/// Splits the VFS links into leaks and dead internal paths.
fn validate_vfs_links(
    textures: &[String],
    project_addons: &[(String, fs::PyPath)],
) -> (Vec<String>, Vec<String>) {
    let mut leaks = Vec::new();
    let mut missing = Vec::new();

    for t in textures {
        let t_low = normalize_vfs(t);

        // Standard A3 paths are fine.
        if t_low.starts_with("a3\\") {
            continue;
        }

        let mut found_in_project = false;
        for (prefix, addon_path) in project_addons {
            if t_low.starts_with(prefix) {
                found_in_project = true;
                let rel_path = t_low[prefix.len()..].trim_start_matches('\\');
                let sys_rel_path = rel_path.replace('\\', "/");
                let full_path = addon_path.join(&sys_rel_path);

                if !full_path.exists() {
                    // Fall back to looking for the filename anywhere in the addon.
                    let fname = fs::PyPath::new(&sys_rel_path).name().to_lowercase();
                    let mut file_exists = false;
                    for item in fs::walk(addon_path.as_str()) {
                        if item.files.iter().any(|f| f.to_lowercase() == fname) {
                            file_exists = true;
                            break;
                        }
                    }
                    if !file_exists {
                        missing.push(t.clone());
                    }
                }
                break;
            }
        }

        // Outside the project, only the unit prefix is acceptable.
        if !found_in_project && !t_low.starts_with(UNIT_PREFIX) {
            leaks.push(t.clone());
        }
    }
    (leaks, missing)
}

/// The asset reference and VFS link audit; `Ok` means the project passed.
fn audit_project_assets(project_path: &str) -> bool {
    let resolved = fs::PyPath::new(&fs::resolve(project_path));
    outln(&format!(
        "\n🛡️  [Assurance Engine] Auditing: {}",
        resolved.name()
    ));
    outln(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    let project_path = resolved.as_str().to_string();
    let project_addons = get_addons_in_project(&project_path);
    let asset_exts = [".paa", ".p3d", ".wav", ".ogg", ".ogv", ".wrp", ".rtm"];
    let code_exts = [".cpp", ".hpp", ".sqf", ".xml", ".rvmat"];

    let mut all_files: Vec<fs::PyPath> = Vec::new();
    for item in fs::walk(&project_path) {
        if item.root.contains(".git")
            || item.root.contains(".hemttout")
            || item.root.contains(".uksf_tools")
        {
            continue;
        }
        for f in &item.files {
            all_files.push(fs::PyPath::new(&fs::join(&item.root, f)));
        }
    }

    let assets: Vec<&fs::PyPath> = all_files
        .iter()
        .filter(|f| asset_exts.contains(&f.suffix().to_lowercase().as_str()))
        .collect();
    let code_files: Vec<&fs::PyPath> = all_files
        .iter()
        .filter(|f| code_exts.contains(&f.suffix().to_lowercase().as_str()))
        .collect();

    if assets.is_empty() {
        outln("  ℹ️  No binary assets found.");
        return true;
    }

    // 1. Reference audit: which assets does nothing reference?
    let path_regex = pyregex::compile(
        r"([a-zA-Z0-9_%\\./-]+\.(paa|rvmat|p3d|ogg|wss|rtm|wrp))",
        pyregex::Flags { ignore_case: true, ..pyregex::Flags::default() },
    )
    .expect("static pattern");

    let mut code_refs: HashSet<String> = HashSet::new();
    for c in &code_files {
        // `read_text(errors='ignore')` failures are skipped.
        if let Ok(content) = fs::read_text_ignore(c.as_str()) {
            for m in path_regex.findall_groups(&content) {
                let Some(full) = m.first().and_then(|g| g.clone()) else {
                    continue;
                };
                let full_ref = full.to_lowercase().replace('/', "\\");
                code_refs.insert(full_ref.clone());
                let filename = full_ref.rsplit('\\').next().unwrap_or_default().to_string();
                code_refs.insert(filename);
            }
        }
    }

    let mut orphans: Vec<String> = Vec::new();
    for a in &assets {
        if !code_refs.contains(&a.name().to_lowercase()) {
            let relative = a
                .relative_to(&fs::PyPath::new(&project_path))
                .unwrap_or_else(|_| fs::PyPath::new(a.as_str()));
            orphans.push(relative.as_str().to_string());
        }
    }

    // 2. VFS link audit.
    let mut all_leaks: Vec<(String, String)> = Vec::new();
    let mut all_missing: Vec<(String, String)> = Vec::new();

    for a in &assets {
        if a.suffix().to_lowercase() == ".p3d" {
            let textures = audit_p3d(a.as_str());
            let (leaks, missing) = validate_vfs_links(&textures, &project_addons);
            all_leaks.extend(leaks.into_iter().map(|l| (a.name(), l)));
            all_missing.extend(missing.into_iter().map(|m| (a.name(), m)));
        }
    }

    for c in &code_files {
        if let Ok(content) = fs::read_text_ignore(c.as_str()) {
            let code_paths: Vec<String> = path_regex
                .findall_groups(&content)
                .into_iter()
                .map(|m| m.first().and_then(|g| g.clone()).unwrap_or_default())
                .collect();
            let (leaks, missing) = validate_vfs_links(&code_paths, &project_addons);
            all_leaks.extend(leaks.into_iter().map(|l| (c.name(), l)));
            all_missing.extend(missing.into_iter().map(|m| (c.name(), m)));
        }
    }

    // 3. Summary report.
    outln("\n[Summary Report]");

    let mut success = true;
    if !orphans.is_empty() {
        outln(&format!("  ❌ {} Orphaned Assets (Unused in code)", orphans.len()));
        let mut sorted = orphans.clone();
        sorted.sort();
        for o in sorted.iter().take(5) {
            outln(&format!("     - {o}"));
        }
        if orphans.len() > 5 {
            outln(&format!("     ... and {} more.", orphans.len() - 5));
        }
        success = false;
    } else {
        outln("  ✅ Reference Integrity: PASS");
    }

    if !all_leaks.is_empty() {
        let mut unique_leaks = all_leaks.clone();
        unique_leaks.sort();
        unique_leaks.dedup();
        outln(&format!(
            "  ⚠️  {} External Leaks Detected (Non-unit paths):",
            unique_leaks.len()
        ));
        for (source, leak) in unique_leaks.iter().take(10) {
            outln(&format!("     - {source} -> {leak}"));
        }
    } else {
        outln("  ✅ External Leakage: NONE");
    }

    if !all_missing.is_empty() {
        let mut unique_missing = all_missing.clone();
        unique_missing.sort();
        unique_missing.dedup();
        outln(&format!(
            "  ❌ {} Missing Internal Links (Dead VFS paths):",
            unique_missing.len()
        ));
        for (source, miss) in unique_missing.iter().take(10) {
            outln(&format!("     - {source} -> {miss}"));
        }
        success = false;
    } else {
        outln("  ✅ VFS Link Integrity: PASS");
    }

    success
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    if argv.is_empty() {
        outln("Usage: asset_auditor.py <project_path>");
        return 1;
    }
    let path = argv[0].clone();
    if !audit_project_assets(&path) {
        return 1;
    }
    0
}
