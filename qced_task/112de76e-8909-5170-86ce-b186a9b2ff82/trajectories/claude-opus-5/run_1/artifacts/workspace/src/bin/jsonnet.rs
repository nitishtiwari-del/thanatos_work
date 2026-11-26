/*
Copyright 2017 Google Inc. All rights reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

//! The Jsonnet command line interpreter.

#[path = "cmdutils.rs"]
mod cmdutils;

use std::collections::BTreeMap;
use std::io::Write;
use std::process::exit;

use cmdutils::{
    go_error_message, next_arg, run_with_large_stack, safe_read_input, safe_str_to_int,
    simplify_args, write_output_file,
};
use jsonnet::{gopath, FileImporter, Vm};

fn version(o: &mut dyn Write) {
    let _ = writeln!(
        o,
        "Jsonnet commandline interpreter (Go implementation) {}",
        jsonnet::version()
    );
}

fn usage(o: &mut dyn Write) {
    version(o);
    let lines = [
        "",
        "jsonnet {<option>} <filename>",
        "",
        "Available options:",
        "  -h / --help                This message",
        "  -e / --exec                Treat filename as code",
        "  -J / --jpath <dir>         Specify an additional library search dir",
        "                             (right-most wins)",
        "  -o / --output-file <file>  Write to the output file rather than stdout",
        "  -m / --multi <dir>         Write multiple files to the directory, list files",
        "                             on stdout",
        "  -c / --create-output-dirs  Automatically creates all parent directories for",
        "                             files",
        "  -y / --yaml-stream         Write output as a YAML stream of JSON documents",
        "  -S / --string              Expect a string, manifest as plain text",
        "  --no-trailing-newline      Do not add a trailing newline to the output",
        "  -s / --max-stack <n>       Number of allowed stack frames",
        "  -t / --max-trace <n>       Max length of stack trace before cropping",
        "  --version                  Print version",
        "",
        "Available options for specifying values of 'external' variables:",
        "  Provide the value as a string:",
        "  -V / --ext-str <var>[=<val>]      If <val> is omitted, get from environment",
        "                                    var <var>",
        "       --ext-str-file <var>=<file>  Read the string from the file",
        "  Provide a value as Jsonnet code:",
        "  --ext-code <var>[=<code>]         If <code> is omitted, get from environment",
        "                                    var <var>",
        "  --ext-code-file <var>=<file>      Read the code from the file",
        "",
        "Available options for specifying values of 'top-level arguments':",
        "  Provide the value as a string:",
        "  -A / --tla-str <var>[=<val>]      If <val> is omitted, get from environment",
        "                                    var <var>",
        "       --tla-str-file <var>=<file>  Read the string from the file",
        "  Provide a value as Jsonnet code:",
        "  --tla-code <var>[=<code>]         If <code> is omitted, get from environment",
        "                                    var <var>",
        "  --tla-code-file <var>=<file>      Read the code from the file",
        "",
        "Environment variables:",
        "  JSONNET_PATH is a colon (semicolon on Windows) separated list of directories",
        "  added in reverse order before the paths specified by --jpath (i.e. left-most",
        "  wins). E.g. these are equivalent:",
        "    JSONNET_PATH=a:b jsonnet -J c -J d",
        "    JSONNET_PATH=d:c:a:b jsonnet",
        "    jsonnet -J b -J a -J c -J d",
        "",
        "In all cases:",
        "  <filename> can be - (stdin)",
        "  Multichar options are expanded e.g. -abc becomes -a -b -c.",
        "  The -- option suppresses option processing for subsequent arguments.",
        "  Note that since filenames and jsonnet programs can begin with -, it is",
        "  advised to use -- if the argument is unknown, e.g. jsonnet -- \"$FILENAME\".",
    ];
    for line in lines {
        let _ = writeln!(o, "{}", line);
    }
}

#[derive(Default)]
struct Config {
    output_file: String,
    eval_multi_output_dir: String,
    input_files: Vec<String>,
    eval_jpath: Vec<String>,
    filename_is_code: bool,
    eval_multi: bool,
    eval_stream: bool,
    eval_create_output_dirs: bool,
}

fn get_var_val(s: &str) -> Result<(String, String), String> {
    match s.split_once('=') {
        Some((name, value)) => Ok((name.to_string(), value.to_string())),
        None => match std::env::var(s) {
            Ok(content) => Ok((s.to_string(), content)),
            Err(_) => Err(format!("environment variable {} was undefined", s)),
        },
    }
}

fn get_var_file(s: &str, imp: &str) -> Result<(String, String), String> {
    match s.split_once('=') {
        Some((name, file)) => Ok((
            name.to_string(),
            format!("{} @'{}'", imp, file.replace('\'', "''")),
        )),
        None => Err(format!("argument not in form <var>=<file> \"{}\"", s)),
    }
}

enum ProcessArgsStatus {
    Continue,
    SuccessUsage,
    FailureUsage,
    Success,
    Failure,
}

/// The kind of external value that an option provides.
enum VarKind {
    ExtStr,
    ExtCode,
    TlaStr,
    TlaCode,
}

fn set_var(vm: &mut Vm, kind: &VarKind, key: &str, val: &str) {
    match kind {
        VarKind::ExtStr => vm.ext_var(key, val),
        VarKind::ExtCode => vm.ext_code(key, val),
        VarKind::TlaStr => vm.tla_var(key, val),
        VarKind::TlaCode => vm.tla_code(key, val),
    }
}

fn process_args(
    given_args: &[String],
    config: &mut Config,
    vm: &mut Vm,
) -> (ProcessArgsStatus, Option<String>) {
    let args = simplify_args(given_args);
    let mut remaining_args: Vec<String> = Vec::with_capacity(args.len());
    let mut i = 0;

    macro_rules! fail {
        ($($arg:tt)*) => {
            return (ProcessArgsStatus::Failure, Some(format!($($arg)*)))
        };
    }

    while i < args.len() {
        let arg = args[i].clone();
        if arg == "-h" || arg == "--help" {
            return (ProcessArgsStatus::SuccessUsage, None);
        } else if arg == "-v" || arg == "--version" {
            version(&mut std::io::stdout());
            return (ProcessArgsStatus::Success, None);
        } else if arg == "-e" || arg == "--exec" {
            config.filename_is_code = true;
        } else if arg == "-o" || arg == "--output-file" {
            let output_file = next_arg(&mut i, &args);
            if output_file.is_empty() {
                fail!("-o argument was empty string");
            }
            config.output_file = output_file;
        } else if arg == "--" {
            // All subsequent args are not options.
            i += 1;
            while i < args.len() {
                remaining_args.push(args[i].clone());
                i += 1;
            }
            break;
        } else if arg == "-s" || arg == "--max-stack" {
            let l = safe_str_to_int(&next_arg(&mut i, &args));
            if l < 1 {
                fail!("invalid --max-stack value: {}", l);
            }
            vm.max_stack = l as usize;
        } else if arg == "-J" || arg == "--jpath" {
            let dir = next_arg(&mut i, &args);
            if dir.is_empty() {
                fail!("-J argument was empty string");
            }
            config.eval_jpath.push(dir);
        } else if let Some(kind) = match arg.as_str() {
            "-V" | "--ext-str" => Some(VarKind::ExtStr),
            "--ext-code" => Some(VarKind::ExtCode),
            "-A" | "--tla-str" => Some(VarKind::TlaStr),
            "--tla-code" => Some(VarKind::TlaCode),
            _ => None,
        } {
            let next = next_arg(&mut i, &args);
            match get_var_val(&next) {
                Ok((name, content)) => set_var(vm, &kind, &name, &content),
                Err(err) => return (ProcessArgsStatus::Failure, Some(err)),
            }
        } else if let Some((kind, imp)) = match arg.as_str() {
            "--ext-str-file" => Some((VarKind::ExtCode, "importstr")),
            "--ext-code-file" => Some((VarKind::ExtCode, "import")),
            "--tla-str-file" => Some((VarKind::TlaCode, "importstr")),
            "--tla-code-file" => Some((VarKind::TlaCode, "import")),
            _ => None,
        } {
            let next = next_arg(&mut i, &args);
            match get_var_file(&next, imp) {
                Ok((name, content)) => set_var(vm, &kind, &name, &content),
                Err(err) => return (ProcessArgsStatus::Failure, Some(err)),
            }
        } else if arg == "-t" || arg == "--max-trace" {
            let l = safe_str_to_int(&next_arg(&mut i, &args));
            if l < 0 {
                fail!("invalid --max-trace value: {}", l);
            }
            vm.error_formatter.max_stack_trace_size = l as usize;
        } else if arg == "-m" || arg == "--multi" {
            config.eval_multi = true;
            let mut output_dir = next_arg(&mut i, &args);
            if output_dir.is_empty() {
                fail!("-m argument was empty string");
            }
            if !output_dir.ends_with('/') {
                output_dir.push('/');
            }
            config.eval_multi_output_dir = output_dir;
        } else if arg == "-c" || arg == "--create-output-dirs" {
            config.eval_create_output_dirs = true;
        } else if arg == "-y" || arg == "--yaml-stream" {
            config.eval_stream = true;
        } else if arg == "-S" || arg == "--string" {
            vm.string_output = true;
        } else if arg == "--no-trailing-newline" {
            vm.output_newline = false;
        } else if arg.len() > 1 && arg.starts_with('-') {
            fail!("unrecognized argument: {}", arg);
        } else {
            remaining_args.push(arg);
        }
        i += 1;
    }

    // --no-trailing-newline is meaningless when used with --yaml-stream so we
    // explicitly reject it to prevent people from relying on it.
    if config.eval_stream && !vm.output_newline {
        fail!("cannot use --no-trailing-newline with --yaml-stream");
    }

    let want = if config.filename_is_code {
        "code"
    } else {
        "filename"
    };
    if remaining_args.is_empty() {
        return (
            ProcessArgsStatus::FailureUsage,
            Some(format!("must give {}", want)),
        );
    }

    // The formatter allows multiple files in test and in-place mode.
    let multiple_files_allowed = false;

    if !multiple_files_allowed && remaining_args.len() > 1 {
        fail!("only one {} is allowed", want);
    }

    config.input_files = remaining_args;
    (ProcessArgsStatus::Continue, None)
}

/// If multiple file output is used, then iterate over each string from the
/// sequence of strings returned by the evaluation, construct pairs of filename
/// and content, and write each output file.
fn write_multi_output_files(
    output: BTreeMap<String, String>,
    output_dir: &str,
    output_file: &str,
    create_dirs: bool,
) -> std::io::Result<()> {
    let mut manifest: Box<dyn Write> = if output_file.is_empty() {
        Box::new(std::io::stdout())
    } else {
        Box::new(std::fs::File::create(output_file)?)
    };

    if output.is_empty() {
        return Ok(());
    }

    let output_dir = gopath::clean(output_dir);
    if let Err(err) = std::fs::metadata(&output_dir) {
        if err.kind() == std::io::ErrorKind::NotFound && create_dirs {
            std::fs::create_dir_all(&output_dir)?;
        } else {
            return Err(std::io::Error::other(format!(
                "open {}: {}",
                output_dir,
                go_error_message(&err)
            )));
        }
    }

    // Iterate through the map in order.
    for (key, new_content) in output.iter() {
        let relpath = if gopath::is_abs(key) {
            gopath::rel_from_root(key)
        } else {
            gopath::clean(key)
        };
        let abspath = gopath::join(&[&output_dir, &relpath]);

        manifest.write_all(format!("{}\n", abspath).as_bytes())?;

        // The files are written relative to the output directory, which they
        // are not allowed to escape.
        if relpath == ".." || relpath.starts_with("../") {
            return Err(std::io::Error::other(format!(
                "openat {}: path escapes from parent",
                relpath
            )));
        }

        if let Ok(existing_content) = std::fs::read(&abspath) {
            if existing_content == new_content.as_bytes() {
                // Do not bump the timestamp on the file if its content is the
                // same.  This may trigger other tools (e.g. make) to do
                // unnecessary work.
                continue;
            }
        }
        if create_dirs {
            std::fs::create_dir_all(gopath::dir(&abspath)).map_err(|err| {
                std::io::Error::other(format!(
                    "mkdirat {}: {}",
                    gopath::dir(&relpath),
                    go_error_message(&err)
                ))
            })?;
        }

        std::fs::write(&abspath, new_content).map_err(|err| {
            std::io::Error::other(format!("openat {}: {}", relpath, go_error_message(&err)))
        })?;
    }

    manifest.flush()
}

/// Writes the output as a YAML stream.
fn write_output_stream(output: &[String], output_file: &str) -> std::io::Result<()> {
    let mut f: Box<dyn Write> = if output_file.is_empty() {
        Box::new(std::io::stdout())
    } else {
        Box::new(std::fs::File::create(output_file)?)
    };

    for doc in output {
        f.write_all(b"---\n")?;
        f.write_all(doc.as_bytes())?;
    }

    if !output.is_empty() {
        f.write_all(b"...\n")?;
    }

    f.flush()
}

fn main() {
    run_with_large_stack(run);
}

fn run() {
    let mut vm = Vm::new();

    let mut config = Config::default();
    let jsonnet_path = std::env::var("JSONNET_PATH").unwrap_or_default();
    for dir in gopath::split_list(&jsonnet_path).iter().rev() {
        config.eval_jpath.push(dir.to_string());
    }

    let args: Vec<String> = std::env::args().skip(1).collect();
    let (status, err) = process_args(&args, &mut config, &mut vm);
    if let Some(err) = &err {
        eprintln!("ERROR: {}", err);
    }
    match status {
        ProcessArgsStatus::Continue => {}
        ProcessArgsStatus::SuccessUsage => {
            usage(&mut std::io::stdout());
            exit(0);
        }
        ProcessArgsStatus::FailureUsage => {
            if err.is_some() {
                eprintln!();
            }
            usage(&mut std::io::stderr());
            exit(1);
        }
        ProcessArgsStatus::Success => exit(0),
        ProcessArgsStatus::Failure => exit(1),
    }

    vm.importer(Box::new(FileImporter::new(config.eval_jpath.clone())));

    assert_eq!(
        config.input_files.len(),
        1,
        "internal error: expected a single input file"
    );
    let mut filename = config.input_files[0].clone();
    let is_stdin = filename == "-";
    let input = safe_read_input(config.filename_is_code, &mut filename);
    let mut output = String::new();
    let mut output_array: Vec<String> = Vec::new();
    let mut output_dict: BTreeMap<String, String> = BTreeMap::new();
    let result: Result<(), String> = if config.filename_is_code || is_stdin {
        if config.eval_multi {
            vm.evaluate_anonymous_snippet_multi(&filename, &input)
                .map(|out| output_dict = out)
        } else if config.eval_stream {
            vm.evaluate_anonymous_snippet_stream(&filename, &input)
                .map(|out| output_array = out)
        } else {
            vm.evaluate_anonymous_snippet(&filename, &input)
                .map(|out| output = out)
        }
    } else if config.eval_multi {
        vm.evaluate_file_multi(&filename)
            .map(|out| output_dict = out)
    } else if config.eval_stream {
        vm.evaluate_file_stream(&filename)
            .map(|out| output_array = out)
    } else {
        vm.evaluate_file(&filename).map(|out| output = out)
    };

    if let Err(err) = result {
        eprintln!("{}", err);
        exit(1);
    }

    // Write the output JSON.
    let write_result = if config.eval_multi {
        write_multi_output_files(
            output_dict,
            &config.eval_multi_output_dir,
            &config.output_file,
            config.eval_create_output_dirs,
        )
    } else if config.eval_stream {
        write_output_stream(&output_array, &config.output_file)
    } else {
        write_output_file(&output, &config.output_file, config.eval_create_output_dirs)
    };
    if let Err(err) = write_result {
        eprintln!("{}", err);
        exit(1);
    }
}
