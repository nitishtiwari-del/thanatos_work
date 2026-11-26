//! Asset assurance: the reference and VFS link audit, and the built-mod
//! integrity check.

use std::collections::BTreeSet;
use std::fs as stdfs;
use std::path::{Path, PathBuf};

use crate::py::argparse::{Nargs, Parser};
use crate::py::{fs, re, text};
use crate::Result;

/// The VFS prefix every unit asset path is expected to start with.
const UNIT_PREFIX: &str = r"z\uksfta\addons";

/// Normalises a path to the Arma virtual file system convention.
fn normalize_vfs(path: &str) -> String {
    path.to_lowercase()
        .replace('/', "\\")
        .trim_start_matches('\\')
        .to_string()
}

/// Maps every addon's `$PBOPREFIX$` to its directory.
fn addons_in_project(project: &Path) -> Vec<(String, PathBuf)> {
    let addons_dir = fs::py_join(project, "addons");
    let mut out = Vec::new();
    for entry in fs::scandir(&addons_dir).unwrap_or_default() {
        if !entry.is_dir() {
            continue;
        }
        let prefix_file = entry.path.join("$PBOPREFIX$");
        if !fs::exists(&prefix_file) {
            continue;
        }
        if let Ok(content) = fs::read_text(&prefix_file) {
            let prefix = text::strip(&content).to_lowercase().replace('/', "\\");
            match out.iter_mut().find(|(p, _): &&mut (String, PathBuf)| *p == prefix) {
                Some(slot) => slot.1 = entry.path.clone(),
                None => out.push((prefix, entry.path.clone())),
            }
        }
    }
    out
}

/// Splits VFS references into paths that leak outside the unit and paths that
/// point at missing files inside it.
fn validate_vfs_links(
    textures: &[String],
    project_addons: &[(String, PathBuf)],
) -> (Vec<String>, Vec<String>) {
    let mut leaks = Vec::new();
    let mut missing = Vec::new();
    for texture in textures {
        let lowered = normalize_vfs(texture);
        if lowered.starts_with("a3\\") {
            continue;
        }
        let mut found_in_project = false;
        for (prefix, addon_path) in project_addons {
            if !lowered.starts_with(prefix.as_str()) {
                continue;
            }
            found_in_project = true;
            let relative: String = lowered
                .chars()
                .skip(prefix.chars().count())
                .collect::<String>()
                .trim_start_matches('\\')
                .to_string();
            let system_relative = relative.replace('\\', "/");
            let full_path = fs::py_join(addon_path, &system_relative);
            if !fs::exists(&full_path) {
                let wanted = fs::basename(&system_relative).to_lowercase();
                let mut exists_somewhere = false;
                for item in fs::walk(addon_path) {
                    if item.files.iter().any(|f| f.to_lowercase() == wanted) {
                        exists_somewhere = true;
                        break;
                    }
                }
                if !exists_somewhere {
                    missing.push(texture.clone());
                }
            }
            break;
        }
        if !found_in_project && !lowered.starts_with(&UNIT_PREFIX.to_lowercase()) {
            leaks.push(texture.clone());
        }
    }
    (leaks, missing)
}

/// `asset_auditor.py`: audits asset references and VFS links in a project.
pub fn asset_auditor(args: &[String]) -> Result<i32> {
    let Some(target) = args.first() else {
        println!("Usage: asset_auditor.py <project_path>");
        return Ok(1);
    };
    let raw = fs::py_path(target);
    let project = stdfs::canonicalize(&raw).unwrap_or_else(|_| fs::abspath(&raw));
    println!(
        "\n🛡️  [Assurance Engine] Auditing: {}",
        fs::path_name(&project)
    );
    println!(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    let project_addons = addons_in_project(&project);
    let asset_exts = [".paa", ".p3d", ".wav", ".ogg", ".ogv", ".wrp", ".rtm"];
    let code_exts = [".cpp", ".hpp", ".sqf", ".xml", ".rvmat"];

    let mut all_files: Vec<PathBuf> = Vec::new();
    for item in fs::walk(&project) {
        let dir = fs::path_str(&item.root);
        if dir.contains(".git") || dir.contains(".hemttout") || dir.contains(".uksf_tools") {
            continue;
        }
        for name in item.files {
            all_files.push(fs::py_join(&item.root, &name));
        }
    }

    let assets: Vec<&PathBuf> = all_files
        .iter()
        .filter(|f| asset_exts.contains(&fs::path_suffix(f).to_lowercase().as_str()))
        .collect();
    let code_files: Vec<&PathBuf> = all_files
        .iter()
        .filter(|f| code_exts.contains(&fs::path_suffix(f).to_lowercase().as_str()))
        .collect();

    if assets.is_empty() {
        println!("  ℹ️  No binary assets found.");
        return Ok(0);
    }

    let path_regex =
        re::compile(r"(?i)([a-zA-Z0-9_%\\./-]+\.(paa|rvmat|p3d|ogg|wss|rtm|wrp))");

    let mut code_refs: BTreeSet<String> = BTreeSet::new();
    for file in &code_files {
        let Ok(content) = fs::read_text_lossy(file) else {
            continue;
        };
        for groups in re::findall_groups(&path_regex, &content) {
            let full = groups[0].to_lowercase().replace('/', "\\");
            let tail = full.rsplit('\\').next().unwrap_or("").to_string();
            code_refs.insert(full);
            code_refs.insert(tail);
        }
    }

    let mut orphans: Vec<String> = Vec::new();
    for asset in &assets {
        if !code_refs.contains(&fs::path_name(asset).to_lowercase()) {
            if let Some(relative) = fs::relative_to(asset, &project) {
                orphans.push(fs::path_str(&relative));
            }
        }
    }

    let mut all_leaks: Vec<(String, String)> = Vec::new();
    let mut all_missing: Vec<(String, String)> = Vec::new();

    let debinarizer = crate::tools::p3d::debinarizer_path();
    for asset in &assets {
        if fs::path_suffix(asset).to_lowercase() != ".p3d" {
            continue;
        }
        let textures = crate::tools::p3d::vfs_links(&debinarizer, asset);
        let (leaks, missing) = validate_vfs_links(&textures, &project_addons);
        let name = fs::path_name(asset);
        all_leaks.extend(leaks.into_iter().map(|l| (name.clone(), l)));
        all_missing.extend(missing.into_iter().map(|m| (name.clone(), m)));
    }

    for file in &code_files {
        let Ok(content) = fs::read_text_lossy(file) else {
            continue;
        };
        let paths: Vec<String> = re::findall_groups(&path_regex, &content)
            .into_iter()
            .map(|groups| groups[0].clone())
            .collect();
        let (leaks, missing) = validate_vfs_links(&paths, &project_addons);
        let name = fs::path_name(file);
        all_leaks.extend(leaks.into_iter().map(|l| (name.clone(), l)));
        all_missing.extend(missing.into_iter().map(|m| (name.clone(), m)));
    }

    println!("\n[Summary Report]");
    let mut success = true;

    if orphans.is_empty() {
        println!("  ✅ Reference Integrity: PASS");
    } else {
        println!("  ❌ {} Orphaned Assets (Unused in code)", orphans.len());
        let mut sorted = orphans.clone();
        sorted.sort();
        for orphan in sorted.iter().take(5) {
            println!("     - {orphan}");
        }
        if orphans.len() > 5 {
            println!("     ... and {} more.", orphans.len() - 5);
        }
        success = false;
    }

    let unique_leaks: Vec<(String, String)> = all_leaks
        .iter()
        .cloned()
        .collect::<BTreeSet<_>>()
        .into_iter()
        .collect();
    if unique_leaks.is_empty() {
        println!("  ✅ External Leakage: NONE");
    } else {
        println!(
            "  ⚠️  {} External Leaks Detected (Non-unit paths):",
            unique_leaks.len()
        );
        for (source, leak) in unique_leaks.iter().take(10) {
            println!("     - {source} -> {leak}");
        }
    }

    let unique_missing: Vec<(String, String)> = all_missing
        .iter()
        .cloned()
        .collect::<BTreeSet<_>>()
        .into_iter()
        .collect();
    if unique_missing.is_empty() {
        println!("  ✅ VFS Link Integrity: PASS");
    } else {
        println!(
            "  ❌ {} Missing Internal Links (Dead VFS paths):",
            unique_missing.len()
        );
        for (source, missing) in unique_missing.iter().take(10) {
            println!("     - {source} -> {missing}");
        }
        success = false;
    }

    Ok(if success { 0 } else { 1 })
}

/// Validates a PBO header, returning the original's status message.
fn check_pbo(pbo: &Path) -> (bool, String) {
    let metadata = match stdfs::metadata(pbo) {
        Ok(metadata) => metadata,
        Err(err) => return (false, format!("Read error: {err}")),
    };
    if metadata.len() == 0 {
        return (false, "Zero-byte file".to_string());
    }
    match stdfs::read(pbo) {
        Ok(data) => {
            if data.first() != Some(&0u8) {
                (
                    false,
                    format!(
                        "Invalid PBO header (expected 0x00, got {:02x})",
                        data.first().copied().unwrap_or(0)
                    ),
                )
            } else {
                (true, "OK".to_string())
            }
        }
        Err(err) => (false, format!("Read error: {err}")),
    }
}

/// `mod_integrity_checker.py`: validates a built mod folder.
pub fn mod_integrity_checker(args: &[String]) -> Result<i32> {
    let parser = Parser::new("mod_integrity_checker.py")
        .description("UKSFTA Mod Integrity Checker")
        .positional(
            "path",
            Nargs::One,
            Some("Path to the built mod folder (e.g. .hemttout/release)"),
        )
        .flag(&["--unsigned"], Some("Allow unsigned PBOs (unit standard)"));
    let parsed = parser.parse(args)?;
    let allow_unsigned = parsed.flag("unsigned");
    let mod_path = fs::py_path(&parsed.str_or_empty("path"));

    let mut errors: Vec<String> = Vec::new();
    let mut warnings: Vec<String> = Vec::new();
    println!("\nAudit: {}", fs::path_str(&mod_path));

    if !fs::exists(&mod_path) {
        errors.push("Mod path does not exist.".to_string());
        return report_integrity(&errors, &warnings);
    }

    let addons_dir = fs::py_join(&mod_path, "addons");
    if !fs::exists(&addons_dir) {
        errors.push("Missing 'addons/' directory.".to_string());
    }

    let all_files = fs::rglob(&mod_path, "*");
    let illegal = " @$#%^&*()+=[]{}|\\:;\"'<>,?";
    let mut file_count = 0u64;
    let mut total_size = 0u64;
    for file in &all_files {
        if !fs::is_file(file) {
            continue;
        }
        file_count += 1;
        total_size += stdfs::metadata(file)?.len();
        let name = fs::path_name(file);
        let relative = fs::relative_to(file, &mod_path)
            .map(|p| fs::path_str(&p))
            .unwrap_or_else(|| fs::path_str(file));
        if name.chars().any(|c| illegal.contains(c)) {
            warnings.push(format!("Illegal characters in filename: {relative}"));
        }
        if !name.is_ascii() {
            errors.push(format!("Non-ASCII characters in filename: {relative}"));
        }
    }

    println!("  Files: {file_count}");
    println!(
        "  Size:  {:.2} MB",
        total_size as f64 / (1024.0 * 1024.0)
    );

    if file_count > 100 {
        warnings.push(format!(
            "High file count ({file_count}). Steam Workshop prefers consolidated PBOs."
        ));
    }

    if fs::exists(&addons_dir) {
        let pbos = fs::glob(&addons_dir, "*.pbo");
        if pbos.is_empty() {
            errors.push("No PBO files found in addons/.".to_string());
        }
        for pbo in &pbos {
            let name = fs::path_name(pbo);
            let (valid, message) = check_pbo(pbo);
            if !valid {
                errors.push(format!("Corrupt PBO: {name} ({message})"));
            }
            if !allow_unsigned {
                let sign = PathBuf::from(format!("{}.bisign", fs::path_str(pbo)));
                if !fs::exists(&sign) {
                    warnings.push(format!("Unsigned PBO: {name}"));
                }
            }
        }
    }

    for file in &all_files {
        if !fs::is_file(file) {
            continue;
        }
        let suffix = fs::path_suffix(file);
        let parts = fs::path_parts(file);
        let relative = fs::relative_to(file, &mod_path)
            .map(|p| fs::path_str(&p))
            .unwrap_or_else(|| fs::path_str(file));
        let parent = file.parent().map(|p| p.to_path_buf()).unwrap_or_default();
        if suffix == ".bikey" && fs::path_name(&parent) != "keys" && parent != mod_path {
            warnings.push(format!(
                "Stray bikey found in non-standard location: {relative}"
            ));
        }
        if suffix == ".bisign" && !parts.iter().any(|p| p == "addons") {
            errors.push(format!("Stray bisign found outside addons folder: {relative}"));
        }
        if suffix == ".pbo" && !parts.iter().any(|p| p == "addons") {
            errors.push(format!("Stray PBO found outside addons folder: {relative}"));
        }
    }

    let leaked = [
        ".sqf", ".paa", ".wav", ".ogg", ".png", ".jpg", ".hpp", ".cpp",
    ];
    for file in &all_files {
        if !fs::is_file(file) || !leaked.contains(&fs::path_suffix(file).to_lowercase().as_str()) {
            continue;
        }
        let name = fs::path_name(file).to_lowercase();
        if name == "mod.cpp" || name == "meta.cpp" {
            continue;
        }
        let parts = fs::path_parts(file);
        if !parts.iter().any(|p| p == "addons") && !parts.iter().any(|p| p == "keys") {
            let relative = fs::relative_to(file, &mod_path)
                .map(|p| fs::path_str(&p))
                .unwrap_or_else(|| fs::path_str(file));
            warnings.push(format!("Potential source leak (loose file): {relative}"));
        }
    }

    let mod_cpp = fs::py_join(&mod_path, "mod.cpp");
    if fs::exists(&mod_cpp) {
        let content = fs::read_text_lossy(&mod_cpp)?.to_lowercase();
        for variable in ["name", "author", "logo"] {
            if !content.contains(&format!("{variable} =")) && !content.contains(&format!("{variable}=")) {
                warnings.push(format!("mod.cpp might be missing '{variable}' definition."));
            }
        }
    } else {
        warnings.push("Missing mod.cpp (required for Launcher visibility).".to_string());
    }

    let meta_cpp = fs::py_join(&mod_path, "meta.cpp");
    if fs::exists(&meta_cpp) {
        let content = fs::read_text_lossy(&meta_cpp)?.to_lowercase();
        if !content.contains("publishedid") {
            warnings.push("meta.cpp missing 'publishedid' field.".to_string());
        }
    } else {
        warnings.push(
            "meta.cpp missing (Steam will generate this, but it's better to provide it)."
                .to_string(),
        );
    }

    report_integrity(&errors, &warnings)
}

/// Prints the collected findings and derives the exit status.
fn report_integrity(errors: &[String], warnings: &[String]) -> Result<i32> {
    if !errors.is_empty() {
        println!("\n[!] INTEGRITY ERRORS FOUND:");
        for error in errors {
            println!("  - {error}");
        }
    }
    if !warnings.is_empty() {
        println!("\n[?] COMPLIANCE WARNINGS:");
        for warning in warnings {
            println!("  - {warning}");
        }
    }
    if errors.is_empty() && warnings.is_empty() {
        println!("\n[OK] Mod structure is valid and clean.");
    }
    Ok(if errors.is_empty() { 0 } else { 1 })
}
