//! The expr expression language: lexer, parser, type checker, optimizer,
//! compiler, virtual machine and builtin functions.
//!
//! This is a Rust port of <https://github.com/expr-lang/expr>, which is
//! distributed under the MIT licence; see the `LICENSE` file.

pub mod ast;
pub mod builtin;
pub mod checker;
pub mod compiler;
pub mod file;
pub mod gojson;
pub mod gomath;
pub mod goregexp;
pub mod gotime;
pub mod govalue;
pub mod lexer;
pub mod methods;
pub mod nature;
pub mod optimizer;
pub mod parser;
pub mod runtime;
pub mod types;
pub mod vm;

use std::rc::Rc;

use file::Source;
use govalue::Value;
use types::{Kind, Type};

/// A compile error: either plain or located in the source.
#[derive(Clone, Debug)]
pub enum Error {
    Plain(String),
    Located(file::Error),
}

impl std::fmt::Display for Error {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            Error::Plain(message) => f.write_str(message),
            Error::Located(err) => write!(f, "{err}"),
        }
    }
}

impl std::error::Error for Error {}

impl From<file::Error> for Error {
    fn from(err: file::Error) -> Self {
        Error::Located(err)
    }
}

impl From<String> for Error {
    fn from(message: String) -> Self {
        Error::Plain(message)
    }
}

/// How many AST nodes a compilation may create by default.
pub const DEFAULT_MAX_NODES: u64 = 10_000;

/// How much memory the virtual machine may allocate by default, counted in
/// elements like the Go implementation does.
pub const DEFAULT_MEMORY_BUDGET: u64 = 1_000_000;

/// Compilation options, mirroring `conf.Config`.
#[derive(Clone)]
pub struct Config {
    pub env: Option<Rc<govalue::StringMap>>,
    pub env_nature: nature::Nature,
    pub expect: Kind,
    pub expect_any: bool,
    pub optimize: bool,
    pub strict: bool,
    pub short_circuit: bool,
    pub max_nodes: u64,
    pub disabled: Vec<String>,
    pub disable_if_operator: bool,
    pub timezone: Option<Rc<gotime::Location>>,
}

impl Default for Config {
    fn default() -> Self {
        Config {
            env: None,
            env_nature: nature::Nature::unknown(),
            expect: Kind::Invalid,
            expect_any: false,
            optimize: true,
            strict: false,
            short_circuit: true,
            max_nodes: DEFAULT_MAX_NODES,
            disabled: Vec::new(),
            disable_if_operator: false,
            timezone: None,
        }
    }
}

impl Config {
    pub fn new() -> Self {
        Config::default()
    }

    /// Sets the environment, like `expr.Env`.
    pub fn with_env(&mut self, env: Rc<govalue::StringMap>) {
        self.env_nature = nature::Nature::of_env(&env);
        self.strict = true;
        self.env = Some(env);
    }

    pub fn is_builtin_disabled(&self, name: &str) -> bool {
        self.disabled.iter().any(|n| n == name)
    }

    /// True when the name is shadowed by an environment variable.
    pub fn is_overridden(&self, name: &str) -> bool {
        self.env_nature.get(name).is_some()
    }
}

/// A compiled program.
pub struct Program {
    pub source: Source,
    pub node_type: Type,
    pub bytecode: Vec<vm::Instruction>,
    pub constants: Vec<vm::Constant>,
    pub locations: Vec<file::Location>,
    pub variables: usize,
}

/// Parses, checks, optimizes and compiles an expression.
pub fn compile(input: &str, config: &Config) -> Result<Program, Error> {
    let source = Source::new(input);
    let mut tree = parser::parse(input, config).map_err(|err| err.bind(&source))?;
    let node_type = checker::check(&mut tree, config).map_err(|err| match err {
        Error::Located(e) => Error::Located(e.bind(&source)),
        other => other,
    })?;
    if config.optimize {
        optimizer::optimize(&mut tree.node, config).map_err(|err| err.bind(&source))?;
    }
    compiler::compile(tree, node_type, config)
}

/// Runs a compiled program against an environment.
pub fn run(program: &Program, env: Option<&Rc<govalue::StringMap>>) -> Result<Value, Error> {
    vm::run(program, env)
}
