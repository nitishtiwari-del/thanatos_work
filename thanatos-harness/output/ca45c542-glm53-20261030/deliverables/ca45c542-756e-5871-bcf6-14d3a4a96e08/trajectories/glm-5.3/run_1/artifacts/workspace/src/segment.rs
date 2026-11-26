//! A segment is a list of consecutive lines that are indented from the first
//! line.

use crate::exception::SqlfmtError;
use crate::line::Line;
use crate::node::NodeTable;

/// Creates segments from a list of lines: a segment is a list of consecutive
/// lines that are indented from the first line.
pub fn create_segments_from_lines(table: &NodeTable, lines: &[Line]) -> Vec<Segment> {
    let mut segments: Vec<Segment> = Vec::new();
    let mut j = 0;

    loop {
        if lines.len() <= j {
            return segments;
        }

        let target_depth = lines[j].depth(table);
        let start_idx = if lines[j].is_standalone_operator(table) {
            j + 2
        } else {
            j + 1
        };
        let mut found = false;
        for (i, line) in lines.iter().enumerate().skip(start_idx) {
            // scan through the lines until we get back to the depth of the
            // first line
            if line.starts_new_segment(table, target_depth) {
                segments.push(Segment::new(lines[j..i].to_vec()));
                j = i;
                found = true;
                break;
            }
        }
        if !found {
            // we've exhausted lines without finding any segments, so append
            // a single segment comprising the original list
            segments.push(Segment::new(lines[j..].to_vec()));
            break;
        }
    }

    segments
}

/// A list of consecutive lines that are indented from the first line.
#[derive(Debug, Clone, Default)]
pub struct Segment {
    pub lines: Vec<Line>,
}

impl Segment {
    pub fn new(lines: Vec<Line>) -> Self {
        Self { lines }
    }

    /// Returns the first nonblank line in the segment, and the index of that
    /// line.
    pub fn head(&self, table: &NodeTable) -> Result<(usize, Line), SqlfmtError> {
        for (i, line) in self.lines.iter().enumerate() {
            if !line.is_blank_line(table) {
                return Ok((i, line.clone()));
            }
        }
        Err(SqlfmtError::Segment(
            "All lines in the segment are empty".to_owned(),
        ))
    }

    /// Returns the last nonblank line in the segment, and the index of that
    /// line (from the bottom).
    pub fn tail(&self, table: &NodeTable) -> Result<(usize, Line), SqlfmtError> {
        for (i, line) in self.lines.iter().enumerate().rev() {
            if !line.is_blank_line(table) {
                return Ok((i, line.clone()));
            }
        }
        Err(SqlfmtError::Segment(
            "All lines in the segment are empty".to_owned(),
        ))
    }

    /// Returns true only if the last line in the segment closes a bracket or
    /// simple jinja block that is opened by the first line in the segment.
    pub fn tail_closes_head(&self, table: &NodeTable) -> bool {
        if self.lines.len() <= 1 {
            return false;
        }

        let (head_idx, head_line) = match self.head(table) {
            Ok(v) => v,
            Err(_) => return false,
        };
        let (tail_idx, tail_line) = match self.tail(table) {
            Ok(v) => v,
            Err(_) => return false,
        };

        if head_idx == tail_idx {
            return false;
        }

        let head_depth = head_line.depth(table);
        let tail_depth = tail_line.depth(table);
        // the lines between the head and the tail
        let between = &self.lines[head_idx + 1..tail_idx];
        tail_depth == head_depth
            && ((tail_line.closes_bracket_from_previous_line(table)
                && between
                    .iter()
                    .all(|line| line.depth(table).0 > head_depth.0))
                || (tail_line.closes_simple_jinja_block_from_previous_line(table)
                    && between
                        .iter()
                        .all(|line| line.depth(table).1 > head_depth.1)))
    }

    /// Takes an index, and returns a list of either one or two segments,
    /// composed of the lines after `idx`, depending on whether the segment
    /// ends with a closing bracket.
    pub fn split_after(&self, table: &NodeTable, idx: usize) -> Vec<Segment> {
        if self.tail_closes_head(table) {
            // the tail index is relative to the bottom in the original, which
            // is the index of the first line of the tail here
            let (tail_idx, _) = self.tail(table).expect("tail");
            vec![
                // the lines between the head and tail
                Segment::new(self.lines[idx + 1..tail_idx].to_vec()),
                // the tail line (and trailing whitespace)
                Segment::new(self.lines[tail_idx..].to_vec()),
            ]
        } else {
            vec![Segment::new(self.lines[idx + 1..].to_vec())]
        }
    }
}
