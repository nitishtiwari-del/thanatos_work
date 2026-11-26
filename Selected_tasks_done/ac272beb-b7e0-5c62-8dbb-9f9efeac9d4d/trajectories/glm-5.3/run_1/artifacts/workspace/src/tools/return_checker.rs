//! `return_checker.py`: checks that SQF functions end the way their docblock's
//! `* Return Value:` says they do.

use crate::py::{fs, pyregex, text};
use crate::tools::{crash, outln};

/// The SQF files of the project, sorted.
fn get_files() -> Vec<String> {
    let root_dir = if fs::exists("addons") { "." } else { ".." };
    let mut sqf_files = Vec::new();
    for item in fs::walk(root_dir) {
        for file in fs::fnmatch_filter(&item.files, "*.sqf") {
            sqf_files.push(fs::join(&item.root, &file));
        }
    }
    sqf_files.sort();
    sqf_files
}

/// The files whose docblock names a return value, with that value.
fn filter_files(filepaths: &[String]) -> Vec<(String, String)> {
    let mut filtered = Vec::new();
    for filepath in filepaths {
        let content = fs::read_text(filepath).unwrap_or_else(|e| crash(&e.to_string()));
        let lines = fs::file_lines(&content);
        // The first line opening a docblock decides: the rest of the file is
        // then searched for the `* Return Value:` comment.
        let Some(open) = lines.iter().position(|l| l.trim().starts_with("/*")) else {
            continue;
        };
        let rest: Vec<&str> = lines[open + 1..].iter().map(|l| l.trim()).collect();
        let Some(index) = rest.iter().position(|l| *l == "* Return Value:") else {
            continue;
        };
        let Some(value_line) = rest.get(index + 1) else {
            crash("IndexError: list index out of range");
        };
        let return_value = text::py_slice_from(value_line, 2);
        filtered.push((filepath.clone(), return_value));
    }
    filtered
}

/// The last non-empty line of the file, stripped.
fn get_last_line(filepath: &str) -> String {
    let content = fs::read_text(filepath).unwrap_or_else(|e| crash(&e.to_string()));
    let lines = fs::file_lines(&content);
    if lines.is_empty() {
        crash("IndexError: list index out of range");
    }
    let last = lines[lines.len() - 1].trim().to_string();
    if !last.is_empty() {
        return last;
    }
    // Walk back over the blank lines at the end.
    let mut i = lines.len() as isize - 2;
    while i >= 0 && lines[i as usize].trim().is_empty() {
        i -= 1;
    }
    if i < 0 {
        crash("IndexError: list index out of range");
    }
    lines[i as usize].trim().to_string()
}

/// Whether the last line matches the docblock's return value.
fn check_last_character(filepath: &str, return_value: &str) -> bool {
    let last_line = get_last_line(filepath);
    let last_character = last_line.chars().next_back().unwrap_or('\0');
    if return_value == "None"
        && (last_character == ';' || last_line == "nil" || last_line == "};") {
        true
    } else {
        return_value != "None" && (last_character != ';' || last_line == "};")
    }
}

/// The line the last line should have been.
fn get_expected_last_line(last_line: &str, return_value: &str) -> String {
    let last_character = last_line.chars().next_back().unwrap_or('\0');
    if return_value == "None" {
        let letter = pyregex::compile(r"[A-Za-z0-9]", pyregex::Flags::default())
            .expect("static pattern")
            .search(&last_character.to_string())
            .is_some();
        if letter {
            format!("{last_line};")
        } else {
            "nil".to_string()
        }
    } else if last_character == ';' {
        text::py_slice(last_line, 0, Some(-1))
    } else {
        "Unknown".to_string()
    }
}

/// The tool's entry point; returns the process exit status.
pub fn run(_argv: &[String]) -> i32 {
    outln("Validating Return Types");
    outln("-----------------------");

    let files = get_files();
    let filtered_files = filter_files(&files);

    let mut bad_files: Vec<(String, String, String)> = Vec::new();
    for (filepath, return_value) in &filtered_files {
        if !check_last_character(filepath, return_value) {
            bad_files.push((filepath.clone(), return_value.clone(), get_last_line(filepath)));
        }
    }

    let error_count = bad_files.len();
    outln(&format!("Found {error_count} error(s)"));

    for (filepath, return_value, last_line) in &bad_files {
        let expected_last_line = get_expected_last_line(last_line, return_value);
        outln(&format!("\nERROR: In file {filepath}"));
        outln(&format!("Incorrect return type, expected `{return_value}`"));
        outln(&format!("Found line    `{last_line}`"));
        outln(&format!("Expected line `{expected_last_line}`"));
    }

    if error_count > 0 {
        outln("\nReturn Validation FAILED");
    } else {
        outln("\nReturn Validation PASSED");
    }
    error_count as i32
}
