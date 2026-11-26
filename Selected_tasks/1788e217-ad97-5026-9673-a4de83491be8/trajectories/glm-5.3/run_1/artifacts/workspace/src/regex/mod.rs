// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! A backtracking regular expression engine with the semantics of the
//! JavaScript runtime without the `u` and `v` flags: UTF-16 code units,
//! lookbehind in the reverse direction, capture clearing inside quantifiers,
//! the empty-iteration rule and `lastIndex` across calls.

pub mod parser;
pub mod tables;

pub use parser::{Flags, Pattern};

use parser::Term;
use std::rc::Rc;

/// The number of capture slots per group, followed by three loop slots per
/// quantifier.
fn slot_count(n_groups: usize, n_loops: usize) -> usize {
    2 * (n_groups + 1) + 3 * n_loops
}

/// A compiled regular expression.
pub struct Regex {
    prog: Vec<Inst>,
    n_groups: usize,
    /// Named groups in declaration order: (name, group number).
    pub names: Vec<(String, usize)>,
    flags: Flags,
    n_loops: usize,
    ignore_case: bool,
    multiline: bool,
    /// `RegExp.prototype.lastIndex`.
    pub last_index: usize,
}

#[derive(Clone, Copy, PartialEq, Eq)]
enum Dir {
    Forward,
    Backward,
}

enum Inst {
    /// Consume one code unit from the ranges, canonicalising it first when
    /// `fold` is set.
    Consume {
        ranges: Rc<Vec<(u16, u16)>>,
        fold: bool,
    },
    /// Try the first target, fall back to the second.
    Split(usize, usize),
    Jmp(usize),
    /// Save the current position into a capture slot.
    Save(usize),
    /// Clear the capture slots of a group range at the start of every
    /// iteration of a quantifier.
    ClearCaps(usize, usize),
    Start,
    End,
    WordBoundary,
    NotWordBoundary,
    /// A lookaround: run the sub-program at `pc`, then continue at `next_pc`.
    Look {
        neg: bool,
        behind: bool,
        pc: usize,
        next_pc: usize,
    },
    /// The end of a lookaround sub-program.
    LookEnd,
    Backref(usize),
    LoopInit {
        loop_id: usize,
        min: u32,
        max: u32,
    },
    LoopSplit {
        loop_id: usize,
        greedy: bool,
        body_pc: usize,
        exit_pc: usize,
    },
    LoopMark {
        loop_id: usize,
    },
    LoopEnd {
        loop_id: usize,
        split_pc: usize,
    },
    Match,
}

/// The result of a successful match.
#[derive(Clone, Debug)]
pub struct MatchResult {
    /// The index of the match in the input, in code units.
    pub index: usize,
    /// The end of the match, in code units.
    pub end: usize,
    /// One entry per capture group (group 0 first), each `(start, end)`.
    pub captures: Vec<Option<(usize, usize)>>,
    /// The named groups that took part, in declaration order.
    pub groups: Vec<(String, (usize, usize))>,
}

/// A compile error (a `SyntaxError` in the runtime).
#[derive(Debug, Clone, Copy)]
pub struct CompileError;

struct Compiler<'a> {
    prog: Vec<Inst>,
    n_loops: usize,
    ignore_case: bool,
    names: &'a [(String, usize)],
}

const INFINITE: u32 = u32::MAX;

impl Regex {
    /// The compiled program, for debugging.
    pub fn debug_prog(&self) -> String {
        use std::fmt::Write;
        let mut out = String::new();
        for (i, inst) in self.prog.iter().enumerate() {
            let text = match inst {
                Inst::Consume { ranges, fold } => {
                    let rs: Vec<String> = ranges
                        .iter()
                        .map(|(a, b)| {
                            format!(
                                "{:?}-{:?}",
                                char::from_u32(*a as u32).unwrap_or('?'),
                                char::from_u32(*b as u32).unwrap_or('?')
                            )
                        })
                        .collect();
                    format!("Consume[{}] fold={}", rs.join(""), fold)
                }
                Inst::Split(a, b) => format!("Split {a} {b}"),
                Inst::Jmp(t) => format!("Jmp {t}"),
                Inst::Save(slot) => format!("Save {slot}"),
                Inst::ClearCaps(a, b) => format!("ClearCaps {a} {b}"),
                Inst::Start => "Start".into(),
                Inst::End => "End".into(),
                Inst::WordBoundary => "WordB".into(),
                Inst::NotWordBoundary => "NotWordB".into(),
                Inst::Look {
                    neg,
                    behind,
                    pc,
                    next_pc,
                } => {
                    format!("Look neg={neg} behind={behind} {pc} next={next_pc}")
                }
                Inst::LookEnd => "LookEnd".into(),
                Inst::Backref(g) => format!("Backref {g}"),
                Inst::LoopInit { loop_id, min, max } => {
                    format!("LoopInit {loop_id} min={min} max={max}")
                }
                Inst::LoopSplit {
                    loop_id,
                    greedy,
                    body_pc,
                    exit_pc,
                } => {
                    format!("LoopSplit {loop_id} g={greedy} body={body_pc} exit={exit_pc}")
                }
                Inst::LoopMark { loop_id } => format!("LoopMark {loop_id}"),
                Inst::LoopEnd { loop_id, split_pc } => {
                    format!("LoopEnd {loop_id} split={split_pc}")
                }
                Inst::Match => "Match".into(),
            };
            let _ = writeln!(out, "{i:3}: {text}");
        }
        out
    }

    /// `new RegExp(source, flags)`.
    pub fn new(source: &[u16], flags: &str) -> Result<Regex, CompileError> {
        let flags = Flags::parse(flags).map_err(|_| CompileError)?;
        let pattern = parser::parse_pattern(source, flags).map_err(|_| CompileError)?;
        Regex::from_pattern(pattern)
    }

    fn from_pattern(pattern: Pattern) -> Result<Regex, CompileError> {
        let Pattern {
            alts,
            n_groups,
            names,
            flags,
        } = pattern;
        let (prog, n_loops) = {
            let mut compiler = Compiler {
                prog: Vec::new(),
                n_loops: 0,
                ignore_case: flags.ignore_case,
                names: &names,
            };
            compiler.compile_disjunction(&alts, Dir::Forward)?;
            compiler.prog.push(Inst::Match);
            (compiler.prog, compiler.n_loops)
        };
        Ok(Regex {
            prog,
            n_groups,
            names,
            flags,
            n_loops,
            ignore_case: flags.ignore_case,
            multiline: flags.multiline,
            last_index: 0,
        })
    }

    pub fn has_named_groups(&self) -> bool {
        !self.names.is_empty()
    }

    /// `RegExp.prototype.exec`.
    pub fn exec(&mut self, input: &[u16]) -> Option<MatchResult> {
        let len = input.len();
        let use_last = self.flags.global || self.flags.sticky;
        let start = if use_last {
            if self.last_index > len {
                self.last_index = 0;
                return None;
            }
            self.last_index
        } else {
            0
        };

        let mut slots = vec![None; slot_count(self.n_groups, self.n_loops)];
        let mut matched: Option<(usize, usize)> = None;
        let mut attempt = start;
        loop {
            if attempt > len {
                break;
            }
            let mut vm = Vm {
                input,
                prog: &self.prog,
                caps_len: 2 * (self.n_groups + 1),
                slots: std::mem::take(&mut slots),
                undo: Vec::new(),
                ignore_case: self.ignore_case,
                multiline: self.multiline,
            };
            let end = vm.run(0, attempt, Dir::Forward);
            slots = std::mem::take(&mut vm.slots);
            if let Some(end) = end {
                matched = Some((attempt, end));
                break;
            }
            if self.flags.sticky {
                break;
            }
            for slot in slots.iter_mut() {
                *slot = None;
            }
            attempt += 1;
        }

        match matched {
            Some((start, end)) => {
                let mut captures: Vec<Option<(usize, usize)>> =
                    Vec::with_capacity(self.n_groups + 1);
                captures.push(Some((start, end)));
                for group in 1..=self.n_groups {
                    let a = slots[2 * group];
                    let b = slots[2 * group + 1];
                    captures.push(match (a, b) {
                        (Some(a), Some(b)) => Some((a as usize, b as usize)),
                        _ => None,
                    });
                }
                let mut groups = Vec::new();
                for (name, index) in &self.names {
                    if let Some(Some(range)) = captures.get(*index) {
                        groups.push((name.clone(), *range));
                    }
                }
                if use_last {
                    self.last_index = end;
                } else {
                    self.last_index = 0;
                }
                Some(MatchResult {
                    index: start,
                    end,
                    captures,
                    groups,
                })
            }
            None => {
                if use_last {
                    self.last_index = 0;
                }
                None
            }
        }
    }

    /// `RegExp.prototype.test`.
    pub fn is_match(&mut self, input: &[u16]) -> bool {
        self.exec(input).is_some()
    }
}

impl<'a> Compiler<'a> {
    fn emit(&mut self, inst: Inst) -> usize {
        self.prog.push(inst);
        self.prog.len() - 1
    }

    fn compile_disjunction(&mut self, alts: &[Vec<Term>], dir: Dir) -> Result<(), CompileError> {
        if alts.len() == 1 {
            return self.compile_seq(&alts[0], dir);
        }
        let mut jmp_holes = Vec::new();
        let mut split_holes = Vec::new();
        for alt in alts.iter().take(alts.len() - 1) {
            split_holes.push(self.emit(Inst::Split(0, 0)));
            self.compile_seq(alt, dir)?;
            jmp_holes.push(self.emit(Inst::Jmp(0)));
            let next = self.prog.len();
            let at = *split_holes.last().expect("split hole");
            self.prog[at] = Inst::Split(at + 1, next);
        }
        if let Some(last) = alts.last() {
            self.compile_seq(last, dir)?;
        }
        let end = self.prog.len();
        for hole in jmp_holes {
            self.prog[hole] = Inst::Jmp(end);
        }
        Ok(())
    }

    fn compile_seq(&mut self, terms: &[Term], dir: Dir) -> Result<(), CompileError> {
        // A lookbehind matches its terms from right to left: the sequence is
        // compiled backwards, so that assertions are evaluated at the
        // position they occupy in the input.
        if dir == Dir::Backward {
            for term in terms.iter().rev() {
                self.compile_term(term, dir)?;
            }
        } else {
            for term in terms {
                self.compile_term(term, dir)?;
            }
        }
        Ok(())
    }

    fn compile_term(&mut self, term: &Term, dir: Dir) -> Result<(), CompileError> {
        use parser::TermKind as K;
        match &term.kind {
            K::Char(unit) => {
                let ranges = Rc::new(vec![(*unit, *unit)]);
                self.emit(Inst::Consume {
                    ranges,
                    fold: self.ignore_case,
                });
            }
            K::Class(ranges) => {
                let ranges = Rc::new(ranges.clone());
                self.emit(Inst::Consume {
                    ranges,
                    fold: self.ignore_case,
                });
            }
            K::Start => {
                self.emit(Inst::Start);
            }
            K::End => {
                self.emit(Inst::End);
            }
            K::WordBoundary => {
                self.emit(Inst::WordBoundary);
            }
            K::NotWordBoundary => {
                self.emit(Inst::NotWordBoundary);
            }
            K::Look {
                negated,
                behind,
                body,
            } => {
                let at = self.emit(Inst::Look {
                    neg: *negated,
                    behind: *behind,
                    pc: 0,
                    next_pc: 0,
                });
                let sub_start = self.prog.len();
                let sub_dir = if *behind { Dir::Backward } else { Dir::Forward };
                self.compile_disjunction(body, sub_dir)?;
                self.emit(Inst::LookEnd);
                let next_pc = self.prog.len();
                self.prog[at] = Inst::Look {
                    neg: *negated,
                    behind: *behind,
                    pc: sub_start,
                    next_pc,
                };
            }
            K::Group { index, body, .. } => {
                if let Some(i) = index {
                    let open = if dir == Dir::Forward {
                        2 * i
                    } else {
                        2 * i + 1
                    };
                    self.emit(Inst::Save(open));
                }
                self.compile_disjunction(body, dir)?;
                if let Some(i) = index {
                    let close = if dir == Dir::Forward {
                        2 * i + 1
                    } else {
                        2 * i
                    };
                    self.emit(Inst::Save(close));
                }
            }
            K::Backref(index) => {
                self.emit(Inst::Backref(*index));
            }
            K::BackrefName(name) => {
                let index = self
                    .names
                    .iter()
                    .find(|(n, _)| n == name)
                    .map(|(_, i)| *i)
                    .ok_or(CompileError)?;
                self.emit(Inst::Backref(index));
            }
            K::Repeat {
                body,
                min,
                max,
                greedy,
            } => {
                let max = max.unwrap_or(INFINITE);
                if *min == 0 && max == 0 {
                    return Ok(());
                }
                let loop_id = self.n_loops;
                self.n_loops += 1;
                self.emit(Inst::LoopInit {
                    loop_id,
                    min: *min,
                    max,
                });
                let split_at = self.emit(Inst::LoopSplit {
                    loop_id,
                    greedy: *greedy,
                    body_pc: 0,
                    exit_pc: 0,
                });
                let body_pc = self.prog.len();
                self.emit(Inst::LoopMark { loop_id });
                if let Some((from, to)) = body.clear {
                    self.emit(Inst::ClearCaps(from, to));
                }
                self.compile_term(body, dir)?;
                self.emit(Inst::LoopEnd {
                    loop_id,
                    split_pc: split_at,
                });
                let exit_pc = self.prog.len();
                self.prog[split_at] = Inst::LoopSplit {
                    loop_id,
                    greedy: *greedy,
                    body_pc,
                    exit_pc,
                };
            }
        }
        Ok(())
    }
}

struct Frame {
    pc: usize,
    pos: usize,
    undo_len: usize,
}

struct Vm<'a> {
    input: &'a [u16],
    prog: &'a [Inst],
    caps_len: usize,
    /// Capture slots (2 per group), then three slots per loop.
    slots: Vec<Option<u32>>,
    undo: Vec<(usize, Option<u32>)>,
    ignore_case: bool,
    multiline: bool,
}

impl<'a> Vm<'a> {
    fn set_slot(&mut self, idx: usize, value: Option<u32>) {
        self.undo.push((idx, self.slots[idx]));
        self.slots[idx] = value;
    }

    fn unwind(&mut self, len: usize) {
        while self.undo.len() > len {
            let (idx, old) = self.undo.pop().expect("undo log underflow");
            self.slots[idx] = old;
        }
    }

    /// Runs the program from `pc` at `pos` in the given direction, returning
    /// the end position or `None` on failure.
    fn run(&mut self, pc: usize, pos: usize, dir: Dir) -> Option<usize> {
        let mut pc = pc;
        let mut pos = pos;
        let mut stack: Vec<Frame> = Vec::new();
        loop {
            let inst = &self.prog[pc];
            let next = pc + 1;
            let ok = match inst {
                Inst::Consume { ranges, fold } => {
                    if self.read(pos, dir).is_none() {
                        false
                    } else {
                        let unit = self.read(pos, dir).unwrap_or(0);
                        let probe = if *fold {
                            tables::canonicalize(unit)
                        } else {
                            unit
                        };
                        if tables::ranges_contain(ranges, probe) {
                            pos = self.step(pos, dir);
                            pc = next;
                            true
                        } else {
                            false
                        }
                    }
                }
                Inst::Split(a, b) => {
                    stack.push(Frame {
                        pc: *b,
                        pos,
                        undo_len: self.undo.len(),
                    });
                    pc = *a;
                    true
                }
                Inst::Jmp(t) => {
                    pc = *t;
                    true
                }
                Inst::Save(slot) => {
                    self.set_slot(*slot, Some(pos as u32));
                    pc = next;
                    true
                }
                Inst::ClearCaps(from, to) => {
                    for group in *from..=*to {
                        self.set_slot(2 * group, None);
                        self.set_slot(2 * group + 1, None);
                    }
                    pc = next;
                    true
                }
                Inst::Start => {
                    let is_start =
                        pos == 0 || (self.multiline && pos > 0 && self.is_line_at(pos - 1));
                    if is_start {
                        pc = next;
                    }
                    is_start
                }
                Inst::End => {
                    let is_end =
                        pos == self.input.len() || (self.multiline && self.is_line_at(pos));
                    if is_end {
                        pc = next;
                    }
                    is_end
                }
                Inst::WordBoundary => {
                    let boundary = self.word_boundary(pos);
                    if boundary {
                        pc = next;
                    }
                    boundary
                }
                Inst::NotWordBoundary => {
                    let boundary = self.word_boundary(pos);
                    if !boundary {
                        pc = next;
                    }
                    !boundary
                }
                Inst::Look {
                    neg,
                    behind,
                    pc: sub,
                    next_pc,
                } => {
                    let saved = pos;
                    let mark = self.undo.len();
                    let sub_dir = if *behind { Dir::Backward } else { Dir::Forward };
                    let matched = self.run(*sub, pos, sub_dir).is_some();
                    if matched != *neg {
                        if matched {
                            // A positive lookaround keeps its captures; the
                            // position does not move.
                            pos = saved;
                        } else {
                            self.unwind(mark);
                        }
                        pc = *next_pc;
                        true
                    } else {
                        self.unwind(mark);
                        false
                    }
                }
                Inst::LookEnd => {
                    return Some(pos);
                }
                Inst::Backref(group) => {
                    let a = self.slots[2 * *group];
                    let b = self.slots[2 * *group + 1];
                    let (a, b) = match (a, b) {
                        (Some(a), Some(b)) => (a as usize, b as usize),
                        _ => {
                            pc = next;
                            (0, 0)
                        }
                    };
                    // A backreference to an empty capture, or to one that the
                    // input repeats at this position, takes no unit.
                    if a == b || self.match_backref(a, b, &mut pos, dir) {
                        pc = next;
                        true
                    } else {
                        false
                    }
                }
                Inst::LoopInit { loop_id, min, max } => {
                    let base = self.caps_len + 3 * loop_id;
                    self.set_slot(base, Some(*min));
                    self.set_slot(base + 1, Some(*max));
                    pc = next;
                    true
                }
                Inst::LoopSplit {
                    loop_id,
                    greedy,
                    body_pc,
                    exit_pc,
                } => {
                    let base = self.caps_len + 3 * loop_id;
                    let min_left = self.slots[base].unwrap_or(0);
                    let max_left = self.slots[base + 1].unwrap_or(0);
                    if max_left == 0 {
                        pc = *exit_pc;
                    } else if min_left > 0 {
                        pc = *body_pc;
                    } else if *greedy {
                        stack.push(Frame {
                            pc: *exit_pc,
                            pos,
                            undo_len: self.undo.len(),
                        });
                        pc = *body_pc;
                    } else {
                        stack.push(Frame {
                            pc: *body_pc,
                            pos,
                            undo_len: self.undo.len(),
                        });
                        pc = *exit_pc;
                    }
                    true
                }
                Inst::LoopMark { loop_id } => {
                    let base = self.caps_len + 3 * loop_id;
                    self.set_slot(base + 2, Some(pos as u32));
                    pc = next;
                    true
                }
                Inst::LoopEnd { loop_id, split_pc } => {
                    let base = self.caps_len + 3 * loop_id;
                    let min_left = self.slots[base].unwrap_or(0);
                    let max_left = self.slots[base + 1].unwrap_or(0);
                    let loop_pos = self.slots[base + 2];
                    let empty = min_left == 0 && loop_pos.is_some_and(|p| p as usize == pos);
                    if empty {
                        // An optional iteration may not match the empty string.
                        false
                    } else {
                        if min_left > 0 {
                            self.set_slot(base, Some(min_left - 1));
                        }
                        if max_left > 0 {
                            self.set_slot(base + 1, Some(max_left - 1));
                        }
                        pc = *split_pc;
                        true
                    }
                }
                Inst::Match => {
                    return Some(pos);
                }
            };
            if !ok {
                match stack.pop() {
                    Some(frame) => {
                        self.unwind(frame.undo_len);
                        pc = frame.pc;
                        pos = frame.pos;
                    }
                    None => return None,
                }
            }
        }
    }

    fn read(&self, pos: usize, dir: Dir) -> Option<u16> {
        match dir {
            Dir::Forward => self.input.get(pos).copied(),
            Dir::Backward => {
                if pos == 0 {
                    None
                } else {
                    self.input.get(pos - 1).copied()
                }
            }
        }
    }

    fn step(&self, pos: usize, dir: Dir) -> usize {
        match dir {
            Dir::Forward => pos + 1,
            Dir::Backward => pos - 1,
        }
    }

    fn is_line_at(&self, at: usize) -> bool {
        tables::is_line_terminator(self.input[at])
    }

    fn word_boundary(&self, pos: usize) -> bool {
        let before = pos > 0 && tables::is_word(self.input[pos - 1]);
        let after = pos < self.input.len() && tables::is_word(self.input[pos]);
        before != after
    }

    fn match_backref(&self, a: usize, b: usize, pos: &mut usize, dir: Dir) -> bool {
        let len = b - a;
        let fold = |u: u16| {
            if self.ignore_case {
                tables::canonicalize(u)
            } else {
                u
            }
        };
        match dir {
            Dir::Forward => {
                if *pos + len > self.input.len() {
                    return false;
                }
                for i in 0..len {
                    if fold(self.input[*pos + i]) != fold(self.input[a + i]) {
                        return false;
                    }
                }
                *pos += len;
                true
            }
            Dir::Backward => {
                if *pos < len {
                    return false;
                }
                for i in 0..len {
                    if fold(self.input[*pos - 1 - i]) != fold(self.input[a + i]) {
                        return false;
                    }
                }
                *pos -= len;
                true
            }
        }
    }
}
