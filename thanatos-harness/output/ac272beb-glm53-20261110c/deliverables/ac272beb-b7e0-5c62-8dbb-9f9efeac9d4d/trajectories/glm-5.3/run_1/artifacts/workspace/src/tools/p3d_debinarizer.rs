//! `p3d_debinarizer.py`: wraps the toolbox's debinarizer binary for one-off
//! and bulk model fixes.

use crate::py::arg::{Nargs, Outcome, Parser};
use crate::py::{fs, proc};
use crate::tools::{outln, tools_root};

/// `get_binary_path`: the binary's path, or the name to look up on `PATH`.
fn get_binary_path() -> Option<String> {
    let bin_path = fs::join_all(&[&tools_root(), "bin", "linux-x64", "debinarizer"]);
    if fs::exists(&bin_path) {
        return Some(bin_path);
    }
    // Fall back to whatever `PATH` holds, as `shutil.which` does.
    for dir in std::env::var("PATH").unwrap_or_default().split(':') {
        if dir.is_empty() {
            continue;
        }
        let candidate = fs::join_all(&[dir, "debinarizer"]);
        if fs::exists(&candidate) && !fs::is_dir(&candidate) {
            return Some(candidate);
        }
    }
    None
}

/// `run_debinarizer`: one run of the binary, or the reason it cannot run.
#[allow(clippy::too_many_arguments)]
pub fn run_debinarizer(
    input_path: &str,
    output_path: Option<&str>,
    show_info: bool,
    show_map: bool,
    recursive: bool,
    rename: Option<(&str, &str)>,
) -> bool {
    let Some(bin_cmd) = get_binary_path() else {
        outln("[Error] P3D Debinarizer binary not found in bin/linux-x64/ or PATH.");
        return false;
    };

    let mut cmd = vec![bin_cmd, input_path.to_string()];
    if let Some(output) = output_path {
        cmd.push(output.to_string());
    }
    if show_info {
        cmd.push("-info".to_string());
    }
    if show_map {
        cmd.push("-map".to_string());
    }
    if recursive {
        cmd.push("-r".to_string());
    }
    if let Some((old, new)) = rename {
        cmd.push("-rename".to_string());
        cmd.push(old.to_string());
        cmd.push(new.to_string());
    }

    let refs: Vec<&str> = cmd.iter().map(String::as_str).collect();
    match proc::run_capture(&refs, None, Some(15.0), true) {
        Ok(output) => {
            if !output.stdout.is_empty() {
                outln(output.stdout.trim());
            }
            if !output.stderr.is_empty() {
                eprintln!("{}", output.stderr.trim());
            }
            output.status == 0
        }
        Err(e) => {
            outln(&format!("[Error] Failed to execute debinarizer: {e}"));
            false
        }
    }
}

/// `fix_project_paths`: the bulk, in-place fix of a whole project.
pub fn fix_project_paths(project_path: &str, old_prefix: &str, new_prefix: &str) -> bool {
    let addons_dir = fs::PyPath::new(project_path).join("addons");
    if !addons_dir.exists() {
        outln(&format!("[Error] Addons directory not found in {project_path}"));
        return false;
    }
    outln(&format!("[*] Bulk migrating paths in {}...", fs::PyPath::new(project_path).name()));
    outln(&format!("[*] {old_prefix} -> {new_prefix}"));
    run_debinarizer(addons_dir.as_str(), None, false, false, true, Some((old_prefix, new_prefix)))
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    let mut parser = Parser::new(
        "p3d_debinarizer.py",
        Some("UKSFTA P3D Debinarizer Wrapper"),
        true,
    );
    parser.add_positional("input", Nargs::One, None, None, Some("Input file or directory"));
    parser.add_positional("output", Nargs::Optional, None, None, Some("Output file or directory"));
    parser.add_store_true(&["-info"], Some("Show model info"));
    parser.add_store_true(&["-map"], Some("Show binary structure map"));
    parser.add_store_true(&["-r"], Some("Recursive directory processing"));
parser.add_count_option(
        &["-rename"],
        2,
        Some("OLD NEW"),
        Some("Rename texture/material paths"),
    );
    let args = match parser.parse(argv) {
        Outcome::Parsed(a) => a,
        Outcome::Exit(code) => return code,
    };

    let input = args.str("input").unwrap_or("").to_string();
    let output = args.str("output").map(str::to_string);
    let rename = {
        let list = args.list("rename");
        if list.len() == 2 {
            Some((list[0].clone(), list[1].clone()))
        } else {
            None
        }
    };
    let rename_ref = rename.as_ref().map(|(o, n)| (o.as_str(), n.as_str()));
    run_debinarizer(
        &input,
        output.as_deref(),
        args.flag("info"),
        args.flag("map"),
        args.flag("r"),
        rename_ref,
    );
    0
}
