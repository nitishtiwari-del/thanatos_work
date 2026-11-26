//! `sqf_validator.py`: scans SQF files for unbalanced brackets.

use crate::py::arg::{Nargs, Outcome, Parser};
use crate::py::fs;
use crate::tools::config_style_checker::scan_files;
use crate::tools::{flush, out, outln};

/// Counts each bracket kind, reporting the unbalanced ones.
fn validate_sqf(filepath: &str) -> usize {
    let mut bad_count = 0usize;
    let content = match fs::read_text_ignore(filepath) {
        Ok(content) => content,
        Err(e) => {
            // `except Exception as e` prints the error and counts it.
            out(&format!("ERROR: Failed to read {filepath}: {e}\n"));
            return 1;
        }
    };
    for (open, close) in [('(', ')'), ('[', ']'), ('{', '}')] {
        if content.chars().filter(|&c| c == open).count()
        != content.chars().filter(|&c| c == close).count()
    {
            out(&format!("ERROR: Unbalanced {open}{close} in {filepath}\n"));
            bad_count += 1;
        }
    }
    bad_count
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    outln("Validating SQF");
    let mut parser = Parser::new("sqf_validator.py", None, true);
    parser.add_option(
        &["-m", "--module"],
        None,
        None,
        Some("only search specified module addon folder"),
        false,
    );
    parser.add_positional("path", Nargs::Optional, None, Some("."), Some("Project path to scan"));
    let args = match parser.parse(argv) {
        Outcome::Parsed(a) => a,
        Outcome::Exit(code) => {
            flush();
            return code;
        }
    };

    let module = args.str("module").unwrap_or("").to_string();
    let path = args.str("path").unwrap_or(".").to_string();

    let scan_root = fs::PyPath::new(&path);
    let addons_dir = scan_root.join("addons");
    let mut target_dir = if addons_dir.exists() { addons_dir } else { scan_root };
    if !module.is_empty() {
        target_dir = target_dir.join(&module);
    }

    if !target_dir.exists() {
        outln(&format!("  [!] Target directory not found: {}", target_dir.as_str()));
        flush();
        return 0;
    }

    let sqf_files = scan_files(&target_dir, &[".sqf"]);
    let mut bad_count = 0usize;
    for f in &sqf_files {
        bad_count += validate_sqf(f);
    }

    outln(&format!(
        "------\nChecked {} files\nErrors detected: {bad_count}",
        sqf_files.len()
    ));
    flush();
    bad_count as i32
}
