//! A small re-implementation of the parts of Click that the original
//! program's command line interface is built from.

pub mod help;
pub mod parse;
pub mod spec;

use help::Formatter;
use spec::Cmd;

pub const PROG: &str = "sqlite-utils";
pub const VERSION: &str = "3.39.1";

#[derive(Debug)]
pub enum Error {
    /// `click.UsageError`: prints the usage line, a hint and the message.
    Usage {
        command_path: String,
        usage: String,
        message: String,
    },
    /// `click.ClickException` and the bare errors raised by the parser.
    Exception { message: String, exit_code: i32 },
}

impl Error {
    pub fn usage(cmd: &Cmd, message: String) -> Error {
        Error::Usage {
            command_path: command_path(cmd),
            usage: cmd.usage_pieces(),
            message,
        }
    }

    pub fn fail(message: impl Into<String>) -> Error {
        Error::Exception {
            message: message.into(),
            exit_code: 1,
        }
    }

    pub fn exit_code(&self) -> i32 {
        match self {
            Error::Usage { .. } => 2,
            Error::Exception { exit_code, .. } => *exit_code,
        }
    }

    pub fn render(&self) -> String {
        match self {
            Error::Usage {
                command_path,
                usage,
                message,
            } => {
                let mut formatter = Formatter::new();
                formatter.write_usage(command_path, usage);
                let rendered = formatter.finish();
                format!(
                    "{}\nTry '{} --help' for help.\n\nError: {}\n",
                    rendered.trim_end_matches('\n'),
                    command_path,
                    message
                )
            }
            Error::Exception { message, .. } => format!("Error: {}\n", message),
        }
    }
}

/// `ctx.command_path` - the program name plus the command name.
pub fn command_path(cmd: &Cmd) -> String {
    if cmd.name.is_empty() {
        PROG.to_string()
    } else {
        format!("{} {}", PROG, cmd.name)
    }
}

/// Render the `--help` page of a single command.
pub fn command_help(cmd: &Cmd) -> String {
    let mut formatter = Formatter::new();
    formatter.write_usage(&command_path(cmd), &cmd.usage_pieces());
    formatter.write_help_text(cmd.help);
    let mut rows: Vec<(String, String)> = Vec::new();
    for opt in &cmd.opts {
        rows.push((opt.help_term(), opt.help_text()));
    }
    rows.push((
        "-h, --help".to_string(),
        "Show this message and exit.".to_string(),
    ));
    formatter.section("Options", |f| f.write_dl(&rows));
    formatter.finish()
}

/// Render the top level `--help` page.
pub fn group_help(commands: &[Cmd]) -> String {
    let mut formatter = Formatter::new();
    formatter.write_usage(PROG, "[OPTIONS] COMMAND [ARGS]...");
    formatter.write_help_text("Commands for interacting with a SQLite database");
    formatter.section("Options", |f| {
        f.write_dl(&[
            (
                "--version".to_string(),
                "Show the version and exit.".to_string(),
            ),
            (
                "-h, --help".to_string(),
                "Show this message and exit.".to_string(),
            ),
        ])
    });

    let mut names: Vec<&str> = commands.iter().map(|c| c.name).collect();
    names.sort_unstable();
    let longest = names.iter().map(|n| n.chars().count()).max().unwrap_or(0);
    let limit = help::WIDTH as usize - 6 - longest;

    let mut rows: Vec<(String, String)> = Vec::new();
    for name in names {
        let cmd = commands.iter().find(|c| c.name == name).unwrap();
        let short = help::make_default_short_help(cmd.help, limit);
        // click_default_group marks the default command and moves it first.
        if name == "query" {
            rows.insert(0, (format!("{}*", name), short));
        } else {
            rows.push((name.to_string(), short));
        }
    }
    formatter.section("Commands", |f| f.write_dl(&rows));
    formatter.finish()
}
