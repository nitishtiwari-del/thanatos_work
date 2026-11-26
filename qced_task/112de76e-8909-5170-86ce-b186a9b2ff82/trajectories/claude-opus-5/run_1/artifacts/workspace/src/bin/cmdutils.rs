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

//! Utilities for parsing and handling command line arguments.

use std::io::{Read, Write};
use std::process::exit;

/// The stack size used for evaluation, which has to accommodate deeply nested
/// programs.  The original implementation relies on the Go runtime growing
/// goroutine stacks on demand instead.
const STACK_SIZE: usize = 1024 * 1024 * 1024;

/// Runs the given function on a thread with a large stack.
pub fn run_with_large_stack(f: fn()) {
    let child = std::thread::Builder::new()
        .stack_size(STACK_SIZE)
        .spawn(f)
        .expect("spawning the main thread");
    if child.join().is_err() {
        // The thread panicked and has already reported the failure.
        exit(2);
    }
}

/// Retrieves the next argument from the command line.
pub fn next_arg(i: &mut usize, args: &[String]) -> String {
    *i += 1;
    if *i >= args.len() {
        eprintln!("Expected another commandline argument.");
        exit(1);
    }
    args[*i].clone()
}

/// Transforms an array of command line arguments so that any `-abc` arg before
/// the first `--` (if any) is expanded into `-a -b -c`.
pub fn simplify_args(args: &[String]) -> Vec<String> {
    let mut r = Vec::with_capacity(args.len() * 2);
    for (i, arg) in args.iter().enumerate() {
        if arg == "--" {
            for arg in &args[i..] {
                r.push(arg.clone());
            }
            break;
        }
        let bytes = arg.as_bytes();
        if bytes.len() > 2 && bytes[0] == b'-' && bytes[1] != b'-' {
            for byte in &bytes[1..] {
                r.push(format!("-{}", *byte as char));
            }
        } else {
            r.push(arg.clone());
        }
    }
    r
}

/// Returns the integer or exits the process.
pub fn safe_str_to_int(s: &str) -> i64 {
    match parse_go_int(s) {
        Some(i) => i,
        None => {
            eprintln!("Invalid integer \"{}\"", s);
            exit(1);
        }
    }
}

/// Parses an integer like Go's `strconv.Atoi`.
fn parse_go_int(s: &str) -> Option<i64> {
    let digits = s.strip_prefix(['+', '-']).unwrap_or(s);
    if digits.is_empty() || !digits.bytes().all(|b| b.is_ascii_digit()) {
        return None;
    }
    s.parse::<i64>().ok()
}

/// Gets Jsonnet code from the given place (file, command line, stdin).  It
/// also updates the given filename to `<stdin>` or `<cmdline>` if it wasn't a
/// real filename.
fn read_input(filename_is_code: bool, filename: &mut String) -> std::io::Result<Vec<u8>> {
    if filename_is_code {
        let input = filename.clone().into_bytes();
        *filename = "<cmdline>".to_string();
        return Ok(input);
    }
    if filename == "-" {
        let mut bytes = Vec::new();
        let result = std::io::stdin().read_to_end(&mut bytes);
        *filename = "<stdin>".to_string();
        result?;
        return Ok(bytes);
    }
    std::fs::read(&filename)
}

/// Runs `read_input`, exiting the process if there was a problem.
pub fn safe_read_input(filename_is_code: bool, filename: &mut String) -> String {
    match read_input(filename_is_code, filename) {
        Ok(input) => String::from_utf8_lossy(&input).into_owned(),
        Err(err) => {
            // Go reports the operation that failed, together with the error
            // that the system call produced.
            let message = go_error_message(&err);
            if err.kind() == std::io::ErrorKind::IsADirectory {
                eprintln!("Reading input file: {}: {}", filename, message);
            } else {
                eprintln!("Opening input file: {}: {}", filename, message);
            }
            exit(1);
        }
    }
}

/// The message Go's `syscall.Errno` produces for an error.
pub fn go_error_message(err: &std::io::Error) -> String {
    let message = match err.raw_os_error() {
        Some(1) => "operation not permitted",
        Some(2) => "no such file or directory",
        Some(5) => "input/output error",
        Some(13) => "permission denied",
        Some(17) => "file exists",
        Some(20) => "not a directory",
        Some(21) => "is a directory",
        Some(24) => "too many open files",
        Some(28) => "no space left on device",
        Some(36) => "file name too long",
        Some(40) => "too many levels of symbolic links",
        _ => return err.to_string(),
    };
    message.to_string()
}

/// Writes the output to the given file, creating directories if requested, and
/// printing to stdout instead if the output file is empty.
pub fn write_output_file(
    output: &str,
    output_file: &str,
    create_dirs: bool,
) -> std::io::Result<()> {
    if output_file.is_empty() {
        print!("{}", output);
        let _ = std::io::stdout().flush();
        return Ok(());
    }

    if create_dirs {
        let dir = jsonnet::gopath::dir(output_file);
        std::fs::create_dir_all(dir)?;
    }

    let mut f = std::fs::File::create(output_file)?;
    f.write_all(output.as_bytes())
}
