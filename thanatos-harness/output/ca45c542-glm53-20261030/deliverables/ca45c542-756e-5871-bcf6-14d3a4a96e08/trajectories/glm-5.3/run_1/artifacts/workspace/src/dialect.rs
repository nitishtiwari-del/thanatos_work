//! SQL dialects.

use crate::analyzer::Analyzer;
use crate::node_manager::NodeManager;
use crate::rules;

/// A SQL dialect.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Dialect {
    /// A universal SQL dialect meant to encompass the common usage of at
    /// least Postgres, MySQL, BigQuery Standard SQL, Snowflake SQL, and
    /// SparkSQL.
    Polyglot,
    /// The polyglot dialect, but respecting case sensitivity in function,
    /// field, and alias names.
    ClickHouse,
}

impl Dialect {
    pub fn from_name(name: &str) -> Option<Self> {
        match name.to_lowercase().as_str() {
            "polyglot" => Some(Self::Polyglot),
            "clickhouse" => Some(Self::ClickHouse),
            _ => None,
        }
    }

    /// Whether names in this dialect are case-sensitive.
    pub fn case_sensitive_names(self) -> bool {
        matches!(self, Self::ClickHouse)
    }

    /// Creates and returns an analyzer that uses this dialect's rules for
    /// lexing.
    pub fn initialize_analyzer(&self, line_length: usize) -> Analyzer {
        Analyzer::new(
            line_length,
            rules::MAIN.as_slice(),
            NodeManager::new(self.case_sensitive_names()),
        )
    }
}
