//! sqlfmt formats your dbt SQL files so you don't have to.

pub mod analyzer;
pub mod api;
pub mod cache;
pub mod cli;
pub mod comment;
pub mod config;
pub mod dialect;
pub mod difflib;
pub mod encoding;
pub mod exception;
pub mod jinja_lex;
pub mod jinja_name_pattern;
pub mod jinjafmt;
pub mod line;
pub mod merger;
pub mod mode;
pub mod node;
pub mod node_manager;
pub mod operator_precedence;
pub mod query;
pub mod query_formatter;
pub mod report;
pub mod rule;
pub mod rules;
pub mod segment;
pub mod splitter;
pub mod textwrap;
pub mod tokens;

pub use api::{format_string, get_matching_paths, run, ApiError};
pub use mode::Mode;
pub use report::Report;
