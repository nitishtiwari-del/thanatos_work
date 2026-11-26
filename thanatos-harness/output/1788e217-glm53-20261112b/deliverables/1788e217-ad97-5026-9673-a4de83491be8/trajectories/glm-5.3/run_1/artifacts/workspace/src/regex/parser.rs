// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Parser for the regular expression dialect of the JavaScript runtime in
//! non-unicode mode (ECMAScript plus its Annex B syntax).

use super::tables::{
    canonicalize, compact_set, is_digit, is_id_continue, is_id_start, is_space, is_word,
};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub struct Flags {
    pub ignore_case: bool,
    pub multiline: bool,
    pub dot_all: bool,
    pub global: bool,
    pub sticky: bool,
    pub has_indices: bool,
}

impl Flags {
    pub fn parse(flags: &str) -> Result<Flags, ParseError> {
        let mut out = Flags::default();
        let mut seen = [false; 8];
        for c in flags.chars() {
            let idx = match c {
                'd' => 0,
                'g' => 1,
                'i' => 2,
                'm' => 3,
                's' => 4,
                'u' => 5,
                'v' => 6,
                'y' => 7,
                _ => return Err(ParseError),
            };
            if seen[idx] {
                return Err(ParseError);
            }
            seen[idx] = true;
        }
        if seen[5] && seen[6] {
            return Err(ParseError);
        }
        out.ignore_case = seen[2];
        out.multiline = seen[3];
        out.dot_all = seen[4];
        out.global = seen[1];
        out.sticky = seen[7];
        out.has_indices = seen[0];
        Ok(out)
    }
}

/// A parsed pattern.
#[derive(Debug, Clone)]
pub struct Pattern {
    /// The alternatives of the top-level disjunction.
    pub alts: Vec<Vec<Term>>,
    pub n_groups: usize,
    /// Named groups in declaration order: (name, group number).
    pub names: Vec<(String, usize)>,
    pub flags: Flags,
}

#[derive(Debug, Clone)]
pub struct Term {
    pub kind: TermKind,
    /// The captures created inside this term, which a quantifier clears at the
    /// start of every iteration: (first group, last group).
    pub clear: Option<(usize, usize)>,
    /// The group number when this term is itself a capture group.
    pub group: Option<usize>,
}

#[derive(Debug, Clone)]
pub enum TermKind {
    /// A literal code unit, already canonicalised when `ignore_case` is set.
    Char(u16),
    /// A character class: code unit ranges, already canonicalised and
    /// complemented when `ignore_case` is set or the class is negated.
    Class(Vec<(u16, u16)>),
    Start,
    End,
    WordBoundary,
    NotWordBoundary,
    Look {
        negated: bool,
        behind: bool,
        body: Box<Vec<Vec<Term>>>,
    },
    Group {
        index: Option<usize>,
        name: Option<String>,
        body: Box<Vec<Vec<Term>>>,
    },
    Backref(usize),
    BackrefName(String),
    Repeat {
        body: Box<Term>,
        min: u32,
        max: Option<u32>,
        greedy: bool,
    },
}

pub struct ParseError;

type PResult<T> = Result<T, ParseError>;

struct Parser<'a> {
    src: &'a [u16],
    pos: usize,
    flags: Flags,
    n_groups: usize,
    names: Vec<(String, usize)>,
    depth: usize,
    ignore_case: bool,
    named_groups: bool,
}

/// A crash guard, not a behavioural limit: the runtime's regular expression
/// parser is iterative and accepts nesting of any depth, and the library's
/// `maxLength` option bounds the patterns it parses by length, not nesting, so
/// no pattern the library accepts can nest more than half its length deep.
/// The command runs on a thread with a stack large enough for this depth.
const MAX_DEPTH: usize = 250_000;
/// The runtime's limit on capture groups.
const MAX_GROUPS: usize = 1 << 16;

/// Parses `source`. The capture groups are counted first so that decimal
/// escapes can be resolved against the total, exactly as the runtime resolves
/// them, and so that `\k<name>` can fall back to a literal when the pattern
/// declares no named group at all.
pub fn parse_pattern(src: &[u16], flags: Flags) -> Result<Pattern, ParseError> {
    let total_groups = count_groups(src);
    let has_named = has_named_groups(src);
    let mut p = Parser {
        src,
        pos: 0,
        flags,
        n_groups: 0,
        names: Vec::new(),
        depth: 0,
        ignore_case: flags.ignore_case,
        named_groups: has_named,
    };
    let alts = p.parse_disjunction(total_groups)?;
    if p.pos != src.len() {
        return Err(ParseError);
    }
    let names = p.names;
    Ok(Pattern {
        alts,
        n_groups: total_groups,
        names,
        flags,
    })
}

/// Whether the pattern declares any named capture group.
fn has_named_groups(src: &[u16]) -> bool {
    let mut i = 0;
    let mut in_class = false;
    while i < src.len() {
        let c = src[i];
        if in_class {
            if c == 0x5C && i + 1 < src.len() {
                i += 2;
                continue;
            }
            if c == 0x5D {
                in_class = false;
            }
            i += 1;
            continue;
        }
        match c {
            0x5C => i += 2,
            0x5B => {
                in_class = true;
                i += 1;
            }
            0x28 => {
                // "(?<"
                if src.get(i + 1) == Some(&0x3F) && src.get(i + 2) == Some(&0x3C) {
                    let next = src.get(i + 3).copied().unwrap_or(0);
                    if next != 0x3D && next != 0x21 {
                        return true;
                    }
                }
                i += 1;
            }
            _ => i += 1,
        }
    }
    false
}

/// Counts the capturing groups of a pattern, for resolving `\1` and friends.
fn count_groups(src: &[u16]) -> usize {
    let mut n = 0;
    let mut i = 0;
    let mut in_class = false;
    while i < src.len() {
        let c = src[i];
        if in_class {
            if c == 0x5C && i + 1 < src.len() {
                i += 2;
                continue;
            }
            if c == 0x5D {
                // ']'
                in_class = false;
            }
            i += 1;
            continue;
        }
        match c {
            0x5C => {
                i += 2;
            }
            0x5B => {
                in_class = true;
                i += 1;
            }
            0x28 => {
                // '('
                if src.get(i + 1) == Some(&0x3F) {
                    match src.get(i + 2) {
                        Some(0x3A) | Some(0x3D) | Some(0x21) => i += 3,
                        Some(0x3C) => {
                            // "(?<"
                            match src.get(i + 3) {
                                Some(0x3D) | Some(0x21) => i += 4,
                                _ => {
                                    n += 1;
                                    i += 2;
                                }
                            }
                        }
                        _ => i += 2,
                    }
                } else {
                    n += 1;
                    i += 1;
                }
            }
            _ => i += 1,
        }
    }
    n
}

impl<'a> Parser<'a> {
    fn peek(&self, off: usize) -> Option<u16> {
        self.src.get(self.pos + off).copied()
    }

    fn bump(&mut self) -> Option<u16> {
        let c = self.peek(0);
        if c.is_some() {
            self.pos += 1;
        }
        c
    }

    /// Steps back over one unit.
    fn bump_back(&mut self) {
        self.pos = self.pos.saturating_sub(1);
    }

    fn fold(&self, c: u16) -> u16 {
        if self.ignore_case {
            canonicalize(c)
        } else {
            c
        }
    }

    fn parse_disjunction(&mut self, total_groups: usize) -> PResult<Vec<Vec<Term>>> {
        self.depth += 1;
        if self.depth > MAX_DEPTH {
            return Err(ParseError);
        }
        let result = (|| {
            let mut alts: Vec<Vec<Term>> = Vec::new();
            loop {
                let seq = self.parse_alternative(total_groups)?;
                alts.push(seq);
                if self.peek(0) == Some(0x7C) {
                    // '|'
                    self.bump();
                    continue;
                }
                break;
            }
            Ok(alts)
        })();
        self.depth -= 1;
        result
    }

    fn parse_alternative(&mut self, total_groups: usize) -> PResult<Vec<Term>> {
        let mut terms: Vec<Term> = Vec::new();
        loop {
            match self.peek(0) {
                None | Some(0x7C) | Some(0x29) => break,
                _ => {}
            }
            let groups_before = self.n_groups;
            let mut term = self.parse_term(total_groups)?;
            let quantifiable = !matches!(
                term.kind,
                TermKind::Start
                    | TermKind::End
                    | TermKind::WordBoundary
                    | TermKind::NotWordBoundary
            ) && !matches!(term.kind, TermKind::Look { behind: true, .. });
            if let Some(group) = term.group {
                // The term is itself a capture group: a quantifier clears only
                // the groups nested inside it, never a group that encloses it.
                if self.n_groups > group {
                    term.clear = Some((group + 1, self.n_groups));
                }
            } else if self.n_groups > groups_before {
                // The groups this term opened, never a group that encloses it:
                // the enclosing group's captures survive the loop.
                term.clear = Some((groups_before + 1, self.n_groups));
            }
            if let Some((min, max, greedy)) = self.parse_quantifier()? {
                if !quantifiable {
                    return Err(ParseError);
                }
                term = Term {
                    kind: TermKind::Repeat {
                        body: Box::new(term),
                        min,
                        max,
                        greedy,
                    },
                    clear: None,
                    group: None,
                };
                // A second quantifier has nothing to repeat.
                if self.parse_quantifier()?.is_some() {
                    return Err(ParseError);
                }
            }
            terms.push(term);
        }
        Ok(terms)
    }

    /// `{n}`, `{n,}`, `{n,m}` with the Annex B fallback to a literal `{`.
    fn parse_quantifier(&mut self) -> PResult<Option<(u32, Option<u32>, bool)>> {
        let (min, max, len) = match self.peek(0) {
            Some(0x2A) => (0u32, None, 1usize),    // '*'
            Some(0x2B) => (1u32, None, 1usize),    // '+'
            Some(0x3F) => (0u32, Some(1), 1usize), // '?'
            Some(0x7B) => {
                // '{'
                match self.parse_braced_quantifier()? {
                    None => return Ok(None),
                    Some(v) => v,
                }
            }
            _ => return Ok(None),
        };
        self.pos += len;
        let greedy = if self.peek(0) == Some(0x3F) {
            // '?'
            self.bump();
            false
        } else {
            true
        };
        Ok(Some((min, max, greedy)))
    }

    fn parse_braced_quantifier(&mut self) -> PResult<Option<(u32, Option<u32>, usize)>> {
        // self.peek(0) == '{'; digits start at self.pos + 1.
        let base = self.pos;
        let mut end = base + 1;
        while matches!(self.peek(end - base), Some(d) if (0x30..=0x39).contains(&d)) {
            end += 1;
        }
        if end == base + 1 {
            return Ok(None);
        }
        let min = self.number(base + 1, end)?;
        let (max, total) = match self.peek(end - base) {
            Some(0x7D) => (Some(min), end + 1 - base), // '}'
            Some(0x2C) => {
                // ','
                let max_start = end + 1;
                let mut after = max_start;
                while matches!(self.peek(after - base), Some(d) if (0x30..=0x39).contains(&d)) {
                    after += 1;
                }
                if self.peek(after - base) != Some(0x7D) {
                    return Ok(None);
                }
                if after == max_start {
                    (None, after + 1 - base)
                } else {
                    let m = self.number(max_start, after)?;
                    if m < min {
                        return Err(ParseError);
                    }
                    (Some(m), after + 1 - base)
                }
            }
            _ => return Ok(None),
        };
        Ok(Some((min, max, total)))
    }

    /// The value of the decimal digits from `start` to `end`; numbers above the
    /// runtime's limit make the quantifier a literal `{`.
    fn number(&self, start: usize, end: usize) -> PResult<u32> {
        let mut v: u64 = 0;
        for i in start..end {
            v = v
                .saturating_mul(10)
                .saturating_add((self.src[i] - 0x30) as u64);
            if v > u32::MAX as u64 {
                return Err(ParseError);
            }
        }
        Ok(v as u32)
    }

    fn parse_term(&mut self, total_groups: usize) -> PResult<Term> {
        let c = match self.peek(0) {
            Some(c) => c,
            None => return Err(ParseError),
        };
        let simple = |kind: TermKind| Term {
            kind,
            clear: None,
            group: None,
        };
        match c {
            0x5E => {
                // '^'
                self.bump();
                Ok(simple(TermKind::Start))
            }
            0x24 => {
                // '$'
                self.bump();
                Ok(simple(TermKind::End))
            }
            0x2E => {
                // '.'
                self.bump();
                Ok(simple(TermKind::Class(self.dot_ranges())))
            }
            0x28 => {
                // '('
                self.bump();
                self.parse_group(total_groups)
            }
            0x5B => {
                // '['
                self.bump();
                let ranges = self.parse_class()?;
                Ok(simple(TermKind::Class(ranges)))
            }
            0x5C => {
                // '\\'
                self.bump();
                self.parse_escape(total_groups)
            }
            0x29 | 0x2A | 0x2B | 0x3F => Err(ParseError),
            0x7B => {
                // '{': a valid quantifier with nothing before it is an error.
                let save = self.pos;
                if self.parse_braced_quantifier()?.is_some() {
                    return Err(ParseError);
                }
                self.pos = save;
                self.bump();
                Ok(simple(TermKind::Char(self.fold(c))))
            }
            _ => {
                self.bump();
                Ok(simple(TermKind::Char(self.fold(c))))
            }
        }
    }

    fn dot_ranges(&self) -> Vec<(u16, u16)> {
        if self.flags.dot_all {
            return vec![(0u16, 0xFFFFu16)];
        }
        let mut set = vec![true; 0x10000];
        for c in [0x0Au16, 0x0D, 0x2028, 0x2029] {
            set[c as usize] = false;
        }
        compact_set(&set)
    }

    fn parse_group(&mut self, total_groups: usize) -> PResult<Term> {
        if self.peek(0) == Some(0x3F) {
            // '?'
            self.bump();
            match self.peek(0) {
                Some(0x3A) => {
                    // ':'
                    self.bump();
                    let body = self.parse_disjunction(total_groups)?;
                    self.expect_close()?;
                    Ok(Term {
                        kind: TermKind::Group {
                            index: None,
                            name: None,
                            body: Box::new(body),
                        },
                        clear: None,
                        group: None,
                    })
                }
                Some(0x3D) | Some(0x21) => {
                    // '=' or '!'
                    let negated = self.peek(0) == Some(0x21);
                    self.bump();
                    let body = self.parse_disjunction(total_groups)?;
                    self.expect_close()?;
                    Ok(Term {
                        kind: TermKind::Look {
                            negated,
                            behind: false,
                            body: Box::new(body),
                        },
                        clear: None,
                        group: None,
                    })
                }
                Some(0x3C) => {
                    // '<'
                    match self.peek(1) {
                        Some(0x3D) | Some(0x21) => {
                            let negated = self.peek(1) == Some(0x21);
                            self.bump();
                            self.bump();
                            let body = self.parse_disjunction(total_groups)?;
                            self.expect_close()?;
                            Ok(Term {
                                kind: TermKind::Look {
                                    negated,
                                    behind: true,
                                    body: Box::new(body),
                                },
                                clear: None,
                                group: None,
                            })
                        }
                        _ => {
                            self.bump();
                            let name = self.parse_group_name()?;
                            self.open_group()?;
                            let index = self.n_groups;
                            if self.names.iter().any(|(n, _)| *n == name) {
                                return Err(ParseError);
                            }
                            self.names.push((name.clone(), index));
                            let body = self.parse_disjunction(total_groups)?;
                            self.expect_close()?;
                            Ok(Term {
                                kind: TermKind::Group {
                                    index: Some(index),
                                    name: Some(name),
                                    body: Box::new(body),
                                },
                                clear: None,
                                group: Some(index),
                            })
                        }
                    }
                }
                _ => Err(ParseError),
            }
        } else {
            self.open_group()?;
            let index = self.n_groups;
            let body = self.parse_disjunction(total_groups)?;
            self.expect_close()?;
            Ok(Term {
                kind: TermKind::Group {
                    index: Some(index),
                    name: None,
                    body: Box::new(body),
                },
                clear: None,
                group: Some(index),
            })
        }
    }

    fn open_group(&mut self) -> PResult<()> {
        if self.n_groups >= MAX_GROUPS {
            return Err(ParseError);
        }
        self.n_groups += 1;
        Ok(())
    }

    fn expect_close(&mut self) -> PResult<()> {
        if self.peek(0) != Some(0x29) {
            // ')'
            return Err(ParseError);
        }
        self.bump();
        Ok(())
    }

    fn parse_group_name(&mut self) -> PResult<String> {
        let mut name = String::new();
        let first = match self.parse_name_unit(true) {
            Some(unit) => unit,
            None => return Err(ParseError),
        };
        name.push(first);
        while self.peek(0).is_some() {
            let before = self.pos;
            match self.parse_name_unit(false) {
                Some(unit) => name.push(unit),
                None => {
                    self.pos = before;
                    break;
                }
            }
        }
        if self.peek(0) != Some(0x3E) {
            // '>'
            return Err(ParseError);
        }
        self.bump();
        Ok(name)
    }

    /// One character of a group name: an identifier character, or a `\u`
    /// escape that the grammar reads as the character it names. `None` ends
    /// the name. The first character must be one that can start a name.
    fn parse_name_unit(&mut self, first: bool) -> Option<char> {
        match self.peek(0) {
            Some(0x5C) => {
                // '\\'
                self.bump();
                if self.peek(0) == Some(0x75) {
                    // 'u'
                    self.bump();
                    let hex = self.take_hex_units()?;
                    let c = char::from_u32(hex)?;
                    self.is_name_char(c, first).then_some(c)
                } else {
                    self.bump_back();
                    None
                }
            }
            Some(c) if self.is_name_unit(c, first) => {
                self.bump();
                char::from_u32(c as u32)
            }
            _ => None,
        }
    }

    fn is_name_unit(&self, c: u16, first: bool) -> bool {
        if first {
            is_id_start(c)
        } else {
            is_id_start(c) || is_id_continue(c)
        }
    }

    fn is_name_char(&self, c: char, first: bool) -> bool {
        let start = c == '$' || c == '_' || c.is_alphabetic();
        if first {
            start
        } else {
            start || c.is_alphanumeric() || c == '\u{200C}' || c == '\u{200D}'
        }
    }

    /// The `\uXXXX` or `\u{XXXX}` escape of a group name.
    fn take_hex_units(&mut self) -> Option<u32> {
        let mut value = 0u32;
        if self.peek(0) == Some(0x7B) {
            // '{'
            self.bump();
            loop {
                let c = self.peek(0)?;
                let digit = hex_digit(c)?;
                self.bump();
                value = value * 16 + digit as u32;
                if self.peek(0) == Some(0x7D) {
                    // '}'
                    self.bump();
                    return Some(value);
                }
            }
        }
        for _ in 0..4 {
            let c = self.peek(0)?;
            let digit = hex_digit(c)?;
            self.bump();
            value = value * 16 + digit as u32;
        }
        Some(value)
    }

    fn parse_escape(&mut self, total_groups: usize) -> PResult<Term> {
        let c = match self.peek(0) {
            Some(c) => c,
            None => return Err(ParseError),
        };
        let simple = |kind: TermKind| Term {
            kind,
            clear: None,
            group: None,
        };
        match c {
            0x62 => {
                // 'b'
                self.bump();
                Ok(simple(TermKind::WordBoundary))
            }
            0x42 => {
                // 'B'
                self.bump();
                Ok(simple(TermKind::NotWordBoundary))
            }
            0x63 => {
                // 'c'
                if matches!(self.peek(1), Some(l) if (0x41..=0x5A).contains(&l) || (0x61..=0x7A).contains(&l))
                {
                    self.bump();
                    let letter = self.bump().unwrap();
                    Ok(simple(TermKind::Char(self.fold(letter & 0x1F))))
                } else {
                    // Annex B: the backslash matches a literal backslash and
                    // the 'c' is parsed again as an ordinary character.
                    Ok(simple(TermKind::Char(0x5C)))
                }
            }
            0x64 | 0x44 | 0x73 | 0x53 | 0x77 | 0x57 => {
                self.bump();
                Ok(simple(TermKind::Class(class_ranges(c))))
            }
            0x6B => {
                // 'k'
                self.bump();
                if self.peek(0) == Some(0x3C) && self.named_groups {
                    // '<'
                    self.bump();
                    let name = self.parse_group_name()?;
                    Ok(simple(TermKind::BackrefName(name)))
                } else {
                    Ok(simple(TermKind::Char(self.fold(0x6B))))
                }
            }
            0x66 => self.literal_escape(0x0C),
            0x6E => self.literal_escape(0x0A),
            0x72 => self.literal_escape(0x0D),
            0x74 => self.literal_escape(0x09),
            0x76 => self.literal_escape(0x0B),
            0x78 => {
                // 'x'
                self.bump();
                match self.hex_escape(2) {
                    Some(unit) => Ok(simple(TermKind::Char(self.fold(unit)))),
                    None => Ok(simple(TermKind::Char(self.fold(0x78)))),
                }
            }
            0x75 => {
                // 'u'
                self.bump();
                match self.unicode_escape() {
                    Some(unit) => Ok(simple(TermKind::Char(self.fold(unit)))),
                    None => Ok(simple(TermKind::Char(self.fold(0x75)))),
                }
            }
            0x30..=0x39 => {
                // A decimal escape: backreference, legacy octal, or literal.
                let unit = self.parse_decimal_escape(total_groups, false)?;
                match unit {
                    Decimal::Backref(index) => Ok(simple(TermKind::Backref(index))),
                    Decimal::Literal(unit) => Ok(simple(TermKind::Char(self.fold(unit)))),
                }
            }
            _ => {
                self.bump();
                Ok(simple(TermKind::Char(self.fold(c))))
            }
        }
    }

    fn literal_escape(&mut self, unit: u16) -> PResult<Term> {
        self.bump();
        Ok(Term {
            kind: TermKind::Char(unit),
            clear: None,
            group: None,
        })
    }

    fn hex_escape(&mut self, n: usize) -> Option<u16> {
        let start = self.pos;
        let mut value: u16 = 0;
        for _ in 0..n {
            match self.peek(0).and_then(hex_digit) {
                Some(d) => {
                    value = value.wrapping_mul(16).wrapping_add(d);
                    self.bump();
                }
                None => {
                    self.pos = start;
                    return None;
                }
            }
        }
        Some(value)
    }

    /// `\uHHHH` (non-unicode mode; `\u{` is not an escape).
    fn unicode_escape(&mut self) -> Option<u16> {
        if self.peek(0) == Some(0x7B) {
            // '{'
            return None;
        }
        self.hex_escape(4)
    }

    fn parse_decimal_escape(&mut self, total_groups: usize, in_class: bool) -> PResult<Decimal> {
        let start = self.pos;
        let mut end = start;
        while matches!(self.peek(end - start), Some(d) if (0x30..=0x39).contains(&d)) {
            end += 1;
        }
        let mut value: u64 = 0;
        for i in start..end {
            value = value * 10 + (self.src[i] - 0x30) as u64;
        }
        // A backreference names a capture group; a leading zero never does.
        if !in_class && self.src[start] != 0x30 && value <= total_groups as u64 {
            self.pos = end;
            return Ok(Decimal::Backref(value as usize));
        }
        self.octal_escape(start)
    }

    /// The legacy octal escape at `start`, or a literal `8`/`9`.
    fn octal_escape(&mut self, start: usize) -> PResult<Decimal> {
        let digits: Vec<u16> = {
            let mut v = Vec::new();
            let mut i = start;
            while let Some(d) = self.src.get(i).copied() {
                if (0x30..=0x37).contains(&d) {
                    v.push(d - 0x30);
                    i += 1;
                } else {
                    break;
                }
            }
            v
        };
        if digits.is_empty() {
            // '\8' and '\9' without a matching group are literal digits.
            if self.src.get(start) == Some(&0x38) || self.src.get(start) == Some(&0x39) {
                self.pos = start + 1;
                return Ok(Decimal::Literal(self.src[start]));
            }
            return Err(ParseError);
        }
        let (value, len) = if digits.len() >= 3 && digits[0] <= 3 {
            (digits[0] * 64 + digits[1] * 8 + digits[2], 3)
        } else if digits.len() >= 2 {
            (digits[0] * 8 + digits[1], 2)
        } else {
            (digits[0], 1)
        };
        self.pos = start + len;
        Ok(Decimal::Literal(value))
    }

    /// Parses a character class body; `self.pos` is just after `[`.
    fn parse_class(&mut self) -> PResult<Vec<(u16, u16)>> {
        let negated = if self.peek(0) == Some(0x5E) {
            // '^'
            self.bump();
            true
        } else {
            false
        };
        let mut members: Vec<(u16, u16)> = Vec::new();
        loop {
            if self.peek(0) == Some(0x5D) {
                // ']' closes the class; `[]` is the empty class.
                self.bump();
                break;
            }
            if self.peek(0).is_none() {
                return Err(ParseError);
            }
            let atom = self.parse_class_atom()?;
            // A range: only between two single code units, and only when the
            // '-' is not last (a trailing '-' stays a literal member).
            let range_possible =
                self.peek(0) == Some(0x2D) && self.peek(1).is_some() && self.peek(1) != Some(0x5D);
            if range_possible {
                if let ClassAtom::Unit(a) = atom {
                    self.bump();
                    let next = self.parse_class_atom()?;
                    match next {
                        ClassAtom::Unit(b) => {
                            if b < a {
                                return Err(ParseError);
                            }
                            if self.ignore_case {
                                for c in a..=b {
                                    members.push((canonicalize(c), canonicalize(c)));
                                }
                            } else {
                                members.push((a, b));
                            }
                            continue;
                        }
                        ClassAtom::Ranges(ranges) => {
                            // The endpoint is a class escape: the dash is a
                            // literal member and the escape stays a member.
                            self.push_unit_member(&mut members, a);
                            self.push_unit_member(&mut members, 0x2D);
                            self.push_ranges_member(&mut members, ranges);
                            continue;
                        }
                    }
                }
            }
            match atom {
                ClassAtom::Unit(u) => self.push_unit_member(&mut members, u),
                ClassAtom::Ranges(ranges) => self.push_ranges_member(&mut members, ranges),
            }
        }
        let mut ranges = super::tables::expand_ranges(&members, false);
        if negated {
            ranges = super::tables::complement_ranges(&ranges);
        }
        Ok(ranges)
    }

    /// Adds a single code unit as a class member, canonicalised with the
    /// `ignore_case` flag.
    fn push_unit_member(&self, members: &mut Vec<(u16, u16)>, unit: u16) {
        if self.ignore_case {
            let c = canonicalize(unit);
            members.push((c, c));
        } else {
            members.push((unit, unit));
        }
    }

    /// Adds class escape ranges as members.
    fn push_ranges_member(&self, members: &mut Vec<(u16, u16)>, mut ranges: Vec<(u16, u16)>) {
        if self.ignore_case {
            ranges = super::tables::expand_ranges(&ranges, true);
        }
        members.append(&mut ranges);
    }

    fn parse_class_atom(&mut self) -> PResult<ClassAtom> {
        let c = match self.peek(0) {
            Some(c) => c,
            None => return Err(ParseError),
        };
        if c != 0x5C {
            self.bump();
            return Ok(ClassAtom::Unit(c));
        }
        // '\\'
        self.bump();
        let esc = match self.peek(0) {
            Some(e) => e,
            None => return Err(ParseError),
        };
        match esc {
            0x62 => {
                // 'b': backspace inside a class
                self.bump();
                Ok(ClassAtom::Unit(0x08))
            }
            0x64 | 0x44 | 0x73 | 0x53 | 0x77 | 0x57 => {
                self.bump();
                Ok(ClassAtom::Ranges(class_ranges(esc)))
            }
            0x63 => {
                // 'c'
                if matches!(self.peek(1), Some(l) if is_word(l)) {
                    self.bump();
                    let letter = self.bump().unwrap();
                    Ok(ClassAtom::Unit(letter & 0x1F))
                } else {
                    // Annex B: a literal backslash member; the 'c' is parsed
                    // again as an ordinary member.
                    Ok(ClassAtom::Unit(0x5C))
                }
            }
            0x66 => {
                self.bump();
                Ok(ClassAtom::Unit(0x0C))
            }
            0x6E => {
                self.bump();
                Ok(ClassAtom::Unit(0x0A))
            }
            0x72 => {
                self.bump();
                Ok(ClassAtom::Unit(0x0D))
            }
            0x74 => {
                self.bump();
                Ok(ClassAtom::Unit(0x09))
            }
            0x76 => {
                self.bump();
                Ok(ClassAtom::Unit(0x0B))
            }
            0x30..=0x39 => {
                let unit = self.parse_decimal_escape(0, true)?;
                match unit {
                    Decimal::Literal(u) => Ok(ClassAtom::Unit(u)),
                    Decimal::Backref(_) => Err(ParseError),
                }
            }
            0x78 => {
                // 'x'
                self.bump();
                match self.hex_escape(2) {
                    Some(unit) => Ok(ClassAtom::Unit(unit)),
                    None => Ok(ClassAtom::Unit(0x78)),
                }
            }
            0x75 => {
                // 'u'
                self.bump();
                match self.unicode_escape() {
                    Some(unit) => Ok(ClassAtom::Unit(unit)),
                    None => Ok(ClassAtom::Unit(0x75)),
                }
            }
            _ => {
                self.bump();
                Ok(ClassAtom::Unit(esc))
            }
        }
    }
}

enum Decimal {
    Backref(usize),
    Literal(u16),
}

enum ClassAtom {
    Unit(u16),
    Ranges(Vec<(u16, u16)>),
}

fn hex_digit(u: u16) -> Option<u16> {
    match u {
        0x30..=0x39 => Some(u - 0x30),
        0x41..=0x46 => Some(u - 0x41 + 10),
        0x61..=0x66 => Some(u - 0x61 + 10),
        _ => None,
    }
}

/// The code unit ranges of `\d`, `\D`, `\s`, `\S`, `\w` and `\W`.
fn class_ranges(c: u16) -> Vec<(u16, u16)> {
    let mut set = vec![false; 0x10000];
    let negate = matches!(c, 0x44 | 0x53 | 0x57);
    for u in 0u16..=0xFFFF {
        let inside = match c {
            0x64 | 0x44 => is_digit(u), // \d \D
            0x73 | 0x53 => is_space(u), // \s \S
            0x77 | 0x57 => is_word(u),  // \w \W
            _ => false,
        };
        set[u as usize] = inside != negate;
    }
    compact_set(&set)
}
