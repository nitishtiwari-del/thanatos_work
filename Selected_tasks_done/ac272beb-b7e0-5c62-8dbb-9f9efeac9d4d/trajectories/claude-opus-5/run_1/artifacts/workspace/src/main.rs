//! Command-line entry point: `uksft-tools <tool> [arguments]`.

use std::io::Write;
use std::process::ExitCode;

use uksft_tools::{tools, Error};

fn main() -> ExitCode {
    let argv: Vec<String> = std::env::args().skip(1).collect();
    let Some((name, rest)) = argv.split_first() else {
        eprint!("{}", tools::usage());
        return ExitCode::from(2);
    };
    if name == "--help" || name == "-h" {
        print!("{}", tools::usage());
        return ExitCode::SUCCESS;
    }
    let Some(tool) = tools::lookup(name) else {
        eprint!("{}", tools::usage());
        eprintln!("uksft-tools: error: unknown tool: {name}");
        return ExitCode::from(2);
    };

    match tool(rest) {
        Ok(status) => ExitCode::from(status as u8),
        Err(Error::Help(text)) => {
            print!("{text}");
            let _ = std::io::stdout().flush();
            ExitCode::SUCCESS
        }
        Err(Error::Usage(text)) => {
            eprint!("{text}");
            ExitCode::from(2)
        }
        Err(err) => {
            let _ = std::io::stdout().flush();
            eprintln!("{name}: error: {err}");
            ExitCode::FAILURE
        }
    }
}
