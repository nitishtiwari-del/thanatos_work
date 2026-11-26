mod cli;
mod commands;
mod db;
mod output;
mod pycsv;
mod pyjson;
mod pytext;

use std::io::Write;
use std::process::ExitCode;

use cli::parse::{parse_command, ParseMode};
use cli::spec::{Cmd, Opt};
use cli::Error;
use commands::common::{echo, write_out};

/// The command `click_default_group` falls back to.
const DEFAULT_COMMAND: &str = "query";

fn group_spec() -> Cmd {
    Cmd::new("", "Commands for interacting with a SQLite database")
        .opt(Opt::new(&["--version"], "version", "Show the version and exit.").flag())
}

fn run() -> Result<(), Error> {
    let argv: Vec<String> = std::env::args().skip(1).collect();
    let commands = commands::specs::all_commands();

    // click_default_group inserts the default command when there are no args.
    let mut argv = argv;
    if argv.is_empty() {
        argv.push(DEFAULT_COMMAND.to_string());
    }

    let group = group_spec();
    let outcome = parse_command(&group, &argv, &ParseMode::GROUP)?;
    if outcome.matches.help {
        write_out(&cli::group_help(&commands));
        return Ok(());
    }
    if outcome.matches.version {
        echo(&format!("{}, version {}", cli::PROG, cli::VERSION));
        return Ok(());
    }

    let rest = outcome.extra;
    if rest.is_empty() {
        // Only possible when the group consumed every word as an option.
        write_out(&cli::group_help(&commands));
        return Ok(());
    }

    // An unknown command name is handled as the first argument of the default
    // command, which is how click_default_group behaves.
    let (cmd, args): (&Cmd, &[String]) = match commands.iter().find(|c| c.name == rest[0]) {
        Some(cmd) => (cmd, &rest[1..]),
        None => (
            commands
                .iter()
                .find(|c| c.name == DEFAULT_COMMAND)
                .expect("the default command is always declared"),
            &rest[..],
        ),
    };

    let outcome = parse_command(cmd, args, &ParseMode::COMMAND)?;
    if outcome.matches.help {
        write_out(&cli::command_help(cmd));
        return Ok(());
    }
    commands::dispatch(cmd.name, &outcome.matches)
}

fn main() -> ExitCode {
    match run() {
        Ok(()) => {
            let _ = std::io::stdout().flush();
            ExitCode::SUCCESS
        }
        Err(err) => {
            let _ = std::io::stdout().flush();
            eprint!("{}", err.render());
            ExitCode::from(err.exit_code() as u8)
        }
    }
}
