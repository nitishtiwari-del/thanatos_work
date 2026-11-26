//! Merges lines to minimize the vertical space used by a query, while
//! maintaining the syntax hierarchy achieved by the splitter.

use crate::comment::Comment;
use crate::error::{Error, Result, SqlfmtError};
use crate::line::Line;
use crate::mode::Mode;
use crate::node::{NodeArena, NodeId};
use crate::operator_precedence::OperatorPrecedence;
use crate::segment::{self, Segment};

/// The reason a group of lines cannot be merged onto one line. The original
/// signals these by raising CannotMergeException, which it always catches.
#[derive(Clone, Copy, Debug)]
pub struct CannotMerge {
    pub reason: &'static str,
}

type MergeResult<T> = std::result::Result<T, CannotMerge>;

fn cannot_merge<T>(reason: &'static str) -> MergeResult<T> {
    Err(CannotMerge { reason })
}

pub struct LineMerger<'a> {
    pub mode: &'a Mode,
}

impl<'a> LineMerger<'a> {
    pub fn new(mode: &'a Mode) -> Self {
        LineMerger { mode }
    }

    /// Returns a new line by merging together all nodes in lines. Fails if the
    /// returned line would be too long, empty, or the nodes in any of the
    /// lines violate the rules in [`LineMerger::raise_unmergeable`].
    fn create_merged_line(&self, arena: &NodeArena, lines: &[Line]) -> MergeResult<Vec<Line>> {
        if lines.len() <= 1 {
            return Ok(lines.to_vec());
        }

        let (nodes, comments) = self.extract_components(arena, lines)?;

        let merged_line = Line::from_nodes(arena, lines[0].previous_node, nodes, comments);

        if merged_line.is_too_long(arena, self.mode.line_length) {
            return cannot_merge("Merged line is too long");
        }

        // add in any leading or trailing blank lines
        let mut merged: Vec<Line> = Self::extract_leading_blank_lines(arena, lines.iter());
        merged.push(merged_line);
        let mut trailing = Self::extract_leading_blank_lines(arena, lines.iter().rev());
        trailing.reverse();
        merged.extend(trailing);

        Ok(merged)
    }

    fn safe_create_merged_line(&self, arena: &NodeArena, lines: &[Line]) -> Vec<Line> {
        match self.create_merged_line(arena, lines) {
            Ok(lines) => lines,
            Err(_) => lines.to_vec(),
        }
    }

    /// Given a list of lines, return the list of all nodes in those lines,
    /// with only a single trailing newline, and the list of all comments in
    /// all of those lines.
    #[allow(clippy::type_complexity)]
    fn extract_components(
        &self,
        arena: &NodeArena,
        lines: &[Line],
    ) -> MergeResult<(Vec<NodeId>, Vec<Comment>)> {
        let mut nodes: Vec<NodeId> = Vec::new();
        let mut comments: Vec<Comment> = Vec::new();
        let mut final_newline: Option<NodeId> = None;
        let mut allow_multiline_jinja = true;
        let mut has_multiline_jinja = false;
        let mut has_inline_comment_above = false;

        for line in lines {
            // only merge lines with comments if it's a standalone comment
            // above the first line or an inline comment after the last line
            if !line.comments.is_empty() {
                if has_inline_comment_above {
                    return cannot_merge(
                        "Can't merge lines with inline comments and other comments",
                    );
                } else if line
                    .comments
                    .iter()
                    .any(|comment| comment.is_databricks_query_hint())
                {
                    return cannot_merge("Can't merge lines with a databricks type hint comment");
                } else if line.comments.len() == 1
                    && line.nodes.len() > 1
                    && (line.comments[0].is_inline()
                        || line.comments[0].previous_node == Some(line.nodes[line.nodes.len() - 2]))
                {
                    // this is a comment that must be rendered inline, so it'll
                    // probably block merging unless the next line is just a
                    // comma
                    has_inline_comment_above = true;
                } else if nodes.len() == 1 && arena.is_operator(nodes[0]) {
                    // if source has standalone operators, we can merge the
                    // operator into the contents, even if there is a comment
                    // in the way
                } else if !nodes.is_empty() {
                    return cannot_merge(
                        "Can't merge lines with standalone comments unless the comments are \
                         above the first line",
                    );
                }
            }
            // make an exception for inline comments followed by a lonely comma
            // (e.g., leading commas with inline comments)
            else if has_inline_comment_above
                && !(line.is_standalone_comma(arena) || line.is_blank_line(arena))
            {
                return cannot_merge(
                    "Can't merge lines with inline comments unless the following line is a \
                     single standalone comma or a blank line",
                );
            }

            if has_multiline_jinja
                && !(line.starts_with_operator(arena) || line.starts_with_comma(arena))
            {
                return cannot_merge("Can't merge lines containing multiline nodes");
            }
            // skip over newline nodes
            let mut content_nodes: Vec<NodeId> = Vec::new();
            for node in &line.nodes {
                if !arena.get(*node).is_newline() {
                    content_nodes.push(Self::raise_unmergeable(
                        arena,
                        *node,
                        allow_multiline_jinja,
                    )?);
                }
            }
            if !content_nodes.is_empty() {
                final_newline = line.nodes.last().copied();
                nodes.extend(content_nodes.iter().copied());
                // we can merge a line containing multiline jinja into a
                // preceding line iff the multiline node is on the second line
                // and follows a standalone operator
                if !(allow_multiline_jinja
                    && content_nodes.len() == 1
                    && arena.is_operator(content_nodes[0]))
                {
                    allow_multiline_jinja = false;
                }
                // we can merge a line into a preceding line that contains
                // multiline jinja iff the line starts with an operator or a
                // comma
                has_multiline_jinja = content_nodes
                    .iter()
                    .any(|node| arena.get(*node).is_multiline_jinja());
            }
            comments.extend(line.comments.iter().cloned());
        }

        // the original tests the truthiness of the final newline node, which
        // is the length of its rendered text, so a zero-length node blocks
        // merging just like a missing one
        let Some(final_newline) = final_newline.filter(|n| arena.get(*n).rendered_len() > 0) else {
            return cannot_merge("Can't merge only whitespace/newlines");
        };
        if nodes.is_empty() {
            return cannot_merge("Can't merge only whitespace/newlines");
        }
        nodes.push(final_newline);

        Ok((nodes, comments))
    }

    /// Fails if the node cannot be merged; otherwise returns the node.
    fn raise_unmergeable(
        arena: &NodeArena,
        id: NodeId,
        allow_multiline_jinja: bool,
    ) -> MergeResult<NodeId> {
        let node = arena.get(id);
        if node.formatting_disabled() {
            cannot_merge("Can't merge lines containing disabled formatting")
        } else if node.divides_queries() {
            cannot_merge("Can't merge multiple queries onto a single line")
        } else if node.is_multiline_jinja() && !allow_multiline_jinja {
            cannot_merge("Can't merge lines containing multiline nodes")
        } else {
            Ok(id)
        }
    }

    fn extract_leading_blank_lines<'l>(
        arena: &NodeArena,
        lines: impl Iterator<Item = &'l Line>,
    ) -> Vec<Line> {
        lines
            .take_while(|line| line.is_blank_line(arena))
            .cloned()
            .collect()
    }

    /// Tries to merge lines into a single line; if that fails, splits lines
    /// into segments of equal depth, merges runs of operators at that depth,
    /// and then recurses into each segment.
    pub fn maybe_merge_lines(&self, arena: &NodeArena, lines: &[Line]) -> Result<Vec<Line>> {
        if lines.is_empty() || lines.iter().all(|line| line.formatting_disabled()) {
            return Ok(lines.to_vec());
        }

        match self.create_merged_line(arena, lines) {
            Ok(merged_lines) => Ok(merged_lines),
            Err(_) => {
                let mut merged_lines: Vec<Line> = Vec::new();
                // doesn't fit onto a single line, so split into segments at
                // the depth of lines[0]
                let segments = segment::create_segments_from_lines(arena, lines);
                // if a segment starts with a standalone operator, the first
                // two lines of that segment should likely be merged before
                // doing anything else
                let segments = self.fix_standalone_operators(arena, segments);
                if segments.len() > 1 {
                    // merge together segments of equal depth that are joined
                    // by operators
                    let segments =
                        self.maybe_merge_operators(arena, segments, OperatorPrecedence::tiers())?;
                    // some operators really should not be by themselves so if
                    // their segments are too long to be merged, we merge just
                    // their first line onto the prior segment
                    let segments = self.maybe_stubbornly_merge(arena, segments)?;
                    // then recurse into each segment and try to merge lines
                    // within individual segments
                    for segment in &segments {
                        merged_lines.extend(self.maybe_merge_lines(arena, segment)?);
                    }
                }
                // if there was only a single segment at the depth of the top
                // line, we need to move down one line and try again. Because
                // of the structure of a well-split set of lines, in this case
                // moving down one line is guaranteed to move us in one depth.
                // If the final line of the segment matches the top line, we
                // need to strip that off so we only segment the indented lines
                else {
                    let only_segment = &segments[0];
                    match segment::head(only_segment, arena) {
                        None => merged_lines.extend(only_segment.iter().cloned()),
                        Some((_, i)) => {
                            merged_lines.extend(only_segment[..i + 1].iter().cloned());
                            for segment in segment::split_after(only_segment, arena, i) {
                                merged_lines.extend(self.maybe_merge_lines(arena, &segment)?);
                            }
                        }
                    }
                }
                Ok(merged_lines)
            }
        }
    }

    /// If the first line of a segment is a standalone operator, we should try
    /// to merge the first two lines together before doing anything else.
    fn fix_standalone_operators(
        &self,
        arena: &NodeArena,
        mut segments: Vec<Segment>,
    ) -> Vec<Segment> {
        for segment in segments.iter_mut() {
            let Some((head, i)) = segment::head(segment, arena) else {
                continue;
            };
            if !head.is_standalone_operator(arena) {
                continue;
            }
            let remainder_after_operator = &segment[i + 1..];
            let Some((_, j)) = segment::head(remainder_after_operator, arena) else {
                continue;
            };
            let end = i + j + 2;
            if let Ok(merged_lines) = self.create_merged_line(arena, &segment[..end]) {
                segment.splice(..end, merged_lines);
            }
        }
        segments
    }

    /// Tries to merge runs of segments that start with operators into previous
    /// segments. Operators have a priority that determines a sort of
    /// hierarchy; if we can't merge a whole run of operators, we increase the
    /// priority to create shorter runs that can be merged.
    fn maybe_merge_operators(
        &self,
        arena: &NodeArena,
        segments: Vec<Segment>,
        mut op_tiers: Vec<OperatorPrecedence>,
    ) -> Result<Vec<Segment>> {
        if segments.len() <= 1 || op_tiers.is_empty() {
            return Ok(segments);
        }
        let mut head = 0;
        let mut new_segments: Vec<Segment> = Vec::new();
        let precedence = op_tiers.pop().expect("op_tiers is not empty");

        for i in 1..segments.len() {
            if !self.segment_continues_operator_sequence(arena, &segments[i], precedence) {
                new_segments.extend(self.try_merge_operator_segments(
                    arena,
                    &segments[head..i],
                    op_tiers.clone(),
                )?);
                head = i;
            }
        }

        // we need to try one more time to merge everything after head
        new_segments.extend(self.try_merge_operator_segments(
            arena,
            &segments[head..],
            op_tiers.clone(),
        )?);

        Ok(new_segments)
    }

    /// Returns true if the first line of the segment is part of a sequence of
    /// operators of priority <= max_precedence.
    fn segment_continues_operator_sequence(
        &self,
        arena: &NodeArena,
        segment: &[Line],
        max_precedence: OperatorPrecedence,
    ) -> bool {
        match segment::head(segment, arena) {
            // if a segment is blank, keep scanning
            None => true,
            Some((line, _)) => {
                (line.starts_with_operator(arena)
                    && !line.previous_token_is_comma(arena)
                    && OperatorPrecedence::from_node(arena, line.nodes[0]) <= max_precedence)
                    || line.starts_with_comma(arena)
            }
        }
    }

    /// Attempts to merge segments into a single line; if that fails, recurses
    /// at a lower operator priority.
    fn try_merge_operator_segments(
        &self,
        arena: &NodeArena,
        segments: &[Segment],
        op_tiers: Vec<OperatorPrecedence>,
    ) -> Result<Vec<Segment>> {
        if segments.len() <= 1 {
            return Ok(segments.to_vec());
        }

        let all_lines: Vec<Line> = segments.iter().flatten().cloned().collect();
        match self.create_merged_line(arena, &all_lines) {
            Ok(merged) => Ok(vec![merged]),
            Err(_) => self.maybe_merge_operators(arena, segments.to_vec(), op_tiers),
        }
    }

    /// We prefer some operators, like `as`, `over()`, `exclude()`, and array
    /// or dictionary accessing with `[]` to be forced onto the prior line,
    /// even if the contents of their brackets don't fit there. This is also
    /// true for most operators that open a bracket, like `in ()` or `+ ()`, as
    /// long as the preceding segment does not also start with an operator.
    ///
    /// This method scans for segments that start with such operators and
    /// partially merges those segments with the prior segments.
    fn maybe_stubbornly_merge(
        &self,
        arena: &NodeArena,
        segments: Vec<Segment>,
    ) -> Result<Vec<Segment>> {
        if segments.len() <= 1 {
            return Ok(segments);
        }

        let mut new_segments: Vec<Segment> = vec![segments[0].clone()];

        // first stubborn-merge all p0 operators
        for segment in &segments[1..] {
            // always stubbornly merge P0 operators (e.g., `over`)
            if self.segment_continues_operator_sequence(
                arena,
                segment,
                OperatorPrecedence::OtherTight,
            ) {
                new_segments = self.stubbornly_merge(arena, &new_segments, segment)?;
            } else {
                new_segments.push(segment.clone());
            }
        }

        if new_segments.len() == 1 {
            return Ok(new_segments);
        }

        // next, stubborn-merge qualifying p1 operators
        let segments = new_segments;
        let mut new_segments: Vec<Segment> = vec![segments[0].clone()];

        let starts_with_p1_operator: Vec<bool> = segments
            .iter()
            .map(|segment| {
                self.segment_continues_operator_sequence(
                    arena,
                    segment,
                    OperatorPrecedence::Comparators,
                )
            })
            .collect();
        for i in 1..segments.len() {
            let segment = &segments[i];
            if !starts_with_p1_operator[i - 1]
                && starts_with_p1_operator[i]
                && segment::tail_closes_head(&self.safe_create_merged_line(arena, segment), arena)
            {
                new_segments = self.stubbornly_merge(arena, &new_segments, segment)?;
            } else {
                new_segments.push(segment.clone());
            }
        }

        Ok(new_segments)
    }

    /// Attempts several different methods of merging the last segment in
    /// new_segments and segment. Returns a list of segments that represent the
    /// best possible merger of those segments.
    fn stubbornly_merge(
        &self,
        arena: &NodeArena,
        prev_segments: &[Segment],
        segment: &Segment,
    ) -> Result<Vec<Segment>> {
        let mut new_segments = prev_segments.to_vec();
        let mut prev_segment = new_segments
            .pop()
            .expect("stubborn merge always follows a segment");
        let Some((head, i)) = segment::head(segment, arena) else {
            new_segments.push(prev_segment);
            new_segments.push(segment.clone());
            return Ok(new_segments);
        };

        // try to merge the first line of this segment with the previous segment
        let mut prev_plus_head = prev_segment.clone();
        prev_plus_head.push(head.clone());
        if let Ok(merged) = self.create_merged_line(arena, &prev_plus_head) {
            let mut merged_segment = merged;
            merged_segment.extend(segment[i + 1..].iter().cloned());
            new_segments.push(merged_segment);
            return Ok(new_segments);
        }

        // try to add this segment to the last line of the previous segment
        let Some((last_line, k)) = segment::tail(&prev_segment, arena) else {
            return Err(Error::Sqlfmt(SqlfmtError::Segment(
                "All lines in the segment are empty".to_string(),
            )));
        };
        let split = prev_segment.len() - (k + 1);

        let mut last_plus_segment = vec![last_line.clone()];
        last_plus_segment.extend(segment.iter().cloned());
        if let Ok(new_last_lines) = self.create_merged_line(arena, &last_plus_segment) {
            prev_segment.splice(split.., new_last_lines);
            new_segments.push(prev_segment);
            return Ok(new_segments);
        }

        // try to add just the first line of this segment to the last line of
        // the previous segment
        match self.create_merged_line(arena, &[last_line, head]) {
            Ok(new_last_lines) => {
                prev_segment.splice(split.., new_last_lines);
                prev_segment.extend(segment[i + 1..].iter().cloned());
                new_segments.push(prev_segment);
            }
            Err(_) => {
                // give up and just return the original segments
                new_segments.push(prev_segment);
                new_segments.push(segment.clone());
            }
        }

        Ok(new_segments)
    }
}
