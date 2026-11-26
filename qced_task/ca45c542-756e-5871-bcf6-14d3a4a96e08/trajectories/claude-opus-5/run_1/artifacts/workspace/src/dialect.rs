//! SQL dialects. Each dialect defines the rule set used for lexing and
//! whether names are case sensitive.

use crate::analyzer::Analyzer;
use crate::node_manager::NodeManager;
use crate::rules::RuleSet;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Dialect {
    /// A universal SQL dialect meant to encompass the common usage of at least
    /// Postgres, MySQL, BigQuery Standard SQL, Snowflake SQL, SparkSQL.
    Polyglot,
    ClickHouse,
}

impl Dialect {
    pub fn case_sensitive_names(self) -> bool {
        match self {
            Dialect::Polyglot => false,
            Dialect::ClickHouse => true,
        }
    }

    pub fn rules(self) -> RuleSet {
        RuleSet::Main
    }

    /// Creates an analyzer that uses the dialect's rules for lexing.
    pub fn initialize_analyzer(self, line_length: i64) -> Analyzer {
        Analyzer::new(
            line_length,
            self.rules(),
            NodeManager::new(self.case_sensitive_names()),
        )
    }
}
