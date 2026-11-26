//! The lex rule sets. Each set is sorted by priority and built once.

pub mod common;
pub mod core;
pub mod dialects;
pub mod jinja;
pub mod main;

use std::sync::OnceLock;

use crate::rule::Rule;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum RuleSet {
    Main,
    Jinja,
    JinjaData,
    Clone,
    Function,
    Grant,
    Pragma,
    Warehouse,
    Unsupported,
}

impl RuleSet {
    /// The set's rules, sorted by priority (lower priorities match first).
    pub fn rules(self) -> &'static [Rule] {
        macro_rules! ruleset {
            ($cell:ident, $builder:expr) => {{
                static $cell: OnceLock<Vec<Rule>> = OnceLock::new();
                $cell.get_or_init(|| sorted($builder)).as_slice()
            }};
        }
        match self {
            RuleSet::Main => ruleset!(MAIN, main::main()),
            RuleSet::Jinja => ruleset!(JINJA, jinja::jinja()),
            RuleSet::JinjaData => ruleset!(JINJA_DATA, jinja::jinja_data()),
            RuleSet::Clone => ruleset!(CLONE, dialects::clone()),
            RuleSet::Function => ruleset!(FUNCTION, dialects::function()),
            RuleSet::Grant => ruleset!(GRANT, dialects::grant()),
            RuleSet::Pragma => ruleset!(PRAGMA, dialects::pragma()),
            RuleSet::Warehouse => ruleset!(WAREHOUSE, dialects::warehouse()),
            RuleSet::Unsupported => ruleset!(UNSUPPORTED, dialects::unsupported()),
        }
    }
}

fn sorted(mut rules: Vec<Rule>) -> Vec<Rule> {
    rules.sort_by_key(|rule| rule.priority);
    rules
}

#[cfg(test)]
mod tests {
    use super::*;

    const ALL: [RuleSet; 9] = [
        RuleSet::Main,
        RuleSet::Jinja,
        RuleSet::JinjaData,
        RuleSet::Clone,
        RuleSet::Function,
        RuleSet::Grant,
        RuleSet::Pragma,
        RuleSet::Warehouse,
        RuleSet::Unsupported,
    ];

    #[test]
    fn every_rule_set_is_sorted_by_priority_and_has_unique_priorities() {
        for ruleset in ALL {
            let rules = ruleset.rules();
            assert!(!rules.is_empty(), "{ruleset:?} has no rules");
            for pair in rules.windows(2) {
                assert!(
                    pair[0].priority < pair[1].priority,
                    "{ruleset:?}: {} and {} are out of order",
                    pair[0].name,
                    pair[1].name,
                );
            }
        }
    }

    #[test]
    fn the_rules_the_actions_look_up_are_present() {
        for ruleset in [RuleSet::Main, RuleSet::Function] {
            let names: Vec<&str> = ruleset.rules().iter().map(|rule| rule.name).collect();
            for name in ["comment", "quoted_name", "operator"] {
                assert!(names.contains(&name), "{ruleset:?} has no {name} rule");
            }
        }
        let jinja: Vec<&str> = RuleSet::Jinja.rules().iter().map(|r| r.name).collect();
        for name in [
            "jinja_statement_start",
            "jinja_statement_end",
            "jinja_expression_start",
            "jinja_expression_end",
        ] {
            assert!(jinja.contains(&name), "the jinja rules have no {name} rule");
        }
    }

    #[test]
    fn the_main_rules_match_the_tokens_they_name() {
        let rules = RuleSet::Main.rules();
        let matching = |source: &str| -> &str {
            rules
                .iter()
                .find(|rule| rule.program.match_at(source, 0).is_some())
                .map(|rule| rule.name)
                .unwrap_or("none")
        };
        for (source, expected) in [
            ("select ", "unterm_keyword"),
            ("with ", "unterm_keyword"),
            ("case ", "statement_start"),
            ("end ", "statement_end"),
            ("and ", "boolean_operator"),
            ("between ", "word_operator"),
            ("union all ", "set_operator"),
            ("on ", "on"),
            ("my_name ", "name"),
            ("'a string'", "quoted_name"),
            ("-- comment", "comment"),
            ("{{ jinja }}", "jinja_start"),
            ("1.5", "number"),
            ("+", "operator"),
            ("::", "double_colon"),
            (",", "comma"),
            (";", "semicolon"),
            ("\n", "newline"),
            ("create table my_table", "unsupported_ddl"),
            ("grant select", "grant"),
            ("explain select 1", "explain"),
            ("-- fmt: off", "fmt_off"),
        ] {
            assert_eq!(expected, matching(source), "for {source:?}");
        }
    }
}
