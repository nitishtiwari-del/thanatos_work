//! Declarative description of the command line interface, plus the help page
//! renderer.
//!
//! The layout produced here follows Click's `HelpFormatter`: an 80 column
//! terminal gives a formatting width of 78, option descriptions live in a
//! second column whose width is derived from the longest option string, and
//! help text is re-wrapped paragraph by paragraph.

use crate::pywrap::{cleandoc, wrap_text, wrap_text_paragraphs};

/// Click's formatter width for an 80 column terminal (`min(80, 80) - 2`).
pub const WIDTH: usize = 78;

/// A set of allowed values for an option or argument.
#[derive(Clone, Copy)]
pub struct Choices {
    /// The values handed to the command implementation.
    pub values: &'static [&'static str],
    /// `click.Choice(case_sensitive=False)`: match and display case-folded.
    pub case_insensitive: bool,
}

impl Choices {
    /// The normalised spellings Click displays and matches against.
    pub fn normalized(&self) -> Vec<String> {
        self.values
            .iter()
            .map(|v| {
                if self.case_insensitive {
                    v.to_lowercase()
                } else {
                    v.to_string()
                }
            })
            .collect()
    }

    /// Resolve `input` to the original choice value.
    pub fn resolve(&self, input: &str) -> Option<&'static str> {
        let needle = if self.case_insensitive {
            input.to_lowercase()
        } else {
            input.to_string()
        };
        self.normalized()
            .iter()
            .position(|n| *n == needle)
            .map(|i| self.values[i])
    }

    /// The `'a', 'b'` list used in Click's invalid-choice message.
    pub fn quoted_list(&self) -> String {
        self.normalized()
            .iter()
            .map(|c| format!("'{}'", c))
            .collect::<Vec<_>>()
            .join(", ")
    }
}

/// The type of value an option or argument accepts.
#[derive(Clone, Copy, PartialEq)]
pub enum ValueKind {
    Text,
    Integer,
    /// `click.Path`; `exists` adds an existence check.
    Path { exists: bool },
    /// `click.File("rb")`, which opens the file while parsing arguments.
    File,
}

#[derive(Clone, Copy)]
pub struct OptSpec {
    /// Key used to look the value up after parsing.
    pub name: &'static str,
    /// Option strings as declared, in declaration order.
    pub opts: &'static [&'static str],
    pub help: &'static str,
    /// Number of values consumed: 0 for a flag, 1, 2 or 3 for a tuple.
    pub nargs: usize,
    /// Metavar shown in the help page; empty for flags.
    pub metavar: &'static str,
    pub multiple: bool,
    pub required: bool,
    /// Rendered `[...]` suffix for the help text, e.g. `default: 4326`.
    pub extra: Option<&'static str>,
    /// Allowed values, applied to the last of the `nargs` values.
    pub choices: Option<Choices>,
    pub kind: ValueKind,
    /// Environment variable consulted when the option is absent.
    pub envvar: Option<&'static str>,
}

/// A convenience constructor for a single-value `TEXT` option.
pub const fn opt(name: &'static str, opts: &'static [&'static str], help: &'static str) -> OptSpec {
    OptSpec {
        name,
        opts,
        help,
        nargs: 1,
        metavar: "TEXT",
        multiple: false,
        required: false,
        extra: None,
        choices: None,
        kind: ValueKind::Text,
        envvar: None,
    }
}

/// A convenience constructor for a boolean flag.
pub const fn flag(
    name: &'static str,
    opts: &'static [&'static str],
    help: &'static str,
) -> OptSpec {
    OptSpec {
        nargs: 0,
        metavar: "",
        ..opt(name, opts, help)
    }
}

#[derive(Clone, Copy)]
pub struct ArgSpec {
    pub name: &'static str,
    /// Metavar used in the usage line and in error messages.
    pub metavar: &'static str,
    /// 1 for a single value, -1 for "all remaining".
    pub nargs: i32,
    pub required: bool,
    pub choices: Option<Choices>,
    pub kind: ValueKind,
}

/// A convenience constructor for a single required text argument.
pub const fn arg(name: &'static str, metavar: &'static str) -> ArgSpec {
    ArgSpec {
        name,
        metavar,
        nargs: 1,
        required: true,
        choices: None,
        kind: ValueKind::Text,
    }
}

pub struct CommandSpec {
    pub name: &'static str,
    /// The command's docstring, formatted as in the Python source.
    pub help: &'static str,
    /// Short help for the command list; `None` derives it from `help`.
    pub short_help: Option<&'static str>,
    pub args: &'static [ArgSpec],
    pub options: &'static [OptSpec],
}

/// The implicit `-h, --help` option every command has.
pub const HELP_OPTION: OptSpec = flag("help", &["-h", "--help"], "Show this message and exit.");

/// The group's `--version` option.
pub const VERSION_OPTION: OptSpec = flag("version", &["--version"], "Show the version and exit.");

impl CommandSpec {
    /// Click's `Command.get_params`: declared parameters then `--help`.
    pub fn help_records(&self) -> Vec<(String, String)> {
        let mut rows: Vec<(String, String)> = Vec::new();
        for o in self.options {
            rows.push(help_record(o));
        }
        rows.push(help_record(&HELP_OPTION));
        rows
    }

    fn usage_args(&self) -> String {
        let mut pieces: Vec<String> = vec!["[OPTIONS]".to_string()];
        for a in self.args {
            pieces.push(a.metavar.to_string());
        }
        pieces.join(" ")
    }

    /// The `Usage: ...` line(s), without a trailing newline.
    pub fn usage(&self, prog: &str) -> String {
        let text = write_usage(prog, &self.usage_args());
        text.trim_end_matches('\n').to_string()
    }

    /// The full help page, as written to standard output.
    pub fn help_page(&self, prog: &str) -> String {
        let mut out = write_usage(prog, &self.usage_args());
        let text = cleandoc(self.help);
        // Click truncates help text at a form feed.
        let text = text.split('\u{c}').next().unwrap_or("").to_string();
        if !text.is_empty() {
            out.push('\n');
            out.push_str(&wrap_text_paragraphs(&text, WIDTH, "  ", "  "));
            out.push('\n');
        }
        out.push('\n');
        out.push_str("Options:\n");
        out.push_str(&write_dl(&self.help_records(), 2));
        out
    }

    /// The short help used in the group's command list.
    pub fn short_help(&self, limit: usize) -> String {
        match self.short_help {
            Some(s) => cleandoc(s).trim().to_string(),
            None => make_default_short_help(&cleandoc(self.help), limit),
        }
    }
}

/// Click's `Option.get_help_record`.
fn help_record(o: &OptSpec) -> (String, String) {
    // `join_options` sorts by prefix length, so short options come first.
    let mut sorted: Vec<&str> = o.opts.to_vec();
    sorted.sort_by_key(|s| if s.starts_with("--") { 2 } else { 1 });
    let mut first = sorted.join(", ");
    if o.nargs > 0 {
        first.push(' ');
        first.push_str(o.metavar);
    }
    let mut help = o.help.to_string();
    let mut extras: Vec<String> = Vec::new();
    if let Some(extra) = o.extra {
        extras.push(extra.to_string());
    }
    if o.required {
        extras.push("required".to_string());
    }
    if !extras.is_empty() {
        let joined = extras.join("; ");
        help = if help.is_empty() {
            format!("[{}]", joined)
        } else {
            format!("{}  [{}]", help, joined)
        };
    }
    (first, help)
}

/// Click's `HelpFormatter.write_usage` with `current_indent == 0`.
fn write_usage(prog: &str, args: &str) -> String {
    let prefix = "Usage: ";
    let usage_prefix = format!("{}{} ", prefix, prog);
    let mut out = String::new();
    if WIDTH >= usage_prefix.chars().count() + 20 {
        let indent = " ".repeat(usage_prefix.chars().count());
        out.push_str(&wrap_text(args, WIDTH, &usage_prefix, &indent));
    } else {
        out.push_str(&usage_prefix);
        out.push('\n');
        let indent = " ".repeat(prefix.chars().count() + 4);
        out.push_str(&wrap_text(args, WIDTH, &indent, &indent));
    }
    out.push('\n');
    out
}

/// Click's `HelpFormatter.write_dl` with `col_max=30` and `col_spacing=2`.
pub fn write_dl(rows: &[(String, String)], current_indent: usize) -> String {
    let col_spacing = 2usize;
    let width0 = rows
        .iter()
        .map(|(a, _)| a.chars().count())
        .max()
        .unwrap_or(0);
    let first_col = width0.min(30) + col_spacing;
    let mut out = String::new();
    for (first, second) in rows {
        out.push_str(&" ".repeat(current_indent));
        out.push_str(first);
        if second.is_empty() {
            out.push('\n');
            continue;
        }
        let first_len = first.chars().count();
        if first_len <= first_col - col_spacing {
            out.push_str(&" ".repeat(first_col - first_len));
        } else {
            out.push('\n');
            out.push_str(&" ".repeat(first_col + current_indent));
        }
        let text_width = (WIDTH.saturating_sub(first_col + 2)).max(10);
        let wrapped = wrap_text_paragraphs(second, text_width, "", "");
        let lines: Vec<&str> = if wrapped.is_empty() {
            Vec::new()
        } else {
            wrapped.split('\n').collect()
        };
        if lines.is_empty() {
            out.push('\n');
        } else {
            out.push_str(lines[0]);
            out.push('\n');
            for line in &lines[1..] {
                out.push_str(&" ".repeat(first_col + current_indent));
                out.push_str(line);
                out.push('\n');
            }
        }
    }
    out
}

/// Click's `make_default_short_help`.
pub fn make_default_short_help(help: &str, max_length: usize) -> String {
    let help = match help.find("\n\n") {
        Some(i) => &help[..i],
        None => help,
    };
    let mut words: Vec<&str> = help.split_whitespace().collect();
    if words.is_empty() {
        return String::new();
    }
    if words[0] == "\u{8}" {
        words.remove(0);
        if words.is_empty() {
            return String::new();
        }
    }
    let mut total_length = 0usize;
    let last_index = words.len() - 1;
    let mut stopped_at: Option<usize> = None;
    for (i, word) in words.iter().enumerate() {
        total_length += word.chars().count() + usize::from(i > 0);
        if total_length > max_length {
            stopped_at = Some(i);
            break;
        }
        if word.ends_with('.') {
            // A sentence ended, so truncate without an ellipsis.
            return words[..i + 1].join(" ");
        }
        if total_length == max_length && i != last_index {
            stopped_at = Some(i);
            break;
        }
    }
    let mut i = match stopped_at {
        Some(i) => i,
        None => return words.join(" "),
    };
    // Account for the ellipsis, then drop words until it fits.
    total_length += 3;
    while i > 0 {
        total_length -= words[i].chars().count() + usize::from(i > 0);
        if total_length <= max_length {
            break;
        }
        i -= 1;
    }
    format!("{}...", words[..i].join(" "))
}

/// Render the top-level group's help page.
pub fn group_help_page(prog: &str, commands: &[&CommandSpec], default_cmd: &str) -> String {
    let mut out = write_usage(prog, "[OPTIONS] COMMAND [ARGS]...");
    out.push('\n');
    out.push_str(&wrap_text_paragraphs(
        "Commands for interacting with a SQLite database",
        WIDTH,
        "  ",
        "  ",
    ));
    out.push('\n');
    out.push('\n');
    out.push_str("Options:\n");
    let option_rows = vec![help_record(&VERSION_OPTION), help_record(&HELP_OPTION)];
    out.push_str(&write_dl(&option_rows, 2));
    out.push('\n');
    out.push_str("Commands:\n");
    let longest = commands
        .iter()
        .map(|c| c.name.chars().count())
        .max()
        .unwrap_or(0);
    let limit = WIDTH - 6 - longest;
    // `DefaultCommandFormatter` moves the default command to the front of the
    // list and marks it with an asterisk.
    let mut rows: Vec<(String, String)> = Vec::new();
    for c in commands {
        let short = c.short_help(limit);
        if c.name == default_cmd {
            rows.insert(0, (format!("{}*", c.name), short));
        } else {
            rows.push((c.name.to_string(), short));
        }
    }
    out.push_str(&write_dl(&rows, 2));
    out
}

/// Click's `UsageError.show` output for a command.
pub fn usage_error_text(usage: &str, prog: &str, message: &str) -> String {
    format!(
        "{}\nTry '{} --help' for help.\n\nError: {}\n",
        usage, prog, message
    )
}
