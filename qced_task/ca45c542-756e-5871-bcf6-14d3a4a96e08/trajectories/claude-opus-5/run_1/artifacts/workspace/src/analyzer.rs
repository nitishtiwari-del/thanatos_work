//! The Analyzer lexes a source string into a Query of Lines of Nodes.

use crate::actions;
use crate::comment::Comment;
use crate::error::{bracket_error, fatal, Error, Result, SqlfmtError};
use crate::line::Line;
use crate::node::{NodeArena, NodeId};
use crate::node_manager::NodeManager;
use crate::pyutil::{char_pos, char_prefix, is_python_space, py_strip};
use crate::query::Query;
use crate::rule::{Program, Rule};
use crate::rules::RuleSet;

/// Whether lexing should continue with the current rule set, or revert to the
/// previous one (which the original signals by raising StopRulesetLexing).
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Flow {
    Continue,
    StopRuleset,
}

/// The Analyzer is initialized by the dialect specified by the user. The
/// dialect specifies the list of rules that the Analyzer will attempt to match
/// to the source string during parsing. The analyzer maintains buffers of
/// lexed nodes, comments, and lines.
pub struct Analyzer {
    pub line_length: i64,
    pub rules: RuleSet,
    pub node_manager: NodeManager,
    pub arena: NodeArena,
    pub node_buffer: Vec<NodeId>,
    pub comment_buffer: Vec<Comment>,
    pub line_buffer: Vec<Line>,
    pub rule_stack: Vec<RuleSet>,
    pub pos: usize,
}

impl Analyzer {
    pub fn new(line_length: i64, rules: RuleSet, node_manager: NodeManager) -> Self {
        Analyzer {
            line_length,
            rules,
            node_manager,
            arena: NodeArena::new(),
            node_buffer: Vec::new(),
            comment_buffer: Vec::new(),
            line_buffer: Vec::new(),
            rule_stack: Vec::new(),
            pos: 0,
        }
    }

    /// The most recently-lexed Node, if it exists.
    pub fn previous_node(&self) -> Option<NodeId> {
        match self.node_buffer.last() {
            Some(id) => Some(*id),
            None => self.previous_line_node(),
        }
    }

    /// The last node of the last complete line.
    pub fn previous_line_node(&self) -> Option<NodeId> {
        self.line_buffer
            .last()
            .and_then(|l| l.nodes.last().copied())
    }

    /// Reset the analyzer's node, comment, and line buffers, and its parsing
    /// position. (It is possible for the same analyzer to be used to lex
    /// twice, so we need to reset buffers before lexing begins.)
    fn clear_buffers(&mut self) {
        self.node_buffer.clear();
        self.comment_buffer.clear();
        self.line_buffer.clear();
        self.pos = 0;
    }

    /// Write the contents of the line buffer to query.lines, taking care to
    /// flush the node and comment buffers first.
    fn write_buffers_to_query(&mut self, query: &mut Query) -> Result<()> {
        // append a final line if the file doesn't end with a newline
        if !self.node_buffer.is_empty() || !self.comment_buffer.is_empty() {
            let mut line = Line::from_nodes(
                &self.arena,
                self.previous_line_node(),
                std::mem::take(&mut self.node_buffer),
                std::mem::take(&mut self.comment_buffer),
            );
            self.node_manager
                .append_newline(&mut self.arena, &mut line)?;
            self.line_buffer.push(line);
        }

        // if the final line(s) are jinja block end tags, they may be indented
        // too far -- they should be formatted as if they have no open_brackets
        for line in self.line_buffer.iter().rev() {
            if line.is_standalone_jinja_statement(&self.arena)
                && line.closes_jinja_block_from_previous_line(&self.arena)
            {
                for node in &line.nodes {
                    self.arena.get_mut(*node).open_brackets.clear();
                }
            } else {
                break;
            }
        }

        query.lines = std::mem::take(&mut self.line_buffer);
        Ok(())
    }

    /// Parse the source string and return a structured Query.
    pub fn parse_query(&mut self, source_string: &str) -> Result<Query> {
        let mut q = Query::new(source_string.to_string(), self.line_length);

        self.clear_buffers();
        // The analyzer keeps its rule stack between parses, so a rule set
        // that was pushed and never popped is still active when the safety
        // check re-parses the formatted query. A rule of that set can then
        // stop lexing at the top level, where the original raises an
        // uncaught StopRulesetLexing.
        if self.lex(source_string, None)? == Flow::StopRuleset {
            return fatal("StopRulesetLexing");
        }
        self.write_buffers_to_query(&mut q)?;
        Ok(q)
    }

    pub fn push_rules(&mut self, new_rules: RuleSet) {
        self.rule_stack.push(self.rules);
        self.rules = new_rules;
    }

    pub fn pop_rules(&mut self) {
        if let Some(rules) = self.rule_stack.pop() {
            self.rules = rules;
        }
    }

    /// Return the rule from the active rule set that matches rule_name.
    pub fn get_rule(&self, rule_name: &str) -> Option<&'static Rule> {
        self.rules.rules().iter().find(|r| r.name == rule_name)
    }

    /// Match Rules to the source_string at the current position and apply the
    /// matched action.
    fn lex_one(&mut self, source_string: &str) -> Result<Flow> {
        for rule in self.rules.rules() {
            if let Some(m) = rule.program.match_at(source_string, self.pos) {
                return actions::apply(&rule.action, self, source_string, &m);
            }
        }
        // nothing matched. Either whitespace or an error
        Err(Error::Sqlfmt(SqlfmtError::Parsing(format!(
            "Could not parse SQL at position {}: '{}'",
            char_pos(source_string, self.pos),
            py_strip(char_prefix(&source_string[self.pos..], 50))
        ))))
    }

    /// Repeatedly match Rules to the source_string (until the source_string is
    /// exhausted) and apply the matched action.
    pub fn lex(&mut self, source_string: &str, eof_pos: Option<usize>) -> Result<Flow> {
        let eof_pos = eof_pos.unwrap_or_else(|| {
            source_string
                .char_indices()
                .rev()
                .find(|(_, c)| !is_python_space(*c))
                .map(|(i, c)| i + c.len_utf8())
                .unwrap_or(0)
        });

        let mut last_loop_pos: Option<usize> = None;
        while self.pos < eof_pos && last_loop_pos.is_none_or(|last| self.pos > last) {
            last_loop_pos = Some(self.pos);
            if self.lex_one(source_string)? == Flow::StopRuleset {
                return Ok(Flow::StopRuleset);
            }
        }
        Ok(Flow::Continue)
    }

    /// Return the ending position of the correct closing bracket that matches
    /// start_rule.
    pub fn search_for_terminating_token(
        &self,
        start_rule: &str,
        program: &Program,
        nesting_program: &Program,
        source_string: &str,
        pos: usize,
    ) -> Result<usize> {
        let tail = &source_string[pos..];
        let Some(m) = program.search(tail) else {
            return bracket_error(format!(
                "Unterminated multiline token '{}' started near position {}.",
                start_rule,
                char_pos(source_string, pos)
            ));
        };
        let (start, end) = m.group;

        if nesting_program.is_match_at(tail, start) {
            let inner_epos = self.search_for_terminating_token(
                start_rule,
                program,
                nesting_program,
                source_string,
                pos + end,
            )?;
            self.search_for_terminating_token(
                start_rule,
                program,
                nesting_program,
                source_string,
                inner_epos,
            )
        } else {
            Ok(pos + end)
        }
    }
}
