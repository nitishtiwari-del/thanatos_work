//! Command line parsing and help rendering, modelled on Click.

pub mod difflib;
pub mod parse;
pub mod spec;
pub mod specs;

pub use parse::{CliError, CliResult, Matches};
pub use spec::CommandSpec;
