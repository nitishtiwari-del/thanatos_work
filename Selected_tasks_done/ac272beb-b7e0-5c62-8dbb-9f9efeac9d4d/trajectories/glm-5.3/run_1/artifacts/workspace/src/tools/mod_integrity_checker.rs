//! `mod_integrity_checker.py`: audits a built mod folder against the Steam
//! Workshop and Arma 3 standards.

use crate::py::arg::{Nargs, Outcome, Parser};
use crate::py::{fs, pynum};
use crate::tools::{outln};

/// `check_pbo`: a PBO's first byte, which must be the version entry's nul.
fn check_pbo(pbo_path: &str) -> Result<(), String> {
    if fs::getsize(pbo_path).unwrap_or(0) == 0 {
        return Err("Zero-byte file".to_string());
    }
    // The original reports the read failure itself.
    let data = fs::read_bytes(pbo_path).map_err(|e| format!("Read error: {e}"))?;
    let first = data.first().copied().unwrap_or(0);
    if first != 0 {
        return Err(format!("Invalid PBO header (expected 0x00, got {first:02x})"));
    }
    Ok(())
}

/// The illegal characters a Workshop filename may not hold.
const ILLEGAL_CHARS: &str = " @$#%^&*()+=[]{}|\\:;\"'<>,?";

/// `check_integrity`: the folder's errors and warnings.
fn check_integrity(mod_path: &str, allow_unsigned: bool) -> (Vec<String>, Vec<String>) {
    let mut errors: Vec<String> = Vec::new();
    let mut warnings: Vec<String> = Vec::new();

    outln(&format!("\nAudit: {mod_path}"));

    let mod_dir = fs::PyPath::new(mod_path);
    if !mod_dir.exists() {
        errors.push("Mod path does not exist.".to_string());
        return (errors, warnings);
    }

    // 1. The structure.
    let addons_dir = mod_dir.join("addons");
    if !addons_dir.exists() {
        errors.push("Missing 'addons/' directory.".to_string());
    }

    // 2. The filesystem.
    let all_files = mod_dir.rglob("*");
    let mut file_count = 0usize;
    let mut total_size = 0u64;
    let illegal = |name: &str| name.chars().any(|c| ILLEGAL_CHARS.contains(c));

    for f in &all_files {
        if !f.is_file() {
            continue;
        }
        file_count += 1;
        total_size += fs::getsize(f.as_str()).unwrap_or(0);
        let name = f.name();
        if illegal(&name) {
            let rel = f
                .relative_to(&mod_dir)
                .unwrap_or_else(|_| fs::PyPath::new(f.as_str()));
            warnings.push(format!("Illegal characters in filename: {}", rel.as_str()));
        }
        if !name.is_ascii() {
            let rel = f
                .relative_to(&mod_dir)
                .unwrap_or_else(|_| fs::PyPath::new(f.as_str()));
            errors.push(format!("Non-ASCII characters in filename: {}", rel.as_str()));
        }
    }

    let total_size_mb = total_size as f64 / (1024.0 * 1024.0);
    outln(&format!("  Files: {file_count}"));
    outln(&format!("  Size:  {} MB", pynum::format_fixed(total_size_mb, 2)));

    if file_count > 100 {
        warnings.push(format!(
            "High file count ({file_count}). Steam Workshop prefers consolidated PBOs."
        ));
    }

    // 3. The PBOs and their signatures.
    if addons_dir.exists() {
        let pbos = addons_dir.glob("*.pbo");
        if pbos.is_empty() {
            errors.push("No PBO files found in addons/.".to_string());
        }
        for pbo in &pbos {
            if let Err(msg) = check_pbo(pbo.as_str()) {
                errors.push(format!("Corrupt PBO: {} ({msg})", pbo.name()));
            }
            if !allow_unsigned {
                let sign_file = pbo.with_suffix(".pbo.bisign");
                if !sign_file.exists() {
                    warnings.push(format!("Unsigned PBO: {}", pbo.name()));
                }
            }
        }
    }

    // Strays outside the addons folder.
    for f in &all_files {
        if !f.is_file() {
            continue;
        }
        let rel = f
            .relative_to(&mod_dir)
            .unwrap_or_else(|_| fs::PyPath::new(f.as_str()));
        if f.suffix() == ".bikey" && f.parent().name() != "keys" && f.parent() != mod_dir {
            warnings.push(format!(
                "Stray bikey found in non-standard location: {}",
                rel.as_str()
            ));
        }
        if f.suffix() == ".bisign" && !f.parts().contains(&"addons".to_string()) {
            errors.push(format!("Stray bisign found outside addons folder: {}", rel.as_str()));
        }
        if f.suffix() == ".pbo" && !f.parts().contains(&"addons".to_string()) {
            errors.push(format!("Stray PBO found outside addons folder: {}", rel.as_str()));
        }
    }

    // 4. Leaks: sources loose in a release.
    let leaked_extensions = [".sqf", ".paa", ".wav", ".ogg", ".png", ".jpg", ".hpp", ".cpp"];
    for f in &all_files {
        if !f.is_file() || !leaked_extensions.contains(&f.suffix().to_lowercase().as_str()) {
            continue;
        }
        if ["mod.cpp", "meta.cpp"].contains(&f.name().to_lowercase().as_str()) {
            continue;
        }
        let parts = f.parts();
        if !parts.contains(&"addons".to_string()) && !parts.contains(&"keys".to_string()) {
            let rel = f
                .relative_to(&mod_dir)
                .unwrap_or_else(|_| fs::PyPath::new(f.as_str()));
            warnings.push(format!("Potential source leak (loose file): {}", rel.as_str()));
        }
    }

    // 5. The metadata.
    let mod_cpp = mod_dir.join("mod.cpp");
    if mod_cpp.exists() {
        let content = fs::read_text_ignore(mod_cpp.as_str()).unwrap_or_default().to_lowercase();
        for var in ["name", "author", "logo"] {
            if !content.contains(&format!("{var} =")) && !content.contains(&format!("{var}=")) {
                warnings.push(format!("mod.cpp might be missing '{var}' definition."));
            }
        }
    } else {
        warnings.push("Missing mod.cpp (required for Launcher visibility).".to_string());
    }

    let meta_cpp = mod_dir.join("meta.cpp");
    if meta_cpp.exists() {
        let content = fs::read_text_ignore(meta_cpp.as_str()).unwrap_or_default().to_lowercase();
        if !content.contains("publishedid") {
            warnings.push("meta.cpp missing 'publishedid' field.".to_string());
        }
    } else {
        warnings.push(
            "meta.cpp missing (Steam will generate this, but it's better to provide it).".to_string(),
        );
    }

    (errors, warnings)
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    let mut parser = Parser::new(
        "mod_integrity_checker.py",
        Some("UKSFTA Mod Integrity Checker"),
        true,
    );
    parser.add_positional(
        "path",
        Nargs::One,
        None,
        None,
        Some("Path to the built mod folder (e.g. .hemttout/release)"),
    );
    parser.add_store_true(&["--unsigned"], Some("Allow unsigned PBOs (unit standard)"));
    let args = match parser.parse(argv) {
        Outcome::Parsed(a) => a,
        Outcome::Exit(code) => return code,
    };

    let path = args.str("path").unwrap_or("").to_string();
    let (errors, warnings) = check_integrity(&path, args.flag("unsigned"));

    if !errors.is_empty() {
        outln("\n[!] INTEGRITY ERRORS FOUND:");
        for err in &errors {
            outln(&format!("  - {err}"));
        }
    }
    if !warnings.is_empty() {
        outln("\n[?] COMPLIANCE WARNINGS:");
        for warn in &warnings {
            outln(&format!("  - {warn}"));
        }
    }
    if errors.is_empty() && warnings.is_empty() {
        outln("\n[OK] Mod structure is valid and clean.");
    }

    if !errors.is_empty() {
        return 1;
    }
    0
}
