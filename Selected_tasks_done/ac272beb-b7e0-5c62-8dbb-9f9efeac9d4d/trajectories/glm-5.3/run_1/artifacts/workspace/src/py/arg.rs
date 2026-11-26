//! `argparse` as CPython 3.12 formats and parses it.
//!
//! The port covers the features the toolbox uses: positionals (including
//! `nargs='?'` and `REMAINDER`), store-true flags, options with values and
//! `type=int`, `choices`, subparsers, abbreviated long options, `--` and the
//! 80-column usage, help and error texts — byte for byte.

/// The width argparse computes for an 80-column terminal.
const WIDTH: usize = 78;
const MAX_HELP_POSITION: usize = 24;

/// How many command-line values an action takes.
#[derive(Debug, Clone, Copy, PartialEq)]
pub enum Nargs {
    One,
    Optional,
    ZeroOrMore,
    OneOrMore,
    /// A fixed `nargs=<int>` count.
    Count(usize),
    Remainder,
    Parser,
}

/// What an action does with its values.
#[derive(Debug, Clone, PartialEq)]
enum Kind {
    /// A positional argument (no option strings).
    Positional,
    /// `action="store_true"`.
    StoreTrue,
    /// A plain option that stores a value.
    Store,
    /// The automatic `-h/--help`.
    Help,
    /// Subcommand dispatch.
    Subparsers,
}

/// One argument definition, mirroring `argparse.Action`.
#[derive(Clone)]
pub struct Action {
    pub option_strings: Vec<String>,
    pub dest: String,
    kind: Kind,
    pub nargs: Nargs,
    pub choices: Option<Vec<String>>,
    pub default: Option<String>,
    pub required: bool,
    pub help: Option<String>,
    pub metavar: Option<String>,
    pub is_int: bool,
    /// For a subparsers action: `(name, help, parser)` triples.
    pub subparsers: Vec<SubCommand>,
}

/// A registered subcommand.
#[derive(Clone)]
pub struct SubCommand {
    pub name: String,
    pub help: Option<String>,
    pub parser: Parser,
}

impl Action {
    fn is_optional(&self) -> bool {
        !self.option_strings.is_empty()
    }

    /// The metavar used in usage and help lines.
    fn metavar(&self) -> String {
        if let Some(m) = &self.metavar {
            return m.clone();
        }
        if let Kind::Subparsers = self.kind {
            return self.sub_choices();
        }
        if self.is_optional() {
            self.dest.to_uppercase()
        } else {
            self.dest.clone()
        }
    }

    /// The metavar shown in help, honouring `choices`.
    fn help_metavar(&self) -> String {
        if let Some(m) = &self.metavar {
            return m.clone();
        }
        if let Kind::Subparsers = self.kind {
            return self.sub_choices();
        }
        if let Some(choices) = &self.choices {
            return format!("{{{}}}", choices.join(","));
        }
        self.metavar()
    }

    /// `{name,...}`: the choices a subparsers action offers.
    fn sub_choices(&self) -> String {
        format!(
            "{{{}}}",
            self.subparsers.iter().map(|s| s.name.as_str()).collect::<Vec<_>>().join(",")
        )
    }

    /// The name errors mention, like `_get_action_name`.
    fn error_name(&self) -> String {
        if !self.option_strings.is_empty() {
            self.option_strings.join("/")
        } else if self.metavar.is_some() {
            self.metavar.clone().unwrap_or_default()
        } else {
            self.dest.clone()
        }
    }
}

/// A parser: its actions, subcommands and texts.
#[derive(Clone)]
pub struct Parser {
    pub prog: String,
    pub description: Option<String>,
    pub add_help: bool,
    pub actions: Vec<Action>,
}

impl Parser {
    /// `argparse.ArgumentParser(prog, description=..., add_help=...)`.
    pub fn new(prog: &str, description: Option<&str>, add_help: bool) -> Self {
        let mut actions = Vec::new();
        if add_help {
            actions.push(Action {
                option_strings: vec!["-h".into(), "--help".into()],
                dest: "help".into(),
                kind: Kind::Help,
                nargs: Nargs::ZeroOrMore,
                choices: None,
                default: Some("==SUPPRESS==".into()),
                required: false,
                help: Some("show this help message and exit".into()),
                metavar: None,
                is_int: false,
                subparsers: Vec::new(),
            });
        }
        Parser {
            prog: prog.to_string(),
            description: description.map(String::from),
            add_help,
            actions,
        }
    }

    /// Adds a positional argument.
    #[allow(clippy::too_many_arguments)]
    pub fn add_positional(
        &mut self,
        name: &str,
        nargs: Nargs,
        choices: Option<Vec<String>>,
        default: Option<&str>,
        help: Option<&str>,
    ) {
        self.actions.push(Action {
            option_strings: Vec::new(),
            dest: name.replace('-', "_"),
            kind: Kind::Positional,
            nargs,
            choices,
            default: default.map(String::from),
            // Positionals are required unless their nargs lets them be
            // absent, which is what `_get_positional_kwargs` decides.
            required: !matches!(
                nargs,
                Nargs::Optional | Nargs::ZeroOrMore | Nargs::Remainder | Nargs::Parser
            ),
            help: help.map(String::from),
            metavar: None,
            is_int: false,
            subparsers: Vec::new(),
        });
    }

    /// Adds an option taking a fixed number of values, as `nargs=<int>` does.
    pub fn add_count_option(
        &mut self,
        options: &[&str],
        count: usize,
        metavar: Option<&str>,
        help: Option<&str>,
    ) {
        self.actions.push(Action {
            option_strings: options.iter().map(|s| s.to_string()).collect(),
            dest: derive_dest(options),
            kind: Kind::Store,
            nargs: Nargs::Count(count),
            choices: None,
            default: None,
            required: false,
            help: help.map(String::from),
            metavar: metavar.map(String::from),
            is_int: false,
            subparsers: Vec::new(),
        });
    }

    /// Adds `action="store_true"`.
    pub fn add_store_true(&mut self, options: &[&str], help: Option<&str>) {
        self.actions.push(Action {
            option_strings: options.iter().map(|s| s.to_string()).collect(),
            dest: derive_dest(options),
            kind: Kind::StoreTrue,
            nargs: Nargs::ZeroOrMore,
            choices: None,
            default: Some("false".into()),
            required: false,
            help: help.map(String::from),
            metavar: None,
            is_int: false,
            subparsers: Vec::new(),
        });
    }

    /// Adds a plain option storing one value.
    pub fn add_option(
        &mut self,
        options: &[&str],
        choices: Option<Vec<String>>,
        default: Option<&str>,
        help: Option<&str>,
        is_int: bool,
    ) {
        self.actions.push(Action {
            option_strings: options.iter().map(|s| s.to_string()).collect(),
            dest: derive_dest(options),
            kind: Kind::Store,
            nargs: Nargs::One,
            choices,
            default: default.map(String::from),
            required: false,
            help: help.map(String::from),
            metavar: None,
            is_int,
            subparsers: Vec::new(),
        });
    }

    /// Adds subcommand dispatch, returning a handle to add subcommands.
    ///
    /// `dest` is the argument the subcommand name is stored under; argparse
    /// suppresses it by default, which the sentinel name models.
    pub fn add_subparsers(&mut self, dest: Option<&str>) -> &mut Action {
        self.actions.push(Action {
            option_strings: Vec::new(),
            dest: dest.unwrap_or(SUPPRESSED_DEST).to_string(),
            kind: Kind::Subparsers,
            nargs: Nargs::Parser,
            choices: None,
            default: Some(SUPPRESS_DEFAULT.to_string()),
            required: false,
            help: None,
            metavar: None,
            is_int: false,
            subparsers: Vec::new(),
        });
        self.actions.last_mut().expect("subparsers action pushed")
    }

    /// The prog a subparser uses, which argparse builds from this parser's
    /// own `prog`.
    pub fn subparser_prog_prefix(&self) -> String {
        self.prog.clone()
    }

    fn positionals(&self) -> impl Iterator<Item = &Action> {
        self.actions.iter().filter(|a| !a.is_optional())
    }

    /// The single optionals list for usage lines.
    fn optionals(&self) -> Vec<&Action> {
        self.actions.iter().filter(|a| a.is_optional()).collect()
    }

    /// `format_usage()`: the usage line with a trailing newline.
    pub fn format_usage(&self) -> String {
        let actions: Vec<&Action> = self.actions.iter().collect();
        let mut line = format_usage_line(self, &actions, "usage: ");
        if line.ends_with('\n') {
            line.pop();
        }
        format!("{line}\n")
    }

    /// `format_help()`: the whole help text, assembled the way
    /// `HelpFormatter.format_help` joins its sections.
    pub fn format_help(&self) -> String {
        let mut out = String::new();
        // The usage item, which ends with a blank line of its own.
        let actions: Vec<&Action> = self.actions.iter().collect();
        let mut usage = format_usage_line(self, &actions, "usage: ");
        while usage.ends_with('\n') {
            usage.pop();
        }
        if !usage.is_empty() {
            out.push_str(&usage);
            out.push_str("\n\n");
        }
        // The description item.
        if let Some(description) = &self.description {
            out.push_str(&fill_text(description, WIDTH));
            out.push_str("\n\n");
        }
        let positionals: Vec<&Action> = self.positionals().collect();
        let optionals = self.optionals();
        // `_action_max_length` spans every action in every section.
        let mut max_len = 0usize;
        for action in positionals.iter().chain(optionals.iter()) {
            max_len = max_len.max(help_invocation(action).chars().count() + 2);
            for sub in &action.subparsers {
                max_len = max_len.max(help_invocation(&sub_action(sub)).chars().count() + 4);
            }
        }
        let help_position = (max_len + 2).min(MAX_HELP_POSITION);
        if !positionals.is_empty() {
            out.push_str("\npositional arguments:\n");
            for action in &positionals {
                // A subparsers action's children follow it, one step deeper.
                out.push_str(&format_action(action, &None, 2, help_position));
            }
            out.push('\n');
        }
        if !optionals.is_empty() {
            out.push_str("\noptions:\n");
            for action in &optionals {
                out.push_str(&format_action(action, &None, 2, help_position));
            }
            out.push('\n');
        }
        // Three or more newlines collapse to two, and the text is stripped.
        let collapsed = collapse_newlines(&out);
        format!("{}\n", collapsed.trim_matches('\n'))
    }

    /// Parses `argv`, printing argparse's own output and returning the exit
    /// code on failure.
    pub fn parse(&self, argv: &[String]) -> Outcome {
        let mut names = Args::default();
        // `parse_known_args` puts every action's default in the namespace
        // before parsing, so a subparser's defaults can override them.
        for action in &self.actions {
            if let Some(default) = &action.default {
                if default != SUPPRESS_DEFAULT {
                    names.set(&action.dest, default_value(action, default));
                }
            } else {
                names.set(&action.dest, Value::Null);
            }
        }
        match self.parse_known(argv, &mut names, &self.prog) {
            Ok(mut extras) => {
                // A subparser's leftovers ride on the namespace.
                extras.extend(names.take_unrecognized());
                if extras.is_empty() {
                    Outcome::Parsed(names)
                } else {
                    let err = self.failure(
                &self.prog,
                &format!("unrecognized arguments: {}", extras.join(" ")),
            );
                    err.into_outcome(self)
                }
            }
            Err(err) => err.into_outcome(self),
        }
    }

    /// The parse loop, mirroring `_parse_known_args`.
    ///
    /// Returns the arguments argparse could not recognise.
    fn parse_known(
        &self,
        argv: &[String],
        names: &mut Args,
        prog: &str,
    ) -> Result<Vec<String>, ParseFailure> {
        let actions: Vec<&Action> = self.actions.iter().collect();
        self.parse_known_actions(argv, names, &actions, prog)
    }
}

/// The result of parsing: either the arguments or an exit code (after any
/// output argparse itself printed).
pub enum Outcome {
    Parsed(Args),
    Exit(i32),
}

/// A parse failure: argparse prints the usage line and its own message.
struct ParseFailure {
    prog: String,
    usage: String,
    message: Option<String>,
    /// Help was requested: print the full help to stdout and exit 0.
    help: bool,
}

impl ParseFailure {
    fn into_outcome(self, parser: &Parser) -> Outcome {
        if self.help {
            print!("{}", parser.format_help());
            return Outcome::Exit(0);
        }
        if let Some(message) = &self.message {
            eprint!("{}", self.usage);
            eprintln!("{}: error: {message}", self.prog);
        }
        Outcome::Exit(2)
    }
}

/// The parsed arguments, by `dest`.
#[derive(Default)]
pub struct Args {
    values: Vec<(String, Value)>,
}

impl Args {
    /// The value for a `dest`.
    pub fn get(&self, dest: &str) -> Option<&Value> {
        self.values.iter().find(|(k, _)| k == dest).map(|(_, v)| v)
    }

    /// A `store_true` flag.
    pub fn flag(&self, dest: &str) -> bool {
        matches!(self.get(dest), Some(Value::Bool(true)))
    }

    /// A value-taking option or positional, as text.
    ///
    /// A `choices`-checked value is stored as a choice, which reads the same
    /// here as a plain string.
    pub fn str(&self, dest: &str) -> Option<&str> {
        match self.get(dest) {
            Some(Value::Text(s)) => s.as_deref(),
            Some(Value::Choice(s)) => Some(s.as_str()),
            _ => None,
        }
    }

    /// A `type=int` option.
    pub fn int(&self, dest: &str) -> Option<i64> {
        match self.get(dest) {
            Some(Value::Int(i)) => Some(*i),
            _ => None,
        }
    }

    /// A `REMAINDER` positional, as a list of strings.
    pub fn list(&self, dest: &str) -> Vec<String> {
        match self.get(dest) {
            Some(Value::List(items)) => items.clone(),
            _ => Vec::new(),
        }
    }

    /// The namespace attribute argparse keeps subparser leftovers in.
    fn set_unrecognized(&mut self, items: Vec<String>) {
        self.set(UNRECOGNIZED_KEY, Value::List(items));
    }

    /// Takes the leftovers out of the namespace, like `_parse_known_args2`.
    fn take_unrecognized(&mut self) -> Vec<String> {
        let found = self.values.iter().position(|(k, _)| k == UNRECOGNIZED_KEY);
        match found {
            Some(i) => match self.values.remove(i) {
                (_, Value::List(items)) => items,
                _ => Vec::new(),
            },
            None => Vec::new(),
        }
    }

    /// Copies every attribute of another namespace onto this one, the way a
    /// subparser's namespace is merged into its parent's.
    fn merge_from(&mut self, other: Args) {
        for (key, value) in other.values {
            self.set(&key, value);
        }
    }

    fn set(&mut self, dest: &str, value: Value) {
        match self.values.iter_mut().find(|(k, _)| k == dest) {
            Some(slot) => slot.1 = value,
            None => self.values.push((dest.to_string(), value)),
        }
    }
}

/// The attribute name argparse stores unrecognized subparser arguments under.
const UNRECOGNIZED_KEY: &str = "\u{0}unrecognized";

/// A stored argument value.
#[derive(Clone, Debug)]
pub enum Value {
    /// `None`, what an action without a default gets.
    Null,
    Bool(bool),
    Text(Option<String>),
    Int(i64),
    List(Vec<String>),
    Choice(String),
}

impl PartialEq for Value {
    fn eq(&self, other: &Self) -> bool {
        match (self, other) {
            (Value::Null, Value::Null) => true,
            (Value::Bool(a), Value::Bool(b)) => a == b,
            (Value::Text(a), Value::Text(b)) => a == b,
            (Value::Int(a), Value::Int(b)) => a == b,
            (Value::List(a), Value::List(b)) => a == b,
            (Value::Choice(a), Value::Choice(b)) => a == b,
            // argparse compares `action.default is getattr(...)`, which for
            // the strings and bools the tools use is a value comparison.
            (Value::Text(Some(a)), Value::Choice(b)) | (Value::Choice(b), Value::Text(Some(a))) => {
                a == b
            }
            _ => false,
        }
    }
}

fn derive_dest(options: &[&str]) -> String {
    let long = options
        .iter()
        .find(|o| o.len() > 1 && o.as_bytes()[1] == b'-')
        .copied()
        .unwrap_or(options[0]);
    long.trim_start_matches('-').replace('-', "_")
}

/// argparse's `SUPPRESS` sentinel, as it appears in an action's default.
const SUPPRESS_DEFAULT: &str = "==SUPPRESS==";

/// The `dest` of a subparsers action argparse suppresses.
const SUPPRESSED_DEST: &str = "\u{0}subparsers";

/// The namespace value a default becomes before parsing.
fn default_value(action: &Action, default: &str) -> Value {
    match action.kind {
        Kind::StoreTrue => Value::Bool(false),
        _ => Value::Text(Some(default.to_string())),
    }
}

/// A string default converted through the action's type, as the end of
/// `_parse_known_args` does.
fn convert_default(action: &Action, default: &str) -> Value {
    if action.is_int {
        match default.parse::<i64>() {
            Ok(i) => Value::Int(i),
            // `int()` failures surface as argparse errors.
            Err(_) => Value::Text(Some(default.to_string())),
        }
    } else {
        Value::Text(Some(default.to_string()))
    }
}

/// `_format_action`: one entry of a help section, laid out the way the
/// formatter does, including its indented subactions.
fn format_action(
    action: &Action,
    sub_help: &Option<String>,
    indent: usize,
    help_position: usize,
) -> String {
    let mut out = String::new();
    let header = help_invocation(action);
    let help: Option<String> = match sub_help {
        Some(h) => Some(h.clone()),
        None => action.help.clone(),
    };
    let help_width = WIDTH.saturating_sub(help_position).max(11);
    let action_width = help_position.saturating_sub(indent + 2);
    let header_len = header.chars().count();
    let mut indent_first = 0usize;
    if help.as_deref().is_none_or(str::is_empty) {
        // No help text: the label stands on its own line.
        out.push_str(&" ".repeat(indent));
        out.push_str(&header);
        out.push('\n');
        return finish_action(out, action, sub_help, indent, help_position);
    }
    let help_text = help.clone().unwrap_or_default();
    if header_len <= action_width {
        out.push_str(&" ".repeat(indent));
        out.push_str(&header);
        out.push_str(&" ".repeat(action_width.saturating_sub(header_len) + 2));
    } else {
        out.push_str(&" ".repeat(indent));
        out.push_str(&header);
        out.push('\n');
        indent_first = help_position;
    }
    for (i, line) in wrap_text(&help_text, help_width).iter().enumerate() {
        if i > 0 {
            out.push('\n');
            out.push_str(&" ".repeat(help_position));
        } else if indent_first > 0 {
            out.push_str(&" ".repeat(indent_first));
        }
        out.push_str(line);
    }
    out.push('\n');
    finish_action(out, action, sub_help, indent, help_position)
}

/// Appends the subactions of a subparsers action, indented one step further.
fn finish_action(
    mut out: String,
    action: &Action,
    _sub_help: &Option<String>,
    _indent: usize,
    help_position: usize,
) -> String {
    for sub in &action.subparsers {
        out.push_str(&format_action(&sub_action(sub), &sub.help, 4, help_position));
    }
    out
}

/// `_format_action_invocation`: the label a help entry is written under.
fn help_invocation(action: &Action) -> String {
    if action.is_optional() {
        // Flags are just their option strings.
        if action.nargs == Nargs::ZeroOrMore {
            return action.option_strings.join(", ");
        }
        // `_metavar_formatter` prefers the choices over the plain name.
        let args_string = format_metavar(action, action.help_metavar());
        action
            .option_strings
            .iter()
            .map(|o| format!("{o} {args_string}"))
            .collect::<Vec<_>>()
            .join(", ")
    } else {
        // Positionals are just their metavar, without the nargs brackets.
        metavar_of(action)
    }
}

/// `_metavar_formatter`: the metavar itself, honouring `metavar` and
/// `choices`.
fn metavar_of(action: &Action) -> String {
    if let Some(m) = &action.metavar {
        return m.clone();
    }
    if let Some(choices) = &action.choices {
        return format!("{{{}}}", choices.join(","));
    }
    if let Kind::Subparsers = action.kind {
        return action.sub_choices();
    }
    action.dest.clone()
}

/// The metavar of a fixed `nargs=<int>` count: once per value, or the tuple
/// the metavar itself already names.
fn count_metavar(action: &Action, n: usize) -> String {
    if action.metavar.is_some() {
        return action.help_metavar();
    }
    let metavar = action.help_metavar();
    vec![metavar; n].join(" ")
}

/// `_format_args`: the metavar with the action's `nargs` applied.
fn format_metavar(action: &Action, metavar: String) -> String {
    match action.nargs {
        Nargs::One => metavar,
        Nargs::Optional => format!("[{metavar}]"),
        Nargs::ZeroOrMore => format!("[{metavar} ...]"),
        Nargs::OneOrMore => format!("{metavar} [{metavar} ...]"),
        // The metavar of a fixed count already carries its own spacing.
        Nargs::Count(_) => metavar,
        Nargs::Remainder => "...".to_string(),
        Nargs::Parser => format!("{metavar} ..."),
    }
}

/// `_long_break_matcher`: three or more newlines collapse to two.
fn collapse_newlines(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut run = 0usize;
    for c in text.chars() {
        if c == '\n' {
            run += 1;
            if run <= 2 {
                out.push('\n');
            }
        } else {
            run = 0;
            out.push(c);
        }
    }
    out
}

/// The metavar with `nargs` applied, for usage lines.
fn format_metavar_usage(action: &Action) -> String {
    let metavar = action.help_metavar();
    match action.nargs {
        Nargs::One => metavar,
        Nargs::Optional => format!("[{metavar}]"),
        Nargs::ZeroOrMore => format!("[{metavar} ...]"),
        Nargs::OneOrMore => format!("{metavar} [{metavar} ...]"),
        // The metavar of a fixed count already carries its own spacing.
        Nargs::Count(_) => metavar,
        Nargs::Remainder => "...".to_string(),
        Nargs::Parser => format!("{metavar} ..."),
    }
}

/// A stand-in action describing a subcommand's line in the help.
fn sub_action(sub: &SubCommand) -> Action {
    Action {
        option_strings: Vec::new(),
        dest: sub.name.clone(),
        kind: Kind::Positional,
        nargs: Nargs::One,
        choices: None,
        default: None,
        required: false,
        help: None,
        metavar: None,
        is_int: false,
        subparsers: Vec::new(),
    }
}

/// Fills `text` at the given width, like `_format_text`.
fn fill_text(text: &str, width: usize) -> String {
    let normalised: Vec<String> = crate::py::text::split_ws(text);
    let normalised = normalised.join(" ");
    wrap_text(&normalised, width).join("\n")
}

/// `textwrap.wrap` without `keepends`: word wrap with a space separator.
fn wrap_text(text: &str, width: usize) -> Vec<String> {
    if text.is_empty() {
        return vec![String::new()];
    }
    let words: Vec<String> = crate::py::text::split_ws(text);
    let mut lines = Vec::new();
    let mut current = String::new();
    for word in words {
        if !current.is_empty() && current.chars().count() + 1 + word.chars().count() > width {
            lines.push(std::mem::take(&mut current));
        }
        if !current.is_empty() {
            current.push(' ');
        }
        current.push_str(&word);
    }
    lines.push(current);
    lines
}

/// Formats the usage line (without the trailing newline handling).
fn format_usage_line(parser: &Parser, actions: &[&Action], prefix: &str) -> String {
    let mut optionals = Vec::new();
    let mut positionals = Vec::new();
    for action in actions {
        if action.is_optional() {
            optionals.push(*action);
        } else {
            positionals.push(*action);
        }
    }
    let optional_parts = actions_usage(&optionals);
    let positional_parts = actions_usage(&positionals);
    let mut parts = vec![parser.prog.clone()];
    parts.extend(optional_parts.iter().cloned());
    parts.extend(positional_parts.iter().cloned());
    let usage = parts.join(" ");
    let prefix_len = prefix.chars().count();
    if prefix_len + usage.chars().count() <= WIDTH {
        if usage.is_empty() {
            return format!("{prefix}{}\n", parser.prog);
        }
        return format!("{prefix}{usage}\n");
    }
    // Wrap: optionals then positionals, in the order argparse lays them out.
    let text_width = WIDTH;
    let mut lines: Vec<String> = Vec::new();
    // argparse's part regexp keeps bracket groups whole and splits on spaces.
    let opt_words: Vec<String> = optional_parts.iter().flat_map(|p| split_usage_parts(p)).collect();
    let pos_words: Vec<String> = positional_parts.iter().flat_map(|p| split_usage_parts(p))
        .collect();
    if prefix_len + parser.prog.chars().count() <= (3 * text_width) / 4 {
        let indent = " ".repeat(prefix_len + parser.prog.chars().count() + 1);
        let mut with_prog = vec![parser.prog.clone()];
        with_prog.extend(opt_words.iter().cloned());
        lines.extend(wrap_parts(&with_prog, &indent, prefix, text_width));
        if !pos_words.is_empty() {
            lines.extend(wrap_parts(&pos_words, &indent, "", text_width));
        }
    } else {
        let indent = " ".repeat(prefix_len);
        let mut all = opt_words.clone();
        all.extend(pos_words.iter().cloned());
        lines.extend(wrap_parts(&all, &indent, "", text_width));
        lines.insert(0, parser.prog.clone());
    }
    lines.join("\n") + "\n"
}

/// Splits usage text into wrappable parts with argparse's regexp.
///
/// Bracket groups stay whole, as `\[.*?\]+` does, and everything else
/// splits on runs of spaces.
fn split_usage_parts(s: &str) -> Vec<String> {
    let chars: Vec<char> = s.chars().collect();
    let mut parts = Vec::new();
    let mut i = 0usize;
    while i < chars.len() {
        if chars[i] == ' ' {
            i += 1;
            continue;
        }
        let open = chars[i] == '[' || chars[i] == '(';
        let close = if chars[i] == '[' { ']' } else { ')' };
        if open {
            // The lazy `.*?` stops at the first closing bracket run.
            let mut j = i + 1;
            while j < chars.len() && chars[j] != close {
                j += 1;
            }
            while j < chars.len() && chars[j] == close {
                j += 1;
            }
            let part: String = chars[i..j].iter().collect();
            // Only a bracket group a space or the end follows counts as one
            // part; otherwise it is an ordinary word.
            if j >= chars.len() || chars[j] == ' ' {
                parts.push(part);
                i = j;
                continue;
            }
        }
        let start = i;
        while i < chars.len() && chars[i] != ' ' {
            i += 1;
        }
        parts.push(chars[start..i].iter().collect());
    }
    parts
}

/// Splits usage text into wrappable parts with argparse's regexp.
fn wrap_parts(parts: &[String], indent: &str, prefix: &str, text_width: usize) -> Vec<String> {
    let mut lines = Vec::new();
    let mut line: Vec<&str> = Vec::new();
    let indent_len = indent.chars().count();
    let mut line_len = if prefix.is_empty() {
        indent_len.saturating_sub(1)
    } else {
        prefix.chars().count().saturating_sub(1)
    };
    for part in parts {
        let part_len = part.chars().count();
        if line_len + 1 + part_len > text_width && !line.is_empty() {
            lines.push(format!("{}{}", indent, line.join(" ")));
            line.clear();
            line_len = indent_len.saturating_sub(1);
        }
        line.push(part);
        line_len += part_len + 1;
    }
    if !line.is_empty() {
        lines.push(format!("{}{}", indent, line.join(" ")));
    }
    if !prefix.is_empty() && !lines.is_empty() {
        // The first line keeps the prefix instead of the indent.
        let stripped = lines[0][indent_len..].to_string();
        lines[0] = format!("{prefix}{stripped}");
    }
    lines
}

/// The bracketed usage fragments for a list of actions.
fn actions_usage(actions: &[&Action]) -> Vec<String> {
    let mut parts = Vec::new();
    for action in actions {
        if action.is_optional() {
            let part = match action.nargs {
                // `store_true` takes no values at all.
                Nargs::ZeroOrMore if matches!(action.kind, Kind::StoreTrue | Kind::Help) => {
                    action.option_strings[0].clone()
                }
                // A fixed count's metavar is the metavar once per value, or
                // the tuple `metavar=("OLD", "NEW")` joined by spaces.
                Nargs::Count(n) => format!(
                    "{} {}",
                    action.option_strings[0],
                    count_metavar(action, n)
                ),
                // The nargs decoration of the metavar belongs to the part;
                // the option's own brackets come from it being optional.
                Nargs::One | Nargs::Optional | Nargs::ZeroOrMore | Nargs::OneOrMore => {
                    format!(
                        "{} {}",
                        action.option_strings[0],
                        format_metavar(action, action.help_metavar())
                    )
                }
                _ => action.option_strings[0].clone(),
            };
            if action.required {
                parts.push(part);
            } else {
                parts.push(format!("[{part}]"));
            }
        } else {
            parts.push(format_metavar_usage(action));
        }
    }
    parts
}

impl Parser {
    /// The parse loop, mirroring `_parse_known_args`.
    fn parse_known_actions(
        &self,
        argv: &[String],
        names: &mut Args,
        actions: &[&Action],
        prog: &str,
    ) -> Result<Vec<String>, ParseFailure> {
        // 1. Classify every argument as an optional, an argument or '--'.
        let mut option_indices: Vec<Option<Vec<(usize, String, Option<char>, Option<String>)>>> =
            vec![None; argv.len()];
        let mut pattern = String::new();
        let mut after_dashdash = false;
        for (i, arg) in argv.iter().enumerate() {
            if after_dashdash {
                pattern.push('A');
                continue;
            }
            if arg == "--" {
                after_dashdash = true;
                pattern.push('-');
                continue;
            }
            match self.parse_optional(arg) {
                Some(tuples) => {
                    option_indices[i] = Some(tuples);
                    pattern.push('O');
                }
                None => pattern.push('A'),
            }
        }

        // 2. Alternate between positionals and optionals.
        let mut extras: Vec<String> = Vec::new();
        let mut seen: Vec<String> = Vec::new();
        let mut positionals: Vec<&Action> =
            actions.iter().copied().filter(|a| !a.is_optional()).collect();
        let max_option_index = option_indices
            .iter()
            .rposition(|o| o.is_some())
            .map(|i| i as i64)
            .unwrap_or(-1);
        let mut start_index = 0usize;
        while start_index as i64 <= max_option_index {
            // The next option at or after this index.
            let next_option_index = option_indices
                .iter()
                .enumerate()
                .filter(|(i, o)| *i >= start_index && o.is_some())
                .map(|(i, _)| i)
                .min()
                .unwrap_or(argv.len());
            if start_index != next_option_index {
                let end = self.consume_positionals(
                    &mut positionals,
                    &pattern,
                    argv,
                    start_index,
                    names,
                    &mut seen,
                    prog,
                )?;
                // Only parse the next optional if the positionals did not
                // already swallow it.
                if end > start_index {
                    start_index = end;
                    continue;
                }
                start_index = end;
            }
            // Arguments before an option we cannot reach are extras.
            if option_indices.get(start_index).is_none_or(|o| o.is_none()) {
                extras.extend_from_slice(&argv[start_index..next_option_index]);
                start_index = next_option_index;
            }
            // Consume the optional at this index.
            start_index = self.consume_optional(
                start_index,
                argv,
                &option_indices,
                &pattern,
                names,
                &mut seen,
                &mut extras,
                prog,
            )?;
        }
        // Trailing positionals, then anything left over.
        let stop_index = self.consume_positionals(
            &mut positionals,
            &pattern,
            argv,
            start_index,
            names,
            &mut seen,
            prog,
        )?;
        extras.extend_from_slice(&argv[stop_index.min(argv.len())..]);
        // Required actions must have been present; string defaults that were
        // never given as arguments go through the type conversion now.
        let mut required: Vec<String> = Vec::new();
        for action in actions {
            if !seen.contains(&action.dest) {
                if action.required {
                    required.push(action.error_name());
                } else if let Some(default) = &action.default {
                    if action.is_int
                        && default != SUPPRESS_DEFAULT
                        && names.get(&action.dest) == Some(&default_value(action, default))
                    {
                        names.set(&action.dest, convert_default(action, default));
                    }
                }
            }
        }
        if !required.is_empty() {
            return Err(self.failure(prog, &format!(
                "the following arguments are required: {}",
                required.join(", ")
            )));
        }
        Ok(extras)
    }

    /// `_parse_optional`: which action an argument might name.
    fn parse_optional(
        &self,
        arg: &str,
    ) -> Option<Vec<(usize, String, Option<char>, Option<String>)>> {
        if arg.is_empty() || !arg.starts_with('-') {
            return None;
        }
        let mut exact: Vec<usize> = Vec::new();
        for (i, action) in self.actions.iter().enumerate() {
            if action.option_strings.iter().any(|o| o == arg) {
                exact.push(i);
            }
        }
        if let Some(&i) = exact.first() {
            return Some(vec![(i, arg.to_string(), None, None)]);
        }
        if arg.chars().count() == 1 {
            return None;
        }
        // --opt=value
        if let Some((option_string, value)) = arg.split_once('=') {
            let matches: Vec<usize> = self
                .actions
                .iter()
                .enumerate()
                .filter(|(_, a)| a.option_strings.iter().any(|o| o == option_string))
                .map(|(i, _)| i)
                .collect();
            if let Some(&i) = matches.first() {
                return Some(vec![
                (i, option_string.to_string(), Some('='), Some(value.to_string())),
            ]);
            }
        }
        // Abbreviations, then unknown option-looking arguments.
        let mut candidates: Vec<(usize, String, Option<char>, Option<String>)> = Vec::new();
        if arg.starts_with("--") {
            let prefix = arg.split('=').next().unwrap_or(arg);
            for (i, action) in self.actions.iter().enumerate() {
                for option_string in &action.option_strings {
                    if option_string.starts_with("--") && option_string.starts_with(prefix) {
                        candidates.push((i, option_string.clone(), None, None));
                    }
                }
            }
            if !candidates.is_empty() {
                return Some(candidates);
            }
        }
        // Short option with an attached value, e.g. -t4.
        let bytes = arg.as_bytes();
        if bytes.len() > 2 && bytes[0] == b'-' && bytes[1] != b'-' {
            let short = &arg[..2];
            let matches: Vec<usize> = self
                .actions
                .iter()
                .enumerate()
                .filter(|(_, a)| a.option_strings.iter().any(|o| *o == short))
                .map(|(i, _)| i)
                .collect();
            if let Some(&i) = matches.first() {
                let tail = arg[2..].to_string();
                return Some(vec![(i, short.to_string(), Some('\0'), Some(tail))]);
            }
        }
        if arg.contains(' ') {
            return None;
        }
        // Negative numbers stay positional.
        if is_negative_number(arg) {
            return None;
        }
        Some(vec![(usize::MAX, arg.to_string(), None, None)])
    }

    fn consume_optional(
        &self,
        start_index: usize,
        argv: &[String],
        option_indices: &[Option<Vec<(usize, String, Option<char>, Option<String>)>>],
        pattern: &str,
        names: &mut Args,
        seen: &mut Vec<String>,
        extras: &mut Vec<String>,
        prog: &str,
    ) -> Result<usize, ParseFailure> {
        let tuples = option_indices[start_index].clone().unwrap_or_default();
        if tuples.len() > 1 {
            let options = tuples
                .iter()
                .map(|(_, o, _, _)| o.clone())
                .collect::<Vec<_>>()
                .join(", ");
            return Err(self.failure(
                prog,
                &format!("ambiguous option: {} could match {}", argv[start_index], options),
            ));
        }
        let (action_idx, option_string, sep, explicit_arg) = tuples[0].clone();
        if action_idx == usize::MAX {
            extras.push(argv[start_index].clone());
            return Ok(start_index + 1);
        }
        let action = self.actions[action_idx].clone();
        // An explicit value from --opt=value or -ovalue.
        if let Some(explicit) = explicit_arg.clone() {
            if action.nargs == Nargs::ZeroOrMore {
                // Flags cannot take an explicit value.
                return Err(self.failure(
                    prog,
                    &format!("ignored explicit argument '{explicit}'"),
                ));
            }
            take_action(self, &action, &[explicit], &option_string, names, seen, prog)?;
            return Ok(start_index + 1);
        }
        let _ = sep;
        // Match the values that follow: flags take none, whatever the
        // pattern offers, the way nargs=0 does.
        let rest = &pattern[start_index + 1..];
        let arg_count = if matches!(action.kind, Kind::StoreTrue | Kind::Help) {
            0
        } else {
            match_argument(&action.nargs, rest).ok_or_else(|| self.nargs_failure(prog, &action))?
        };
        let stop = start_index + 1 + arg_count;
        let values = argv[start_index + 1..stop].to_vec();
        take_action(self, &action, &values, &option_string, names, seen, prog)?;
        Ok(stop)
    }

    /// `consume_positionals`: matches positionals against the pattern from
    /// `start_index` on and takes their actions.
    fn consume_positionals(
        &self,
        positionals: &mut Vec<&Action>,
        pattern: &str,
        argv: &[String],
        start_index: usize,
        names: &mut Args,
        seen: &mut Vec<String>,
        prog: &str,
    ) -> Result<usize, ParseFailure> {
        let tail = &pattern[start_index.min(pattern.len())..];
        let arg_counts = match_arguments_partial(positionals, tail);
        let mut index = start_index;
        for (i, count) in arg_counts.iter().enumerate() {
            let action = (*positionals[i]).clone();
            let end = (index + count).min(argv.len());
            let mut values: Vec<String> = argv[index..end].to_vec();
            // The first `--` is stripped unless the action takes everything.
            if action.nargs == Nargs::Parser {
                if pattern.as_bytes().get(index) == Some(&b'-') {
                    if let Some(pos) = values.iter().position(|v| v == "--") {
                        values.remove(pos);
                    }
                }
            } else if action.nargs != Nargs::Remainder {
                let window_end = (index + count).min(pattern.len());
                if pattern.as_bytes()[index..window_end].contains(&b'-') {
                    if let Some(pos) = values.iter().position(|v| v == "--") {
                        values.remove(pos);
                    }
                }
            }
            index += count;
            take_action(self, &action, &values, "", names, seen, prog)?;
        }
        positionals.drain(0..arg_counts.len());
        Ok(index)
    }

    fn nargs_failure(&self, prog: &str, action: &Action) -> ParseFailure {
        let message = match action.nargs {
            Nargs::One => "expected one argument".to_string(),
            Nargs::Optional => "expected at most one argument".to_string(),
            Nargs::OneOrMore => "expected at least one argument".to_string(),
            Nargs::Count(n) => format!("expected {n} arguments"),
            Nargs::ZeroOrMore | Nargs::Remainder | Nargs::Parser => {
                "expected one argument".to_string()
            }
        };
        self.failure_action(prog, action, &message)
    }

    fn failure(&self, prog: &str, message: &str) -> ParseFailure {
        ParseFailure {
            prog: prog.to_string(),
            usage: self.format_usage_for_prog(prog),
            message: Some(message.to_string()),
            help: false,
        }
    }

    fn failure_action(&self, prog: &str, action: &Action, message: &str) -> ParseFailure {
        let name = action.error_name();
        ParseFailure {
            prog: prog.to_string(),
            usage: self.format_usage_for_prog(prog),
            message: Some(format!("argument {name}: {message}")),
            help: false,
        }
    }

    /// The usage line printed with an error, for a given prog.
    fn format_usage_for_prog(&self, prog: &str) -> String {
        let mut clone = self.clone();
        clone.prog = prog.to_string();
        clone.format_usage()
    }
}

fn is_negative_number(arg: &str) -> bool {
    let body = arg.strip_prefix('-').unwrap_or(arg);
    !body.is_empty() && body.chars().all(|c| c.is_ascii_digit())
}

/// Applies an action's values to the namespace, converting and validating.
fn take_action(
    parser: &Parser,
    action: &Action,
    values: &[String],
    option_string: &str,
    names: &mut Args,
    seen: &mut Vec<String>,
    prog: &str,
) -> Result<(), ParseFailure> {
    let _ = option_string;
    // The help action prints the help and exits.
    if action.kind == Kind::Help {
        return Err(ParseFailure {
            prog: prog.to_string(),
            usage: String::new(),
            message: None,
            help: true,
        });
    }
    if action.kind == Kind::Subparsers {
        // The subcommand name is stored under the tool's `dest`, or under the
        // suppressed sentinel argparse uses when there is none.
        let value = values.first().cloned().unwrap_or_default();
        names.set(&action.dest, Value::Text(Some(value.clone())));
        let Some(sub) = action.subparsers.iter().find(|s| s.name == value) else {
            let choices = action
                .subparsers
                .iter()
                .map(|s| s.name.clone())
                .collect::<Vec<_>>()
                .join(", ");
            return Err(parser.failure(
                prog,
                &format!(
                    "argument {}: invalid choice: '{value}' (choose from {choices})",
                    action.error_name()
                ),
            ));
        };
        // The subcommand parses what follows into a fresh namespace, which is
        // then merged over ours; its own leftovers are ours to report.
        let sub_prog = format!("{} {}", parser.subparser_prog_prefix(), sub.name);
        let remaining: Vec<String> = values.iter().skip(1).cloned().collect();
        let mut sub_names = Args::default();
        for sub_action in &sub.parser.actions {
            if let Some(default) = &sub_action.default {
                if default != SUPPRESS_DEFAULT {
                    sub_names.set(&sub_action.dest, default_value(sub_action, default));
                }
            } else {
                sub_names.set(&sub_action.dest, Value::Null);
            }
        }
        let sub_actions: Vec<&Action> = sub.parser.actions.iter().collect();
        let sub_extras =
            sub.parser.parse_known_actions(&remaining, &mut sub_names, &sub_actions, &sub_prog)?;
        names.merge_from(sub_names);
        if !sub_extras.is_empty() {
            names.set_unrecognized(sub_extras);
        }
        seen.push(action.dest.clone());
        return Ok(());
    }
    if action.kind == Kind::StoreTrue {
        names.set(&action.dest, Value::Bool(true));
        seen.push(action.dest.clone());
        return Ok(());
    }
    // Convert and validate the values.
    let mut converted: Vec<Value> = Vec::new();
    match action.nargs {
        Nargs::Optional if values.is_empty() => {
            // An absent `nargs='?'` argument is None when no default names
            // one, exactly as argparse leaves it.
            converted.push(Value::Text(action.default.clone()));
        }
        Nargs::ZeroOrMore if values.is_empty() && !action.is_optional() => {
            match &action.default {
                Some(default) => converted.push(Value::Text(Some(default.clone()))),
                None => converted.push(Value::List(Vec::new())),
            }
        }
        _ => {
            if values.len() == 1 && matches!(action.nargs, Nargs::One | Nargs::Optional) {
                let value = convert_value(parser, action, &values[0], prog)?;
                check_value(parser, action, &value, prog)?;
                converted.push(value);
            } else if action.nargs == Nargs::Remainder {
                converted.push(Value::List(values.to_vec()));
            } else {
                let mut list = Vec::new();
                for v in values {
                    let value = convert_value(parser, action, v, prog)?;
                    if action.choices.is_some() {
                        check_value(parser, action, &value, prog)?;
                    }
                    list.push(value);
                }
                converted.push(Value::List(
                    list.iter()
                        .map(|v| match v {
                            Value::Text(Some(t)) | Value::Choice(t) => t.clone(),
                            _ => String::new(),
                        })
                        .collect(),
                ));
            }
        }
    }
    // Store the value.
    for value in converted {
        match value {
            Value::Text(Some(t)) if action.choices.is_some() => {
                check_value_str(parser, action, &t, prog)?;
                names.set(&action.dest, Value::Choice(t));
            }
            value => names.set(&action.dest, value),
        }
    }
    seen.push(action.dest.clone());
    Ok(())
}

fn check_value_str(
    parser: &Parser,
    action: &Action,
    value: &str,
    prog: &str,
) -> Result<(), ParseFailure> {
    if let Some(choices) = &action.choices {
        if !choices.iter().any(|c| c == value) {
            let joined = choices.join(", ");
            return Err(parser.failure(
                prog,
                &format!("argument {}: invalid choice: '{value}' (choose from {joined})", action.error_name()),
            ));
        }
    }
    let _ = value;
    Ok(())
}

fn convert_value(
    parser: &Parser,
    action: &Action,
    value: &str,
    prog: &str,
) -> Result<Value, ParseFailure> {
    if action.is_int {
        match value.parse::<i64>() {
            Ok(i) => Ok(Value::Int(i)),
            Err(_) => Err(parser.failure(
                prog,
                &format!("argument {}: invalid int value: '{value}'", action.error_name()),
            )),
        }
    } else {
        Ok(Value::Text(Some(value.to_string())))
    }
}

fn check_value(
    parser: &Parser,
    action: &Action,
    value: &Value,
    prog: &str,
) -> Result<(), ParseFailure> {
    let text = match value {
        Value::Text(Some(t)) => Some(t.clone()),
        Value::Choice(t) => Some(t.clone()),
        Value::Int(i) => Some(i.to_string()),
        _ => None,
    };
    if let Some(text) = text {
        return check_value_str(parser, action, &text, prog);
    }
    Ok(())
}

/// `match_argument`: how many pattern characters this action consumes.
fn match_argument(nargs: &Nargs, tail: &str) -> Option<usize> {
    let bytes = tail.as_bytes();
    let mut i = 0usize;
    while i < bytes.len() && bytes[i] == b'-' {
        i += 1;
    }
    match nargs {
        Nargs::One => {
            if i < bytes.len() && bytes[i] == b'A' {
                Some(i + 1)
            } else {
                None
            }
        }
        Nargs::Optional => {
            if i < bytes.len() && bytes[i] == b'A' {
                let mut j = i + 1;
                while j < bytes.len() && bytes[j] == b'-' {
                    j += 1;
                }
                Some(j)
            } else {
                Some(i)
            }
        }
        Nargs::ZeroOrMore => {
            let mut j = i;
            while j < bytes.len() && (bytes[j] == b'A' || bytes[j] == b'-') {
                j += 1;
            }
            Some(j)
        }
        Nargs::OneOrMore => {
            if i < bytes.len() && bytes[i] == b'A' {
                let mut j = i + 1;
                while j < bytes.len() && (bytes[j] == b'A' || bytes[j] == b'-') {
                    j += 1;
                }
                Some(j)
            } else {
                None
            }
        }
        Nargs::Count(n) => {
            // `(-*A-*){n}`: exactly that many values, then no more.
            let n = *n;
            let mut j = i;
            let mut seen = 0usize;
            while j < bytes.len() && (bytes[j] == b'A' || bytes[j] == b'-') {
                if bytes[j] == b'A' {
                    seen += 1;
                }
                j += 1;
            }
            if seen < n {
                None
            } else {
                Some(j)
            }
        }
        Nargs::Remainder => Some(bytes.len()),
        Nargs::Parser => {
            if i < bytes.len() && bytes[i] == b'A' {
                let mut j = i + 1;
                while j < bytes.len() && matches!(bytes[j], b'A' | b'O' | b'-') {
                    j += 1;
                }
                Some(j)
            } else {
                None
            }
        }
    }
}

/// `match_arguments_partial`: greedily hand the pattern to the positionals.
fn match_arguments_partial(positionals: &[&Action], tail: &str) -> Vec<usize> {
    for count in (1..=positionals.len()).rev() {
        let slice = &positionals[..count];
        let kinds: Vec<&Nargs> = slice.iter().map(|a| &a.nargs).collect();
        if let Some(lengths) = match_groups(&kinds, tail.as_bytes()) {
            let end = lengths.iter().sum::<usize>();
            let trimmed = if end < tail.len()
                && tail.as_bytes()[end] == b'O'
            {
                let mut result = lengths.clone();
                while let Some(last) = result.last() {
                    if *last == 0 {
                        result.pop();
                    } else {
                        break;
                    }
                }
                result
            } else {
                lengths
            };
            return trimmed;
        }
    }
    Vec::new()
}

/// Matches a sequence of nargs patterns against the tail, with the greedy
/// and backtracking behaviour of the regular expressions argparse builds.
fn match_groups(kinds: &[&Nargs], text: &[u8]) -> Option<Vec<usize>> {
    fn recurse(kinds: &[&Nargs], text: &[u8], pos: usize, caps: &mut Vec<usize>) -> bool {
        let (kind, rest) = match kinds.split_first() {
            Some(pair) => pair,
            None => return true,
        };
        let mut lead = 0usize;
        while pos + lead < text.len() && text[pos + lead] == b'-' {
            lead += 1;
        }
        match kind {
            Nargs::Count(n) => {
                // `(-*A-*){n}`: exactly `n` values, greedily.
                let n = *n;
                let mut end = pos;
                let mut seen = 0usize;
                while end < text.len() && seen < n {
                    if text[end] == b'A' {
                        seen += 1;
                        end += 1;
                    } else if text[end] == b'-' {
                        end += 1;
                    } else {
                        break;
                    }
                }
                if seen == n {
                    caps.push(end - pos);
                    if recurse(rest, text, end, caps) {
                        return true;
                    }
                    caps.pop();
                }
                false
            }
            Nargs::One => {
                for l in (0..=lead).rev() {
                    let q = pos + l;
                    if q >= text.len() || text[q] != b'A' {
                        continue;
                    }
                    let r = q + 1;
                    let mut trail = 0usize;
                    while r + trail < text.len() && text[r + trail] == b'-' {
                        trail += 1;
                    }
                    for t in (0..=trail).rev() {
                        let end = r + t;
                        caps.push(end - pos);
                        if recurse(rest, text, end, caps) {
                            return true;
                        }
                        caps.pop();
                    }
                }
                false
            }
            Nargs::Optional => {
                for l in (0..=lead).rev() {
                    let q = pos + l;
                    // Try consuming one 'A' first (greedy).
                    if q < text.len() && text[q] == b'A' {
                        let r = q + 1;
                        let mut trail = 0usize;
                        while r + trail < text.len() && text[r + trail] == b'-' {
                            trail += 1;
                        }
                        for t in (0..=trail).rev() {
                            let end = r + t;
                            caps.push(end - pos);
                            if recurse(rest, text, end, caps) {
                                return true;
                            }
                            caps.pop();
                        }
                    }
                    // Then without the 'A'.
                    let mut trail = 0usize;
                    while q + trail < text.len() && text[q + trail] == b'-' {
                        trail += 1;
                    }
                    for t in (0..=trail).rev() {
                        let end = q + t;
                        caps.push(end - pos);
                        if recurse(rest, text, end, caps) {
                            return true;
                        }
                        caps.pop();
                    }
                }
                false
            }
            Nargs::ZeroOrMore => {
                for l in (0..=lead).rev() {
                    let q = pos + l;
                    let mut max = 0usize;
                    while q + max < text.len() && matches!(text[q + max], b'A' | b'-') {
                        max += 1;
                    }
                    for m in (0..=max).rev() {
                        let end = q + m;
                        caps.push(end - pos);
                        if recurse(rest, text, end, caps) {
                            return true;
                        }
                        caps.pop();
                    }
                }
                false
            }
            Nargs::OneOrMore => {
                for l in (0..=lead).rev() {
                    let q = pos + l;
                    if q >= text.len() || text[q] != b'A' {
                        continue;
                    }
                    let r = q + 1;
                    let mut max = 0usize;
                    while r + max < text.len() && matches!(text[r + max], b'A' | b'-') {
                        max += 1;
                    }
                    for m in (0..=max).rev() {
                        let end = r + m;
                        caps.push(end - pos);
                        if recurse(rest, text, end, caps) {
                            return true;
                        }
                        caps.pop();
                    }
                }
                false
            }
            Nargs::Remainder => {
                for end in (pos..=text.len()).rev() {
                    caps.push(end - pos);
                    if recurse(rest, text, end, caps) {
                        return true;
                    }
                    caps.pop();
                }
                false
            }
            Nargs::Parser => {
                for l in (0..=lead).rev() {
                    let q = pos + l;
                    if q >= text.len() || text[q] != b'A' {
                        continue;
                    }
                    let r = q + 1;
                    let mut max = 0usize;
                    while r + max < text.len() && matches!(text[r + max], b'A' | b'O' | b'-') {
                        max += 1;
                    }
                    for m in (0..=max).rev() {
                        let end = r + m;
                        caps.push(end - pos);
                        if recurse(rest, text, end, caps) {
                            return true;
                        }
                        caps.pop();
                    }
                }
                false
            }
        }
    }
    let mut caps = Vec::new();
    if recurse(kinds, text, 0, &mut caps) {
        Some(caps)
    } else {
        None
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn manager_parser() -> Parser {
        let mut p = Parser::new("manage_mods.py", Some("UKSFTA Mod Manager"), true);
        p.add_positional(
            "command",
            Nargs::Optional,
            Some(vec!["sync".into(), "identify".into(), "verify".into()]),
            Some("sync"),
            None,
        );
        p.add_store_true(&["--offline"], None);
        p.add_store_true(&["--dry-run"], None);
        p
    }

    #[test]
    fn usage_and_help_match_argparse() {
        let p = manager_parser();
        assert_eq!(
            p.format_usage(),
            "usage: manage_mods.py [-h] [--offline] [--dry-run] [{sync,identify,verify}]\n"
        );
        let help = p.format_help();
        assert_eq!(
            help,
            "usage: manage_mods.py [-h] [--offline] [--dry-run] [{sync,identify,verify}]\n\n\
             UKSFTA Mod Manager\n\n\
             positional arguments:\n  {sync,identify,verify}\n\n\
             options:\n  -h, --help            show this help message and exit\n  --offline\n  --dry-run\n"
        );
    }

    #[test]
    fn parses_flags_and_positionals() {
        let p = manager_parser();
        match p.parse(&["--offline".to_string(), "verify".to_string()]) {
            Outcome::Parsed(args) => {
                assert!(args.flag("offline"));
                assert!(!args.flag("dry_run"));
                assert_eq!(args.get("command"), Some(&Value::Choice("verify".into())));
            }
            _ => panic!("expected a parsed namespace"),
        }
        match p.parse(&[]) {
            Outcome::Parsed(args) => {
                assert_eq!(args.get("command"), Some(&Value::Choice("sync".into())));
            }
            _ => panic!("expected a parsed namespace"),
        }
    }

    #[test]
    fn release_usage_wraps_like_argparse() {
        let mut p = Parser::new("release.py", Some("UKSFTA Release Tool"), true);
        p.add_store_true(&["-p", "--patch"], Some("Bump patch"));
        p.add_store_true(&["-m", "--minor"], Some("Bump minor"));
        p.add_store_true(&["-M", "--major"], Some("Bump major"));
        p.add_store_true(&["-n", "--none"], Some("No bump"));
        p.add_store_true(&["-y", "--yes"], Some("Auto-yes"));
        p.add_option(&["-t", "--threads"], None, None, Some("Number of threads for HEMTT (default: cpu_count - 2)"), true);
        p.add_store_true(&["--skip-build"], Some("Skip the build process and use existing artifacts in .hemttout/release"));
        p.add_store_true(&["--dry-run"], Some("Simulate release"));
        p.add_store_true(&["--offline"], Some("Offline mode"));
        assert_eq!(
            p.format_usage(),
            "usage: release.py [-h] [-p] [-m] [-M] [-n] [-y] [-t THREADS] [--skip-build]\n                  [--dry-run] [--offline]\n"
        );
        let help = p.format_help();
        assert!(help.contains(
            "  -t THREADS, --threads THREADS\n                        Number of threads for HEMTT"
        ));
        assert!(help.contains("  --skip-build          Skip the build process and use existing artifacts in\n                        .hemttout/release"));
    }
}
