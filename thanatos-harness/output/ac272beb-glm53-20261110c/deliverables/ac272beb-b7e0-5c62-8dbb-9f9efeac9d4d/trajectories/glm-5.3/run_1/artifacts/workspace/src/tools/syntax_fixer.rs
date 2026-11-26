//! `syntax_fixer.py`: normalises indentation, trailing whitespace and the
//! final newline of the project's sources.

use crate::py::arg::{Nargs, Outcome, Parser};
use crate::py::fs;
use crate::tools::outln;

/// Whether a file needs the fixer's changes, applying them unless `dry_run`.
fn fix_file(file_path: &str, dry_run: bool) -> Result<bool, String> {
    let content = fs::read_text_ignore(file_path).map_err(|e| e.to_string())?;

    // 1. Tabs become four spaces, and 2. each line loses its trailing blanks.
    let lines: Vec<String> = crate::py::text::splitlines(&content)
        .into_iter()
        .map(|line| {
            // `rstrip()` drops every whitespace character from the tail.
            line.replace('\t', "    ")
                .trim_end_matches(|c: char| c.is_whitespace())
                .to_string()
        })
        .collect();
    // 3. The whole content is stripped and ends with one newline.
    let fixed_content = format!("{}\n", lines.join("\n").trim());

    if content == fixed_content {
        return Ok(false);
    }
    if !dry_run {
        fs::write_text(file_path, &fixed_content).map_err(|e| e.to_string())?;
    }
    Ok(true)
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    let mut parser = Parser::new("syntax_fixer.py", Some("UKSFTA Syntax Fixer"), true);
    parser.add_positional("target", Nargs::One, None, None, Some("Target directory"));
    parser.add_store_true(&["--dry-run"], Some("Preview changes without writing"));
    let args = match parser.parse(argv) {
        Outcome::Parsed(a) => a,
        Outcome::Exit(code) => return code,
    };

    let target = args.str("target").unwrap_or("").to_string();
    let root = fs::PyPath::new(&target);
    let mode_str = if args.flag("dry_run") { "[DRY-RUN] " } else { "" };
    outln(&format!("🧹 {mode_str}Standardizing syntax in: {}", root.name()));

    let exts = [".cpp", ".hpp", ".sqf", ".rhai", ".toml", ".txt", ".ext"];
    let mut count = 0;
    for file in root.rglob("*") {
        let path_str = file.as_str();
        if !exts.contains(&file.suffix().to_lowercase().as_str())
            || path_str.contains(".hemttout")
            || path_str.contains(".git")
        {
            continue;
        }
        match fix_file(file.as_str(), args.flag("dry_run")) {
            Ok(true) => {
                if args.flag("dry_run") {
                    let relative = file
                        .relative_to(&root)
                        .unwrap_or_else(|_| fs::PyPath::new(file.as_str()));
                    outln(&format!("  [DRY-RUN] Would fix: {}", relative.as_str()));
                }
                count += 1;
            }
            Ok(false) => {}
            // The original's bare `except` reports no failure here.
            Err(_) => {}
        }
    }

    let msg = if args.flag("dry_run") { "Would standardize" } else { "Standardized" };
    outln(&format!("  ✅ {msg} {count} files."));
    0
}
