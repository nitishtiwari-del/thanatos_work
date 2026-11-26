//! `config_style_checker.py`: scans config files for brackets that look
//! unbalanced, tracking strings and comments as it goes.

use crate::py::arg::{Nargs, Outcome, Parser};
use crate::py::fs;
use crate::tools::{flush, out, outln};

/// The bracket state machine, reporting what looks wrong in one file.
fn check_config_style(filepath: &str) -> usize {
    let mut bad_count_file = 0usize;
    let Ok(content) = fs::read_text_ignore(filepath) else {
        // The original ignores files it cannot read.
        return 0;
    };

    let mut brackets_list: Vec<char> = Vec::new();
    let mut is_in_comment_block = false;
    let mut check_if_in_comment = false;
    let mut ignore_till_end_of_line = false;
    let mut check_if_next_is_closing_block = false;
    let mut is_in_string = false;
    let mut in_string_type = '\0';
    let mut last_is_curly_brace = false;
    let mut line_number = 1usize;

    for c in content.chars() {
        if last_is_curly_brace {
            last_is_curly_brace = false;
        }
        if c == '\n' {
            line_number += 1;
        }
        if is_in_string {
            if c == in_string_type {
                is_in_string = false;
            }
        } else if !is_in_comment_block {
            if check_if_in_comment {
                check_if_in_comment = false;
                if c == '*' {
                    is_in_comment_block = true;
                } else if c == '/' {
                    ignore_till_end_of_line = true;
                }
            }
            if !is_in_comment_block {
                if ignore_till_end_of_line {
                    if c == '\n' {
                        ignore_till_end_of_line = false;
                    }
                } else if c == '"' || c == '\'' {
                    is_in_string = true;
                    in_string_type = c;
                } else if c == '/' {
                    check_if_in_comment = true;
                } else if c == '(' {
                    brackets_list.push('(');
                } else if c == ')' {
                    if matches!(brackets_list.last(), Some('{') | Some('[')) {
                        out(&format!(
                            "ERROR: Possible missing round bracket ')' detected at {filepath} Line number: {line_number}\n"
                        ));
                        bad_count_file += 1;
                    }
                    brackets_list.push(')');
                } else if c == '[' {
                    brackets_list.push('[');
                } else if c == ']' {
                    if matches!(brackets_list.last(), Some('{') | Some('(')) {
                        out(&format!(
                            "ERROR: Possible missing square bracket ']' detected at {filepath} Line number: {line_number}\n"
                        ));
                        bad_count_file += 1;
                    }
                    brackets_list.push(']');
                } else if c == '{' {
                    brackets_list.push('{');
                } else if c == '}' {
                    last_is_curly_brace = true;
                    if matches!(brackets_list.last(), Some('(') | Some('[')) {
                        out(&format!(
                            "ERROR: Possible missing curly brace '}}' detected at {filepath} Line number: {line_number}\n"
                        ));
                        bad_count_file += 1;
                    }
                    brackets_list.push('}');
                }
            }
        } else if c == '*' {
            check_if_next_is_closing_block = true;
        } else if check_if_next_is_closing_block {
            if c == '/' {
                is_in_comment_block = false;
            } else if c != '*' {
                check_if_next_is_closing_block = false;
            }
        }
    }

    let count = |c: char| brackets_list.iter().filter(|&&b| b == c).count();
    if count('[') != count(']') {
        out(&format!("ERROR: A possible missing square bracket [ or ] in file {filepath}\n"));
        bad_count_file += 1;
    }
    if count('(') != count(')') {
        out(&format!("ERROR: A possible missing round bracket ( or ) in file {filepath}\n"));
        bad_count_file += 1;
    }
    if count('{') != count('}') {
        out(&format!("ERROR: A possible missing curly brace {{ or }} in file {filepath}\n"));
        bad_count_file += 1;
    }
    bad_count_file
}

/// The files a project scan covers, shared with `sqf_validator`.
pub fn scan_files(target_dir: &fs::PyPath, suffixes: &[&str]) -> Vec<String> {
    let mut list = Vec::new();
    for item in fs::walk(target_dir.as_str()) {
        if item.root.contains(".hemttout") || item.root.contains(".uksf_tools") {
            continue;
        }
        for filename in &item.files {
            let lowered = filename.to_lowercase();
            if suffixes.iter().any(|s| lowered.ends_with(s)) {
                list.push(fs::join(&item.root, filename));
            }
        }
    }
    list
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    outln("Validating Config Style");
    let mut parser = Parser::new("config_style_checker.py", None, true);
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

    let sqf_list = scan_files(&target_dir, &[".cpp", ".hpp"]);
    let mut bad_count = 0usize;
    for filename in &sqf_list {
        bad_count += check_config_style(filename);
    }

    outln(&format!(
        "------\nChecked {} files\nErrors detected: {bad_count}",
        sqf_list.len()
    ));
    flush();
    bad_count as i32
}
