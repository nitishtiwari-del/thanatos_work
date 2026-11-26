//! Splits lines to make line depth consistent and syntax apparent.

use crate::comment::Comment;
use crate::exception::{MergeError, MergeResult};
use crate::line::Line;
use crate::node::{NodeId, NodeTable};
use crate::node_manager::NodeManager;
use crate::query::Query;

/// Evaluates lines for splitting.
pub struct LineSplitter {
    node_manager: NodeManager,
}

impl LineSplitter {
    pub fn new(node_manager: NodeManager) -> Self {
        Self { node_manager }
    }

    /// Evaluates a line for splitting.  If the line matches criteria for
    /// splitting, returns a list of new lines; otherwise returns a list of
    /// only the original line.
    pub fn maybe_split(&self, query: &mut Query, line: Line) -> MergeResult<Vec<Line>> {
        if !line.formatting_disabled.is_empty() {
            return Ok(vec![line]);
        }

        let mut line = line;
        let mut comments = std::mem::take(&mut line.comments);
        let mut new_lines: Vec<Line> = Vec::new();
        let mut head = 0;
        let mut always_split_after = false;
        let mut never_split_after = false;

        for (i, node) in line.nodes.iter().enumerate() {
            let node = *node;
            if query.nodes.is_newline(node) {
                if head == 0 {
                    line.comments = comments;
                    new_lines.push(line);
                } else {
                    let (new_line, tail) =
                        self.split_at_index(query, &line, head, i, comments, true)?;
                    debug_assert!(tail.is_empty(), "comments must be empty here");
                    new_lines.push(new_line);
                }
                return Ok(new_lines);
            } else if i > head
                && !never_split_after
                && !query.nodes.is_formatting_disabled(node)
                && (always_split_after || self.maybe_split_before(&query.nodes, node))
            {
                let (new_line, tail) =
                    self.split_at_index(query, &line, head, i, comments, false)?;
                comments = tail;
                new_lines.push(new_line);
                head = i;
                // node now follows a new newline node, so we need to update
                // its previous node (this can impact its depth)
                let last_node = new_lines.last().expect("split line").nodes.last().copied();
                query.nodes.get_mut(node).previous_node = last_node;
            }

            let (always, never) = self.maybe_split_after(&query.nodes, node);
            always_split_after = always;
            never_split_after = never;
        }

        let (new_line, tail) =
            self.split_at_index(query, &line, head, line.nodes.len(), comments, true)?;
        debug_assert!(tail.is_empty(), "comments must be empty here");
        new_lines.push(new_line);
        Ok(new_lines)
    }

    /// Returns true if we should split before node.
    fn maybe_split_before(&self, table: &NodeTable, node: NodeId) -> bool {
        // if there is a multiline node on this line and it isn't the only
        // thing on this line, then split before the multiline node
        table.is_multiline_jinja(node)
            // always split before any unterm kw
            || table.is_unterm_keyword(node)
            // always split before any opening jinja block
            || table.is_opening_jinja_block(node)
            // always split before operators
            || table.is_operator(node)
            // always split before any node that decreases depth
            || table.is_closing_bracket(node)
            || table.is_closing_jinja_block(node)
            // always split before a node that divides queries
            || table.divides_queries(node)
            // split if an opening bracket immediately follows a closing
            // bracket
            || self.maybe_split_between_brackets(table, node)
    }

    /// Returns true if this is an open bracket that follows a closing
    /// bracket.  This is typically for BQ array indexing, like
    /// `split(my_field)[offset(1)]`, or dictionary accessing, like
    /// `my_json['outer']['inner']`.
    fn maybe_split_between_brackets(&self, table: &NodeTable, node: NodeId) -> bool {
        table.is_opening_bracket(node)
            && table
                .get(node)
                .previous_node
                .is_some_and(|prev| table.is_closing_bracket(prev))
    }

    /// Returns whether we should always split after node, and whether we
    /// should never split after it.
    fn maybe_split_after(&self, table: &NodeTable, node: NodeId) -> (bool, bool) {
        // always split after any comma that doesn't end a line, after a token
        // that increases depth, or after a token that divides queries
        if table.is_comma(node)
            || table.is_opening_bracket(node)
            || table.is_opening_jinja_block(node)
            || table.is_unterm_keyword(node)
            || table.divides_queries(node)
        {
            (true, false)
        } else if table.is_formatting_disabled(node) {
            (false, true)
        } else {
            (false, false)
        }
    }

    /// Returns a new line comprised of the nodes line[head:index], plus a
    /// newline node.
    ///
    /// Also returns a list of comments that need to be included in the tail
    /// of the split line.  This includes inline comments and, if the head is
    /// just a comma, all comments.
    fn split_at_index(
        &self,
        query: &mut Query,
        line: &Line,
        head: usize,
        index: usize,
        comments: Vec<Comment>,
        no_tail: bool,
    ) -> MergeResult<(Line, Vec<Comment>)> {
        let new_nodes: Vec<NodeId> = if no_tail || index >= line.nodes.len() {
            line.nodes[head..].to_vec()
        } else {
            line.nodes[head..index].to_vec()
        };
        debug_assert!(!new_nodes.is_empty(), "cannot split a line without nodes");

        let (head_comments, tail_comments) = if no_tail {
            (comments, Vec::new())
        } else if !comments.is_empty() {
            self.split_comments(&query.nodes, line, &new_nodes, index, comments)
        } else {
            (Vec::new(), Vec::new())
        };

        let previous_node = query.nodes.get(new_nodes[0]).previous_node;
        let mut new_line = Line::from_nodes(&query.nodes, previous_node, new_nodes, head_comments);
        if !query
            .nodes
            .is_newline(*new_line.nodes.last().expect("nodes"))
        {
            self.node_manager
                .append_newline(&mut query.nodes, &query.source_string, &mut new_line)
                .map_err(MergeError::Sqlfmt)?;
        }

        Ok((new_line, tail_comments))
    }

    /// Divides comments between the head and the tail of a split line.
    fn split_comments(
        &self,
        table: &NodeTable,
        line: &Line,
        new_nodes: &[NodeId],
        index: usize,
        comments: Vec<Comment>,
    ) -> (Vec<Comment>, Vec<Comment>) {
        let mut head_comments: Vec<Comment> = Vec::new();
        let mut tail_comments: Vec<Comment> = Vec::new();

        // if the head is just a comma, all comments stay with the tail
        if table.is_comma(new_nodes[0]) {
            return (head_comments, comments);
        }
        // the only thing after the split is an operator + newline, so keep
        // the comments with the stuff before the operator
        if index == line.nodes.len() - 2 && table.is_operator(line.nodes[index]) {
            return (comments, tail_comments);
        }
        for comment in comments {
            if comment.is_standalone || comment.is_multiline() || comment.previous_node.is_none() {
                head_comments.push(comment);
            } else if comment.is_inline() {
                tail_comments.push(comment);
            } else if comment.is_c_style()
                && comment
                    .previous_node
                    .is_some_and(|n| new_nodes.contains(&n))
            {
                head_comments.push(comment);
            } else {
                tail_comments.push(comment);
            }
        }
        (head_comments, tail_comments)
    }
}
