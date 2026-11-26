//! The pattern grammar of JavaScript regular expressions without the `u` flag,
//! Annex B syntax included.

use crate::js::string::JsString;

/// A pattern that `new RegExp` would reject. The text is for diagnostics only:
/// the library turns a rejected pattern into one that never matches.
#[derive(Debug, PartialEq, Eq)]
pub struct SyntaxError(pub &'static str);

type Result<T> = std::result::Result<T, SyntaxError>;

/// `max` of a repetition that has no upper bound.
pub const UNBOUNDED: u32 = u32::MAX;

#[derive(Debug, Clone)]
pub enum Node {
    /// One term after another; an empty sequence matches the empty string.
    Seq(Sequence),
    Alt {
        items: Vec<Node>,
        /// The least width of the alternatives.
        min_width: u32,
    },
    /// One literal code unit.
    Unit(u16),
    Class(Class),
    Start,
    End,
    WordBoundary {
        negate: bool,
    },
    Group {
        index: usize,
        body: Box<Node>,
    },
    Look {
        behind: bool,
        negate: bool,
        body: Box<Node>,
    },
    Backref(usize),
    Repeat(Box<Repeat>),
}

/// How deeply groups may nest before the pattern is rejected, as a stand in for
/// the runtime's own limit on the recursion of its parser.
const MAX_DEPTH: usize = 1000;

#[derive(Debug, Clone)]
pub struct Repeat {
    pub min: u32,
    pub max: u32,
    pub greedy: bool,
    pub body: Node,
    /// The capture indices inside the repeated atom, reset at every repetition.
    pub groups: (usize, usize),
    /// The least width of one repetition, and of the whole repetition.
    pub body_min_width: u32,
    pub min_width: u32,
}

/// A sequence of terms, with the least width of its items summed up so that the
/// matcher can tell at once that what is left of the input is too short.
#[derive(Debug, Clone)]
pub struct Sequence {
    pub items: Vec<Node>,
    /// The prefix sums of the least widths of the items.
    sums: Vec<u32>,
}

impl Sequence {
    pub fn new(items: Vec<Node>) -> Sequence {
        let mut sums = Vec::with_capacity(items.len() + 1);
        let mut total = 0u32;
        sums.push(0);
        for item in &items {
            total = total.saturating_add(min_width(item));
            sums.push(total);
        }
        Sequence { items, sums }
    }

    pub fn min_width(&self) -> u32 {
        self.sums.last().copied().unwrap_or(0)
    }

    /// The least width of the items before `index`.
    pub fn min_width_before(&self, index: usize) -> u32 {
        self.sums.get(index).copied().unwrap_or(0)
    }

    /// The least width of the items after `index`.
    pub fn min_width_after(&self, index: usize) -> u32 {
        self.min_width() - self.sums.get(index + 1).copied().unwrap_or(0)
    }
}

/// The least number of code units a node can match. It is a lower bound: a back
/// reference and a lookaround count as nothing.
pub fn min_width(node: &Node) -> u32 {
    match node {
        Node::Seq(sequence) => sequence.min_width(),
        Node::Alt { min_width, .. } => *min_width,
        Node::Unit(_) | Node::Class(_) => 1,
        Node::Group { body, .. } => min_width(body),
        Node::Repeat(repeat) => repeat.min_width,
        Node::Start | Node::End | Node::WordBoundary { .. } | Node::Look { .. } => 0,
        Node::Backref(_) => 0,
    }
}

/// A set of code units: sorted, disjoint ranges, negated or not.
#[derive(Debug, Clone, Default)]
pub struct Class {
    pub negated: bool,
    pub ranges: Vec<(u16, u16)>,
}

impl Class {
    pub fn contains(&self, unit: u16) -> bool {
        self.ranges
            .binary_search_by(|&(low, high)| {
                if unit < low {
                    std::cmp::Ordering::Greater
                } else if unit > high {
                    std::cmp::Ordering::Less
                } else {
                    std::cmp::Ordering::Equal
                }
            })
            .is_ok()
    }
}

/// The flags of a regular expression.
#[derive(Debug, Clone, Copy, Default)]
pub struct Flags {
    pub has_indices: bool,
    pub global: bool,
    pub ignore_case: bool,
    pub multiline: bool,
    pub dot_all: bool,
    pub unicode: bool,
    pub unicode_sets: bool,
    pub sticky: bool,
}

/// Parses a flags string the way `new RegExp` does.
pub fn parse_flags(flags: &[u16]) -> Result<Flags> {
    let mut out = Flags::default();
    for &unit in flags {
        let seen = match unit {
            0x64 => &mut out.has_indices,
            0x67 => &mut out.global,
            0x69 => &mut out.ignore_case,
            0x6d => &mut out.multiline,
            0x73 => &mut out.dot_all,
            0x75 => &mut out.unicode,
            0x76 => &mut out.unicode_sets,
            0x79 => &mut out.sticky,
            _ => return Err(SyntaxError("Invalid flags")),
        };
        if *seen {
            return Err(SyntaxError("Duplicate flag"));
        }
        *seen = true;
    }
    if out.unicode && out.unicode_sets {
        return Err(SyntaxError("Invalid flags"));
    }
    Ok(out)
}

/// The result of parsing a pattern.
pub struct Pattern {
    pub root: Node,
    pub group_count: usize,
    pub group_names: Vec<(JsString, usize)>,
}

pub fn parse(source: &[u16], flags: Flags) -> Result<Pattern> {
    let (group_count, group_names) = scan_for_captures(source);
    for (index, (name, _)) in group_names.iter().enumerate() {
        if group_names[..index].iter().any(|(other, _)| other == name) {
            return Err(SyntaxError("Duplicate capture group name"));
        }
    }
    let mut parser = Parser {
        source,
        position: 0,
        flags,
        group_count,
        group_names,
        next_group: 1,
    };
    let root = parser.parse_disjunction(0)?;
    if parser.position < source.len() {
        // Only a `)` can stop the top level disjunction.
        return Err(SyntaxError("Unmatched ')'"));
    }
    Ok(Pattern {
        root,
        group_count: parser.group_count,
        group_names: parser.group_names,
    })
}

/// Counts the capture groups of a pattern and names the named ones before
/// parsing: the meaning of `\1` and of `\k` depends on both.
fn scan_for_captures(source: &[u16]) -> (usize, Vec<(JsString, usize)>) {
    let mut count = 0;
    let mut names = Vec::new();
    let mut in_class = false;
    let mut index = 0;
    while index < source.len() {
        match source[index] {
            0x5c => index += 1,
            0x5b => in_class = true,
            0x5d => in_class = false,
            0x28 if !in_class => {
                if source.get(index + 1) == Some(&0x3f) {
                    if source.get(index + 2) == Some(&0x3c)
                        && !matches!(source.get(index + 3), Some(0x3d) | Some(0x21))
                    {
                        count += 1;
                        let mut name = JsString::new();
                        let mut at = index + 3;
                        while let Some(&unit) = source.get(at) {
                            if unit == 0x3e {
                                break;
                            }
                            name.push(unit);
                            at += 1;
                        }
                        names.push((name, count));
                    }
                } else {
                    count += 1;
                }
            }
            _ => {}
        }
        index += 1;
    }
    (count, names)
}

struct Parser<'a> {
    source: &'a [u16],
    position: usize,
    flags: Flags,
    group_count: usize,
    group_names: Vec<(JsString, usize)>,
    next_group: usize,
}

/// What a class atom contributes: one code unit, or a whole set.
enum ClassAtom {
    Unit(u16),
    Set(Vec<(u16, u16)>),
}

impl<'a> Parser<'a> {
    fn at(&self, position: usize) -> Option<u16> {
        self.source.get(position).copied()
    }

    fn peek(&self) -> Option<u16> {
        self.at(self.position)
    }

    fn next(&self, offset: usize) -> Option<u16> {
        self.at(self.position + offset)
    }

    fn parse_disjunction(&mut self, depth: usize) -> Result<Node> {
        if depth > MAX_DEPTH {
            return Err(SyntaxError("Too deeply nested"));
        }
        let mut alternatives = vec![self.parse_alternative(depth)?];
        while self.peek() == Some(0x7c) {
            self.position += 1;
            alternatives.push(self.parse_alternative(depth)?);
        }
        if alternatives.len() == 1 {
            return Ok(alternatives
                .pop()
                .unwrap_or_else(|| Node::Seq(Sequence::new(Vec::new()))));
        }
        let min_width = alternatives.iter().map(min_width).min().unwrap_or(0);
        Ok(Node::Alt {
            items: alternatives,
            min_width,
        })
    }

    fn parse_alternative(&mut self, depth: usize) -> Result<Node> {
        let mut terms = Vec::new();
        loop {
            match self.peek() {
                None | Some(0x7c) | Some(0x29) => break,
                _ => terms.push(self.parse_term(depth)?),
            }
        }
        Ok(Node::Seq(Sequence::new(terms)))
    }

    fn parse_term(&mut self, depth: usize) -> Result<Node> {
        match self.peek() {
            Some(0x5e) => {
                self.position += 1;
                self.reject_quantifier()?;
                Ok(Node::Start)
            }
            Some(0x24) => {
                self.position += 1;
                self.reject_quantifier()?;
                Ok(Node::End)
            }
            Some(0x5c) if matches!(self.next(1), Some(0x62) | Some(0x42)) => {
                let negate = self.next(1) == Some(0x42);
                self.position += 2;
                self.reject_quantifier()?;
                Ok(Node::WordBoundary { negate })
            }
            Some(0x2a) | Some(0x2b) | Some(0x3f) => Err(SyntaxError("Nothing to repeat")),
            Some(0x7b) if self.quantifier_ahead() => Err(SyntaxError("Nothing to repeat")),
            Some(0x28) if self.next(1) == Some(0x3f) && self.is_lookaround() => {
                let behind = self.next(2) == Some(0x3c);
                let negate = if behind {
                    self.next(3) == Some(0x21)
                } else {
                    self.next(2) == Some(0x21)
                };
                self.position += if behind { 4 } else { 3 };
                let first_group = self.next_group;
                let body = self.parse_disjunction(depth + 1)?;
                self.expect_group_end()?;
                let node = Node::Look {
                    behind,
                    negate,
                    body: Box::new(body),
                };
                if behind {
                    self.reject_quantifier()?;
                    Ok(node)
                } else {
                    self.apply_quantifier(node, first_group)
                }
            }
            _ => {
                let first_group = self.next_group;
                let atom = self.parse_atom(depth)?;
                self.apply_quantifier(atom, first_group)
            }
        }
    }

    /// True when `(?` starts a lookahead or a lookbehind.
    fn is_lookaround(&self) -> bool {
        match self.next(2) {
            Some(0x3d) | Some(0x21) => true,
            Some(0x3c) => matches!(self.next(3), Some(0x3d) | Some(0x21)),
            _ => false,
        }
    }

    fn expect_group_end(&mut self) -> Result<()> {
        if self.peek() != Some(0x29) {
            return Err(SyntaxError("Unterminated group"));
        }
        self.position += 1;
        Ok(())
    }

    fn parse_atom(&mut self, depth: usize) -> Result<Node> {
        let unit = match self.peek() {
            None => return Err(SyntaxError("Unexpected end of pattern")),
            Some(unit) => unit,
        };
        match unit {
            0x2e => {
                self.position += 1;
                Ok(Node::Class(self.dot_class()))
            }
            0x5c => self.parse_atom_escape(),
            0x5b => self.parse_class(),
            0x28 => {
                self.position += 1;
                if self.peek() == Some(0x3f) {
                    match self.next(1) {
                        Some(0x3a) => {
                            self.position += 2;
                            let body = self.parse_disjunction(depth + 1)?;
                            self.expect_group_end()?;
                            Ok(body)
                        }
                        Some(0x3c) => {
                            self.position += 2;
                            self.parse_group_name()?;
                            let index = self.next_group;
                            self.next_group += 1;
                            let body = self.parse_disjunction(depth + 1)?;
                            self.expect_group_end()?;
                            Ok(Node::Group {
                                index,
                                body: Box::new(body),
                            })
                        }
                        _ => Err(SyntaxError("Invalid group")),
                    }
                } else {
                    let index = self.next_group;
                    self.next_group += 1;
                    let body = self.parse_disjunction(depth + 1)?;
                    self.expect_group_end()?;
                    Ok(Node::Group {
                        index,
                        body: Box::new(body),
                    })
                }
            }
            _ => {
                self.position += 1;
                Ok(Node::Unit(unit))
            }
        }
    }

    /// `.`: every code unit but the line terminators, unless the `s` flag is set.
    fn dot_class(&self) -> Class {
        Class {
            negated: true,
            ranges: if self.flags.dot_all {
                Vec::new()
            } else {
                vec![(0x0a, 0x0a), (0x0d, 0x0d), (0x2028, 0x2029)]
            },
        }
    }

    fn parse_group_name(&mut self) -> Result<JsString> {
        let mut name = JsString::new();
        loop {
            let unit = match self.peek() {
                None => return Err(SyntaxError("Invalid capture group name")),
                Some(unit) => unit,
            };
            if unit == 0x3e {
                self.position += 1;
                break;
            }
            let unit = if unit == 0x5c {
                if self.next(1) != Some(0x75) {
                    return Err(SyntaxError("Invalid capture group name"));
                }
                self.position += 2;
                match self.read_fixed_hex(4) {
                    Some(value) => value,
                    None => return Err(SyntaxError("Invalid capture group name")),
                }
            } else {
                self.position += 1;
                unit
            };
            let first = name.is_empty();
            if !is_identifier_unit(unit, first) {
                return Err(SyntaxError("Invalid capture group name"));
            }
            name.push(unit);
        }
        if name.is_empty() {
            return Err(SyntaxError("Invalid capture group name"));
        }
        Ok(name)
    }

    /// Reads exactly `count` hexadecimal digits, consuming them only if they are all there.
    fn read_fixed_hex(&mut self, count: usize) -> Option<u16> {
        let mut value = 0u16;
        for offset in 0..count {
            let digit = hex_value(self.next(offset)?)?;
            value = (value << 4) | digit;
        }
        self.position += count;
        Some(value)
    }

    fn parse_atom_escape(&mut self) -> Result<Node> {
        // The backslash is at `self.position`.
        let escape = match self.next(1) {
            None => return Err(SyntaxError("\\ at end of pattern")),
            Some(escape) => escape,
        };
        match escape {
            0x64 | 0x44 | 0x73 | 0x53 | 0x77 | 0x57 => {
                self.position += 2;
                Ok(Node::Class(Class {
                    negated: false,
                    ranges: builtin_class(escape),
                }))
            }
            0x31..=0x39 => {
                let start = self.position;
                self.position += 1;
                let mut value: u64 = 0;
                while let Some(digit) = self.peek().and_then(decimal_value) {
                    value = value * 10 + digit as u64;
                    if value > 0xffff {
                        break;
                    }
                    self.position += 1;
                }
                if value <= self.group_count as u64 && value <= 0xffff {
                    return Ok(Node::Backref(value as usize));
                }
                self.position = start + 1;
                if escape <= 0x37 {
                    Ok(Node::Unit(self.parse_octal()))
                } else {
                    self.position += 1;
                    Ok(Node::Unit(escape))
                }
            }
            0x30 => {
                self.position += 1;
                Ok(Node::Unit(self.parse_octal()))
            }
            0x6b if !self.group_names.is_empty() => {
                self.position += 2;
                if self.peek() != Some(0x3c) {
                    return Err(SyntaxError("Invalid named reference"));
                }
                self.position += 1;
                let name = self.parse_group_name()?;
                match self.group_names.iter().find(|(known, _)| *known == name) {
                    Some((_, index)) => Ok(Node::Backref(*index)),
                    None => Err(SyntaxError("Invalid named capture referenced")),
                }
            }
            _ => {
                self.position += 1;
                Ok(Node::Unit(self.parse_character_escape()))
            }
        }
    }

    /// A legacy octal escape: up to three digits with a value below 256.
    fn parse_octal(&mut self) -> u16 {
        let mut value = match self.peek().and_then(octal_value) {
            Some(value) => value,
            None => return 0,
        };
        self.position += 1;
        if let Some(digit) = self.peek().and_then(octal_value) {
            value = value * 8 + digit;
            self.position += 1;
            if value < 32 {
                if let Some(digit) = self.peek().and_then(octal_value) {
                    value = value * 8 + digit;
                    self.position += 1;
                }
            }
        }
        value
    }

    /// A character escape, with the backslash consumed and `self.position` on the
    /// escape character itself.
    fn parse_character_escape(&mut self) -> u16 {
        let escape = match self.peek() {
            None => return 0x5c,
            Some(escape) => escape,
        };
        self.position += 1;
        match escape {
            0x66 => 0x0c,
            0x6e => 0x0a,
            0x72 => 0x0d,
            0x74 => 0x09,
            0x76 => 0x0b,
            0x78 => match self.read_fixed_hex(2) {
                Some(value) => value,
                None => escape,
            },
            0x75 => match self.read_fixed_hex(4) {
                Some(value) => value,
                None => escape,
            },
            0x63 => match self.peek() {
                Some(letter) if is_control_letter(letter) => {
                    self.position += 1;
                    letter & 0x1f
                }
                // Not a control letter: the backslash itself is the literal, and
                // the `c` is read again as a character of the pattern.
                _ => {
                    self.position -= 1;
                    0x5c
                }
            },
            _ => escape,
        }
    }

    /// `[...]`
    fn parse_class(&mut self) -> Result<Node> {
        self.position += 1;
        let negated = self.peek() == Some(0x5e);
        if negated {
            self.position += 1;
        }
        let mut ranges: Vec<(u16, u16)> = Vec::new();
        loop {
            match self.peek() {
                None => return Err(SyntaxError("Unterminated character class")),
                Some(0x5d) => {
                    self.position += 1;
                    break;
                }
                _ => {}
            }
            let first = self.parse_class_atom()?;
            if self.peek() == Some(0x2d) && !matches!(self.next(1), None | Some(0x5d)) {
                self.position += 1;
                let second = self.parse_class_atom()?;
                match (first, second) {
                    (ClassAtom::Unit(low), ClassAtom::Unit(high)) => {
                        if low > high {
                            return Err(SyntaxError("Range out of order in character class"));
                        }
                        ranges.push((low, high));
                    }
                    // A class escape on either side: the dash is a literal.
                    (first, second) => {
                        push_atom(&mut ranges, first);
                        ranges.push((0x2d, 0x2d));
                        push_atom(&mut ranges, second);
                    }
                }
            } else {
                push_atom(&mut ranges, first);
            }
        }
        Ok(Node::Class(Class {
            negated,
            ranges: normalize(ranges),
        }))
    }

    fn parse_class_atom(&mut self) -> Result<ClassAtom> {
        let unit = match self.peek() {
            None => return Err(SyntaxError("Unterminated character class")),
            Some(unit) => unit,
        };
        if unit != 0x5c {
            self.position += 1;
            return Ok(ClassAtom::Unit(unit));
        }
        let escape = match self.next(1) {
            None => return Err(SyntaxError("\\ at end of pattern")),
            Some(escape) => escape,
        };
        match escape {
            0x64 | 0x44 | 0x73 | 0x53 | 0x77 | 0x57 => {
                self.position += 2;
                Ok(ClassAtom::Set(builtin_class(escape)))
            }
            0x62 => {
                self.position += 2;
                Ok(ClassAtom::Unit(0x08))
            }
            0x2d => {
                self.position += 2;
                Ok(ClassAtom::Unit(0x2d))
            }
            0x63 => {
                // In a class, `\c` also accepts a digit or an underscore.
                match self.next(2) {
                    Some(letter)
                        if is_control_letter(letter) || is_class_control_letter(letter) =>
                    {
                        self.position += 3;
                        Ok(ClassAtom::Unit(letter & 0x1f))
                    }
                    _ => {
                        self.position += 1;
                        Ok(ClassAtom::Unit(0x5c))
                    }
                }
            }
            0x30..=0x37 => {
                self.position += 1;
                Ok(ClassAtom::Unit(self.parse_octal()))
            }
            _ => {
                self.position += 1;
                Ok(ClassAtom::Unit(self.parse_character_escape()))
            }
        }
    }

    /// Consumes a quantifier if one follows, and wraps `atom` in it.
    fn apply_quantifier(&mut self, atom: Node, first_group: usize) -> Result<Node> {
        let (min, max, consumed) = match self.peek() {
            Some(0x2a) => (0, UNBOUNDED, 1),
            Some(0x2b) => (1, UNBOUNDED, 1),
            Some(0x3f) => (0, 1, 1),
            Some(0x7b) => match self.read_braced_quantifier() {
                Some((min, max, consumed)) => {
                    if max < min {
                        return Err(SyntaxError("numbers out of order in {} quantifier"));
                    }
                    (min, max, consumed)
                }
                None => return Ok(atom),
            },
            _ => return Ok(atom),
        };
        self.position += consumed;
        let greedy = if self.peek() == Some(0x3f) {
            self.position += 1;
            false
        } else {
            true
        };
        let body_min_width = min_width(&atom);
        Ok(Node::Repeat(Box::new(Repeat {
            min,
            max,
            greedy,
            body: atom,
            groups: (first_group, self.next_group),
            body_min_width,
            min_width: body_min_width.saturating_mul(min),
        })))
    }

    /// Fails when a quantifier follows something that cannot be repeated.
    fn reject_quantifier(&self) -> Result<()> {
        match self.peek() {
            Some(0x2a) | Some(0x2b) | Some(0x3f) => Err(SyntaxError("Nothing to repeat")),
            Some(0x7b) if self.quantifier_ahead() => Err(SyntaxError("Nothing to repeat")),
            _ => Ok(()),
        }
    }

    fn quantifier_ahead(&self) -> bool {
        self.read_braced_quantifier().is_some()
    }

    /// `{n}`, `{n,}` or `{n,m}`, and how many code units it spans.
    fn read_braced_quantifier(&self) -> Option<(u32, u32, usize)> {
        let mut offset = 1;
        let mut min: u64 = 0;
        let mut digits = 0;
        while let Some(digit) = self.next(offset).and_then(decimal_value) {
            min = (min * 10 + digit as u64).min(UNBOUNDED as u64);
            offset += 1;
            digits += 1;
        }
        if digits == 0 {
            return None;
        }
        let max = match self.next(offset) {
            Some(0x7d) => {
                offset += 1;
                min
            }
            Some(0x2c) => {
                offset += 1;
                let mut max: u64 = 0;
                let mut digits = 0;
                while let Some(digit) = self.next(offset).and_then(decimal_value) {
                    max = (max * 10 + digit as u64).min(UNBOUNDED as u64);
                    offset += 1;
                    digits += 1;
                }
                if self.next(offset) != Some(0x7d) {
                    return None;
                }
                offset += 1;
                if digits == 0 {
                    UNBOUNDED as u64
                } else {
                    max
                }
            }
            _ => return None,
        };
        Some((min as u32, max as u32, offset))
    }
}

fn push_atom(ranges: &mut Vec<(u16, u16)>, atom: ClassAtom) {
    match atom {
        ClassAtom::Unit(unit) => ranges.push((unit, unit)),
        ClassAtom::Set(set) => ranges.extend(set),
    }
}

/// Sorts and merges ranges so that membership is a binary search.
fn normalize(mut ranges: Vec<(u16, u16)>) -> Vec<(u16, u16)> {
    ranges.sort_unstable();
    let mut out: Vec<(u16, u16)> = Vec::with_capacity(ranges.len());
    for (low, high) in ranges {
        match out.last_mut() {
            Some(last) if low as u32 <= last.1 as u32 + 1 => {
                if high > last.1 {
                    last.1 = high;
                }
            }
            _ => out.push((low, high)),
        }
    }
    out
}

fn complement(ranges: &[(u16, u16)]) -> Vec<(u16, u16)> {
    let mut out = Vec::new();
    let mut next = 0u32;
    for &(low, high) in ranges {
        if (low as u32) > next {
            out.push((next as u16, low - 1));
        }
        next = high as u32 + 1;
    }
    if next <= 0xffff {
        out.push((next as u16, 0xffff));
    }
    out
}

/// The ranges of `\d`, `\D`, `\s`, `\S`, `\w` and `\W`.
fn builtin_class(escape: u16) -> Vec<(u16, u16)> {
    let digit = vec![(0x30, 0x39)];
    let word = vec![(0x30, 0x39), (0x41, 0x5a), (0x5f, 0x5f), (0x61, 0x7a)];
    let space = vec![
        (0x09, 0x0d),
        (0x20, 0x20),
        (0xa0, 0xa0),
        (0x1680, 0x1680),
        (0x2000, 0x200a),
        (0x2028, 0x2029),
        (0x202f, 0x202f),
        (0x205f, 0x205f),
        (0x3000, 0x3000),
        (0xfeff, 0xfeff),
    ];
    match escape {
        0x64 => digit,
        0x44 => complement(&digit),
        0x77 => word,
        0x57 => complement(&word),
        0x73 => space,
        _ => complement(&space),
    }
}

fn hex_value(unit: u16) -> Option<u16> {
    match unit {
        0x30..=0x39 => Some(unit - 0x30),
        0x41..=0x46 => Some(unit - 0x41 + 10),
        0x61..=0x66 => Some(unit - 0x61 + 10),
        _ => None,
    }
}

fn decimal_value(unit: u16) -> Option<u16> {
    match unit {
        0x30..=0x39 => Some(unit - 0x30),
        _ => None,
    }
}

fn octal_value(unit: u16) -> Option<u16> {
    match unit {
        0x30..=0x37 => Some(unit - 0x30),
        _ => None,
    }
}

fn is_control_letter(unit: u16) -> bool {
    matches!(unit, 0x41..=0x5a | 0x61..=0x7a)
}

fn is_class_control_letter(unit: u16) -> bool {
    matches!(unit, 0x30..=0x39 | 0x5f)
}

/// The identifier code units a capture group name may hold.
fn is_identifier_unit(unit: u16, first: bool) -> bool {
    if matches!(unit, 0x24 | 0x5f) {
        return true;
    }
    match char::from_u32(unit as u32) {
        Some(ch) if first => ch.is_alphabetic(),
        Some(ch) => ch.is_alphanumeric() || matches!(unit, 0x200c | 0x200d),
        None => true,
    }
}
