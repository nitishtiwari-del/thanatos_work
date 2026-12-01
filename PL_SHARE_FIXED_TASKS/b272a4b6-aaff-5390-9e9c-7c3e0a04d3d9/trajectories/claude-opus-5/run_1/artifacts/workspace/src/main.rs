// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! The `jsdiff` command; see [`jsdiff::cli`] for the requests it answers.

use std::io::{Read, Write};
use std::process::ExitCode;

fn main() -> ExitCode {
    let arguments: Vec<String> = std::env::args().skip(1).collect();
    let mut input = Vec::new();
    if arguments.is_empty() && std::io::stdin().read_to_end(&mut input).is_err() {
        input.clear();
    }

    let output = jsdiff::cli::run(&arguments, &input);
    let mut stdout = std::io::stdout();
    let _ = stdout.write_all(&output.stdout);
    let _ = stdout.flush();
    let mut stderr = std::io::stderr();
    let _ = stderr.write_all(&output.stderr);
    let _ = stderr.flush();

    ExitCode::from(output.status.clamp(0, 255) as u8)
}
