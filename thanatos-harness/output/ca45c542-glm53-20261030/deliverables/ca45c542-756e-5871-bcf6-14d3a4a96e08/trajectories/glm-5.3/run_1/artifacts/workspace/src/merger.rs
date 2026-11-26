//! Merges lines to minimize vertical space used by the query, while
//! maintaining the syntax hierarchy achieved by the splitter.

use crate::comment::Comment;
use crate::exception::{MergeError, MergeResult};
use crate::line::Line;
use crate::node::{NodeId, NodeTable};
use crate::operator_precedence::{self, OperatorPrecedence};
use crate::query::Query;
use crate::segment::{create_segments_from_lines, Segment};

/// Merges lines together.
pub struct LineMerger {
    line_length: usize,
}

impl LineMerger {
    pub fn new(line_length: usize) -> Self {
        Self { line_length }
    }

    /// Returns a new list of lines by merging together all nodes in lines.
    ///
    /// Returns the original lines if the merged line would be too long, or
    /// the nodes in any of the lines violate the rules in
    /// [`LineMerger::raise_unmergeable`].
    pub fn create_merged_line(&self, table: &NodeTable, lines: &[Line]) -> MergeResult<Vec<Line>> {
        if lines.len() <= 1 {
            return Ok(lines.to_vec());
        }

        let (nodes, comments) = self.extract_components(table, lines)?;

        let merged_line = Line::from_nodes(table, lines[0].previous_node, nodes, comments);

        if merged_line.is_too_long(table, self.line_length) {
            return Err(MergeError::CannotMerge);
        }

        // add in any leading or trailing blank lines
        let leading: Vec<Line> = lines
            .iter()
            .take_while(|line| line.is_blank_line(table))
            .cloned()
            .collect();
        let mut trailing: Vec<Line> = lines
            .iter()
            .rev()
            .take_while(|line| line.is_blank_line(table))
            .cloned()
            .collect();
        trailing.reverse();

        let mut result = leading;
        result.push(merged_line);
        result.extend(trailing);
        Ok(result)
    }

    /// Returns a new list of lines by merging together all nodes in lines, or
    /// the original lines if they cannot be merged.
    pub fn safe_create_merged_line(&self, table: &NodeTable, lines: &[Line]) -> Vec<Line> {
        self.create_merged_line(table, lines)
            .unwrap_or_else(|_| lines.to_vec())
    }

    /// Given a list of lines, returns the nodes and comments of a merged
    /// line, with only a single trailing newline.
    ///
    /// Raises `CannotMerge` if the lines contain nodes that cannot be merged.
    fn extract_components(
        &self,
        table: &NodeTable,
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
                if has_inline_comment_above
                    || line
                        .comments
                        .iter()
                        .any(|comment| comment.is_databricks_query_hint())
                {
                    // can't merge lines with inline comments and other
                    // comments, or with a databricks type hint comment
                    return Err(MergeError::CannotMerge);
                } else if line.comments.len() == 1
                    && line.nodes.len() > 1
                    && (line.comments[0].is_inline()
                        || line.comments[0].previous_node
                            == line.nodes.get(line.nodes.len() - 2).copied())
                {
                    // this is a comment that must be rendered inline, so
                    // it'll probably block merging unless the next line is
                    // just a comma
                    has_inline_comment_above = true;
                } else if nodes.len() == 1 && table.is_operator(nodes[0]) {
                    // if the source has standalone operators, we can merge
                    // the operator into the contents, even if there is a
                    // comment in the way
                } else if !nodes.is_empty() {
                    return Err(MergeError::CannotMerge);
                }
            }
            // make an exception for inline comments followed by a lonely
            // comma (e.g., leading commas with inline comments)
            else if has_inline_comment_above
                && !(line.is_standalone_comma(table) || line.is_blank_line(table))
            {
                return Err(MergeError::CannotMerge);
            }

            if has_multiline_jinja
                && !(line.starts_with_operator(table) || line.starts_with_comma(table))
            {
                return Err(MergeError::CannotMerge);
            }
            // skip over newline nodes
            let mut content_nodes: Vec<NodeId> = Vec::new();
            for node in &line.nodes {
                if table.is_newline(*node) {
                    continue;
                }
                self.raise_unmergeable(table, *node, allow_multiline_jinja)?;
                content_nodes.push(*node);
            }
            if !content_nodes.is_empty() {
                final_newline = Some(*line.nodes.last().expect("nodes"));
                nodes.extend(content_nodes.iter().copied());
                // we can merge a line containing multiline jinja into a
                // preceding line iff the multiline node is on the second line
                // and follows a standalone operator
                if !(allow_multiline_jinja
                    && content_nodes.len() == 1
                    && table.is_operator(content_nodes[0]))
                {
                    allow_multiline_jinja = false;
                }
                // we can merge a line into a preceding line that contains
                // multiline jinja iff the line starts with an operator or a
                // comma
                has_multiline_jinja = content_nodes
                    .iter()
                    .any(|node| table.is_multiline_jinja(*node));
            }
            comments.extend(line.comments.iter().cloned());
        }

        if nodes.is_empty() || final_newline.is_none() {
            return Err(MergeError::CannotMerge);
        }
        nodes.push(final_newline.expect("final newline"));

        Ok((nodes, comments))
    }

    /// Returns an error if the node cannot be merged.
    fn raise_unmergeable(
        &self,
        table: &NodeTable,
        node: NodeId,
        allow_multiline_jinja: bool,
    ) -> MergeResult<()> {
        if table.is_formatting_disabled(node)
            || table.divides_queries(node)
            || (table.is_multiline_jinja(node) && !allow_multiline_jinja)
        {
            return Err(MergeError::CannotMerge);
        }
        Ok(())
    }

    /// Tries to merge lines into a single line; if that fails, splits lines
    /// into segments of equal depth, merges runs of operators at that depth,
    /// and then recurses into each segment.
    ///
    /// Returns a new list of lines.
    pub fn maybe_merge_lines(&self, query: &Query, lines: Vec<Line>) -> MergeResult<Vec<Line>> {
        let table = &query.nodes;
        if lines.is_empty() || lines.iter().all(|l| !l.formatting_disabled.is_empty()) {
            return Ok(lines);
        }

        match self.create_merged_line(table, &lines) {
            Ok(merged) => Ok(merged),
            Err(MergeError::Sqlfmt(e)) => Err(MergeError::Sqlfmt(e)),
            Err(MergeError::CannotMerge) => {
                // doesn't fit onto a single line, so split into segments at
                // the depth of the first line
                let mut merged_lines: Vec<Line> = Vec::new();
                let mut segments = create_segments_from_lines(table, &lines);
                // if a segment starts with a standalone operator, the first
                // two lines of that segment should likely be merged before
                // doing anything else
                segments = self.fix_standalone_operators(table, segments);
                if segments.len() > 1 {
                    // merge together segments of equal depth that are
                    // joined by operators
                    segments =
                        self.maybe_merge_operators(table, segments, operator_precedence::tiers());
                    // some operators really should not be by themselves so
                    // if their segments are too long to be merged, we merge
                    // just their first line onto the prior segment
                    segments = self.maybe_stubbornly_merge(table, segments)?;
                    // then recurse into each segment and try to merge lines
                    // within individual segments
                    for segment in segments {
                        merged_lines.extend(self.maybe_merge_lines(query, segment.lines)?);
                    }
                } else {
                    // if there was only a single segment at the depth of the
                    // top line, we need to move down one line and try again.
                    // Because of the structure of a well-split set of
                    // lines, in this case moving down one line is guaranteed
                    // to move us in one depth.  If the final line of the
                    // segment matches the top line, we need to strip that off
                    // so we only segment the indented lines.
                    let only_segment = segments.into_iter().next().expect("segment");
                    match only_segment.head(table) {
                        Err(_) => merged_lines.extend(only_segment.lines),
                        Ok((i, _)) => {
                            merged_lines.extend(only_segment.lines[..i + 1].to_vec());
                            for segment in only_segment.split_after(table, i) {
                                merged_lines.extend(self.maybe_merge_lines(query, segment.lines)?);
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
    pub fn fix_standalone_operators(
        &self,
        table: &NodeTable,
        segments: Vec<Segment>,
    ) -> Vec<Segment> {
        segments
            .into_iter()
            .map(|mut segment| {
                if let Ok((i, head_line)) = segment.head(table) {
                    if head_line.is_standalone_operator(table) {
                        let remainder = Segment::new(segment.lines[i + 1..].to_vec());
                        if let Ok((j, _)) = remainder.head(table) {
                            let end = i + j + 2;
                            if end <= segment.lines.len() {
                                if let Ok(merged) =
                                    self.create_merged_line(table, &segment.lines[..end])
                                {
                                    segment.lines.splice(..end, merged);
                                }
                            }
                        }
                    }
                }
                segment
            })
            .collect()
    }

    /// Tries to merge runs of segments that start with operators into
    /// previous segments.  Operators have a priority that determines a sort
    /// of hierarchy; if we can't merge a whole run of operators, we increase
    /// the priority to create shorter runs that can be merged.
    pub fn maybe_merge_operators(
        &self,
        table: &NodeTable,
        segments: Vec<Segment>,
        mut op_tiers: Vec<OperatorPrecedence>,
    ) -> Vec<Segment> {
        if segments.len() <= 1 || op_tiers.is_empty() {
            return segments;
        }
        let mut head = 0;
        let mut new_segments: Vec<Segment> = Vec::new();
        let precedence = op_tiers.pop().expect("operator tier");

        for i in 1..segments.len() {
            if !self.segment_continues_operator_sequence(table, &segments[i], precedence) {
                new_segments.extend(self.try_merge_operator_segments(
                    table,
                    segments[head..i].to_vec(),
                    op_tiers.clone(),
                ));
                head = i;
            }
        }
        // we need to try one more time to merge everything after head
        new_segments.extend(self.try_merge_operator_segments(
            table,
            segments[head..].to_vec(),
            op_tiers.clone(),
        ));

        new_segments
    }

    /// Returns true if the first line of the segment is part of a sequence of
    /// operators of priority <= max_precedence.
    pub fn segment_continues_operator_sequence(
        &self,
        table: &NodeTable,
        segment: &Segment,
        max_precedence: OperatorPrecedence,
    ) -> bool {
        match segment.head(table) {
            // if a segment is blank, keep scanning
            Err(_) => true,
            Ok((_, line)) => {
                (line.starts_with_operator(table)
                    && !line.previous_token_is_comma(table)
                    && OperatorPrecedence::from_node(table, line.nodes[0]) <= max_precedence)
                    || line.starts_with_comma(table)
            }
        }
    }

    /// Attempts to merge segments into a single line; if that fails,
    /// recurses at a lower operator priority.
    fn try_merge_operator_segments(
        &self,
        table: &NodeTable,
        segments: Vec<Segment>,
        op_tiers: Vec<OperatorPrecedence>,
    ) -> Vec<Segment> {
        if segments.len() <= 1 {
            return segments;
        }
        let all_lines: Vec<Line> = segments
            .iter()
            .flat_map(|segment| segment.lines.iter().cloned())
            .collect();
        match self.create_merged_line(table, &all_lines) {
            Ok(merged) => vec![Segment::new(merged)],
            Err(MergeError::CannotMerge) => self.maybe_merge_operators(table, segments, op_tiers),
            Err(_) => segments,
        }
    }

    /// We prefer some operators, like `as`, `over()`, `exclude()`, and array
    /// or dictionary accessing with `[]` to be forced onto the prior line,
    /// even if the contents of their brackets don't fit there.  This is also
    /// true for most operators that open a bracket, like `in ()` or `+ ()`,
    /// as long as the preceding segment does not also start with an operator.
    ///
    /// This method scans for segments that start with such operators and
    /// partially merges those segments with the prior segments.
    pub fn maybe_stubbornly_merge(
        &self,
        table: &NodeTable,
        segments: Vec<Segment>,
    ) -> MergeResult<Vec<Segment>> {
        if segments.len() <= 1 {
            return Ok(segments);
        }

        let mut new_segments: Vec<Segment> = vec![segments[0].clone()];

        // first stubbornly-merge all p0 operators
        for segment in segments.iter().skip(1) {
            if self.segment_continues_operator_sequence(
                table,
                segment,
                OperatorPrecedence::OtherTight,
            ) {
                new_segments = self.stubbornly_merge(table, new_segments, segment)?;
            } else {
                new_segments.push(segment.clone());
            }
        }

        if new_segments.len() == 1 {
            return Ok(new_segments);
        }

        // next, stubbornly-merge qualifying p1 operators
        let segments = new_segments;
        let mut new_segments: Vec<Segment> = vec![segments[0].clone()];

        let starts_with_p1_operator: Vec<bool> = segments
            .iter()
            .map(|segment| {
                self.segment_continues_operator_sequence(
                    table,
                    segment,
                    OperatorPrecedence::Comparators,
                )
            })
            .collect();
        for (i, segment) in segments.iter().enumerate().skip(1) {
            if !starts_with_p1_operator[i - 1]
                && starts_with_p1_operator[i]
                && Segment::new(self.safe_create_merged_line(table, &segment.lines))
                    .tail_closes_head(table)
            {
                new_segments = self.stubbornly_merge(table, new_segments, segment)?;
            } else {
                new_segments.push(segment.clone());
            }
        }

        Ok(new_segments)
    }

    /// Attempts several different methods of merging the last segment in
    /// new_segments and segment.  Returns a list of segments that represent
    /// the best possible merger of those segments.
    fn stubbornly_merge(
        &self,
        table: &NodeTable,
        prev_segments: Vec<Segment>,
        segment: &Segment,
    ) -> MergeResult<Vec<Segment>> {
        let mut new_segments = prev_segments;
        let mut prev_segment = new_segments.pop().expect("segment");
        let (i, head_line) = match segment.head(table) {
            // all lines in the segment are empty
            Err(_) => {
                new_segments.push(prev_segment);
                new_segments.push(segment.clone());
                return Ok(new_segments);
            }
            Ok((i, head_line)) => (i, head_line),
        };

        // try to merge the first line of this segment with the previous
        // segment
        let mut merged_head: Vec<Line> = prev_segment.lines.clone();
        merged_head.push(head_line.clone());
        if let Ok(merged) = self.create_merged_line(table, &merged_head) {
            prev_segment = Segment::new(merged);
            prev_segment
                .lines
                .extend(segment.lines[i + 1..].iter().cloned());
            new_segments.push(prev_segment);
            return Ok(new_segments);
        }

        // try to add this segment to the last line of the previous segment
        let (k, last_line) = prev_segment.tail(table).map_err(MergeError::Sqlfmt)?;
        let mut merged_last: Vec<Line> = vec![last_line.clone()];
        merged_last.extend(segment.lines.iter().cloned());
        if let Ok(new_last_lines) = self.create_merged_line(table, &merged_last) {
            let tail_start = k;
            prev_segment.lines.splice(tail_start.., new_last_lines);
            new_segments.push(prev_segment);
            return Ok(new_segments);
        }

        // try to add just the first line of this segment to the last line of
        // the previous segment
        let merged_last_head: Vec<Line> = vec![last_line.clone(), head_line.clone()];
        if let Ok(new_last_lines) = self.create_merged_line(table, &merged_last_head) {
            let tail_start = k;
            prev_segment.lines.splice(tail_start.., new_last_lines);
            prev_segment
                .lines
                .extend(segment.lines[i + 1..].iter().cloned());
            new_segments.push(prev_segment);
            return Ok(new_segments);
        }

        // give up and just return the original segments
        new_segments.push(prev_segment);
        new_segments.push(segment.clone());
        Ok(new_segments)
    }
}
