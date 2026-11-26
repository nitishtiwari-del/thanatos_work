// Python Markdown
//
// A Rust implementation of John Gruber's Markdown, ported from Python-Markdown.
//
// Copyright 2007-2023 The Python Markdown Project (v. 1.7 and later)
//
// License: BSD (see LICENSE.md for details).

//! Emphasis and strong emphasis.
//!
//! Mirrors `markdown.inlinepatterns.Delimiter` and `DelimiterProcessor`. A run
//! of delimiters is matched, paired against a stack of pending openings, and
//! turned into a list of regions; the regions are then built into nested
//! elements. Because one call can produce several sibling elements, the extra
//! ones are cached and handed back on the following calls.

use std::rc::Rc;

use crate::core::Md;
use crate::etree::ElementId;
use crate::pyre::{self, Pattern, EOS, S, W};

use super::{Handled, Node};

/// Which of the three alternatives of a boundary pattern matched.
#[derive(Copy, Clone, PartialEq, Eq, Debug)]
enum Kind {
    Ambiguous,
    End,
    Start,
}

impl Kind {
    fn from_name(name: Option<&str>) -> Kind {
        match name {
            Some("end") => Kind::End,
            Some("start") => Kind::Start,
            _ => Kind::Ambiguous,
        }
    }

    /// Python's `m.lastgroup[0] != 'e'`.
    fn is_start(self) -> bool {
        self != Kind::End
    }

    /// Python's `not is_start or m.lastgroup[0] != 's'`.
    fn is_end(self) -> bool {
        self != Kind::Start
    }
}

/// One pending opening delimiter: start, end, ambiguity and remaining size.
type StackEntry = (usize, usize, bool, usize);

/// A paired region: open start, open end, close start, close end, tags, size.
type Region = (usize, usize, usize, usize, (String, String), usize);

/// A delimiter token and the patterns that find its boundaries.
#[derive(Clone, Debug)]
pub struct Delimiter {
    pub token: String,
    pub tags: (String, String),
    pub tag_count: usize,
    pub double: bool,
    pub single: bool,
    pub smart: bool,
    pub max_size: usize,
    pub stack: Vec<StackEntry>,
    boundary: Rc<Pattern>,
    bad: Rc<Pattern>,
}

impl Delimiter {
    /// Build a delimiter for `token` producing the comma separated `tags`.
    pub fn new(token: &str, tags: &str, smart: bool, double: bool) -> Delimiter {
        let temp: Vec<&str> = tags.split(',').collect();
        let tag_count = temp.len();
        let tags = if tag_count == 2 {
            (temp[0].to_string(), temp[1].to_string())
        } else {
            (temp[0].to_string(), temp[0].to_string())
        };
        let double = tag_count != 2 && double;
        let single = tag_count != 2 && !double;
        let max_size = if tag_count != 2 && !double { 1 } else { 2 };

        let etoken = pyre::escape(token);
        // Avoid matching at the start and at the end of a word. `_` is both a
        // delimiter and a word character, so it gets a simpler form.
        let (xstart, xend) = if token != "_" {
            (
                format!(r"(?:(?<=_)|(?<![{W}{etoken}]))"),
                format!(r"(?:(?=_)|(?![{W}{etoken}]))"),
            )
        } else {
            (
                format!(r"(?<![{W}{etoken}])"),
                format!(r"(?![{W}{etoken}])"),
            )
        };
        let mut boundary = String::new();
        if smart {
            boundary.push_str(&format!(
                r"(?<ambiguous>(?<!^)(?<![{S}{etoken}]){xstart}{etoken}{{1,}}{xend}(?![{S}{etoken}])(?!{EOS}))|"
            ));
            boundary.push_str(&format!(
                r"(?<end>(?<!^)(?<![{S}{etoken}]){etoken}{{1,}}{xend})|"
            ));
            boundary.push_str(&format!(
                r"(?<start>{xstart}{etoken}{{1,}}(?![{S}{etoken}])(?!{EOS}))"
            ));
        } else {
            boundary.push_str(&format!(
                r"(?<ambiguous>(?<!^)(?<![{S}{etoken}]){etoken}{{1,}}(?![{S}{etoken}])(?!{EOS}))|"
            ));
            boundary.push_str(&format!(r"(?<end>(?<!^)(?<![{S}{etoken}]){etoken}{{1,}})|"));
            boundary.push_str(&format!(
                r"(?<start>{etoken}{{1,}}(?![{S}{etoken}])(?!{EOS}))"
            ));
        }
        Delimiter {
            token: token.to_string(),
            tags,
            tag_count,
            double,
            single,
            smart,
            max_size,
            stack: Vec::new(),
            boundary: Rc::new(Pattern::new(&boundary)),
            bad: Rc::new(Pattern::new(&format!("{etoken}+"))),
        }
    }

    fn reset(&mut self) {
        self.stack.clear();
    }
}

/// Processor for handling complex nested patterns such as strong and em matches.
#[derive(Clone, Debug)]
pub struct DelimiterProcessor {
    regions: Vec<Region>,
    stack: Vec<StackEntry>,
    tokens: Vec<String>,
    delimiters: Vec<Delimiter>,
    cache_index: usize,
    cache_pos: usize,
    pattern: Rc<Pattern>,
}

impl DelimiterProcessor {
    /// Build a processor with a first delimiter.
    pub fn new(token: &str, tags: &str, smart: bool, double: bool) -> DelimiterProcessor {
        let mut p = DelimiterProcessor {
            regions: Vec::new(),
            stack: Vec::new(),
            tokens: Vec::new(),
            delimiters: Vec::new(),
            cache_index: 0,
            cache_pos: 0,
            pattern: Rc::new(Pattern::new("(?!)")),
        };
        p.add(token, tags, smart, double);
        p
    }

    /// Add a delimiter, replacing any delimiter already using the same token.
    pub fn add(&mut self, token: &str, tags: &str, smart: bool, double: bool) {
        assert_eq!(
            token.len(),
            1,
            "delimiter tokens are looked up a byte at a time"
        );
        if !self.tokens.iter().any(|t| t == token) {
            self.tokens.push(token.to_string());
        }
        let delim = Delimiter::new(token, tags, smart, double);
        match self.delimiters.iter().position(|d| d.token == token) {
            Some(i) => self.delimiters[i] = delim,
            None => self.delimiters.push(delim),
        }
        self.rebuild_pattern();
    }

    /// Remove a token.
    pub fn remove(&mut self, token: &str) {
        self.tokens.retain(|t| t != token);
        self.delimiters.retain(|d| d.token != token);
        self.rebuild_pattern();
    }

    fn rebuild_pattern(&mut self) {
        let joined = self
            .tokens
            .iter()
            .map(|t| pyre::escape(t))
            .collect::<Vec<String>>()
            .join("|");
        self.pattern = Rc::new(Pattern::new(if joined.is_empty() {
            "(?!)"
        } else {
            &joined
        }));
    }

    /// The pattern that finds candidate delimiters.
    pub fn pattern(&self) -> Rc<Pattern> {
        Rc::clone(&self.pattern)
    }

    /// Clear all cached state.
    pub fn reset(&mut self) {
        for d in &mut self.delimiters {
            d.reset();
        }
        self.regions.clear();
        self.stack.clear();
        self.cache_index = 0;
        self.cache_pos = 0;
    }

    fn index_of(&self, token: u8) -> Option<usize> {
        self.delimiters
            .iter()
            .position(|d| d.token.as_bytes() == [token])
    }

    fn any_other_stack(&self, except: usize) -> bool {
        self.delimiters
            .iter()
            .enumerate()
            .any(|(i, d)| i != except && !d.stack.is_empty())
    }

    fn any_stack(&self) -> bool {
        self.delimiters.iter().any(|d| !d.stack.is_empty())
    }

    /// First delimiter whose boundary pattern matches exactly at `start`.
    fn get_match(&self, data: &str, start: usize) -> Option<(usize, pyre::Match)> {
        for (i, d) in self.delimiters.iter().enumerate() {
            if let Some(m) = d.boundary.match_at(data, start) {
                return Some((i, m));
            }
        }
        None
    }

    /// Next delimiter boundary at or after `start`, skipping closing
    /// delimiters whose stack is empty.
    fn search(&self, data: &str, start: usize) -> Option<(usize, pyre::Match)> {
        let bytes = data.as_bytes();
        for (i, byte) in bytes.iter().enumerate().skip(start) {
            let Some(di) = self.index_of(*byte) else {
                continue;
            };
            let d = &self.delimiters[di];
            if let Some(m) = d.boundary.match_at(data, i) {
                if d.stack.is_empty() && Kind::from_name(m.last_group()) == Kind::End {
                    continue;
                }
                return Some((di, m));
            }
        }
        None
    }

    fn add_region(&mut self, di: usize, a: usize, b: usize, c: usize, d: usize, size: usize) {
        let tags = self.delimiters[di].tags.clone();
        self.regions.push((a, b, c, d, tags, size));
        for delim in &mut self.delimiters {
            while let Some(entry) = delim.stack.last() {
                let p = entry.0;
                // `max(p, a) <= min(p, d - 1)` holds exactly when the pending
                // opening lies inside the region that was just closed.
                if p >= a && p < d {
                    delim.stack.pop();
                    continue;
                }
                break;
            }
        }
    }
}

/// Parse a delimiter run and return the element it produced.
pub fn handle_match(md: &mut Md, m: &pyre::Match, data: &str) -> Handled {
    // The processor is moved out so that both it and the arena can be borrowed
    // mutably; Python reaches the same object through `md.delimiters`.
    let Some(mut proc) = md.ps.delimiters.take() else {
        return Handled::Rejected;
    };
    let result = run(md, &mut proc, m, data);
    md.ps.delimiters = Some(proc);
    result
}

#[allow(clippy::too_many_lines)]
fn run(md: &mut Md, proc: &mut DelimiterProcessor, m: &pyre::Match, data: &str) -> Handled {
    // Hand back entries which have not been returned yet.
    if !proc.regions.is_empty() {
        return get_cached_result(md, proc, m.start(), data);
    }

    // If the token is not an opening, quit.
    let found = proc.get_match(data, m.start());
    let is_opening = found
        .as_ref()
        .is_some_and(|(_, m2)| Kind::from_name(m2.last_group()) != Kind::End);
    if !is_opening {
        let (start, end) = match &found {
            Some((_, m2)) => (m2.start(), m2.end()),
            None => {
                let di = proc
                    .index_of(data.as_bytes()[m.start()])
                    .expect("the pattern only matches known tokens");
                let bad = proc.delimiters[di]
                    .bad
                    .match_at(data, m.start())
                    .expect("a token is one or more of itself");
                (bad.start(), bad.end())
            }
        };
        // Advance past the full length of the delimiter found.
        return Handled::Consumed(start, end);
    }
    let (mut di, m2) = found.expect("checked above");

    let mut start = m2.start();
    let mut end = m2.end();
    let length = end - start;

    // A double delimiter needs at least a size of two.
    if proc.delimiters[di].double && length < 2 {
        return Handled::Consumed(m.start(), m.end());
    }

    let is_ambiguous_open = Kind::from_name(m2.last_group()) != Kind::Start;
    proc.delimiters[di]
        .stack
        .push((start, start + length, is_ambiguous_open, length));

    // Pair tokens until the stacks are empty or no more tokens are found.
    'outer: while proc.any_stack() {
        let Some((found_di, m2)) = proc.search(data, end) else {
            break;
        };
        di = found_di;
        start = m2.start();
        end = m2.end();

        // Current and last delimiter size.
        let mut current = end - start;
        let kind = Kind::from_name(m2.last_group());
        let mut is_start = kind.is_start();
        let mut is_end = kind.is_end();
        let is_ambiguous = is_start && is_end;

        let mut last = proc.delimiters[di].stack.last().map(|e| e.3).unwrap_or(0);

        // Find closing tokens: `*em*`, `**strong**`, `***strong,em***`,
        // `*em**`, `*em***`, `**strong***`. Ambiguous tokens that could be a
        // start or an end are avoided; openings are consumed until the end
        // token is used up, and whatever remains is left to the next rule.
        if !proc.delimiters[di].stack.is_empty()
            && is_end
            && ((!is_ambiguous && current > last) || current == last || current >= 3)
        {
            is_start = false;

            let original = current;
            while !proc.delimiters[di].stack.is_empty() && current > 0 && last <= current {
                let delimiter = proc.delimiters[di].stack.pop().expect("non-empty");
                let d = &proc.delimiters[di];
                let size = delimiter.3.min(if d.tag_count == 2 && delimiter.3 == 3 {
                    1
                } else {
                    d.max_size
                });
                proc.add_region(
                    di,
                    delimiter.1 - size,
                    delimiter.1,
                    start,
                    start + size,
                    size,
                );
                start += size;
                current -= size;
                if size < delimiter.3 && (!proc.delimiters[di].double || (delimiter.3 - size) != 1)
                {
                    let new = delimiter.3 - size;
                    proc.delimiters[di].stack.push((
                        delimiter.0,
                        delimiter.1 - size,
                        delimiter.2,
                        new,
                    ));
                }

                if proc.delimiters[di].stack.is_empty() {
                    if proc.any_other_stack(di) {
                        proc.delimiters[di].reset();
                        continue;
                    }
                    // The original also clears `is_end` here, which the
                    // assignment after the loop immediately overwrites.
                    break;
                }

                last = proc.delimiters[di].stack.last().expect("non-empty").3;
            }

            if original >= 3 && current > 0 && is_ambiguous {
                // Treat the remainder as a new start.
                proc.delimiters[di].stack.push((
                    m2.start() + (original - current),
                    end,
                    false,
                    current,
                ));
                is_end = false;
            } else {
                // Is there still more to consume?
                is_end = current > 0 && !proc.delimiters[di].stack.is_empty() && last > current;
            }
        }

        // Looking for `***em*`, `***strong**`, `**em*`.
        if !proc.delimiters[di].stack.is_empty()
            && is_end
            && (last >= 3 || !is_ambiguous)
            && last > current
        {
            let mut delimiter = proc.delimiters[di].stack.pop().expect("non-empty");

            // Do not pair with an ambiguous opening.
            while !proc.delimiters[di].stack.is_empty() && delimiter.3 != 3 && delimiter.2 {
                delimiter = proc.delimiters[di].stack.pop().expect("non-empty");
                last = delimiter.3;
            }

            if delimiter.2 && delimiter.3 != 3 {
                if proc.any_other_stack(di) {
                    proc.delimiters[di].reset();
                    continue 'outer;
                }
                break;
            }

            // Create new regions.
            is_start = false;
            let (ds, mut de) = (delimiter.0, delimiter.1);
            while current > 0 && (!proc.delimiters[di].double || current != 1) {
                let d = &proc.delimiters[di];
                let size = current.min(if d.tag_count == 2 && current == 3 {
                    1
                } else {
                    d.max_size
                });
                let new = last - size;
                proc.add_region(di, ds + new, de, start, start + size, size);
                start += size;
                current -= size;
                last -= size;
                de -= size;
            }
            if last > 0 && (!proc.delimiters[di].double || last > 1) {
                proc.delimiters[di].stack.push((ds, de, false, last));
            }
        }

        // Find opening tokens: `*em ...*`, `**strong ...*`, `***em ...*`.
        if is_start && (!proc.delimiters[di].double || current != 1) {
            proc.delimiters[di]
                .stack
                .push((start, end, is_ambiguous, current));
        }
    }

    // Combine the stacks and order them.
    let pending: Vec<StackEntry> = proc
        .delimiters
        .iter()
        .flat_map(|d| d.stack.iter().copied())
        .collect();
    proc.stack.extend(pending);
    proc.stack.sort_by_key(|e| e.0);

    // Build the HTML elements.
    if !proc.regions.is_empty() {
        // Regions may be out of order.
        proc.regions.sort_by_key(|r| r.0);
        let (start, end) = (proc.regions[0].0, proc.regions[0].3);
        let (el, count) = build_element(md, proc, data, 0, 0);
        increment_next_position(proc, start, count);
        return match el {
            Some(el) => Handled::Node(Node::Element(el), start, end),
            None => Handled::Consumed(start, end),
        };
    }

    // No valid start/end pair: avoid the parsed range on the next pass.
    let start = m.start();
    let end = proc.stack.last().map(|e| e.1).unwrap_or_else(|| m.end());
    proc.reset();
    Handled::Consumed(start, end)
}

fn get_cached_result(
    md: &mut Md,
    proc: &mut DelimiterProcessor,
    pos: usize,
    data: &str,
) -> Handled {
    // Process the next region(s) in the cache. The offset accounts for the
    // placeholders inserted into `data` since the regions were computed.
    let offset = if pos != proc.cache_pos {
        pos as isize - proc.cache_pos as isize
    } else {
        pos as isize - proc.regions[proc.cache_index].0 as isize
    };
    let (start, end) = (
        proc.regions[proc.cache_index].0,
        proc.regions[proc.cache_index].3,
    );
    let (el, count) = build_element(md, proc, data, proc.cache_index, offset);
    increment_next_position(proc, start, count);
    let start = (start as isize + offset) as usize;
    let end = (end as isize + offset) as usize;
    match el {
        Some(el) => Handled::Node(Node::Element(el), start, end),
        None => Handled::Consumed(start, end),
    }
}

/// Move the cache position to the next place an insertion can start.
fn increment_next_position(proc: &mut DelimiterProcessor, start: usize, count: usize) {
    proc.cache_index += count;
    if proc.cache_index < proc.regions.len() {
        proc.cache_pos = proc.regions[proc.cache_index].0;
        while !proc.stack.is_empty() {
            let entry = proc.stack.remove(0);
            if start < entry.0 && entry.0 <= proc.cache_pos {
                proc.cache_pos = entry.0;
                break;
            }
        }
    } else {
        proc.reset();
    }
}

/// Build the elements the cached regions describe, starting at `start`.
///
/// Returns the outermost element and how many regions it consumed.
#[allow(clippy::too_many_lines)]
fn build_element(
    md: &mut Md,
    proc: &DelimiterProcessor,
    data: &str,
    start: usize,
    offset: isize,
) -> (Option<ElementId>, usize) {
    let regions = &proc.regions;
    let slice = |a: usize, b: usize| -> String {
        let a = (a as isize + offset).max(0) as usize;
        let b = (b as isize + offset).max(0) as usize;
        data.get(a..b).unwrap_or("").to_string()
    };

    let mut el: Option<ElementId> = None;
    let mut last: Option<ElementId> = None;
    let mut previous: Option<Region> = None;
    let mut outer: Vec<ElementId> = Vec::new();
    let mut outer_r: Vec<Region> = Vec::new();

    let end = regions.len();
    let mut idx = 0usize;
    for (n, i) in (start..end).enumerate() {
        idx = n + 1;
        let r = regions[i].clone();
        // Not contained within the first region.
        if r.0 >= regions[start].3 {
            idx -= 1;
            break;
        }

        // A size of two takes the first tag, anything else the second.
        let tag = if r.5 == 2 { &r.4 .0 } else { &r.4 .1 };
        let el1 = md.arena.element(tag);

        if idx > 1 {
            let last_el = last.expect("set on the first iteration");
            let prev = previous.clone().expect("set on the first iteration");
            if md.arena[last_el].text.is_none() {
                let text = if prev.2 < r.0 {
                    slice(prev.1, prev.2)
                } else {
                    slice(prev.1, r.0)
                };
                md.arena.set_text(last_el, text);
            }
            if Some(last_el) != outer.last().copied() && md.arena[last_el].tail.is_none() {
                let outer_last = outer_r.last().expect("outer is non-empty").clone();
                if r.0 < outer_last.3 {
                    let tail = slice(prev.3, r.0);
                    md.arena.set_tail(last_el, tail);
                } else {
                    let tail = slice(prev.3, outer_last.2);
                    md.arena.set_tail(last_el, tail);
                    let outer_el = *outer.last().expect("outer is non-empty");
                    let tail = slice(outer_last.3, r.0);
                    md.arena.set_tail(outer_el, tail);
                }
            }
        }

        if el.is_none() {
            el = Some(el1);
            last = Some(el1);
            outer.push(el1);
            outer_r.push(r.clone());
        } else {
            // Is the current outer element no longer wrapping this one?
            while outer_r.len() > 1 && r.3 > outer_r[outer_r.len() - 1].3 {
                outer.pop();
                outer_r.pop();
            }
            md.arena
                .append(*outer.last().expect("outer is non-empty"), el1);

            // Is this element wrapping the next?
            if i + 1 < end && r.3 > regions[i + 1].3 {
                outer.push(el1);
                outer_r.push(r.clone());
            }

            last = Some(el1);
        }

        previous = Some(r);
    }

    // Populate the remaining elements with their text.
    while !outer.is_empty() {
        let last_el = last.expect("outer is non-empty so last is set");
        let prev = previous
            .clone()
            .expect("outer is non-empty so previous is set");
        if md.arena[last_el].text.is_none() {
            let text = slice(prev.1, prev.2);
            md.arena.set_text(last_el, text);
        }
        if md.arena[last_el].tail.is_none() && Some(last_el) != outer.last().copied() {
            let tail = slice(prev.3, outer_r.last().expect("non-empty").2);
            md.arena.set_tail(last_el, tail);
        }
        last = outer.pop();
        previous = outer_r.pop();
    }

    (el, idx)
}
