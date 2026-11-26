//! A port of Click's option parser and parameter processing.
//!
//! Click's behaviour determines not only which values a command receives but
//! also the order in which errors are reported, so the two-phase structure of
//! the original (parse all tokens, then process parameters in
//! "invocation order") is kept.

use super::difflib;
use super::spec::{ArgSpec, Choices, CommandSpec, OptSpec, ValueKind};
use std::collections::HashMap;

/// A failure that aborts the program.
pub enum CliError {
    /// `click.UsageError`: usage line, hint, message; exit status 2.
    Usage(String),
    /// `click.ClickException`: just `Error: message`; exit status 1.
    Exception(String),
}

impl CliError {
    pub fn usage(msg: impl Into<String>) -> Self {
        CliError::Usage(msg.into())
    }
    pub fn exception(msg: impl Into<String>) -> Self {
        CliError::Exception(msg.into())
    }
}

pub type CliResult<T> = Result<T, CliError>;

/// Values collected for one command invocation.
pub struct Matches {
    /// Option values, one entry per occurrence, each holding `nargs` strings.
    opts: HashMap<&'static str, Vec<Vec<String>>>,
    /// Number of times each flag was given.
    flags: HashMap<&'static str, usize>,
    /// Argument values.
    args: HashMap<&'static str, Vec<String>>,
}

impl Matches {
    pub fn flag(&self, name: &str) -> bool {
        self.flags.get(name).copied().unwrap_or(0) > 0
    }

    /// The last value given for a single-value option.
    pub fn value(&self, name: &str) -> Option<&str> {
        self.opts
            .get(name)
            .and_then(|v| v.last())
            .map(|t| t[0].as_str())
    }

    /// Every value given for a `multiple=True` single-value option.
    pub fn values(&self, name: &str) -> Vec<&str> {
        self.opts
            .get(name)
            .map(|v| v.iter().map(|t| t[0].as_str()).collect())
            .unwrap_or_default()
    }

    /// Every tuple given for a `multiple=True` option with `nargs > 1`.
    pub fn tuples(&self, name: &str) -> Vec<&Vec<String>> {
        self.opts.get(name).map(|v| v.iter().collect()).unwrap_or_default()
    }

    pub fn int_value(&self, name: &str) -> Option<i64> {
        self.value(name).map(|v| v.parse::<i64>().unwrap_or(0))
    }

    /// The value of a single-value argument.
    pub fn arg(&self, name: &str) -> Option<&str> {
        self.args.get(name).and_then(|v| v.first()).map(|s| s.as_str())
    }

    /// The values of a variadic argument.
    pub fn arg_list(&self, name: &str) -> Vec<&str> {
        self.args
            .get(name)
            .map(|v| v.iter().map(|s| s.as_str()).collect())
            .unwrap_or_default()
    }
}

/// Whether a parsed token belongs to an option or an argument, used to rebuild
/// Click's parameter processing order.
enum Processed {
    Option(&'static str),
    Argument(&'static str),
}

/// Parse `tokens` against `cmd`. Returns `None` if `--help` was requested.
pub fn parse(cmd: &CommandSpec, tokens: &[String]) -> CliResult<Option<Matches>> {
    let mut long_opts: HashMap<String, &OptSpec> = HashMap::new();
    let mut short_opts: HashMap<String, &OptSpec> = HashMap::new();
    let help_opt = super::spec::HELP_OPTION;
    let mut all_opts: Vec<&OptSpec> = cmd.options.iter().collect();
    all_opts.push(&help_opt);
    for o in &all_opts {
        for decl in o.opts {
            if decl.starts_with("--") {
                long_opts.insert(decl.to_string(), o);
            } else {
                short_opts.insert(decl.to_string(), o);
            }
        }
    }

    let mut raw: HashMap<&'static str, Vec<Vec<String>>> = HashMap::new();
    let mut flags: HashMap<&'static str, usize> = HashMap::new();
    let mut order: Vec<Processed> = Vec::new();
    let mut largs: Vec<String> = Vec::new();
    let mut rargs: Vec<String> = tokens.to_vec();

    while !rargs.is_empty() {
        let token = rargs.remove(0);
        if token == "--" {
            break;
        }
        if token.starts_with('-') && token.chars().count() > 1 {
            process_opts(
                &token,
                &long_opts,
                &short_opts,
                &mut rargs,
                &mut raw,
                &mut flags,
                &mut order,
            )?;
        } else {
            largs.push(token);
        }
    }
    largs.extend(rargs.drain(..));

    // `-h` / `--help` is eager: handled before anything else.
    if flags.contains_key("help") {
        return Ok(None);
    }

    // `_process_args_for_args`: distribute positional tokens.
    let nargs_spec: Vec<i32> = cmd.args.iter().map(|a| a.nargs).collect();
    let unpacked = unpack_args(&largs, &nargs_spec);
    let mut args: HashMap<&'static str, Vec<String>> = HashMap::new();
    for (idx, a) in cmd.args.iter().enumerate() {
        args.insert(a.name, unpacked[idx].clone());
        order.push(Processed::Argument(a.name));
    }

    // Processing order: invoked parameters first (in order of appearance),
    // then the rest in declaration order.
    let mut processed: Vec<&'static str> = Vec::new();
    let mut converted_opts: HashMap<&'static str, Vec<Vec<String>>> = HashMap::new();
    for entry in &order {
        match entry {
            Processed::Option(name) => {
                if processed.contains(name) {
                    continue;
                }
                processed.push(name);
                let o = all_opts.iter().find(|o| o.name == *name).unwrap();
                if let Some(occurrences) = raw.get(name) {
                    converted_opts.insert(name, convert_option(o, occurrences)?);
                }
            }
            Processed::Argument(name) => {
                processed.push(name);
                let a = cmd.args.iter().find(|a| a.name == *name).unwrap();
                let values = args.get_mut(name).unwrap();
                *values = convert_argument(a, values)?;
            }
        }
    }
    for o in &all_opts {
        if processed.contains(&o.name) {
            continue;
        }
        if let Some(env) = o.envvar {
            if let Ok(value) = std::env::var(env) {
                if !value.is_empty() {
                    if o.nargs == 0 {
                        // Click treats any truthy string as the flag being set.
                        let falsey = matches!(
                            value.to_lowercase().as_str(),
                            "0" | "false" | "f" | "no" | "n" | "off"
                        );
                        if !falsey {
                            flags.insert(o.name, 1);
                        }
                    } else {
                        converted_opts
                            .insert(o.name, convert_option(o, &[vec![value.clone()]])?);
                    }
                    continue;
                }
            }
        }
        if o.required {
            return Err(CliError::usage(format!(
                "Missing option {}.",
                hint_for_option(o)
            )));
        }
    }

    Ok(Some(Matches {
        opts: converted_opts,
        flags,
        args,
    }))
}

fn hint_for_option(o: &OptSpec) -> String {
    o.opts
        .iter()
        .map(|s| format!("'{}'", s))
        .collect::<Vec<_>>()
        .join(" / ")
}

#[allow(clippy::too_many_arguments)]
fn process_opts(
    token: &str,
    long_opts: &HashMap<String, &OptSpec>,
    short_opts: &HashMap<String, &OptSpec>,
    rargs: &mut Vec<String>,
    raw: &mut HashMap<&'static str, Vec<Vec<String>>>,
    flags: &mut HashMap<&'static str, usize>,
    order: &mut Vec<Processed>,
) -> CliResult<()> {
    let (long_opt, explicit_value) = match token.split_once('=') {
        Some((a, b)) => (a.to_string(), Some(b.to_string())),
        None => (token.to_string(), None),
    };
    if let Some(o) = long_opts.get(&long_opt) {
        return match_option(o, &long_opt, explicit_value, rargs, raw, flags, order);
    }
    // Not a known long option. A token starting with a single dash is retried
    // as a (possibly bundled) short option.
    if !token.starts_with("--") {
        return match_short_opts(token, short_opts, rargs, raw, flags, order);
    }
    let possibilities: Vec<String> = long_opts.keys().cloned().collect();
    let close = difflib::get_close_matches(&long_opt, &possibilities);
    let message = if close.is_empty() {
        format!("No such option '{}'.", long_opt)
    } else {
        format!(
            "No such option '{}'. {}",
            long_opt,
            difflib::format_possibilities(&close)
        )
    };
    Err(CliError::usage(message))
}

#[allow(clippy::too_many_arguments)]
fn match_short_opts(
    token: &str,
    short_opts: &HashMap<String, &OptSpec>,
    rargs: &mut Vec<String>,
    raw: &mut HashMap<&'static str, Vec<Vec<String>>>,
    flags: &mut HashMap<&'static str, usize>,
    order: &mut Vec<Processed>,
) -> CliResult<()> {
    let chars: Vec<char> = token.chars().collect();
    let prefix = chars[0];
    let mut i = 1usize;
    while i < chars.len() {
        let name = format!("{}{}", prefix, chars[i]);
        i += 1;
        let o = match short_opts.get(&name) {
            Some(o) => *o,
            None => return Err(CliError::usage(format!("No such option: {}", name))),
        };
        if o.nargs > 0 && i < chars.len() {
            // The remainder of the bundle is the option's value.
            let rest: String = chars[i..].iter().collect();
            rargs.insert(0, rest);
            match_option(&o, &name, None, rargs, raw, flags, order)?;
            return Ok(());
        }
        match_option(&o, &name, None, rargs, raw, flags, order)?;
    }
    Ok(())
}

#[allow(clippy::too_many_arguments)]
fn match_option(
    o: &&OptSpec,
    opt_name: &str,
    explicit_value: Option<String>,
    rargs: &mut Vec<String>,
    raw: &mut HashMap<&'static str, Vec<Vec<String>>>,
    flags: &mut HashMap<&'static str, usize>,
    order: &mut Vec<Processed>,
) -> CliResult<()> {
    if o.nargs == 0 {
        if explicit_value.is_some() {
            return Err(CliError::usage(format!(
                "Option '{}' does not take a value.",
                opt_name
            )));
        }
        *flags.entry(o.name).or_insert(0) += 1;
        order.push(Processed::Option(o.name));
        return Ok(());
    }
    if let Some(v) = explicit_value {
        rargs.insert(0, v);
    }
    if rargs.len() < o.nargs {
        let message = if o.nargs == 1 {
            format!("Option '{}' requires an argument.", opt_name)
        } else {
            format!("Option '{}' requires {} arguments.", opt_name, o.nargs)
        };
        return Err(CliError::usage(message));
    }
    let values: Vec<String> = rargs.drain(..o.nargs).collect();
    raw.entry(o.name).or_default().push(values);
    order.push(Processed::Option(o.name));
    Ok(())
}

/// Click's `Parameter.type_cast_value` for options.
fn convert_option(o: &OptSpec, occurrences: &[Vec<String>]) -> CliResult<Vec<Vec<String>>> {
    let mut out: Vec<Vec<String>> = Vec::new();
    let kept = if o.multiple {
        occurrences
    } else {
        // Click keeps the last occurrence of a non-multiple option.
        &occurrences[occurrences.len() - 1..]
    };
    for occurrence in kept {
        let mut converted: Vec<String> = Vec::new();
        for (i, value) in occurrence.iter().enumerate() {
            let is_last = i + 1 == o.nargs;
            let hint = hint_for_option(o);
            if let (Some(choices), true) = (o.choices, is_last) {
                converted.push(resolve_choice(choices, value, &hint)?);
            } else if o.kind == ValueKind::Integer {
                converted.push(convert_int(value, &hint)?);
            } else {
                check_path(o.kind, value, &hint)?;
                converted.push(value.clone());
            }
        }
        out.push(converted);
    }
    Ok(out)
}

/// Click's `Parameter.type_cast_value` and required check for arguments.
fn convert_argument(a: &ArgSpec, values: &[String]) -> CliResult<Vec<String>> {
    let hint = format!("'{}'", a.metavar);
    let mut out: Vec<String> = Vec::new();
    for value in values {
        if let Some(choices) = a.choices {
            out.push(resolve_choice(choices, value, &hint)?);
        } else if a.kind == ValueKind::Integer {
            out.push(convert_int(value, &hint)?);
        } else {
            check_path(a.kind, value, &hint)?;
            out.push(value.clone());
        }
    }
    if a.required && out.is_empty() {
        return Err(CliError::usage(format!("Missing argument {}.", hint)));
    }
    Ok(out)
}

fn resolve_choice(choices: Choices, value: &str, hint: &str) -> CliResult<String> {
    match choices.resolve(value) {
        Some(v) => Ok(v.to_string()),
        None => {
            let list = choices.quoted_list();
            let message = if choices.values.len() == 1 {
                format!("'{}' is not {}.", value, list)
            } else {
                format!("'{}' is not one of {}.", value, list)
            };
            Err(CliError::usage(format!(
                "Invalid value for {}: {}",
                hint, message
            )))
        }
    }
}

fn convert_int(value: &str, hint: &str) -> CliResult<String> {
    match value.parse::<i64>() {
        Ok(v) => Ok(v.to_string()),
        Err(_) => Err(CliError::usage(format!(
            "Invalid value for {}: '{}' is not a valid integer.",
            hint, value
        ))),
    }
}

fn check_path(kind: ValueKind, value: &str, hint: &str) -> CliResult<()> {
    if kind == ValueKind::File {
        // `click.File("rb")` opens the file eagerly; `-` means stdin.
        if value != "-" {
            if let Err(e) = std::fs::File::open(value) {
                return Err(CliError::usage(format!(
                    "Invalid value for {}: '{}': {}",
                    hint,
                    value,
                    match e.kind() {
                        std::io::ErrorKind::NotFound => "No such file or directory".to_string(),
                        std::io::ErrorKind::PermissionDenied => "Permission denied".to_string(),
                        _ => e.to_string(),
                    }
                )));
            }
        }
        return Ok(());
    }
    if let ValueKind::Path { exists: true } = kind {
        let meta = std::fs::metadata(value);
        match meta {
            Err(_) => {
                return Err(CliError::usage(format!(
                    "Invalid value for {}: File '{}' does not exist.",
                    hint, value
                )))
            }
            Ok(m) if m.is_dir() => {
                return Err(CliError::usage(format!(
                    "Invalid value for {}: File '{}' is a directory.",
                    hint, value
                )))
            }
            Ok(_) => {}
        }
    }
    Ok(())
}

/// Click's `_unpack_args`: at most one `nargs == -1` spec, which soaks up
/// whatever the fixed-size specs on either side of it do not take.
fn unpack_args(args: &[String], nargs_spec: &[i32]) -> Vec<Vec<String>> {
    let mut front: Vec<String> = args.to_vec();
    let mut rv: Vec<Vec<String>> = Vec::new();
    let mut spos: Option<usize> = None;
    let mut specs: Vec<i32> = nargs_spec.to_vec();
    loop {
        let nargs = if spos.is_none() {
            if specs.is_empty() {
                break;
            }
            specs.remove(0)
        } else {
            match specs.pop() {
                Some(n) => n,
                None => break,
            }
        };
        if nargs == 1 {
            let value = if spos.is_none() {
                if front.is_empty() {
                    None
                } else {
                    Some(front.remove(0))
                }
            } else {
                front.pop()
            };
            rv.push(value.into_iter().collect());
        } else if nargs > 1 {
            let mut collected: Vec<String> = Vec::new();
            for _ in 0..nargs {
                let value = if spos.is_none() {
                    if front.is_empty() {
                        None
                    } else {
                        Some(front.remove(0))
                    }
                } else {
                    front.pop()
                };
                if let Some(v) = value {
                    collected.push(v);
                }
            }
            if spos.is_some() {
                collected.reverse();
            }
            rv.push(collected);
        } else {
            spos = Some(rv.len());
            rv.push(Vec::new());
        }
    }
    if let Some(spos) = spos {
        rv[spos] = front;
        let tail: Vec<Vec<String>> = rv.split_off(spos + 1).into_iter().rev().collect();
        rv.extend(tail);
    }
    rv
}

#[cfg(test)]
mod tests {
    use super::unpack_args;

    fn s(items: &[&str]) -> Vec<String> {
        items.iter().map(|s| s.to_string()).collect()
    }

    #[test]
    fn variadic_in_the_middle_takes_the_remainder() {
        // `convert`: db_path, table, columns..., code
        let out = unpack_args(&s(&["db", "t", "c1", "c2", "code"]), &[1, 1, -1, 1]);
        assert_eq!(out[0], s(&["db"]));
        assert_eq!(out[1], s(&["t"]));
        assert_eq!(out[2], s(&["c1", "c2"]));
        assert_eq!(out[3], s(&["code"]));
    }

    #[test]
    fn variadic_first_leaves_the_last_token() {
        // `memory`: paths..., sql
        let out = unpack_args(&s(&["one.csv", "two.csv", "select 1"]), &[-1, 1]);
        assert_eq!(out[0], s(&["one.csv", "two.csv"]));
        assert_eq!(out[1], s(&["select 1"]));
    }

    #[test]
    fn missing_values_become_empty() {
        let out = unpack_args(&s(&[]), &[1, 1]);
        assert!(out[0].is_empty());
        assert!(out[1].is_empty());
    }
}
