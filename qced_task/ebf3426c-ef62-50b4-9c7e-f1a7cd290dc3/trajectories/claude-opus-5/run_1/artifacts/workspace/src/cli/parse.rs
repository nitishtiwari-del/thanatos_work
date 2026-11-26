//! Port of Click's option parser and parameter processing, including the
//! error messages it produces.

use std::collections::HashMap;
use std::collections::VecDeque;

use super::spec::{Arg, Cmd, Opt, Ty};
use super::Error;
use crate::pytext::{get_close_matches, py_repr};

/// Where a `click.File("rb")` argument points.
#[derive(Clone, Debug, PartialEq)]
pub enum FileArg {
    Stdin,
    Path(String),
}

#[derive(Default)]
pub struct Matches {
    opts: HashMap<String, Vec<Vec<String>>>,
    args: HashMap<String, Vec<String>>,
    defaults: HashMap<String, String>,
    file: Option<FileArg>,
    /// True when `--help` was given.
    pub help: bool,
    pub version: bool,
}

impl Matches {
    pub fn flag(&self, name: &str) -> bool {
        self.opts.contains_key(name)
    }

    pub fn opt(&self, name: &str) -> Option<&str> {
        self.opts
            .get(name)
            .and_then(|v| v.last())
            .and_then(|t| t.first())
            .map(|s| s.as_str())
            .or_else(|| self.defaults.get(name).map(|s| s.as_str()))
    }

    pub fn opt_int(&self, name: &str) -> Option<i64> {
        self.opt(name).map(|v| parse_int(v).unwrap_or_default())
    }

    /// All values of a `multiple=True` option.
    pub fn multi(&self, name: &str) -> Vec<String> {
        match self.opts.get(name) {
            None => Vec::new(),
            Some(values) => values.iter().filter_map(|t| t.first().cloned()).collect(),
        }
    }

    /// All values of a `multiple=True` option with a tuple type.
    pub fn multi_tuple(&self, name: &str) -> Vec<Vec<String>> {
        self.opts.get(name).cloned().unwrap_or_default()
    }

    pub fn arg(&self, name: &str) -> &str {
        self.args
            .get(name)
            .and_then(|v| v.first())
            .map(|s| s.as_str())
            .unwrap_or("")
    }

    pub fn arg_opt(&self, name: &str) -> Option<&str> {
        self.args
            .get(name)
            .and_then(|v| v.first())
            .map(|s| s.as_str())
    }

    pub fn args(&self, name: &str) -> Vec<String> {
        self.args.get(name).cloned().unwrap_or_default()
    }

    pub fn file(&self) -> FileArg {
        self.file.clone().unwrap_or(FileArg::Stdin)
    }
}

fn parse_int(value: &str) -> Option<i64> {
    let trimmed = value.trim();
    let cleaned: String = trimmed.chars().filter(|c| *c != '_').collect();
    cleaned.parse::<i64>().ok()
}

fn is_short(decl: &str) -> bool {
    decl.len() == 2 && decl.starts_with('-') && !decl.starts_with("--")
}

struct Parser<'a> {
    cmd: &'a Cmd,
    ignore_unknown: bool,
    allow_interspersed: bool,
}

/// Result of the raw parsing stage: option occurrences in command line order
/// plus the leftover positional words.
struct RawParse<'a> {
    opts: Vec<(&'a Opt, Vec<String>)>,
    positional: Vec<String>,
}

/// Failure of a single option match: an unknown option is retried as a group
/// of short options, anything else is final.
enum MatchError {
    NoSuchOption(Error),
    Other(Error),
}

/// Every command gets `-h, --help` added by Click's context settings.
pub const HELP_OPT: Opt = Opt {
    decls: &["-h", "--help"],
    name: "help",
    help: "Show this message and exit.",
    ty: Ty::Text,
    is_flag: true,
    required: false,
    default: None,
    show_default: false,
    envvar: None,
};

impl<'a> Parser<'a> {
    fn long_opts(&self) -> Vec<(&'a str, &'a Opt)> {
        let mut out = Vec::new();
        for opt in self.cmd.opts.iter().chain(std::iter::once(&HELP_OPT)) {
            for decl in opt.decls {
                if !is_short(decl) {
                    out.push((*decl, opt));
                }
            }
        }
        out
    }

    fn short_opts(&self) -> Vec<(&'a str, &'a Opt)> {
        let mut out = Vec::new();
        for opt in self.cmd.opts.iter().chain(std::iter::once(&HELP_OPT)) {
            for decl in opt.decls {
                if is_short(decl) {
                    out.push((*decl, opt));
                }
            }
        }
        out
    }

    fn usage_error(&self, message: String) -> Error {
        Error::usage(self.cmd, message)
    }

    fn no_such_option(&self, name: &str) -> Error {
        let possibilities: Vec<String> = self
            .long_opts()
            .iter()
            .map(|(decl, _)| decl.to_string())
            .collect();
        let matches = get_close_matches(name, &possibilities);
        let mut message = format!("No such option {}.", py_repr(name));
        if !matches.is_empty() {
            let mut sorted = matches.clone();
            sorted.sort();
            let joined = sorted
                .iter()
                .map(|p| py_repr(p))
                .collect::<Vec<_>>()
                .join(", ");
            if sorted.len() == 1 {
                message.push_str(&format!(" Did you mean {}?", joined));
            } else {
                message.push_str(&format!(" (Did you mean one of: {}?)", joined));
            }
        }
        self.usage_error(message)
    }

    fn get_value_from_state(
        &self,
        option_name: &str,
        opt: &Opt,
        rargs: &mut VecDeque<String>,
    ) -> Result<Vec<String>, Error> {
        let nargs = opt.ty.nargs();
        if rargs.len() < nargs {
            // BadOptionUsage is raised without a context, so no usage line.
            let message = if nargs == 1 {
                format!("Option {} requires an argument.", py_repr(option_name))
            } else {
                format!(
                    "Option {} requires {} arguments.",
                    py_repr(option_name),
                    nargs
                )
            };
            return Err(Error::Exception {
                message,
                exit_code: 2,
            });
        }
        let mut values = Vec::with_capacity(nargs);
        for _ in 0..nargs {
            values.push(rargs.pop_front().unwrap());
        }
        Ok(values)
    }

    fn match_long_opt(
        &self,
        name: &str,
        explicit_value: Option<String>,
        rargs: &mut VecDeque<String>,
        out: &mut Vec<(&'a Opt, Vec<String>)>,
    ) -> Result<(), MatchError> {
        let opt = match self.long_opts().into_iter().find(|(decl, _)| *decl == name) {
            Some((_, opt)) => opt,
            None => return Err(MatchError::NoSuchOption(self.no_such_option(name))),
        };
        if !opt.is_flag {
            if let Some(value) = explicit_value {
                rargs.push_front(value);
            }
            let values = self
                .get_value_from_state(name, opt, rargs)
                .map_err(MatchError::Other)?;
            out.push((opt, values));
        } else if explicit_value.is_some() {
            return Err(MatchError::Other(Error::Exception {
                message: format!("Option {} does not take a value.", py_repr(name)),
                exit_code: 2,
            }));
        } else {
            out.push((opt, Vec::new()));
        }
        Ok(())
    }

    fn match_short_opt(
        &self,
        arg: &str,
        rargs: &mut VecDeque<String>,
        largs: &mut Vec<String>,
        out: &mut Vec<(&'a Opt, Vec<String>)>,
    ) -> Result<(), Error> {
        let chars: Vec<char> = arg.chars().collect();
        let prefix = chars[0];
        let mut unknown: Vec<char> = Vec::new();
        let mut i = 1;
        for ch in &chars[1..] {
            let name = format!("{}{}", prefix, ch);
            i += 1;
            let found = self
                .short_opts()
                .into_iter()
                .find(|(decl, _)| *decl == name)
                .map(|(_, opt)| opt);
            let opt = match found {
                Some(opt) => opt,
                None => {
                    if self.ignore_unknown {
                        unknown.push(*ch);
                        continue;
                    }
                    return Err(self.usage_error(format!("No such option {}.", py_repr(&name))));
                }
            };
            let mut stop = false;
            if !opt.is_flag {
                if i < chars.len() {
                    let rest: String = chars[i..].iter().collect();
                    rargs.push_front(rest);
                    stop = true;
                }
                let values = self.get_value_from_state(&name, opt, rargs)?;
                out.push((opt, values));
            } else {
                out.push((opt, Vec::new()));
            }
            if stop {
                break;
            }
        }
        if self.ignore_unknown && !unknown.is_empty() {
            largs.push(format!("{}{}", prefix, unknown.iter().collect::<String>()));
        }
        Ok(())
    }

    fn process_opts(
        &self,
        arg: &str,
        rargs: &mut VecDeque<String>,
        largs: &mut Vec<String>,
        out: &mut Vec<(&'a Opt, Vec<String>)>,
    ) -> Result<(), Error> {
        let (long_opt, explicit_value) = match arg.find('=') {
            Some(pos) => (&arg[..pos], Some(arg[pos + 1..].to_string())),
            None => (arg, None),
        };
        match self.match_long_opt(long_opt, explicit_value, rargs, out) {
            Ok(()) => Ok(()),
            Err(MatchError::Other(err)) => Err(err),
            Err(MatchError::NoSuchOption(err)) => {
                // Only retry as a group of short options when the prefix is a
                // single dash.
                if !arg.starts_with("--") {
                    return self.match_short_opt(arg, rargs, largs, out);
                }
                if !self.ignore_unknown {
                    return Err(err);
                }
                largs.push(arg.to_string());
                Ok(())
            }
        }
    }

    fn raw_parse(&self, argv: &[String]) -> Result<RawParse<'a>, Error> {
        let mut rargs: VecDeque<String> = argv.iter().cloned().collect();
        let mut largs: Vec<String> = Vec::new();
        let mut opts: Vec<(&'a Opt, Vec<String>)> = Vec::new();

        while let Some(arg) = rargs.pop_front() {
            if arg == "--" {
                break;
            } else if arg.starts_with('-') && arg.chars().count() > 1 {
                self.process_opts(&arg, &mut rargs, &mut largs, &mut opts)?;
            } else if self.allow_interspersed {
                largs.push(arg);
            } else {
                rargs.push_front(arg);
                break;
            }
        }
        largs.extend(rargs);
        Ok(RawParse {
            opts,
            positional: largs,
        })
    }
}

/// Port of `click.parser._unpack_args`.
fn unpack_args(args: Vec<String>, nargs_spec: &[i32]) -> (Vec<Vec<String>>, Vec<String>) {
    let mut args: VecDeque<String> = args.into();
    let mut spec: VecDeque<i32> = nargs_spec.iter().copied().collect();
    let mut rv: Vec<Vec<String>> = Vec::new();
    let mut spos: Option<usize> = None;

    while let Some(nargs) = if spos.is_none() {
        spec.pop_front()
    } else {
        spec.pop_back()
    } {
        if nargs >= 1 {
            let mut values = Vec::new();
            for _ in 0..nargs {
                let value = if spos.is_none() {
                    args.pop_front()
                } else {
                    args.pop_back()
                };
                if let Some(value) = value {
                    values.push(value);
                }
            }
            if spos.is_some() {
                values.reverse();
            }
            rv.push(values);
        } else {
            spos = Some(rv.len());
            rv.push(Vec::new());
        }
    }

    if let Some(spos) = spos {
        rv[spos] = args.drain(..).collect();
        let tail: Vec<Vec<String>> = rv.split_off(spos + 1).into_iter().rev().collect();
        rv.extend(tail);
    }

    (rv, args.into_iter().collect())
}

fn convert_value(
    cmd: &Cmd,
    hint: &str,
    ty: &Ty,
    value: &str,
    matches: &mut Matches,
) -> Result<String, Error> {
    match ty {
        Ty::Text => Ok(value.to_string()),
        Ty::Int => match parse_int(value) {
            Some(v) => Ok(v.to_string()),
            None => Err(Error::usage(
                cmd,
                format!(
                    "Invalid value for {}: {} is not a valid integer.",
                    hint,
                    py_repr(value)
                ),
            )),
        },
        Ty::Choice {
            choices,
            case_sensitive,
        } => {
            let normalize = |s: &str| {
                if *case_sensitive {
                    s.to_string()
                } else {
                    s.to_lowercase()
                }
            };
            let normed = normalize(value);
            for choice in choices.iter() {
                if normalize(choice) == normed {
                    return Ok(choice.to_string());
                }
            }
            let joined = choices
                .iter()
                .map(|c| py_repr(&normalize(c)))
                .collect::<Vec<_>>()
                .join(", ");
            let message = if choices.len() == 1 {
                format!(
                    "Invalid value for {}: {} is not {}.",
                    hint,
                    py_repr(value),
                    joined
                )
            } else {
                format!(
                    "Invalid value for {}: {} is not one of {}.",
                    hint,
                    py_repr(value),
                    joined
                )
            };
            Err(Error::usage(cmd, message))
        }
        Ty::Path {
            exists,
            file_okay,
            dir_okay,
            allow_dash,
        } => {
            let is_dash = *file_okay && *allow_dash && value == "-";
            if !is_dash {
                let name = ty.name();
                let title = {
                    let mut chars = name.chars();
                    match chars.next() {
                        Some(first) => first.to_uppercase().collect::<String>() + chars.as_str(),
                        None => name.clone(),
                    }
                };
                match std::fs::metadata(value) {
                    Err(_) => {
                        if *exists {
                            return Err(Error::usage(
                                cmd,
                                format!(
                                    "Invalid value for {}: {} {} does not exist.",
                                    hint,
                                    title,
                                    py_repr(value)
                                ),
                            ));
                        }
                    }
                    Ok(meta) => {
                        if !*file_okay && meta.is_file() {
                            return Err(Error::usage(
                                cmd,
                                format!(
                                    "Invalid value for {}: {} {} is a file.",
                                    hint,
                                    title,
                                    py_repr(value)
                                ),
                            ));
                        }
                        if !*dir_okay && meta.is_dir() {
                            return Err(Error::usage(
                                cmd,
                                format!(
                                    "Invalid value for {}: {} {} is a directory.",
                                    hint,
                                    title,
                                    py_repr(value)
                                ),
                            ));
                        }
                    }
                }
            }
            Ok(value.to_string())
        }
        Ty::File => {
            if value == "-" {
                matches.file = Some(FileArg::Stdin);
            } else {
                // click.File opens the file during conversion, so a failure is
                // reported as a usage error here.
                if std::fs::metadata(value).map(|m| m.is_dir()).unwrap_or(false) {
                    return Err(Error::usage(
                        cmd,
                        format!(
                            "Invalid value for {}: {}: Is a directory",
                            hint,
                            py_repr(value)
                        ),
                    ));
                }
                if let Err(err) = std::fs::File::open(value) {
                    return Err(Error::usage(
                        cmd,
                        format!(
                            "Invalid value for {}: {}: {}",
                            hint,
                            py_repr(value),
                            strerror(&err)
                        ),
                    ));
                }
                matches.file = Some(FileArg::Path(value.to_string()));
            }
            Ok(value.to_string())
        }
        Ty::Tuple(_) => Ok(value.to_string()),
    }
}

/// Python's `OSError.strerror` for the errors `open()` can raise here.
fn strerror(err: &std::io::Error) -> String {
    match err.raw_os_error() {
        Some(libc_errno) => match libc_errno {
            2 => "No such file or directory".to_string(),
            13 => "Permission denied".to_string(),
            21 => "Is a directory".to_string(),
            _ => err.to_string(),
        },
        None => err.to_string(),
    }
}

fn convert_tuple(
    cmd: &Cmd,
    hint: &str,
    ty: &Ty,
    values: &[String],
    matches: &mut Matches,
) -> Result<Vec<String>, Error> {
    match ty {
        Ty::Tuple(parts) => {
            let mut out = Vec::new();
            for (part, value) in parts.iter().zip(values.iter()) {
                out.push(convert_value(cmd, hint, part, value, matches)?);
            }
            Ok(out)
        }
        _ => Ok(vec![convert_value(cmd, hint, ty, &values[0], matches)?]),
    }
}

pub struct ParseOutcome {
    pub matches: Matches,
    /// Words that were not consumed by this command's parameters.
    pub extra: Vec<String>,
}

/// The context settings Click applies to a group and to a command.
pub struct ParseMode {
    pub ignore_unknown_options: bool,
    pub allow_interspersed_args: bool,
    pub allow_extra_args: bool,
}

impl ParseMode {
    /// A `DefaultGroup`: stops at the first non-option and keeps the rest for
    /// the subcommand, ignoring options it does not know.
    pub const GROUP: ParseMode = ParseMode {
        ignore_unknown_options: true,
        allow_interspersed_args: false,
        allow_extra_args: true,
    };

    /// A command: options and arguments may be interspersed and anything left
    /// over is an error.
    pub const COMMAND: ParseMode = ParseMode {
        ignore_unknown_options: false,
        allow_interspersed_args: true,
        allow_extra_args: false,
    };
}

pub fn parse_command(cmd: &Cmd, argv: &[String], mode: &ParseMode) -> Result<ParseOutcome, Error> {
    let allow_extra = mode.allow_extra_args;
    let parser = Parser {
        cmd,
        ignore_unknown: mode.ignore_unknown_options,
        allow_interspersed: mode.allow_interspersed_args,
    };
    let raw = parser.raw_parse(argv)?;

    // --help and --version are eager: they win over any other parameter error.
    let mut matches = Matches::default();
    for (opt, _) in &raw.opts {
        if opt.name == "help" {
            matches.help = true;
        }
        if opt.name == "version" {
            matches.version = true;
        }
    }
    if matches.help || matches.version {
        return Ok(ParseOutcome {
            matches,
            extra: Vec::new(),
        });
    }

    let nargs_spec: Vec<i32> = cmd.args.iter().map(|a| a.nargs).collect();
    let (unpacked, extra) = unpack_args(raw.positional, &nargs_spec);

    // Click processes supplied options in command line order, then arguments in
    // declaration order, then the options that were not supplied.
    for (opt, values) in &raw.opts {
        let hint = opt
            .decls
            .iter()
            .map(|d| format!("'{}'", d))
            .collect::<Vec<_>>()
            .join(" / ");
        let converted = if opt.is_flag {
            Vec::new()
        } else {
            convert_tuple(cmd, &hint, &opt.ty, values, &mut matches)?
        };
        matches
            .opts
            .entry(opt.name.to_string())
            .or_default()
            .push(converted);
    }

    for (arg, values) in cmd.args.iter().zip(unpacked.iter()) {
        process_argument(cmd, arg, values, &mut matches)?;
    }

    for opt in &cmd.opts {
        if matches.opts.contains_key(opt.name) {
            continue;
        }
        if let Some(envvar) = opt.envvar {
            if let Ok(value) = std::env::var(envvar) {
                if !value.is_empty() {
                    matches
                        .opts
                        .entry(opt.name.to_string())
                        .or_default()
                        .push(vec![value]);
                    continue;
                }
            }
        }
        if opt.required {
            let hint = opt
                .decls
                .iter()
                .map(|d| format!("'{}'", d))
                .collect::<Vec<_>>()
                .join(" / ");
            return Err(Error::usage(cmd, format!("Missing option {}.", hint)));
        }
        if let Some(default) = opt.default {
            matches
                .defaults
                .insert(opt.name.to_string(), default.to_string());
        }
    }

    if !extra.is_empty() && !allow_extra {
        let message = if extra.len() == 1 {
            format!("Got unexpected extra argument ({})", extra.join(" "))
        } else {
            format!("Got unexpected extra arguments ({})", extra.join(" "))
        };
        return Err(Error::usage(cmd, message));
    }

    Ok(ParseOutcome { matches, extra })
}

fn process_argument(
    cmd: &Cmd,
    arg: &Arg,
    values: &[String],
    matches: &mut Matches,
) -> Result<(), Error> {
    let hint = arg.error_hint();
    if values.is_empty() && arg.required {
        return Err(Error::usage(
            cmd,
            format!("Missing argument {}.", hint),
        ));
    }
    let mut converted = Vec::new();
    for value in values {
        converted.push(convert_value(cmd, &hint, &arg.ty, value, matches)?);
    }
    matches.args.insert(arg.name.to_string(), converted);
    Ok(())
}
