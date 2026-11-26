//! Splits lines so that the depth of the query is consistent and its syntax
//! is apparent.

use crate::comment::Comment;
use crate::error::{fatal, Result};
use crate::line::Line;
use crate::node::{NodeArena, NodeId};
use crate::node_manager::NodeManager;

#[derive(Clone, Copy, Debug)]
pub struct LineSplitter {
    pub node_manager: NodeManager,
}

/// Where a line should be split, relative to the node the splitter is looking
/// at.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
enum SplitAfter {
    Always,
    Never,
    Maybe,
}

impl LineSplitter {
    pub fn new(node_manager: NodeManager) -> Self {
        LineSplitter { node_manager }
    }

    /// Evaluates a line for splitting. If line matches criteria for splitting,
    /// returns a list of new lines; otherwise returns a list of only the
    /// original line.
    pub fn maybe_split(&self, arena: &mut NodeArena, line: &Line) -> Result<Vec<Line>> {
        if line.formatting_disabled() {
            return Ok(vec![line.clone()]);
        }

        let mut new_lines: Vec<Line> = Vec::new();
        let mut comments = line.comments.clone();
        let mut head = 0;
        let mut split_after = SplitAfter::Maybe;
        for i in 0..line.nodes.len() {
            let node = line.nodes[i];
            if arena.get(node).is_newline() {
                if head == 0 {
                    new_lines.push(line.clone());
                } else {
                    let (new_line, tail_comments) =
                        self.split_at_index(arena, line, head, Some(i), comments, true)?;
                    if !tail_comments.is_empty() {
                        return fatal("Comments must be empty here or we'll drop them");
                    }
                    new_lines.push(new_line);
                }
                return Ok(new_lines);
            } else if i > head
                && split_after != SplitAfter::Never
                && !arena.get(node).formatting_disabled()
                && (split_after == SplitAfter::Always || self.maybe_split_before(arena, node))
            {
                let (new_line, tail_comments) =
                    self.split_at_index(arena, line, head, Some(i), comments, false)?;
                comments = tail_comments;
                head = i;
                // node now follows a new newline node, so we need to update
                // its previous node (this can impact its depth)
                let previous_node = *new_line
                    .nodes
                    .last()
                    .expect("split lines always have nodes");
                arena.get_mut(node).previous_node = Some(previous_node);
                new_lines.push(new_line);
            }

            split_after = self.maybe_split_after(arena, node);
        }

        let (new_line, tail_comments) =
            self.split_at_index(arena, line, head, None, comments, true)?;
        if !tail_comments.is_empty() {
            return fatal("Comments must be empty here or we'll drop them");
        }
        new_lines.push(new_line);
        Ok(new_lines)
    }

    /// Return True if we should split before node.
    fn maybe_split_before(&self, arena: &NodeArena, id: NodeId) -> bool {
        let node = arena.get(id);
        if
        // if there is a multiline node on this line and it isn't the only
        // thing on this line, then split before the multiline node
        node.is_multiline_jinja()
            // always split before any unterm kw
            || node.is_unterm_keyword()
            // always split before any opening jinja block
            || node.is_opening_jinja_block()
            // always split before operators
            || arena.is_operator(id)
            // always split before any node that decreases depth
            || node.is_closing_bracket()
            || node.is_closing_jinja_block()
            // always split before a node that divides queries
            || node.divides_queries()
        {
            true
        } else {
            // split if an opening bracket immediately follows a closing bracket
            self.maybe_split_between_brackets(arena, id)
        }
    }

    /// Return true if this is an open bracket that follows a closing bracket.
    /// This is typically for BQ array indexing, like
    /// `split(my_field)[offset(1)]`, or dictionary accessing, like
    /// `my_json['outer']['inner']`.
    fn maybe_split_between_brackets(&self, arena: &NodeArena, id: NodeId) -> bool {
        let node = arena.get(id);
        node.is_opening_bracket()
            && node
                .previous_node
                .is_some_and(|p| arena.get(p).is_closing_bracket())
    }

    /// Whether we should always, never, or maybe split after node; "maybe"
    /// means that splitting depends on the contents of the next node.
    fn maybe_split_after(&self, arena: &NodeArena, id: NodeId) -> SplitAfter {
        let node = arena.get(id);
        if
        // always split after any comma that doesn't end a line
        node.is_comma()
            // always split after a token that increases depth
            || node.is_opening_bracket()
            || node.is_opening_jinja_block()
            || node.is_unterm_keyword()
            // always split after a token that divides queries
            || node.divides_queries()
        {
            SplitAfter::Always
        } else if node.formatting_disabled() {
            SplitAfter::Never
        } else {
            SplitAfter::Maybe
        }
    }

    /// Return a new line comprised of the nodes `line[head..index]`, plus a
    /// newline node.
    ///
    /// Also return a list of comments that need to be included in the tail of
    /// the split line. This includes inline comments and, if the head is just
    /// a comma, all comments.
    pub fn split_at_index(
        &self,
        arena: &mut NodeArena,
        line: &Line,
        head: usize,
        index: Option<usize>,
        comments: Vec<Comment>,
        no_tail: bool,
    ) -> Result<(Line, Vec<Comment>)> {
        let new_nodes: Vec<NodeId> = match index {
            None => line.nodes[head..].to_vec(),
            Some(index) => {
                if index <= head {
                    return fatal("Cannot split at start of line!");
                }
                line.nodes[head..index].to_vec()
            }
        };

        if new_nodes.is_empty() {
            return fatal("Cannot split a line without nodes!");
        }

        let (head_comments, tail_comments) = if no_tail {
            (comments, Vec::new())
        } else if comments.is_empty() {
            (Vec::new(), Vec::new())
        } else if arena.get(new_nodes[0]).is_comma() {
            (Vec::new(), comments)
        } else if index.is_some_and(|index| {
            index == line.nodes.len() - 2 && arena.is_operator(line.nodes[index])
        }) {
            // the only thing after the split is an operator + \n, so keep the
            // comments with the stuff before the operator
            (comments, Vec::new())
        } else {
            let mut head_comments: Vec<Comment> = Vec::new();
            let mut tail_comments: Vec<Comment> = Vec::new();
            for comment in comments {
                if comment.is_standalone
                    || comment.is_multiline()
                    || comment.previous_node.is_none()
                {
                    head_comments.push(comment);
                } else if comment.is_inline() {
                    tail_comments.push(comment);
                } else if comment.is_c_style()
                    && comment
                        .previous_node
                        .is_some_and(|p| new_nodes.contains(&p))
                {
                    head_comments.push(comment);
                } else {
                    tail_comments.push(comment);
                }
            }
            (head_comments, tail_comments)
        };

        let previous_node = arena.get(new_nodes[0]).previous_node;
        let mut new_line = Line::from_nodes(arena, previous_node, new_nodes, head_comments);
        if !arena
            .get(*new_line.nodes.last().expect("new_nodes is not empty"))
            .is_newline()
        {
            self.node_manager.append_newline(arena, &mut new_line)?;
        }

        Ok((new_line, tail_comments))
    }
}
