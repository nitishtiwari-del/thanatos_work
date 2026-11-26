//! Running a pattern: the backtracking matcher of the specification.

use super::case;
use super::parser::{min_width, Class, Flags, Node, Repeat, Sequence, UNBOUNDED};

/// Where every capture group matched, as a pair of positions.
pub type Captures = Vec<Option<(usize, usize)>>;

/// A continuation: what has to match after the current node.
type Cont<'c> = &'c mut dyn FnMut(&mut Captures, usize) -> bool;

/// A span of captures, saved so that a failed attempt can put them back.
type Saved = [Option<(usize, usize)>];

pub struct Matcher<'a> {
    pub input: &'a [u16],
    pub flags: Flags,
}

impl Matcher<'_> {
    /// Matches `root` at `start` and returns the captures of the match that the
    /// backtracking order finds first, with the whole match as capture zero.
    pub fn match_at(&self, root: &Node, group_count: usize, start: usize) -> Option<Captures> {
        let mut captures: Captures = vec![None; group_count + 1];
        let mut end = None;
        let matched = {
            let mut accept = |_: &mut Captures, position: usize| {
                end = Some(position);
                true
            };
            self.node(root, &mut captures, start, 1, &mut accept, 0)
        };
        match (matched, end) {
            (true, Some(end)) => {
                captures[0] = Some((start, end));
                Some(captures)
            }
            _ => None,
        }
    }

    /// Matches one node, with `tail` the least width of the continuation: what
    /// is left of the input has to be long enough for both.
    fn node(
        &self,
        node: &Node,
        captures: &mut Captures,
        position: usize,
        direction: i8,
        k: Cont,
        tail: u32,
    ) -> bool {
        let available = if direction > 0 {
            self.input.len() - position
        } else {
            position
        };
        if (available as u64) < min_width(node) as u64 + tail as u64 {
            return false;
        }

        match node {
            Node::Seq(sequence) => {
                self.sequence(sequence, 0, captures, position, direction, k, tail)
            }
            Node::Alt { items, .. } => {
                for item in items {
                    if self.node(item, captures, position, direction, &mut *k, tail) {
                        return true;
                    }
                }
                false
            }
            Node::Unit(unit) => match self.step(position, direction) {
                Some((found, next)) => {
                    let same = if self.flags.ignore_case {
                        case::canonicalize(found) == case::canonicalize(*unit)
                    } else {
                        found == *unit
                    };
                    same && k(captures, next)
                }
                None => false,
            },
            Node::Class(class) => match self.step(position, direction) {
                Some((found, next)) => self.in_class(class, found) && k(captures, next),
                None => false,
            },
            Node::Start => {
                let at_start = position == 0
                    || (self.flags.multiline && is_line_terminator(self.input[position - 1]));
                at_start && k(captures, position)
            }
            Node::End => {
                let at_end = position == self.input.len()
                    || (self.flags.multiline && is_line_terminator(self.input[position]));
                at_end && k(captures, position)
            }
            Node::WordBoundary { negate } => {
                let before = position > 0 && is_word_char(self.input[position - 1]);
                let after = position < self.input.len() && is_word_char(self.input[position]);
                ((before != after) != *negate) && k(captures, position)
            }
            Node::Group { index, body } => {
                let index = *index;
                let start = position;
                let mut inner = |captures: &mut Captures, end: usize| {
                    let saved = captures[index];
                    captures[index] = Some(if direction > 0 {
                        (start, end)
                    } else {
                        (end, start)
                    });
                    if k(captures, end) {
                        return true;
                    }
                    captures[index] = saved;
                    false
                };
                self.node(body, captures, position, direction, &mut inner, tail)
            }
            Node::Look {
                behind,
                negate,
                body,
            } => {
                let saved = captures.clone();
                let matched = {
                    let mut accept = |_: &mut Captures, _: usize| true;
                    self.node(
                        body,
                        captures,
                        position,
                        if *behind { -1 } else { 1 },
                        &mut accept,
                        0,
                    )
                };
                if *negate {
                    captures.clone_from(&saved);
                    !matched && k(captures, position)
                } else if matched && k(captures, position) {
                    true
                } else {
                    captures.clone_from(&saved);
                    false
                }
            }
            Node::Backref(index) => self.backref(*index, captures, position, direction, k),
            Node::Repeat(repeat) => self.repeat(
                repeat, repeat.min, repeat.max, captures, position, direction, k, tail,
            ),
        }
    }

    #[allow(clippy::too_many_arguments)]
    fn sequence(
        &self,
        sequence: &Sequence,
        index: usize,
        captures: &mut Captures,
        position: usize,
        direction: i8,
        k: Cont,
        tail: u32,
    ) -> bool {
        let items = &sequence.items;
        if index == items.len() {
            return k(captures, position);
        }
        let (item, rest) = if direction > 0 {
            (&items[index], sequence.min_width_after(index))
        } else {
            let at = items.len() - 1 - index;
            (&items[at], sequence.min_width_before(at))
        };
        let mut next = |captures: &mut Captures, position: usize| {
            self.sequence(
                sequence,
                index + 1,
                captures,
                position,
                direction,
                &mut *k,
                tail,
            )
        };
        self.node(
            item,
            captures,
            position,
            direction,
            &mut next,
            rest.saturating_add(tail),
        )
    }

    #[allow(clippy::too_many_arguments)]
    fn repeat(
        &self,
        repeat: &Repeat,
        min: u32,
        max: u32,
        captures: &mut Captures,
        position: usize,
        direction: i8,
        k: Cont,
        tail: u32,
    ) -> bool {
        if max == 0 {
            return k(captures, position);
        }
        let (from, to) = repeat.groups;
        if from == to {
            if let Some((body, width)) = fixed_width(&repeat.body, captures) {
                if width == 0 {
                    // Every repetition would match the empty string.
                    return k(captures, position);
                }
                return self.repeat_fixed(
                    body,
                    width,
                    repeat.greedy,
                    min,
                    max,
                    captures,
                    position,
                    direction,
                    k,
                );
            }
        }
        let saved: Vec<Option<(usize, usize)>> = if from == to {
            Vec::new()
        } else {
            captures[from..to].to_vec()
        };
        if min != 0 {
            return self.iterate(
                repeat, min, max, captures, position, direction, &saved, k, tail,
            );
        }
        if repeat.greedy {
            self.iterate(
                repeat, min, max, captures, position, direction, &saved, &mut *k, tail,
            ) || k(captures, position)
        } else {
            k(captures, position)
                || self.iterate(
                    repeat, min, max, captures, position, direction, &saved, k, tail,
                )
        }
    }

    /// One repetition of a quantified atom, with the captures inside it reset.
    #[allow(clippy::too_many_arguments)]
    fn iterate(
        &self,
        repeat: &Repeat,
        min: u32,
        max: u32,
        captures: &mut Captures,
        position: usize,
        direction: i8,
        saved: &Saved,
        k: Cont,
        tail: u32,
    ) -> bool {
        let (from, to) = repeat.groups;
        for slot in &mut captures[from..to] {
            *slot = None;
        }
        let mut again = |captures: &mut Captures, end: usize| {
            // An empty repetition past the lower bound would loop for ever.
            if min == 0 && end == position {
                return false;
            }
            let next_max = if max == UNBOUNDED { UNBOUNDED } else { max - 1 };
            self.repeat(
                repeat,
                min.saturating_sub(1),
                next_max,
                captures,
                end,
                direction,
                &mut *k,
                tail,
            )
        };
        // What the repetitions that are still due need, over the body itself.
        let due = repeat
            .body_min_width
            .saturating_mul(min.saturating_sub(1))
            .saturating_add(tail);
        if self.node(&repeat.body, captures, position, direction, &mut again, due) {
            return true;
        }
        captures[from..to].clone_from_slice(saved);
        false
    }

    /// A repetition of an atom of a known width without captures inside it: the
    /// repetitions can be counted instead of recursed over.
    #[allow(clippy::too_many_arguments)]
    fn repeat_fixed(
        &self,
        body: Fixed,
        width: usize,
        greedy: bool,
        min: u32,
        max: u32,
        captures: &mut Captures,
        position: usize,
        direction: i8,
        k: Cont,
    ) -> bool {
        let step = |position: usize| -> Option<usize> {
            match body {
                Fixed::Unit(unit) => {
                    let (found, next) = self.step(position, direction)?;
                    let same = if self.flags.ignore_case {
                        case::canonicalize(found) == case::canonicalize(unit)
                    } else {
                        found == unit
                    };
                    same.then_some(next)
                }
                Fixed::Class(class) => {
                    let (found, next) = self.step(position, direction)?;
                    self.in_class(class, found).then_some(next)
                }
                Fixed::Backref(start) => {
                    let next = if direction > 0 {
                        if position + width > self.input.len() {
                            return None;
                        }
                        position + width
                    } else {
                        if position < width {
                            return None;
                        }
                        position - width
                    };
                    self.same_text(next.min(position), start, width)
                        .then_some(next)
                }
            }
        };

        let mut at = position;
        let mut count = 0;
        while count < min {
            at = match step(at) {
                Some(next) => next,
                None => return false,
            };
            count += 1;
        }

        if !greedy {
            loop {
                if k(captures, at) {
                    return true;
                }
                if count == max {
                    return false;
                }
                at = match step(at) {
                    Some(next) => next,
                    None => return false,
                };
                count += 1;
            }
        }

        // Greedy: take as many repetitions as the input allows, then give them
        // back one at a time. Every repetition is as wide as the last, so where
        // each of them ends is a matter of counting.
        while count < max {
            at = match step(at) {
                Some(next) => next,
                None => break,
            };
            count += 1;
        }
        loop {
            let end = if direction > 0 {
                position + count as usize * width
            } else {
                position - count as usize * width
            };
            if k(captures, end) {
                return true;
            }
            if count == min {
                return false;
            }
            count -= 1;
        }
    }

    /// Whether the `width` code units at `at` are the ones at `start`.
    fn same_text(&self, at: usize, start: usize, width: usize) -> bool {
        (0..width).all(|offset| {
            let found = self.input[at + offset];
            let expected = self.input[start + offset];
            if self.flags.ignore_case {
                case::canonicalize(found) == case::canonicalize(expected)
            } else {
                found == expected
            }
        })
    }

    fn backref(
        &self,
        index: usize,
        captures: &mut Captures,
        position: usize,
        direction: i8,
        k: Cont,
    ) -> bool {
        let (start, end) = match captures.get(index).copied().flatten() {
            Some(span) => span,
            // A capture that took no part matches the empty string.
            None => return k(captures, position),
        };
        let length = end - start;
        let next = if direction > 0 {
            if position + length > self.input.len() {
                return false;
            }
            position + length
        } else {
            if position < length {
                return false;
            }
            position - length
        };
        if !self.same_text(next.min(position), start, length) {
            return false;
        }
        k(captures, next)
    }

    /// The code unit at `position` in the direction of the match, and the
    /// position after consuming it.
    fn step(&self, position: usize, direction: i8) -> Option<(u16, usize)> {
        if direction > 0 {
            if position >= self.input.len() {
                return None;
            }
            Some((self.input[position], position + 1))
        } else {
            if position == 0 {
                return None;
            }
            Some((self.input[position - 1], position - 1))
        }
    }

    fn in_class(&self, class: &Class, unit: u16) -> bool {
        let found = if self.flags.ignore_case {
            case::any_equivalent(unit, |candidate| class.contains(candidate))
        } else {
            class.contains(unit)
        };
        found != class.negated
    }
}

/// An atom whose width is the same at every repetition.
#[derive(Clone, Copy)]
enum Fixed<'a> {
    Unit(u16),
    Class(&'a Class),
    /// Where the text the back reference has to match again starts.
    Backref(usize),
}

fn fixed_width<'a>(node: &'a Node, captures: &Captures) -> Option<(Fixed<'a>, usize)> {
    match node {
        Node::Unit(unit) => Some((Fixed::Unit(*unit), 1)),
        Node::Class(class) => Some((Fixed::Class(class), 1)),
        Node::Backref(index) => match captures.get(*index).copied().flatten() {
            Some((start, end)) => Some((Fixed::Backref(start), end - start)),
            None => Some((Fixed::Backref(0), 0)),
        },
        _ => None,
    }
}

fn is_word_char(unit: u16) -> bool {
    matches!(unit, 0x30..=0x39 | 0x41..=0x5a | 0x5f | 0x61..=0x7a)
}

fn is_line_terminator(unit: u16) -> bool {
    matches!(unit, 0x0a | 0x0d | 0x2028 | 0x2029)
}
