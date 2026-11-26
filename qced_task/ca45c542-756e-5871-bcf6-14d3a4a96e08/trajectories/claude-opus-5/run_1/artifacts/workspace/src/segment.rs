//! A segment is a list of consecutive lines that are indented from the first
//! line.

use crate::line::Line;
use crate::node::NodeArena;

pub type Segment = Vec<Line>;

/// Takes a list of lines and returns a list of segments.
///
/// This is basically an unfold/corecursion, but due to recursion limits we
/// need to do it as a loop.
pub fn create_segments_from_lines(arena: &NodeArena, lines: &[Line]) -> Vec<Segment> {
    let mut segments: Vec<Segment> = Vec::new();
    let mut j = 0;

    loop {
        if j >= lines.len() {
            return segments;
        }

        let target_depth = lines[j].depth(arena);
        let start_idx = if lines[j].is_standalone_operator(arena) {
            j + 2
        } else {
            j + 1
        };
        // scan through the lines until we get back to the depth of the first
        // line
        let next = lines
            .iter()
            .enumerate()
            .skip(start_idx)
            .find(|(_, line)| line.starts_new_segment(arena, target_depth))
            .map(|(i, _)| i);
        match next {
            Some(i) => {
                segments.push(lines[j..i].to_vec());
                j = i;
            }
            None => {
                // we've exhausted lines without finding any segments, so
                // append a single segment comprising the original list
                segments.push(lines[j..].to_vec());
                return segments;
            }
        }
    }
}

/// Returns the first nonblank line in the Segment, and the index of that line.
pub fn head(segment: &[Line], arena: &NodeArena) -> Option<(Line, usize)> {
    segment
        .iter()
        .enumerate()
        .find(|(_, line)| !line.is_blank_line(arena))
        .map(|(i, line)| (line.clone(), i))
}

/// Returns the last nonblank line in the Segment, and the index of that line
/// counted from the bottom of the segment.
pub fn tail(segment: &[Line], arena: &NodeArena) -> Option<(Line, usize)> {
    segment
        .iter()
        .rev()
        .enumerate()
        .find(|(_, line)| !line.is_blank_line(arena))
        .map(|(i, line)| (line.clone(), i))
}

/// Returns True only if the last line in the segment closes a bracket or
/// simple jinja block that is opened by the first line in the segment.
pub fn tail_closes_head(segment: &[Line], arena: &NodeArena) -> bool {
    if segment.len() <= 1 {
        return false;
    }

    let (Some((head_line, i)), Some((tail_line, j))) = (head(segment, arena), tail(segment, arena))
    else {
        return false;
    };

    if i == segment.len() - 1 - j {
        return false;
    }

    let between_lines = &segment[i + 1..segment.len() - (j + 1)];
    let head_depth = head_line.depth(arena);
    tail_line.depth(arena) == head_depth
        && ((tail_line.closes_bracket_from_previous_line(arena)
            && between_lines
                .iter()
                .all(|line| line.depth(arena).0 > head_depth.0))
            || (tail_line.closes_simple_jinja_block_from_previous_line(arena)
                && between_lines
                    .iter()
                    .all(|line| line.depth(arena).1 > head_depth.1)))
}

/// Takes an index, and returns a list of either one or two segments, composed
/// of the lines after that index, depending on whether the segment ends with a
/// closing bracket.
pub fn split_after(segment: &[Line], arena: &NodeArena, idx: usize) -> Vec<Segment> {
    if tail_closes_head(segment, arena) {
        let (_, j) = tail(segment, arena).expect("tail_closes_head implies a tail");
        let split = segment.len() - (j + 1);
        vec![
            // the lines between the head and tail
            segment[idx + 1..split].to_vec(),
            // the tail line (and trailing whitespace)
            segment[split..].to_vec(),
        ]
    } else {
        vec![segment[idx + 1..].to_vec()]
    }
}
