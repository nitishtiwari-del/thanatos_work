//! Applies the formatting transformations to a parsed Query.

use crate::error::{fatal, Result};
use crate::jinjafmt;
use crate::line::Line;
use crate::merger::LineMerger;
use crate::mode::Mode;
use crate::node::{NodeArena, NodeId};
use crate::node_manager::NodeManager;
use crate::query::Query;
use crate::splitter::LineSplitter;

pub struct QueryFormatter<'a> {
    pub mode: &'a Mode,
}

impl<'a> QueryFormatter<'a> {
    pub fn new(mode: &'a Mode) -> Self {
        QueryFormatter { mode }
    }

    /// Splits lines to make line depth consistent and syntax apparent.
    fn split_lines(&self, arena: &mut NodeArena, lines: &[Line]) -> Result<Vec<Line>> {
        let node_manager = NodeManager::new(self.mode.dialect.case_sensitive_names());
        let splitter = LineSplitter::new(node_manager);
        let mut new_lines = Vec::new();
        for line in lines {
            new_lines.extend(splitter.maybe_split(arena, line)?);
        }
        Ok(new_lines)
    }

    /// Formats the contents of jinja tags (the code between the curlies) by
    /// mutating existing jinja nodes.
    fn format_jinja(&self, arena: &mut NodeArena, lines: Vec<Line>) -> Vec<Line> {
        for line in &lines {
            jinjafmt::format_line(arena, line);
        }
        lines
    }

    /// Jinja block tags, like `{% if foo %}` and `{% endif %}`, shouldn't be
    /// printed at their depth, since their contents may be dedented farther.
    /// This dedents the tags as necessary, in a single pass.
    fn dedent_jinja_blocks(&self, arena: &mut NodeArena, lines: Vec<Line>) -> Result<Vec<Line>> {
        let mut start_node: Option<NodeId> = None;
        for line in &lines {
            if line.is_standalone_jinja_statement(arena)
                && arena.get(line.nodes[0]).is_closing_jinja_block()
                && !line.formatting_disabled()
            {
                let Some(start_node) = start_node else {
                    return fatal("Internal Error! Open an issue. Dedented a jinja block that was never opened.");
                };
                let open_brackets = arena.get(start_node).open_brackets.clone();
                arena.get_mut(line.nodes[0]).open_brackets = open_brackets;
            }

            if let Some(last) = line.nodes.last() {
                if let Some(open_block) = arena.get(*last).open_jinja_blocks.last().copied() {
                    start_node = Some(open_block);
                    let line_open_brackets = line.open_brackets(arena);
                    let start = arena.get(open_block);
                    if line_open_brackets.len() < start.open_brackets.len()
                        && !start.formatting_disabled()
                    {
                        arena.get_mut(open_block).open_brackets = line_open_brackets;
                    }
                }
            }
        }
        Ok(lines)
    }

    /// Merge lines to minimize vertical space used by the query, while
    /// maintaining the syntax hierarchy achieved by the splitter.
    fn merge_lines(&self, arena: &NodeArena, lines: &[Line]) -> Result<Vec<Line>> {
        let merger = LineMerger::new(self.mode);
        merger.maybe_merge_lines(arena, lines)
    }

    /// A query can have at most 2 consecutive blank lines at depth (0,0) and 1
    /// consecutive blank line at any other depth. See issue #249 for
    /// motivation and details.
    fn remove_extra_blank_lines(&self, arena: &NodeArena, lines: Vec<Line>) -> Vec<Line> {
        let mut new_lines: Vec<Line> = Vec::new();
        // initialize cnt high so we remove any extra lines at the beginning of
        // files.
        let mut cnt = 2;
        for line in lines {
            if line.is_blank_line(arena) {
                let max_cnt = if line.depth(arena) == (0, 0) { 2 } else { 1 };
                if cnt < max_cnt || line.formatting_disabled() {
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

    /// Applies the transformations to a Query:
    /// 1. Splits lines
    /// 2. Formats jinja tags
    /// 3. Dedents jinja block tags to match their least-indented contents
    /// 4. Merges lines
    /// 5. Removes extra blank lines
    pub fn format(&self, arena: &mut NodeArena, raw_query: &Query) -> Result<Query> {
        let lines = self.split_lines(arena, &raw_query.lines)?;
        let lines = self.format_jinja(arena, lines);
        let lines = self.dedent_jinja_blocks(arena, lines)?;
        let lines = self.merge_lines(arena, &lines)?;
        let lines = self.remove_extra_blank_lines(arena, lines);

        Ok(Query {
            source_string: raw_query.source_string.clone(),
            line_length: raw_query.line_length,
            lines,
        })
    }
}
