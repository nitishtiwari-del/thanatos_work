//! sqlfmt formats your dbt SQL files so you don't have to.
//!
//! The library is organized around the stages of formatting: an [`analyzer`]
//! lexes a source string into a [`query`] of [`mod@line`]s of [`node`]s, and a
//! [`query_formatter`] splits and merges those lines. The [`api`] and [`cli`]
//! modules wrap that in file discovery, caching and reporting.

pub mod actions;
pub mod analyzer;
pub mod api;
pub mod cache;
pub mod cli;
pub mod comment;
pub mod config;
pub mod dialect;
pub mod diff;
pub mod encoding;
pub mod error;
pub mod help;
pub mod jinja_lexer;
pub mod jinjafmt;
pub mod line;
pub mod merger;
pub mod mode;
pub mod node;
pub mod node_manager;
pub mod operator_precedence;
pub mod pyglob;
pub mod pyutil;
pub mod query;
pub mod query_formatter;
pub mod report;
pub mod rule;
pub mod rules;
pub mod segment;
pub mod splitter;
pub mod tokens;
