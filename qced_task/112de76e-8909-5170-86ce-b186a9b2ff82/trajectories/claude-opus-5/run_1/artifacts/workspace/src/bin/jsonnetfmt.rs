/*
Copyright 2019 Google Inc. All rights reserved.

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

//! The Jsonnet reformatter.

#[path = "cmdutils.rs"]
mod cmdutils;

use std::io::Write;
use std::process::exit;

use cmdutils::{
    next_arg, run_with_large_stack, safe_read_input, safe_str_to_int, simplify_args,
    write_output_file,
};
use jsonnet::formatter::{self, CommentStyle, Options, StringStyle};

fn version(o: &mut dyn Write) {
    let _ = writeln!(o, "Jsonnet reformatter {}", jsonnet::version());
}

fn usage(o: &mut dyn Write) {
    version(o);
    let lines = [
        "",
        "jsonnetfmt {<option>} { <filename> }",
        "",
        "Available options:",
        "  -h / --help                This message",
        "  -e / --exec                Treat filename as code",
        "  -o / --output-file <file>  Write to the output file rather than stdout",
        "  -c / --create-output-dirs  Automatically creates all parent directories for",
        "                             files",
        "  -i / --in-place            Update the Jsonnet file(s) in place",
        "  --test                     Exit with failure if reformatting changed the",
        "                             file(s)",
        "  -n / --indent <n>          Number of spaces to indent by",
        "                             (default 2, 0 means no change)",
        "  --max-blank-lines <n>      Max vertical spacing (default 2, 0 means no change)",
        "  --string-style <d|s|l>     Enforce double, single (default) quotes or 'leave'",
        "  --comment-style <h|s|l>    # (h), // (s) (default), or 'leave'; never changes",
        "                             she-bang",
        "  --[no-]pretty-field-names  Use syntax sugar for fields and indexing",
        "                             (on by default)",
        "  --[no-]pad-arrays          [ 1, 2, 3 ] instead of [1, 2, 3]",
        "  --[no-]pad-objects         { x: 1, y: 2 } instead of {x: 1, y: 2}",
        "                             (on by default)",
        "  --[no-]sort-imports        Sorting of imports (on by default)",
        "  --[no-]use-implicit-plus   Remove plus signs where they are not required",
        "                             (on by default)",
        "  --version                  Print version",
        "",
        "In all cases:",
        "  <filename> can be - (stdin)",
        "  Multichar options are expanded e.g. -abc becomes -a -b -c.",
        "  The -- option suppresses option processing for subsequent arguments.",
        "  Note that since filenames and jsonnet programs can begin with -, it is",
        "  advised to use -- if the argument is unknown, e.g. jsonnetfmt -- \"$FILENAME\".",
    ];
    for line in lines {
        let _ = writeln!(o, "{}", line);
    }
}

#[derive(Default)]
struct Config {
    output_file: String,
    input_files: Vec<String>,
    eval_create_output_dirs: bool,
    filename_is_code: bool,
    in_place: bool,
    test: bool,
    options: Options,
}

enum ProcessArgsStatus {
    Continue,
    SuccessUsage,
    FailureUsage,
    Success,
    Failure,
}

fn process_args(given_args: &[String], config: &mut Config) -> (ProcessArgsStatus, Option<String>) {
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
        } else if arg == "-i" || arg == "--in-place" {
            config.in_place = true;
        } else if arg == "--test" {
            config.test = true;
        } else if arg == "-n" || arg == "--indent" {
            let n = safe_str_to_int(&next_arg(&mut i, &args));
            if n < 0 {
                fail!("invalid --indent value: {}", n);
            }
            config.options.indent = n as usize;
        } else if arg == "--max-blank-lines" {
            let n = safe_str_to_int(&next_arg(&mut i, &args));
            if n < 0 {
                fail!("invalid --max-blank-lines value: {}", n);
            }
            config.options.max_blank_lines = n as usize;
        } else if arg == "--string-style" {
            let s = next_arg(&mut i, &args);
            match s.as_str() {
                "d" => config.options.string_style = StringStyle::Double,
                "s" => config.options.string_style = StringStyle::Single,
                "l" => config.options.string_style = StringStyle::Leave,
                _ => fail!("invalid --string-style value: {}", s),
            }
        } else if arg == "--comment-style" {
            let s = next_arg(&mut i, &args);
            match s.as_str() {
                "h" => config.options.comment_style = CommentStyle::Hash,
                "s" => config.options.comment_style = CommentStyle::Slash,
                "l" => config.options.comment_style = CommentStyle::Leave,
                _ => fail!("invalid --comment-style value: {}", s),
            }
        } else if arg == "--use-implicit-plus" {
            config.options.use_implicit_plus = true;
        } else if arg == "--no-use-implicit-plus" {
            config.options.use_implicit_plus = false;
        } else if arg == "--pretty-field-names" {
            config.options.pretty_field_names = true;
        } else if arg == "--no-pretty-field-names" {
            config.options.pretty_field_names = false;
        } else if arg == "--pad-arrays" {
            config.options.pad_arrays = true;
        } else if arg == "--no-pad-arrays" {
            config.options.pad_arrays = false;
        } else if arg == "--pad-objects" {
            config.options.pad_objects = true;
        } else if arg == "--no-pad-objects" {
            config.options.pad_objects = false;
        } else if arg == "--sort-imports" {
            config.options.sort_imports = true;
        } else if arg == "--no-sort-imports" {
            config.options.sort_imports = false;
        } else if arg == "-c" || arg == "--create-output-dirs" {
            config.eval_create_output_dirs = true;
        } else if arg.len() > 1 && arg.starts_with('-') {
            fail!("unrecognized argument: {}", arg);
        } else {
            remaining_args.push(arg);
        }
        i += 1;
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

    if !config.test && !config.in_place && remaining_args.len() > 1 {
        fail!("only one {} is allowed", want);
    }

    config.input_files = remaining_args;
    (ProcessArgsStatus::Continue, None)
}

fn main() {
    run_with_large_stack(run);
}

fn run() {
    let mut config = Config::default();

    let args: Vec<String> = std::env::args().skip(1).collect();
    let (status, err) = process_args(&args, &mut config);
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

    if config.in_place || config.test {
        assert!(
            !config.input_files.is_empty(),
            "internal error: expected at least one input file"
        );
        let mut changed_files = false;
        for input_file in config.input_files.iter() {
            let mut input_file = input_file.clone();
            let output_file = input_file.clone();
            let input_is_stdin = input_file == "-";
            if config.in_place {
                if input_is_stdin {
                    eprintln!("ERROR: cannot use --in-place with stdin");
                    exit(1);
                }
                if config.filename_is_code {
                    eprintln!("ERROR: cannot use --in-place with --exec");
                    exit(1);
                }
            }
            let input = safe_read_input(config.filename_is_code, &mut input_file);
            let output = match formatter::format(&input_file, &input, config.options) {
                Ok(output) => output,
                Err(err) => {
                    eprintln!("{}", err);
                    exit(1);
                }
            };

            if output != input {
                changed_files = true;
                if config.in_place {
                    if let Err(err) = write_output_file(&output, &output_file, false) {
                        eprintln!("{}", err);
                        exit(1);
                    }
                }
                if !config.filename_is_code && !input_is_stdin {
                    println!("{}", input_file);
                }
            }
        }

        if changed_files && config.test {
            exit(2);
        }
    } else {
        assert_eq!(
            config.input_files.len(),
            1,
            "internal error: expected a single input file"
        );
        let mut input_file = config.input_files[0].clone();
        let input = safe_read_input(config.filename_is_code, &mut input_file);
        let output = match formatter::format(&input_file, &input, config.options) {
            Ok(output) => output,
            Err(err) => {
                eprintln!("{}", err);
                exit(1);
            }
        };

        if let Err(err) = write_output_file(&output, &config.output_file, true) {
            eprintln!("{}", err);
            exit(1);
        }
    }
}
