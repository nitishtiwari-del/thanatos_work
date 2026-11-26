//! A focused re-implementation of CPython's `argparse` covering the command
//! lines the toolbox exposes, including its 80-column usage, help and error
//! texts.

use std::collections::BTreeMap;
use std::fmt;

use super::text;

const TOTAL_WIDTH: usize = 78;
const MAX_HELP_POSITION: usize = 24;
const INDENT: usize = 2;

/// How many command-line words an argument consumes.
#[derive(Clone, Copy, PartialEq, Eq, Debug)]
pub enum Nargs {
    /// Exactly one value.
    One,
    /// Zero values: a flag.
    Zero,
    /// An optional single value.
    Optional,
    /// A fixed count of values.
    Count(usize),
    /// Everything that is left, verbatim.
    Remainder,
    /// A sub-command name followed by its own arguments.
    Parser,
}

/// The kind of value an argument produces.
#[derive(Clone, Copy, PartialEq, Eq, Debug)]
pub enum ArgType {
    Str,
    Int,
}

/// A parsed value, mirroring the contents of an `argparse.Namespace`.
#[derive(Clone, PartialEq, Debug)]
pub enum Value {
    None,
    Bool(bool),
    Str(String),
    Int(i64),
    List(Vec<String>),
}

/// One declared command-line argument.
#[derive(Clone, Debug)]
pub struct Action {
    option_strings: Vec<String>,
    dest: String,
    nargs: Nargs,
    help: Option<String>,
    choices: Option<Vec<String>>,
    metavar: Option<String>,
    default: Value,
    required: bool,
    arg_type: ArgType,
    is_help: bool,
    /// Sub-command names with their one-line descriptions, for sub-parsers.
    subcommands: Vec<(String, Option<String>)>,
}

impl Action {
    fn is_positional(&self) -> bool {
        self.option_strings.is_empty()
    }
}

/// The outcome of a parse: either a namespace or a request to exit.
pub struct Namespace {
    values: BTreeMap<String, Value>,
}

impl Namespace {
    /// The value bound to `dest`, or [`Value::None`] when absent.
    pub fn get(&self, dest: &str) -> Value {
        self.values.get(dest).cloned().unwrap_or(Value::None)
    }

    /// The string bound to `dest`, if it holds one.
    pub fn str(&self, dest: &str) -> Option<String> {
        match self.get(dest) {
            Value::Str(s) => Some(s),
            _ => None,
        }
    }

    /// The string bound to `dest`, or the empty string.
    pub fn str_or_empty(&self, dest: &str) -> String {
        self.str(dest).unwrap_or_default()
    }

    /// The boolean bound to `dest`; absent flags read as `false`.
    pub fn flag(&self, dest: &str) -> bool {
        matches!(self.get(dest), Value::Bool(true))
    }

    /// The integer bound to `dest`, if it holds one.
    pub fn int(&self, dest: &str) -> Option<i64> {
        match self.get(dest) {
            Value::Int(i) => Some(i),
            _ => None,
        }
    }

    /// The string list bound to `dest`; absent lists read as empty.
    pub fn list(&self, dest: &str) -> Vec<String> {
        match self.get(dest) {
            Value::List(items) => items,
            _ => Vec::new(),
        }
    }
}

/// Why a parse did not produce a namespace.
#[derive(Debug)]
pub enum ParseExit {
    /// Help was requested: print `text` on standard output and exit zero.
    Help(String),
    /// The command line was wrong: print `text` on standard error and exit two.
    Error(String),
}

impl fmt::Display for ParseExit {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            ParseExit::Help(text) | ParseExit::Error(text) => f.write_str(text),
        }
    }
}

/// An `argparse.ArgumentParser`.
#[derive(Clone)]
pub struct Parser {
    prog: String,
    description: Option<String>,
    actions: Vec<Action>,
    subparsers: Vec<(String, Parser)>,
    subparser_dest: Option<String>,
}

impl Parser {
    /// Creates a parser whose program name is `prog`.
    pub fn new(prog: &str) -> Parser {
        let mut parser = Parser {
            prog: prog.to_string(),
            description: None,
            actions: Vec::new(),
            subparsers: Vec::new(),
            subparser_dest: None,
        };
        parser.push_help_action();
        parser
    }

    /// Creates a parser without the automatic `-h/--help` option.
    pub fn new_without_help(prog: &str) -> Parser {
        Parser {
            prog: prog.to_string(),
            description: None,
            actions: Vec::new(),
            subparsers: Vec::new(),
            subparser_dest: None,
        }
    }

    fn push_help_action(&mut self) {
        self.actions.push(Action {
            option_strings: vec!["-h".to_string(), "--help".to_string()],
            dest: "help".to_string(),
            nargs: Nargs::Zero,
            help: Some("show this help message and exit".to_string()),
            choices: None,
            metavar: None,
            default: Value::Bool(false),
            required: false,
            arg_type: ArgType::Str,
            is_help: true,
            subcommands: Vec::new(),
        });
    }

    /// Sets the parser description shown above the argument lists.
    pub fn description(mut self, text: &str) -> Parser {
        self.description = Some(text.to_string());
        self
    }

    /// Declares a `store_true` flag.
    pub fn flag(mut self, options: &[&str], help: Option<&str>) -> Parser {
        let dest = dest_for_options(options);
        self.actions.push(Action {
            option_strings: options.iter().map(|s| s.to_string()).collect(),
            dest,
            nargs: Nargs::Zero,
            help: help.map(|h| h.to_string()),
            choices: None,
            metavar: None,
            default: Value::Bool(false),
            required: false,
            arg_type: ArgType::Str,
            is_help: false,
            subcommands: Vec::new(),
        });
        self
    }

    /// Declares an option that stores a value.
    pub fn option(mut self, options: &[&str], help: Option<&str>) -> Parser {
        let dest = dest_for_options(options);
        self.actions.push(Action {
            option_strings: options.iter().map(|s| s.to_string()).collect(),
            dest,
            nargs: Nargs::One,
            help: help.map(|h| h.to_string()),
            choices: None,
            metavar: None,
            default: Value::None,
            required: false,
            arg_type: ArgType::Str,
            is_help: false,
            subcommands: Vec::new(),
        });
        self
    }

    /// Declares a positional argument.
    pub fn positional(mut self, dest: &str, nargs: Nargs, help: Option<&str>) -> Parser {
        self.actions.push(Action {
            option_strings: Vec::new(),
            dest: dest.to_string(),
            nargs,
            help: help.map(|h| h.to_string()),
            choices: None,
            metavar: None,
            default: Value::None,
            required: nargs != Nargs::Optional,
            arg_type: ArgType::Str,
            is_help: false,
            subcommands: Vec::new(),
        });
        self
    }

    /// Restricts the last declared argument to a set of values.
    pub fn choices(mut self, values: &[&str]) -> Parser {
        if let Some(action) = self.actions.last_mut() {
            action.choices = Some(values.iter().map(|s| s.to_string()).collect());
        }
        self
    }

    /// Sets the default of the last declared argument.
    pub fn default(mut self, value: Value) -> Parser {
        if let Some(action) = self.actions.last_mut() {
            action.default = value;
        }
        self
    }

    /// Makes the last declared argument parse its value as an integer.
    pub fn int_type(mut self) -> Parser {
        if let Some(action) = self.actions.last_mut() {
            action.arg_type = ArgType::Int;
        }
        self
    }

    /// Sets the metavar of the last declared argument.
    pub fn metavar(mut self, value: &str) -> Parser {
        if let Some(action) = self.actions.last_mut() {
            action.metavar = Some(value.to_string());
        }
        self
    }

    /// Declares the sub-command slot, like `add_subparsers(dest=...)`.
    pub fn subparsers(mut self, dest: &str) -> Parser {
        self.subparser_dest = Some(dest.to_string());
        self.actions.push(Action {
            option_strings: Vec::new(),
            dest: dest.to_string(),
            nargs: Nargs::Parser,
            help: None,
            choices: Some(Vec::new()),
            metavar: None,
            default: Value::None,
            required: false,
            arg_type: ArgType::Str,
            is_help: false,
            subcommands: Vec::new(),
        });
        self
    }

    /// Registers a sub-command handled by its own parser.
    pub fn subparser(mut self, name: &str, help: Option<&str>, build: impl Fn(Parser) -> Parser) -> Parser {
        let child_prog = format!("{} {}", self.prog, name);
        let child = build(Parser::new(&child_prog));
        if let Some(action) = self.actions.iter_mut().find(|a| a.nargs == Nargs::Parser) {
            if let Some(choices) = action.choices.as_mut() {
                choices.push(name.to_string());
            }
            action
                .subcommands
                .push((name.to_string(), help.map(|h| h.to_string())));
        }
        self.subparsers.push((name.to_string(), child));
        self
    }

    /// Parses `args`, which must not include the program name.
    pub fn parse(&self, args: &[String]) -> Result<Namespace, ParseExit> {
        let mut values: BTreeMap<String, Value> = BTreeMap::new();
        for action in &self.actions {
            if action.is_help {
                continue;
            }
            values.insert(action.dest.clone(), action.default.clone());
        }

        let mut positional_words: Vec<String> = Vec::new();
        let mut extras: Vec<String> = Vec::new();
        let mut index = 0;
        let positional_actions: Vec<&Action> =
            self.actions.iter().filter(|a| a.is_positional()).collect();
        let takes_remainder = positional_actions
            .iter()
            .any(|a| matches!(a.nargs, Nargs::Remainder | Nargs::Parser));

        while index < args.len() {
            let arg = &args[index];
            if arg == "--" {
                index += 1;
                while index < args.len() {
                    positional_words.push(args[index].clone());
                    index += 1;
                }
                break;
            }
            if is_option_like(arg) {
                index = self.consume_option(args, index, &mut values, &mut extras)?;
                continue;
            }
            positional_words.push(arg.clone());
            index += 1;
            if takes_remainder {
                let filled = self.count_filled_before_remainder(&positional_actions);
                if positional_words.len() > filled {
                    while index < args.len() {
                        positional_words.push(args[index].clone());
                        index += 1;
                    }
                }
            }
        }

        let mut words = positional_words.into_iter();
        let mut pending: Vec<String> = words.by_ref().collect();
        let mut missing: Vec<String> = Vec::new();
        let mut subcommand: Option<(String, Vec<String>)> = None;

        for (slot, action) in positional_actions.iter().enumerate() {
            let required_after: usize = positional_actions[slot + 1..]
                .iter()
                .map(|a| match a.nargs {
                    Nargs::One => 1,
                    Nargs::Count(n) => n,
                    _ => 0,
                })
                .sum();
            match action.nargs {
                Nargs::Remainder => {
                    let taken: Vec<String> = pending.drain(..).collect();
                    values.insert(action.dest.clone(), Value::List(taken));
                }
                Nargs::Parser => {
                    if pending.is_empty() {
                        continue;
                    }
                    let name = pending.remove(0);
                    let choices = action.choices.clone().unwrap_or_default();
                    if !choices.contains(&name) {
                        return Err(self.error(&invalid_choice(
                            &self.action_name(action),
                            &name,
                            &choices,
                        )));
                    }
                    values.insert(action.dest.clone(), Value::Str(name.clone()));
                    subcommand = Some((name, pending.drain(..).collect()));
                }
                Nargs::Optional => {
                    if pending.len() > required_after {
                        let word = pending.remove(0);
                        self.store_value(action, &word, &mut values)?;
                    }
                }
                Nargs::Count(n) => {
                    if pending.len() >= n {
                        let taken: Vec<String> = pending.drain(..n).collect();
                        values.insert(action.dest.clone(), Value::List(taken));
                    } else {
                        missing.push(self.action_name(action));
                    }
                }
                _ => {
                    if pending.is_empty() {
                        missing.push(self.action_name(action));
                    } else {
                        let word = pending.remove(0);
                        self.store_value(action, &word, &mut values)?;
                    }
                }
            }
        }

        extras.extend(pending);

        if let Some((name, rest)) = subcommand {
            let child = self
                .subparsers
                .iter()
                .find(|(n, _)| *n == name)
                .map(|(_, p)| p)
                .expect("registered sub-command");
            let child_namespace = child.parse(&rest)?;
            for (key, value) in child_namespace.values {
                values.insert(key, value);
            }
            return Ok(Namespace { values });
        }

        if !missing.is_empty() {
            return Err(self.error(&format!(
                "the following arguments are required: {}",
                missing.join(", ")
            )));
        }
        if !extras.is_empty() {
            return Err(self.error(&format!(
                "unrecognized arguments: {}",
                extras.join(" ")
            )));
        }
        Ok(Namespace { values })
    }

    fn count_filled_before_remainder(&self, positionals: &[&Action]) -> usize {
        let mut count = 0;
        for action in positionals {
            match action.nargs {
                Nargs::Remainder | Nargs::Parser => break,
                Nargs::Count(n) => count += n,
                _ => count += 1,
            }
        }
        count
    }

    /// The name `argparse` uses for an argument in its error messages.
    fn action_name(&self, action: &Action) -> String {
        if let Some(metavar) = &action.metavar {
            return metavar.clone();
        }
        if action.is_positional() {
            return action.dest.clone();
        }
        action.option_strings.join("/")
    }

    fn metavar_of(&self, action: &Action) -> String {
        if let Some(metavar) = &action.metavar {
            return metavar.clone();
        }
        if let Some(choices) = &action.choices {
            return format!("{{{}}}", choices.join(","));
        }
        if action.is_positional() {
            action.dest.clone()
        } else {
            action.dest.to_uppercase()
        }
    }

    fn store_value(
        &self,
        action: &Action,
        word: &str,
        values: &mut BTreeMap<String, Value>,
    ) -> Result<(), ParseExit> {
        if let Some(choices) = &action.choices {
            if !choices.contains(&word.to_string()) {
                return Err(self.error(&invalid_choice(&self.action_name(action), word, choices)));
            }
        }
        let value = match action.arg_type {
            ArgType::Str => Value::Str(word.to_string()),
            ArgType::Int => match super::num::parse_int(word) {
                Some(v) => Value::Int(v),
                None => {
                    return Err(self.error(&format!(
                        "argument {}: invalid int value: {}",
                        self.action_name(action),
                        text::repr(word)
                    )));
                }
            },
        };
        values.insert(action.dest.clone(), value);
        Ok(())
    }

    fn consume_option(
        &self,
        args: &[String],
        index: usize,
        values: &mut BTreeMap<String, Value>,
        extras: &mut Vec<String>,
    ) -> Result<usize, ParseExit> {
        let arg = &args[index];
        let (name, inline) = match arg.split_once('=') {
            Some((n, v)) if n.starts_with("--") => (n.to_string(), Some(v.to_string())),
            _ => (arg.clone(), None),
        };

        let matched = self.lookup_option(&name)?;
        let action = match matched {
            Some(action) => action,
            None => {
                if !name.starts_with("--") && name.len() > 2 {
                    // A short option possibly carrying its value, e.g. -mfoo.
                    let head = &name[..2];
                    if let Some(action) = self.lookup_option(head)? {
                        if action.nargs == Nargs::One {
                            self.store_value(action, &name[2..], values)?;
                            return Ok(index + 1);
                        }
                    }
                }
                extras.push(arg.clone());
                return Ok(index + 1);
            }
        };

        if action.is_help {
            return Err(ParseExit::Help(self.format_help()));
        }
        match action.nargs {
            Nargs::Zero => {
                if let Some(value) = inline {
                    return Err(self.error(&format!(
                        "argument {}: ignored explicit argument {}",
                        action.option_strings.join("/"),
                        text::repr(&value)
                    )));
                }
                values.insert(action.dest.clone(), Value::Bool(true));
                Ok(index + 1)
            }
            Nargs::Count(n) => {
                let mut taken = Vec::new();
                if let Some(value) = inline {
                    taken.push(value);
                }
                let mut cursor = index + 1;
                while taken.len() < n && cursor < args.len() && !is_option_like(&args[cursor]) {
                    taken.push(args[cursor].clone());
                    cursor += 1;
                }
                if taken.len() < n {
                    return Err(self.error(&format!(
                        "argument {}: expected {n} arguments",
                        action.option_strings.join("/")
                    )));
                }
                values.insert(action.dest.clone(), Value::List(taken));
                Ok(cursor)
            }
            _ => {
                let (word, next) = match inline {
                    Some(value) => (value, index + 1),
                    None => {
                        if index + 1 < args.len() && !is_option_like(&args[index + 1]) {
                            (args[index + 1].clone(), index + 2)
                        } else {
                            return Err(self.error(&format!(
                                "argument {}: expected one argument",
                                action.option_strings.join("/")
                            )));
                        }
                    }
                };
                self.store_value(action, &word, values)?;
                Ok(next)
            }
        }
    }

    fn lookup_option(&self, name: &str) -> Result<Option<&Action>, ParseExit> {
        for action in &self.actions {
            if action.option_strings.iter().any(|o| o == name) {
                return Ok(Some(action));
            }
        }
        if !name.starts_with("--") {
            return Ok(None);
        }
        let mut candidates: Vec<&Action> = Vec::new();
        let mut names: Vec<String> = Vec::new();
        for action in &self.actions {
            for option in &action.option_strings {
                if option.starts_with(name) {
                    candidates.push(action);
                    names.push(option.clone());
                }
            }
        }
        match candidates.len() {
            0 => Ok(None),
            1 => Ok(Some(candidates[0])),
            _ => Err(self.error(&format!(
                "ambiguous option: {name} could match {}",
                names.join(", ")
            ))),
        }
    }

    /// Builds the `prog: error: ...` exit, prefixed with the usage line.
    pub fn error(&self, message: &str) -> ParseExit {
        ParseExit::Error(format!(
            "{}{}: error: {message}\n",
            self.format_usage(),
            self.prog
        ))
    }

    /// The `usage: ...` text as `print_usage` writes it: one trailing newline.
    pub fn format_usage(&self) -> String {
        format!("{}\n", self.usage_block().trim_end_matches('\n'))
    }

    /// The `usage: ...` block as the help formatter emits it, with the blank
    /// line that separates it from the sections below.
    fn usage_block(&self) -> String {
        let prefix = "usage: ";
        let optionals: Vec<&Action> = self.actions.iter().filter(|a| !a.is_positional()).collect();
        let positionals: Vec<&Action> = self.actions.iter().filter(|a| a.is_positional()).collect();
        let opt_parts = split_usage_parts(&optionals.iter().map(|a| self.usage_part(a)).collect::<Vec<_>>());
        let pos_parts = split_usage_parts(&positionals.iter().map(|a| self.usage_part(a)).collect::<Vec<_>>());
        let all: Vec<String> = opt_parts.iter().chain(pos_parts.iter()).cloned().collect();
        let single = if all.is_empty() {
            self.prog.clone()
        } else {
            format!("{} {}", self.prog, all.join(" "))
        };

        if prefix.len() + single.chars().count() <= TOTAL_WIDTH {
            return format!("{prefix}{single}\n\n");
        }

        let lines = if prefix.len() + self.prog.chars().count() <= (TOTAL_WIDTH * 3) / 4 {
            let indent = " ".repeat(prefix.len() + self.prog.chars().count() + 1);
            let mut head: Vec<String> = vec![self.prog.clone()];
            head.extend(opt_parts.clone());
            let mut lines = wrap_parts(&head, &indent, Some(prefix));
            lines.extend(wrap_parts(&pos_parts, &indent, None));
            lines
        } else {
            let indent = " ".repeat(prefix.len());
            let mut lines = wrap_parts(&opt_parts, &indent, None);
            lines.extend(wrap_parts(&pos_parts, &indent, None));
            let mut all_lines = vec![self.prog.clone()];
            all_lines.extend(lines);
            all_lines
        };
        format!("{prefix}{}\n\n", lines.join("\n"))
    }

    fn usage_part(&self, action: &Action) -> String {
        if action.is_positional() {
            return match action.nargs {
                Nargs::Optional => format!("[{}]", self.metavar_of(action)),
                Nargs::Remainder => "...".to_string(),
                Nargs::Parser => format!("{} ...", self.metavar_of(action)),
                Nargs::Count(n) => {
                    let metavar = self.metavar_of(action);
                    vec![metavar; n].join(" ")
                }
                _ => self.metavar_of(action),
            };
        }
        let option = &action.option_strings[0];
        let body = match action.nargs {
            Nargs::Zero => option.clone(),
            Nargs::Count(n) => {
                let metavar = self.metavar_of(action);
                format!("{option} {}", vec![metavar; n].join(" "))
            }
            _ => format!("{option} {}", self.metavar_of(action)),
        };
        if action.required {
            body
        } else {
            format!("[{body}]")
        }
    }

    fn invocation(&self, action: &Action) -> String {
        if action.is_positional() {
            return self.metavar_of(action);
        }
        match action.nargs {
            Nargs::Zero => action.option_strings.join(", "),
            Nargs::Count(n) => {
                let metavar = self.metavar_of(action);
                let args = vec![metavar; n].join(" ");
                action
                    .option_strings
                    .iter()
                    .map(|o| format!("{o} {args}"))
                    .collect::<Vec<_>>()
                    .join(", ")
            }
            _ => {
                let metavar = self.metavar_of(action);
                action
                    .option_strings
                    .iter()
                    .map(|o| format!("{o} {metavar}"))
                    .collect::<Vec<_>>()
                    .join(", ")
            }
        }
    }

    /// The complete `--help` text.
    pub fn format_help(&self) -> String {
        let mut out = self.usage_block();
        if let Some(description) = &self.description {
            let collapsed = text::collapse_whitespace(description);
            let filled = text::wrap(text::strip(&collapsed), TOTAL_WIDTH);
            out.push_str(&filled.join("\n"));
            out.push_str("\n\n");
        }

        let positionals: Vec<&Action> = self.actions.iter().filter(|a| a.is_positional()).collect();
        let optionals: Vec<&Action> = self.actions.iter().filter(|a| !a.is_positional()).collect();
        let help_position = self.help_position();

        if !positionals.is_empty() {
            out.push_str("positional arguments:\n");
            for action in &positionals {
                out.push_str(&self.format_action(action, help_position, INDENT));
            }
            out.push('\n');
        }
        if !optionals.is_empty() {
            out.push_str("options:\n");
            for action in &optionals {
                out.push_str(&self.format_action(action, help_position, INDENT));
            }
            out.push('\n');
        }

        while out.contains("\n\n\n") {
            out = out.replace("\n\n\n", "\n\n");
        }
        format!("{}\n", out.trim_matches('\n'))
    }

    fn help_position(&self) -> usize {
        let mut max_length = 0;
        for action in &self.actions {
            let length = self.invocation(action).chars().count() + INDENT;
            max_length = max_length.max(length);
            for (name, _) in &action.subcommands {
                max_length = max_length.max(name.chars().count() + INDENT * 2);
            }
        }
        (max_length + 2).min(MAX_HELP_POSITION)
    }

    fn format_action(&self, action: &Action, help_position: usize, indent: usize) -> String {
        let invocation = if indent > INDENT {
            action.dest.clone()
        } else {
            self.invocation(action)
        };
        let action_width = help_position.saturating_sub(indent + 2);
        let help_width = (TOTAL_WIDTH.saturating_sub(help_position)).max(11);
        let mut out = String::new();
        let mut first_indent = 0;
        if action.help.is_none() {
            out.push_str(&" ".repeat(indent));
            out.push_str(&invocation);
            out.push('\n');
        } else if invocation.chars().count() <= action_width {
            out.push_str(&" ".repeat(indent));
            out.push_str(&text::ljust(&invocation, action_width));
            out.push_str("  ");
        } else {
            out.push_str(&" ".repeat(indent));
            out.push_str(&invocation);
            out.push('\n');
            first_indent = help_position;
        }
        if let Some(help) = &action.help {
            if !text::strip(help).is_empty() {
                let collapsed = text::collapse_whitespace(help);
                let lines = text::wrap(text::strip(&collapsed), help_width);
                for (position, line) in lines.iter().enumerate() {
                    let pad = if position == 0 {
                        first_indent
                    } else {
                        help_position
                    };
                    out.push_str(&" ".repeat(pad));
                    out.push_str(line);
                    out.push('\n');
                }
                if lines.is_empty() {
                    out.push('\n');
                }
            }
        }
        for (name, help) in &action.subcommands {
            let child = Action {
                option_strings: Vec::new(),
                dest: name.clone(),
                nargs: Nargs::One,
                help: help.clone(),
                choices: None,
                metavar: Some(name.clone()),
                default: Value::None,
                required: true,
                arg_type: ArgType::Str,
                is_help: false,
                subcommands: Vec::new(),
            };
            out.push_str(&self.format_action(&child, help_position, indent + INDENT));
        }
        out
    }
}

/// Splits rendered usage fragments the way `argparse` does before wrapping:
/// bracketed groups stay together, everything else splits on whitespace.
fn split_usage_parts(parts: &[String]) -> Vec<String> {
    let pattern = fancy_regex::Regex::new(r"\(.*?\)+(?=\s|$)|\[.*?\]+(?=\s|$)|\S+")
        .expect("built-in regular expression");
    let joined = parts.join(" ");
    pattern
        .find_iter(&joined)
        .filter_map(|m| m.ok())
        .map(|m| m.as_str().to_string())
        .collect()
}

fn wrap_parts(parts: &[String], indent: &str, prefix: Option<&str>) -> Vec<String> {
    let mut lines: Vec<String> = Vec::new();
    let mut line: Vec<String> = Vec::new();
    let mut line_len = match prefix {
        Some(p) => p.chars().count() as isize - 1,
        None => indent.chars().count() as isize - 1,
    };
    for part in parts {
        let part_len = part.chars().count() as isize;
        if line_len + 1 + part_len > TOTAL_WIDTH as isize && !line.is_empty() {
            lines.push(format!("{indent}{}", line.join(" ")));
            line.clear();
            line_len = indent.chars().count() as isize - 1;
        }
        line.push(part.clone());
        line_len += 1 + part_len;
    }
    if !line.is_empty() {
        lines.push(format!("{indent}{}", line.join(" ")));
    }
    if prefix.is_some() {
        if let Some(first) = lines.first_mut() {
            *first = first[indent.len()..].to_string();
        }
    }
    lines
}

fn invalid_choice(label: &str, value: &str, choices: &[String]) -> String {
    format!(
        "argument {label}: invalid choice: {} (choose from {})",
        text::repr(value),
        choices.join(", ")
    )
}

fn is_option_like(arg: &str) -> bool {
    if arg.len() < 2 || !arg.starts_with('-') {
        return false;
    }
    if arg == "--" {
        return true;
    }
    // A negative number is a value, not an option.
    arg.chars().nth(1).map(|c| !c.is_ascii_digit()).unwrap_or(false) && arg != "-"
}

fn dest_for_options(options: &[&str]) -> String {
    let long = options.iter().find(|o| o.starts_with("--"));
    let chosen = long.copied().unwrap_or(options[0]);
    chosen.trim_start_matches('-').replace('-', "_")
}
