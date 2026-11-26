//! Source linters: the config and SQF bracket checks, the function header
//! return-type check and the private variable search.

use std::collections::BTreeSet;
use std::path::{Path, PathBuf};

use crate::py::argparse::{Nargs, Parser, Value};
use crate::py::{fs, re, text};
use crate::Result;

/// Collects the files under `target` that the bracket linters consider.
fn collect_sources(target: &Path, extensions: &[&str]) -> Vec<String> {
    let mut out = Vec::new();
    for item in fs::walk(target) {
        let root = fs::path_str(&item.root);
        if root.contains(".hemttout") || root.contains(".uksf_tools") {
            continue;
        }
        for name in item.files {
            let lowered = name.to_lowercase();
            if extensions.iter().any(|e| lowered.ends_with(e)) {
                out.push(fs::join(&root, &name));
            }
        }
    }
    out
}

/// Resolves the directory the bracket linters scan, mirroring their shared
/// `addons/` preference and `--module` narrowing.
fn linter_target(path: &str, module: &str) -> PathBuf {
    let scan_root = fs::py_path(path);
    let addons = fs::py_join(&scan_root, "addons");
    let mut target = if fs::exists(&addons) {
        addons
    } else {
        scan_root
    };
    if !module.is_empty() {
        target = fs::py_join(&target, module);
    }
    target
}

/// Checks one config file for unbalanced brackets, outside strings and
/// comments, exactly as the original character scanner did.
fn check_config_style(filepath: &str) -> i64 {
    let mut bad = 0;
    let content = match fs::read_text_lossy(Path::new(filepath)) {
        Ok(c) => c,
        Err(_) => return 0,
    };

    let mut brackets: Vec<char> = Vec::new();
    let mut in_comment_block = false;
    let mut check_if_in_comment = false;
    let mut ignore_till_end_of_line = false;
    let mut check_if_next_is_closing_block = false;
    let mut in_string = false;
    let mut string_type = '\0';
    let mut line_number = 1u64;

    for c in content.chars() {
        if c == '\n' {
            line_number += 1;
        }
        if in_string {
            if c == string_type {
                in_string = false;
            }
        } else if !in_comment_block {
            if check_if_in_comment {
                check_if_in_comment = false;
                if c == '*' {
                    in_comment_block = true;
                } else if c == '/' {
                    ignore_till_end_of_line = true;
                }
            }
            if !in_comment_block {
                if ignore_till_end_of_line {
                    if c == '\n' {
                        ignore_till_end_of_line = false;
                    }
                } else {
                    match c {
                        '"' | '\'' => {
                            in_string = true;
                            string_type = c;
                        }
                        '/' => check_if_in_comment = true,
                        '(' => brackets.push('('),
                        ')' => {
                            if matches!(brackets.last(), Some('{') | Some('[')) {
                                println!(
                                    "ERROR: Possible missing round bracket ')' detected at {filepath} Line number: {line_number}"
                                );
                                bad += 1;
                            }
                            brackets.push(')');
                        }
                        '[' => brackets.push('['),
                        ']' => {
                            if matches!(brackets.last(), Some('{') | Some('(')) {
                                println!(
                                    "ERROR: Possible missing square bracket ']' detected at {filepath} Line number: {line_number}"
                                );
                                bad += 1;
                            }
                            brackets.push(']');
                        }
                        '{' => brackets.push('{'),
                        '}' => {
                            if matches!(brackets.last(), Some('(') | Some('[')) {
                                println!(
                                    "ERROR: Possible missing curly brace '}}' detected at {filepath} Line number: {line_number}"
                                );
                                bad += 1;
                            }
                            brackets.push('}');
                        }
                        _ => {}
                    }
                }
            }
        } else if c == '*' {
            check_if_next_is_closing_block = true;
        } else if check_if_next_is_closing_block {
            if c == '/' {
                in_comment_block = false;
            } else if c != '*' {
                check_if_next_is_closing_block = false;
            }
        }
    }

    let count = |wanted: char| brackets.iter().filter(|c| **c == wanted).count();
    if count('[') != count(']') {
        println!("ERROR: A possible missing square bracket [ or ] in file {filepath}");
        bad += 1;
    }
    if count('(') != count(')') {
        println!("ERROR: A possible missing round bracket ( or ) in file {filepath}");
        bad += 1;
    }
    if count('{') != count('}') {
        println!("ERROR: A possible missing curly brace {{ or }} in file {filepath}");
        bad += 1;
    }
    bad
}

/// `config_style_checker.py`: reports unbalanced brackets in `.cpp`/`.hpp`.
pub fn config_style_checker(args: &[String]) -> Result<i32> {
    println!("Validating Config Style");
    let parser = Parser::new("config_style_checker.py")
        .option(
            &["-m", "--module"],
            Some("only search specified module addon folder"),
        )
        .default(Value::Str(String::new()))
        .positional("path", Nargs::Optional, Some("Project path to scan"))
        .default(Value::Str(".".to_string()));
    let parsed = parser.parse(args)?;

    let target = linter_target(&parsed.str_or_empty("path"), &parsed.str_or_empty("module"));
    if !fs::exists(&target) {
        println!("  [!] Target directory not found: {}", fs::path_str(&target));
        return Ok(0);
    }

    let files = collect_sources(&target, &[".cpp", ".hpp"]);
    let mut bad = 0i64;
    for file in &files {
        bad += check_config_style(file);
    }
    println!("------\nChecked {} files\nErrors detected: {bad}", files.len());
    Ok(bad as i32)
}

/// `sqf_validator.py`: reports unbalanced bracket pairs in `.sqf` files.
pub fn sqf_validator(args: &[String]) -> Result<i32> {
    println!("Validating SQF");
    let parser = Parser::new("sqf_validator.py")
        .option(
            &["-m", "--module"],
            Some("only search specified module addon folder"),
        )
        .default(Value::Str(String::new()))
        .positional("path", Nargs::Optional, Some("Project path to scan"))
        .default(Value::Str(".".to_string()));
    let parsed = parser.parse(args)?;

    let target = linter_target(&parsed.str_or_empty("path"), &parsed.str_or_empty("module"));
    if !fs::exists(&target) {
        println!("  [!] Target directory not found: {}", fs::path_str(&target));
        return Ok(0);
    }

    let files = collect_sources(&target, &[".sqf"]);
    let mut bad = 0i64;
    for file in &files {
        match fs::read_text_lossy(Path::new(file)) {
            Ok(content) => {
                for (open, close) in [('(', ')'), ('[', ']'), ('{', '}')] {
                    let opens = content.chars().filter(|c| *c == open).count();
                    let closes = content.chars().filter(|c| *c == close).count();
                    if opens != closes {
                        println!("ERROR: Unbalanced {open}{close} in {file}");
                        bad += 1;
                    }
                }
            }
            Err(err) => {
                println!("ERROR: Failed to read {file}: {err}");
                bad += 1;
            }
        }
    }
    println!("------\nChecked {} files\nErrors detected: {bad}", files.len());
    Ok(bad as i32)
}

/// Collects the `.sqf` files `return_checker.py` inspects.
fn return_checker_files() -> Vec<String> {
    let root = if fs::exists(Path::new("addons")) {
        "."
    } else {
        ".."
    };
    let mut files = Vec::new();
    for item in fs::walk(Path::new(root)) {
        let dir = fs::path_str(&item.root);
        for name in item.files {
            if fs::fnmatch(&name, "*.sqf") {
                files.push(fs::join(&dir, &name));
            }
        }
    }
    files.sort();
    files
}

/// The declared return type of a documented function, if the file carries the
/// expected doc block.
fn declared_return_value(filepath: &str) -> Result<Option<String>> {
    let content = fs::read_text(Path::new(filepath))?;
    let mut lines = text::splitlines_keepends(&content).into_iter();
    for line in lines.by_ref() {
        if text::strip(&line).starts_with("/*") {
            let rest: Vec<String> = lines
                .map(|l| text::strip(&l).to_string())
                .collect();
            let Some(index) = rest.iter().position(|l| l == "* Return Value:") else {
                return Ok(None);
            };
            let Some(value) = rest.get(index + 1) else {
                return Err(crate::Error::Other(format!(
                    "{filepath}: truncated doc block after '* Return Value:'"
                )));
            };
            let chars: Vec<char> = value.chars().collect();
            return Ok(Some(chars[2.min(chars.len())..].iter().collect()));
        }
    }
    Ok(None)
}

/// The last non-blank line of a file, stripped.
fn last_line(filepath: &str) -> Result<String> {
    let content = fs::read_text(Path::new(filepath))?;
    let lines = text::splitlines_keepends(&content);
    let Some(last) = lines.last() else {
        return Err(crate::Error::Other(format!("{filepath}: file is empty")));
    };
    if !text::strip(last).is_empty() {
        return Ok(text::strip(last).to_string());
    }
    for line in lines.iter().rev().skip(1) {
        if !text::strip(line).is_empty() {
            return Ok(text::strip(line).to_string());
        }
    }
    Err(crate::Error::Other(format!(
        "{filepath}: file has no content line"
    )))
}

/// The line the checker would expect for the declared return type.
fn expected_last_line(last: &str, return_value: &str) -> String {
    let Some(last_char) = last.chars().last() else {
        return "Unknown".to_string();
    };
    if return_value == "None" {
        if last_char.is_ascii_alphanumeric() {
            format!("{last};")
        } else {
            "nil".to_string()
        }
    } else if last_char == ';' {
        let mut trimmed: Vec<char> = last.chars().collect();
        trimmed.pop();
        trimmed.into_iter().collect()
    } else {
        "Unknown".to_string()
    }
}

/// `return_checker.py`: verifies documented return types against the last line.
pub fn return_checker(_args: &[String]) -> Result<i32> {
    println!("Validating Return Types");
    println!("-----------------------");

    let mut bad: Vec<(String, String, String)> = Vec::new();
    for filepath in return_checker_files() {
        let Some(return_value) = declared_return_value(&filepath)? else {
            continue;
        };
        let last = last_line(&filepath)?;
        let Some(last_char) = last.chars().last() else {
            return Err(crate::Error::Other(format!("{filepath}: blank last line")));
        };
        let acceptable = if return_value == "None" {
            last_char == ';' || last == "nil" || last == "};"
        } else {
            last_char != ';' || last == "};"
        };
        if !acceptable {
            bad.push((filepath.clone(), return_value, last));
        }
    }

    println!("Found {} error(s)", bad.len());
    for (filepath, return_value, last) in &bad {
        println!("\nERROR: In file {filepath}");
        println!("Incorrect return type, expected `{return_value}`");
        println!("Found line    `{last}`");
        println!("Expected line `{}`", expected_last_line(last, return_value));
    }
    if bad.is_empty() {
        println!("\nReturn Validation PASSED");
    } else {
        println!("\nReturn Validation FAILED");
    }
    Ok(bad.len() as i32)
}

/// The private variables a file declares, in the original's two passes.
fn private_declarations(content: &str) -> Vec<String> {
    let name_pattern = re::compile(r#"(?<![_a-zA-Z0-9])(_[a-zA-Z]*?)[ ,\}\]\)";]"#);
    let mut declared = Vec::new();
    for pattern in [
        r"private.*",
        r"params \[.*\]|PARAMS_[0-9].*|EXPLODE_[0-9]_PVT.*|DEFAULT_PARAM.*|KEY_PARAM.*|IGNORE_PRIVATE_WARNING.*",
    ] {
        let found: BTreeSet<String> = re::findall(&re::compile(pattern), content)
            .into_iter()
            .collect();
        let joined: String = found.into_iter().collect::<Vec<_>>().concat();
        let split: BTreeSet<String> = re::findall(&name_pattern, &joined).into_iter().collect();
        declared.extend(split);
    }
    declared
}

/// Removes the first occurrence of `value` from `items`, like `list.remove`.
fn remove_first(items: &mut Vec<String>, value: &str) {
    if let Some(index) = items.iter().position(|item| item == value) {
        items.remove(index);
    }
}

/// Reports the privates a single file declares but never uses again.
fn check_privates(filepath: &str) -> Result<i64> {
    let content = fs::read_text(Path::new(filepath))?;
    let name_pattern = re::compile(r#"(?<![_a-zA-Z0-9])(_[a-zA-Z]*?)[ ,\}\]\)";]"#);
    let mut used = re::findall(&name_pattern, &content);
    let mut declared = private_declarations(&content);

    for special in ["_this", "_x", "_forEachIndex", "_forEachIndex", "_forEachindex"] {
        remove_first(&mut declared, special);
        remove_first(&mut used, special);
    }

    let mut unused: Vec<String> = Vec::new();
    for name in &declared {
        if used.iter().filter(|u| *u == name).count() == 1 {
            let lowered = name.to_lowercase();
            if !unused.iter().any(|u| u.to_lowercase() == lowered) {
                unused.push(name.clone());
            }
        }
    }

    if unused.is_empty() {
        return Ok(0);
    }
    println!("{filepath}");
    let mut output = String::from("private[");
    for (index, name) in unused.iter().enumerate() {
        if index == 0 {
            output.push('"');
        } else {
            output.push_str("\", \"");
        }
        output.push_str(name);
    }
    output.push_str("\"];");
    println!("{output}");
    for name in &unused {
        println!("\t{name}");
    }
    Ok(unused.len() as i64)
}

/// `search_unused_privates.py`: lists privates declared but used only once.
pub fn search_unused_privates(args: &[String]) -> Result<i32> {
    println!("#########################");
    println!("# Search your Privates  #");
    println!("#   (~ ACE 33664af)     #");
    println!("#########################");

    let parser = Parser::new("search_unused_privates.py")
        .option(
            &["-m", "--module"],
            Some("only search specified module addon folder"),
        )
        .default(Value::Str(".".to_string()));
    let parsed = parser.parse(args)?;

    let root = format!("../addons/{}", parsed.str_or_empty("module"));
    let mut files = Vec::new();
    for item in fs::walk(Path::new(&root)) {
        let dir = fs::path_str(&item.root);
        for name in item.files {
            if fs::fnmatch(&name, "*.sqf") {
                files.push(fs::join(&dir, &name));
            }
        }
    }

    let mut bad = 0i64;
    for file in &files {
        bad += check_privates(file)?;
    }
    println!("Bad Count {bad}");
    Ok(0)
}
