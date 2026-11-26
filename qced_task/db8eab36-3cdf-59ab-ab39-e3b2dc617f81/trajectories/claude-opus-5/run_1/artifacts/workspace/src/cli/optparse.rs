//! The part of Python's `optparse` the command line uses.
//!
//! Option parsing, the error messages and the help layout all have to match,
//! so this is a port of `OptionParser` and `IndentedHelpFormatter` restricted
//! to the actions `markdown.__main__` uses.

use super::textwrap;

/// The program name the original reports.
///
/// `python -m markdown` runs the package's `__main__` module, so `optparse`
/// takes the base name of that file as `%prog`.
const PROG: &str = "__main__.py";

/// Default width `optparse` formats help at when `COLUMNS` is not set.
const DEFAULT_WIDTH: usize = 80;
/// `HelpFormatter.indent_increment`.
const INDENT_INCREMENT: usize = 2;
/// `HelpFormatter.max_help_position`.
const MAX_HELP_POSITION: usize = 24;

/// What an option does with its value.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Action {
    Store,
    StoreFalse,
    StoreConst(i32),
    Append,
    Help,
    Version,
}

/// One command line option.
#[derive(Clone, Debug)]
pub struct OptionSpec {
    short: Vec<String>,
    long: Vec<String>,
    dest: String,
    metavar: Option<String>,
    help: String,
    action: Action,
}

impl OptionSpec {
    fn new(
        names: &[&str],
        dest: &str,
        action: Action,
        metavar: Option<&str>,
        help: &str,
    ) -> OptionSpec {
        let pick = |long: bool| -> Vec<String> {
            names
                .iter()
                .filter(|n| n.starts_with("--") == long)
                .map(|n| (*n).to_string())
                .collect()
        };
        OptionSpec {
            short: pick(false),
            long: pick(true),
            dest: dest.to_string(),
            metavar: metavar.map(str::to_string),
            help: help.to_string(),
            action,
        }
    }

    /// An option which stores the value that follows it.
    pub fn value(names: &[&str], dest: &str, metavar: &str, help: &str) -> OptionSpec {
        OptionSpec::new(names, dest, Action::Store, Some(metavar), help)
    }

    /// An option which appends the value that follows it to a list.
    pub fn append(names: &[&str], dest: &str, metavar: &str, help: &str) -> OptionSpec {
        OptionSpec::new(names, dest, Action::Append, Some(metavar), help)
    }

    /// An option which takes no value.
    pub fn flag(names: &[&str], dest: &str, action: Action, help: &str) -> OptionSpec {
        OptionSpec::new(names, dest, action, None, help)
    }

    fn takes_value(&self) -> bool {
        matches!(self.action, Action::Store | Action::Append)
    }

    /// `HelpFormatter.format_option_strings`.
    fn option_strings(&self) -> String {
        let mut opts: Vec<String> = Vec::new();
        if self.takes_value() {
            let metavar = self
                .metavar
                .clone()
                .unwrap_or_else(|| self.dest.to_uppercase());
            opts.extend(self.short.iter().map(|o| format!("{o} {metavar}")));
            opts.extend(self.long.iter().map(|o| format!("{o}={metavar}")));
        } else {
            opts.extend(self.short.iter().cloned());
            opts.extend(self.long.iter().cloned());
        }
        opts.join(", ")
    }
}

/// The values the parser collected.
#[derive(Clone, Debug, Default)]
pub struct Values {
    strings: Vec<(String, String)>,
    lists: Vec<(String, Vec<String>)>,
    ints: Vec<(String, i32)>,
    /// The arguments that are not options.
    pub positional: Vec<String>,
}

impl Values {
    /// A string valued option.
    pub fn get(&self, dest: &str) -> Option<String> {
        self.strings
            .iter()
            .find(|(d, _)| d == dest)
            .map(|(_, v)| v.clone())
    }

    /// An option that appends.
    pub fn get_list(&self, dest: &str) -> Vec<String> {
        self.lists
            .iter()
            .find(|(d, _)| d == dest)
            .map(|(_, v)| v.clone())
            .unwrap_or_default()
    }

    /// An option that stores a constant.
    pub fn get_int(&self, dest: &str) -> Option<i32> {
        self.ints.iter().find(|(d, _)| d == dest).map(|(_, v)| *v)
    }
}

/// The result of parsing a command line.
pub enum ParseOutcome {
    Values(Values),
    Help(String),
    Version(String),
    Error(String),
}

/// A parser for a fixed set of options.
pub struct OptionParser {
    usage: String,
    description: String,
    epilog: String,
    version: String,
    options: Vec<OptionSpec>,
    append_dests: Vec<String>,
}

impl OptionParser {
    /// Create a parser with the standard `--version` and `--help` options.
    pub fn new(usage: &str, description: &str, epilog: &str, version: &str) -> OptionParser {
        let mut parser = OptionParser {
            usage: usage.to_string(),
            description: description.to_string(),
            epilog: epilog.to_string(),
            version: version.to_string(),
            options: Vec::new(),
            append_dests: Vec::new(),
        };
        // `_populate_option_list` adds the version option before the help one.
        parser.add(OptionSpec::flag(
            &["--version"],
            "version",
            Action::Version,
            "show program's version number and exit",
        ));
        parser.add(OptionSpec::flag(
            &["-h", "--help"],
            "help",
            Action::Help,
            "show this help message and exit",
        ));
        parser
    }

    /// Add an option.
    pub fn add(&mut self, option: OptionSpec) {
        if option.action == Action::Append {
            // An appending option starts out as an empty list rather than
            // unset, which is what `markdown.__main__` relies on.
            self.append_dests.push(option.dest.clone());
        }
        self.options.push(option);
    }

    fn long_options(&self) -> Vec<(String, &OptionSpec)> {
        let mut out = Vec::new();
        for option in &self.options {
            for name in &option.long {
                out.push((name.clone(), option));
            }
        }
        out
    }

    fn short_option(&self, name: &str) -> Option<&OptionSpec> {
        self.options
            .iter()
            .find(|o| o.short.iter().any(|s| s == name))
    }

    /// `OptionParser.format_usage`.
    fn format_usage(&self) -> String {
        format!("Usage: {}\n", self.usage.replace("%prog", PROG))
    }

    fn error(&self, message: &str) -> ParseOutcome {
        ParseOutcome::Error(format!(
            "{}\n{PROG}: error: {message}\n",
            self.format_usage()
        ))
    }

    /// Parse the arguments.
    pub fn parse(&self, args: &[String]) -> ParseOutcome {
        let mut values = Values::default();
        for dest in &self.append_dests {
            values.lists.push((dest.clone(), Vec::new()));
        }
        let mut rargs: Vec<String> = args.to_vec();

        while !rargs.is_empty() {
            let arg = rargs[0].clone();
            if arg == "--" {
                rargs.remove(0);
                values.positional.append(&mut rargs);
                break;
            }
            if arg.starts_with("--") {
                match self.process_long_opt(&mut rargs, &mut values) {
                    Ok(Some(outcome)) => return outcome,
                    Ok(None) => {}
                    Err(outcome) => return outcome,
                }
            } else if arg.starts_with('-') && arg.chars().count() > 1 {
                match self.process_short_opts(&mut rargs, &mut values) {
                    Ok(Some(outcome)) => return outcome,
                    Ok(None) => {}
                    Err(outcome) => return outcome,
                }
            } else {
                // `allow_interspersed_args` is on by default.
                values.positional.push(rargs.remove(0));
            }
        }
        ParseOutcome::Values(values)
    }

    /// Resolve a possibly abbreviated long option name.
    fn match_long_opt(&self, name: &str) -> Result<&OptionSpec, ParseOutcome> {
        let long = self.long_options();
        if let Some((_, option)) = long.iter().find(|(n, _)| n == name) {
            return Ok(option);
        }
        let mut possibilities: Vec<&String> = long
            .iter()
            .filter(|(n, _)| n.starts_with(name))
            .map(|(n, _)| n)
            .collect();
        match possibilities.len() {
            1 => Ok(long
                .iter()
                .find(|(n, _)| n == possibilities[0])
                .expect("just found")
                .1),
            0 => Err(self.error(&format!("no such option: {name}"))),
            _ => {
                possibilities.sort();
                let names: Vec<String> = possibilities.iter().map(|n| (*n).clone()).collect();
                Err(self.error(&format!("ambiguous option: {name} ({}?)", names.join(", "))))
            }
        }
    }

    fn process_long_opt(
        &self,
        rargs: &mut Vec<String>,
        values: &mut Values,
    ) -> Result<Option<ParseOutcome>, ParseOutcome> {
        let arg = rargs.remove(0);
        let (name, had_explicit_value) = match arg.split_once('=') {
            Some((name, value)) => {
                rargs.insert(0, value.to_string());
                (name.to_string(), true)
            }
            None => (arg, false),
        };
        let option = self.match_long_opt(&name)?;
        let value = if option.takes_value() {
            if rargs.is_empty() {
                return Err(self.error(&format!("{name} option requires 1 argument")));
            }
            Some(rargs.remove(0))
        } else if had_explicit_value {
            return Err(self.error(&format!("{name} option does not take a value")));
        } else {
            None
        };
        Ok(self.process(option, value, values))
    }

    fn process_short_opts(
        &self,
        rargs: &mut Vec<String>,
        values: &mut Values,
    ) -> Result<Option<ParseOutcome>, ParseOutcome> {
        let arg = rargs.remove(0);
        let chars: Vec<char> = arg.chars().collect();
        let mut i = 1usize;
        for ch in &chars[1..] {
            let name = format!("-{ch}");
            i += 1;
            let Some(option) = self.short_option(&name) else {
                return Err(self.error(&format!("no such option: {name}")));
            };
            let mut stop = false;
            let value = if option.takes_value() {
                if i < chars.len() {
                    rargs.insert(0, chars[i..].iter().collect());
                    stop = true;
                }
                if rargs.is_empty() {
                    return Err(self.error(&format!("{name} option requires 1 argument")));
                }
                Some(rargs.remove(0))
            } else {
                None
            };
            if let Some(outcome) = self.process(option, value, values) {
                return Ok(Some(outcome));
            }
            if stop {
                break;
            }
        }
        Ok(None)
    }

    fn process(
        &self,
        option: &OptionSpec,
        value: Option<String>,
        values: &mut Values,
    ) -> Option<ParseOutcome> {
        match &option.action {
            Action::Store => {
                let value = value.unwrap_or_default();
                match values.strings.iter_mut().find(|(d, _)| *d == option.dest) {
                    Some(slot) => slot.1 = value,
                    None => values.strings.push((option.dest.clone(), value)),
                }
            }
            Action::Append => {
                let value = value.unwrap_or_default();
                match values.lists.iter_mut().find(|(d, _)| *d == option.dest) {
                    Some(slot) => slot.1.push(value),
                    None => values.lists.push((option.dest.clone(), vec![value])),
                }
            }
            Action::StoreFalse => {
                // `-n` sets `lazy_ol` to `False`, which the parser ignores.
                values.ints.retain(|(d, _)| *d != option.dest);
                values.ints.push((option.dest.clone(), 0));
            }
            Action::StoreConst(constant) => {
                values.ints.retain(|(d, _)| *d != option.dest);
                values.ints.push((option.dest.clone(), *constant));
            }
            Action::Help => return Some(ParseOutcome::Help(self.format_help())),
            Action::Version => {
                return Some(ParseOutcome::Version(format!("{PROG} {}\n", self.version)))
            }
        }
        None
    }

    // ------------------------------------------------------------ help

    fn width(&self) -> usize {
        let columns = std::env::var("COLUMNS")
            .ok()
            .and_then(|v| v.parse::<usize>().ok())
            .unwrap_or(DEFAULT_WIDTH);
        columns.saturating_sub(2)
    }

    /// `OptionParser.format_help`.
    pub fn format_help(&self) -> String {
        let width = self.width();
        let mut result = String::new();
        result.push_str(&self.format_usage());
        result.push('\n');
        result.push_str(&textwrap::fill(&self.description, width.max(11)));
        result.push_str("\n\n");
        result.push_str(&self.format_option_help(width));
        result.push('\n');
        result.push_str(&textwrap::fill(&self.epilog, width.max(11)));
        result.push('\n');
        result
    }

    /// `OptionParser.format_option_help`.
    fn format_option_help(&self, width: usize) -> String {
        // `store_option_strings` measures every option at one indent level.
        let strings: Vec<String> = self.options.iter().map(|o| o.option_strings()).collect();
        let max_len = strings
            .iter()
            .map(|s| s.chars().count() + INDENT_INCREMENT)
            .max()
            .unwrap_or(0);
        let help_position = (max_len + 2).min(MAX_HELP_POSITION);
        let help_width = width.saturating_sub(help_position).max(11);

        let mut out = String::from("Options:\n");
        let current_indent = INDENT_INCREMENT;
        let opt_width = help_position - current_indent - 2;
        for (option, opts) in self.options.iter().zip(&strings) {
            // An option list too wide for the help column goes on its own
            // line and the help text starts indented on the next one.
            let indent_first = if opts.chars().count() > opt_width {
                out.push_str(&" ".repeat(current_indent));
                out.push_str(opts);
                out.push('\n');
                help_position
            } else {
                out.push_str(&" ".repeat(current_indent));
                out.push_str(opts);
                out.push_str(&" ".repeat(opt_width - opts.chars().count()));
                out.push_str("  ");
                0
            };
            let help_lines = textwrap::wrap(&option.help, help_width);
            for (i, line) in help_lines.iter().enumerate() {
                let indent = if i == 0 { indent_first } else { help_position };
                out.push_str(&" ".repeat(indent));
                out.push_str(line);
                out.push('\n');
            }
        }
        out
    }
}
