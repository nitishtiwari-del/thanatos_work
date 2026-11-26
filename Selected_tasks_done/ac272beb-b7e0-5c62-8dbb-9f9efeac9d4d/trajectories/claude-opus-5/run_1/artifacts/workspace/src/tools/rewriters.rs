//! Source rewriters: the VFS sanitizer, the deep path refactor and the syntax
//! standardiser.

use std::fs as stdfs;
use std::path::Path;

use crate::py::argparse::{Nargs, Parser};
use crate::py::{fs, re, text};
use crate::Result;

/// Collapses recursive VFS prefixes in a block of source text.
fn sanitize_content(content: &str) -> String {
    let mut out = re::sub_literal(
        &re::compile(r"(?i)(\\?z\\)+"),
        content,
        "z\\",
    );
    let nesting = re::compile(r"(?i)addons\\[a-zA-Z0-9_]+\\addons");
    for _ in 0..4 {
        out = re::sub_literal(&nesting, &out, "addons");
    }
    out.replace("\\\\", "\\")
}

/// Decodes bytes as UTF-8 and falls back to Latin-1, like the original did.
fn decode_utf8_or_latin1(data: &[u8]) -> String {
    match std::str::from_utf8(data) {
        Ok(text) => text.to_string(),
        Err(_) => data.iter().map(|b| *b as char).collect(),
    }
}

/// `vfs_sanitizer.py`: repairs recursive VFS paths across a project.
pub fn vfs_sanitizer(args: &[String]) -> Result<i32> {
    let Some(project) = args.first() else {
        println!("Usage: vfs_sanitizer.py <project_path>");
        return Ok(1);
    };
    let root = fs::py_path(project);
    println!("\n✨ [VFS Sanitizer] Repairing: {}", fs::path_name(&root));
    println!(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    let extensions = [".cpp", ".hpp", ".sqf", ".rvmat", ".ext", ".cfg"];
    let mut count = 0usize;
    for item in fs::walk(&root) {
        let dir = fs::path_str(&item.root);
        if dir.contains(".git") || dir.contains(".hemttout") {
            continue;
        }
        for name in item.files {
            let path = fs::py_join(&item.root, &name);
            if !extensions.contains(&fs::path_suffix(&path).to_lowercase().as_str()) {
                continue;
            }
            match stdfs::read(&path) {
                Ok(data) => {
                    let content = decode_utf8_or_latin1(&data);
                    let sanitized = sanitize_content(&content);
                    if sanitized != content {
                        stdfs::write(&path, sanitized.as_bytes())?;
                        let shown = fs::relative_to(&path, &root)
                            .map(|p| fs::path_str(&p))
                            .unwrap_or_else(|| fs::path_str(&path));
                        println!("  ✅ Repaired: {shown}");
                        count += 1;
                    }
                }
                Err(err) => println!("  ❌ Error processing {name}: {err}"),
            }
        }
    }
    println!("\n✨ Sanitization complete. Fixed {count} files.");
    Ok(0)
}

/// `path_refactor.py`: byte-level search and replace across source and models.
pub fn path_refactor(args: &[String]) -> Result<i32> {
    if args.len() < 3 {
        println!("Usage: path_refactor.py <project_path> <old_string> <new_string>");
        return Ok(1);
    }
    let root = fs::py_path(&args[0]);
    let old_tag = &args[1];
    let new_prefix = &args[2];

    println!("\n[*] Global Deep Refactor: {}", fs::path_name(&root));
    println!("[*] Targeting: {old_tag} -> {new_prefix}");
    println!(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    let extensions = [
        ".cpp", ".hpp", ".sqf", ".rvmat", ".ext", ".cfg", ".p3d", ".wrp",
    ];
    let mut variations: Vec<String> = vec![
        old_tag.clone(),
        old_tag.to_lowercase(),
        old_tag.to_uppercase(),
        text::capitalize(old_tag),
    ];
    variations.sort();
    variations.dedup();
    let needles: Vec<Vec<u8>> = variations.iter().map(|v| v.as_bytes().to_vec()).collect();
    let replacement = new_prefix.as_bytes();

    let mut count = 0usize;
    for item in fs::walk(&root) {
        let dir = fs::path_str(&item.root);
        if dir.contains(".git") || dir.contains(".hemttout") {
            continue;
        }
        for name in item.files {
            let path = fs::py_join(&item.root, &name);
            if !extensions.contains(&fs::path_suffix(&path).to_lowercase().as_str()) {
                continue;
            }
            match stdfs::read(&path) {
                Ok(original) => {
                    let mut content = original.clone();
                    for needle in &needles {
                        content = replace_bytes(&content, needle, replacement);
                    }
                    if content != original {
                        stdfs::write(&path, &content)?;
                        let shown = fs::relative_to(&path, &root)
                            .map(|p| fs::path_str(&p))
                            .unwrap_or_else(|| fs::path_str(&path));
                        println!("  ✅ Refactored: {shown}");
                        count += 1;
                    }
                }
                Err(err) => println!("  ❌ Error processing {name}: {err}"),
            }
        }
    }
    println!("\n✨ Deep Refactor complete. Updated {count} files.");
    Ok(0)
}

/// `bytes.replace` for raw file contents.
fn replace_bytes(haystack: &[u8], needle: &[u8], replacement: &[u8]) -> Vec<u8> {
    if needle.is_empty() {
        return haystack.to_vec();
    }
    let mut out = Vec::with_capacity(haystack.len());
    let mut index = 0;
    while index < haystack.len() {
        if haystack[index..].starts_with(needle) {
            out.extend_from_slice(replacement);
            index += needle.len();
        } else {
            out.push(haystack[index]);
            index += 1;
        }
    }
    out
}

/// Normalises indentation, trailing whitespace and the final newline of one
/// file, reporting whether anything changed.
fn fix_file(path: &Path, dry_run: bool) -> bool {
    let Ok(content) = fs::read_text_lossy(path) else {
        return false;
    };
    let lines: Vec<String> = text::splitlines(&content)
        .into_iter()
        .map(|line| {
            line.replace('\t', "    ")
                .trim_end_matches(text::is_py_space)
                .to_string()
        })
        .collect();
    let joined = lines.join("\n");
    let fixed = format!("{}\n", text::strip(&joined));
    if content == fixed {
        return false;
    }
    if !dry_run && stdfs::write(path, fixed.as_bytes()).is_err() {
        return false;
    }
    true
}

/// `syntax_fixer.py`: enforces the unit's whitespace standard.
pub fn syntax_fixer(args: &[String]) -> Result<i32> {
    let parser = Parser::new("syntax_fixer.py")
        .description("UKSFTA Syntax Fixer")
        .positional("target", Nargs::One, Some("Target directory"))
        .flag(&["--dry-run"], Some("Preview changes without writing"));
    let parsed = parser.parse(args)?;

    let root = fs::py_path(&parsed.str_or_empty("target"));
    let dry_run = parsed.flag("dry_run");
    let mode = if dry_run { "[DRY-RUN] " } else { "" };
    println!("🧹 {mode}Standardizing syntax in: {}", fs::path_name(&root));

    let extensions = [".cpp", ".hpp", ".sqf", ".rhai", ".toml", ".txt", ".ext"];
    let mut count = 0usize;
    for path in fs::rglob(&root, "*") {
        let shown = fs::path_str(&path);
        if !extensions.contains(&fs::path_suffix(&path).to_lowercase().as_str())
            || shown.contains(".hemttout")
            || shown.contains(".git")
        {
            continue;
        }
        if fix_file(&path, dry_run) {
            if dry_run {
                let relative = fs::relative_to(&path, &root)
                    .map(|p| fs::path_str(&p))
                    .unwrap_or_else(|| shown.clone());
                println!("  [DRY-RUN] Would fix: {relative}");
            }
            count += 1;
        }
    }

    let verb = if dry_run {
        "Would standardize"
    } else {
        "Standardized"
    };
    println!("  ✅ {verb} {count} files.");
    Ok(0)
}
