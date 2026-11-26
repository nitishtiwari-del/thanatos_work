//! Applies the formatting transformations to a query.

use crate::exception::MergeResult;
use crate::jinjafmt::JinjaFormatter;
use crate::line::Line;
use crate::merger::LineMerger;
use crate::node::{NodeId, NodeTable};
use crate::node_manager::NodeManager;
use crate::query::Query;
use crate::splitter::LineSplitter;

/// Formats a query.
pub struct QueryFormatter {
    case_sensitive_names: bool,
    line_length: usize,
}

impl QueryFormatter {
    pub fn new(case_sensitive_names: bool, line_length: usize) -> Self {
        Self {
            case_sensitive_names,
            line_length,
        }
    }

    /// Splits lines to make line depth consistent and syntax apparent.
    pub fn split_lines(&self, query: &mut Query, lines: Vec<Line>) -> MergeResult<Vec<Line>> {
        let splitter = LineSplitter::new(NodeManager::new(self.case_sensitive_names));
        let mut new_lines = Vec::new();
        for line in lines {
            new_lines.extend(splitter.maybe_split(query, line)?);
        }
        Ok(new_lines)
    }

    /// Formats the contents of jinja tags (the code between the curlies) by
    /// mutating existing jinja nodes.
    pub fn format_jinja(&self, query: &mut Query, lines: Vec<Line>) -> MergeResult<Vec<Line>> {
        let formatter = JinjaFormatter::new();
        let mut new_lines: Vec<Line> = Vec::new();
        for line in lines {
            new_lines.extend(formatter.format_line(query, line)?);
        }
        Ok(new_lines)
    }

    /// Merge lines to minimize vertical space used by the query, while
    /// maintaining the syntax hierarchy achieved by the splitter.
    pub fn merge_lines(&self, query: &Query, lines: Vec<Line>) -> MergeResult<Vec<Line>> {
        let merger = LineMerger::new(self.line_length);
        merger.maybe_merge_lines(query, lines)
    }

    /// Jinja block tags, like {% if foo %} and {% endif %}, shouldn't be
    /// printed at their depth, since their contents may be dedented farther.
    /// This dedents the tags as necessary, in a single pass.
    pub fn dedent_jinja_blocks(&self, query: &mut Query, lines: Vec<Line>) -> Vec<Line> {
        let mut lines = lines;
        let mut start_node: Option<NodeId> = None;
        for line in lines.iter_mut() {
            let table: &NodeTable = &query.nodes;
            let mut closing_start_node = None;
            let mut new_start = None;
            if line.is_standalone_jinja_statement(table)
                && table.is_closing_jinja_block(line.nodes[0])
                && line.formatting_disabled.is_empty()
            {
                closing_start_node = start_node;
            }
            if let Some(start_node) = closing_start_node {
                let open_brackets = table.get(start_node).open_brackets.clone();
                query.nodes.get_mut(line.nodes[0]).open_brackets = open_brackets;
            }

            if !line.nodes.is_empty() {
                let last_node = *line.nodes.last().expect("nodes");
                if !query.nodes.get(last_node).open_jinja_blocks.is_empty() {
                    new_start = Some(
                        *query
                            .nodes
                            .get(last_node)
                            .open_jinja_blocks
                            .last()
                            .expect("open jinja blocks"),
                    );
                }
            }

            if let Some(new_start) = new_start {
                let line_open_brackets = line.open_brackets(&query.nodes);
                let start_len = query.nodes.get(new_start).open_brackets.len();
                let start_disabled = !query.nodes.get(new_start).formatting_disabled.is_empty();
                if line_open_brackets.len() < start_len && !start_disabled {
                    query.nodes.get_mut(new_start).open_brackets = line_open_brackets;
                }
                start_node = Some(new_start);
            }
        }
        lines
    }

    /// A query can have at most 2 consecutive blank lines at depth (0,0) and
    /// 1 consecutive blank line at any other depth.
    pub fn remove_extra_blank_lines(&self, query: &Query, lines: Vec<Line>) -> Vec<Line> {
        let table = &query.nodes;
        let mut new_lines: Vec<Line> = Vec::new();
        // initialize cnt high so we remove any extra lines at the beginning
        // of files
        let mut cnt = 2;
        for line in lines {
            if line.is_blank_line(table) {
                let max_cnt = if line.depth(table) == (0, 0) { 2 } else { 1 };
                if cnt < max_cnt || !line.formatting_disabled.is_empty() {
                    new_lines.push(line);
                }
                cnt += 1;
            } else {
                new_lines.push(line);
                cnt = 0;
            }
        }
        new_lines
    }

    /// Applies the transformations to a query:
    ///
    /// 1. Splits lines
    /// 2. Formats jinja tags
    /// 3. Dedents jinja block tags to match their least-indented contents
    /// 4. Merges lines
    /// 5. Removes extra blank lines
    ///
    /// The query is mutated in place: its lines are replaced by the
    /// formatted lines.
    pub fn format(&self, query: &mut Query) -> MergeResult<()> {
        let mut lines = std::mem::take(&mut query.lines);
        lines = self.split_lines(query, lines)?;
        lines = self.format_jinja(query, lines)?;
        lines = self.dedent_jinja_blocks(query, lines);
        lines = self.merge_lines(query, lines)?;
        lines = self.remove_extra_blank_lines(query, lines);
        query.lines = lines;
        Ok(())
    }
}
