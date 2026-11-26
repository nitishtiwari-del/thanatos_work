//! Declarative description of commands, options and arguments, mirroring the
//! Click objects used by the original program.

#[derive(Clone, Debug, PartialEq)]
pub enum Ty {
    Text,
    Int,
    /// `click.Path(...)`
    Path {
        exists: bool,
        file_okay: bool,
        dir_okay: bool,
        allow_dash: bool,
    },
    /// `click.File("rb")`
    File,
    Choice {
        choices: &'static [&'static str],
        case_sensitive: bool,
    },
    Tuple(&'static [Ty]),
}

impl Ty {
    /// Number of command line words a single occurrence consumes.
    pub fn nargs(&self) -> usize {
        match self {
            Ty::Tuple(parts) => parts.len(),
            _ => 1,
        }
    }

    /// `ParamType.name`, used to build metavars.
    pub fn name(&self) -> String {
        match self {
            Ty::Text => "text".into(),
            Ty::Int => "integer".into(),
            Ty::Path {
                file_okay,
                dir_okay,
                ..
            } => {
                if *file_okay && !*dir_okay {
                    "file".into()
                } else if *dir_okay && !*file_okay {
                    "directory".into()
                } else {
                    "path".into()
                }
            }
            Ty::File => "filename".into(),
            Ty::Choice { .. } => "choice".into(),
            Ty::Tuple(_) => "nargs".into(),
        }
    }

    /// `ParamType.get_metavar()` - `None` when the type has no opinion.
    pub fn metavar(&self, is_required_argument: bool) -> Option<String> {
        match self {
            Ty::Choice {
                choices,
                case_sensitive,
            } => {
                // Click builds the metavar from the normalized choices, which
                // are lower cased for case insensitive choices.
                let joined = choices
                    .iter()
                    .map(|c| {
                        if *case_sensitive {
                            c.to_string()
                        } else {
                            c.to_lowercase()
                        }
                    })
                    .collect::<Vec<_>>()
                    .join("|");
                if is_required_argument {
                    Some(format!("{{{}}}", joined))
                } else {
                    Some(format!("[{}]", joined))
                }
            }
            Ty::Tuple(parts) => Some(format!(
                "<{}>",
                parts
                    .iter()
                    .map(|p| p.name().to_uppercase())
                    .collect::<Vec<_>>()
                    .join(" ")
            )),
            _ => None,
        }
    }
}

#[derive(Clone, Debug)]
pub struct Opt {
    pub decls: &'static [&'static str],
    pub name: &'static str,
    pub help: &'static str,
    pub ty: Ty,
    pub is_flag: bool,
    pub required: bool,
    pub default: Option<&'static str>,
    pub show_default: bool,
    pub envvar: Option<&'static str>,
}

impl Opt {
    pub fn new(decls: &'static [&'static str], name: &'static str, help: &'static str) -> Opt {
        Opt {
            decls,
            name,
            help,
            ty: Ty::Text,
            is_flag: false,
            required: false,
            default: None,
            show_default: false,
            envvar: None,
        }
    }

    pub fn flag(self) -> Opt {
        Opt {
            is_flag: true,
            ..self
        }
    }

    pub fn required(self) -> Opt {
        Opt {
            required: true,
            ..self
        }
    }

    pub fn ty(self, ty: Ty) -> Opt {
        Opt { ty, ..self }
    }

    pub fn default(self, default: &'static str) -> Opt {
        Opt {
            default: Some(default),
            ..self
        }
    }

    pub fn show_default(self) -> Opt {
        Opt {
            show_default: true,
            ..self
        }
    }

    pub fn envvar(self, envvar: &'static str) -> Opt {
        Opt {
            envvar: Some(envvar),
            ..self
        }
    }

    pub fn metavar(&self) -> String {
        let mut var = self
            .ty
            .metavar(false)
            .unwrap_or_else(|| self.ty.name().to_uppercase());
        if self.ty.nargs() != 1 {
            var.push_str("...");
        }
        var
    }

    /// First column of the option's row in the help page.
    pub fn help_term(&self) -> String {
        // click.formatting.join_options sorts by prefix length, so short
        // options come first.
        let mut decls: Vec<&str> = self.decls.to_vec();
        decls.sort_by_key(|d| if d.starts_with("--") { 1 } else { 0 });
        let mut term = decls.join(", ");
        if !self.is_flag {
            term.push(' ');
            term.push_str(&self.metavar());
        }
        term
    }

    /// Second column of the option's row in the help page.
    pub fn help_text(&self) -> String {
        let mut extra: Vec<String> = Vec::new();
        if self.show_default {
            if let Some(default) = self.default {
                extra.push(format!("default: {}", default));
            }
        }
        if self.required {
            extra.push("required".to_string());
        }
        if extra.is_empty() {
            self.help.to_string()
        } else if self.help.is_empty() {
            format!("[{}]", extra.join("; "))
        } else {
            format!("{}  [{}]", self.help, extra.join("; "))
        }
    }
}

#[derive(Clone, Debug)]
pub struct Arg {
    pub name: &'static str,
    pub ty: Ty,
    pub required: bool,
    /// -1 for a variadic argument.
    pub nargs: i32,
}

impl Arg {
    pub fn new(name: &'static str) -> Arg {
        Arg {
            name,
            ty: Ty::Text,
            required: true,
            nargs: 1,
        }
    }

    pub fn ty(self, ty: Ty) -> Arg {
        Arg { ty, ..self }
    }

    pub fn optional(self) -> Arg {
        Arg {
            required: false,
            ..self
        }
    }

    pub fn variadic(self) -> Arg {
        Arg {
            nargs: -1,
            required: false,
            ..self
        }
    }

    /// A variadic argument that must have at least one value.
    pub fn variadic_required(self) -> Arg {
        Arg {
            nargs: -1,
            required: true,
            ..self
        }
    }

    pub fn metavar(&self) -> String {
        let mut var = self
            .ty
            .metavar(self.required && self.nargs == 1)
            .unwrap_or_else(|| self.name.to_uppercase());
        let already_bracketed = var.starts_with('[') && var.ends_with(']');
        if !self.required && !already_bracketed {
            var = format!("[{}]", var);
        }
        if self.nargs != 1 {
            var.push_str("...");
        }
        var
    }

    /// The name used when this argument is mentioned in an error message.
    pub fn error_hint(&self) -> String {
        format!("'{}'", self.metavar())
    }
}

pub struct Cmd {
    pub name: &'static str,
    pub help: &'static str,
    pub args: Vec<Arg>,
    pub opts: Vec<Opt>,
}

impl Cmd {
    pub fn new(name: &'static str, help: &'static str) -> Cmd {
        Cmd {
            name,
            help,
            args: Vec::new(),
            opts: Vec::new(),
        }
    }

    pub fn arg(mut self, arg: Arg) -> Cmd {
        self.args.push(arg);
        self
    }

    pub fn opt(mut self, opt: Opt) -> Cmd {
        self.opts.push(opt);
        self
    }

    pub fn usage_pieces(&self) -> String {
        let mut pieces = vec!["[OPTIONS]".to_string()];
        for arg in &self.args {
            pieces.push(arg.metavar());
        }
        pieces.join(" ")
    }
}
