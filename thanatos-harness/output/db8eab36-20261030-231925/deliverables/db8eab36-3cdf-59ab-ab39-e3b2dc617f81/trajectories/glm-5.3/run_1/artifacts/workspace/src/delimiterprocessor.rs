//! The delimiter processor: handles complex nested patterns such as strong and
//! emphasis matches.
//!
//! Both `*` and `_` are run through this processor, and the patterns depend on
//! whether the delimiter is "smart" (intraword emphasis is allowed).

use crate::inlinepatterns::{Handled, PatternContext, StashValue};
use fancy_regex::{Captures, Regex};
use std::collections::VecDeque;

/// One delimiter character, with the patterns and state which go with it.
pub struct Delimiter {
    pub token: String,
    /// The two tags this delimiter can produce, outer and inner.
    pub tags: (String, String),
    pub tag_count: usize,
    pub double: bool,
    pub smart: bool,
    pub max_size: usize,
    pub boundary: Regex,
    pub bad: Regex,
    pub stack: VecDeque<(usize, usize, bool, usize)>,
}

impl Delimiter {
    pub fn new(token: &str, tags: &str, smart: bool, double: bool) -> Self {
        let temp: Vec<&str> = tags.split(',').collect();
        let tag_count = temp.len();
        let pair = if tag_count == 2 {
            (temp[0].to_string(), temp[1].to_string())
        } else {
            (temp[0].to_string(), temp[0].to_string())
        };
        let double = tag_count != 2 && double;
        let etoken = escape_token(token);
        // Avoid at start and end.
        let xstart = if token != "_" {
            format!(r"(?:(?<=_)|(?<![\w{etoken}]))")
        } else {
            format!(r"(?<![\w{etoken}])")
        };
        let xend = if token != "_" {
            format!(r"(?:(?=_)|(?![\w{etoken}]))")
        } else {
            format!(r"(?![\w{etoken}])")
        };
        let max_size = if tag_count != 2 && !double { 1 } else { 2 };
        let boundary = if smart {
            crate::pytext::py_compile(&format!(
                "(?x)\n\
                (?P<ambiguous>(?<!^)(?<![\\s{etoken}]){xstart}{etoken}{{1,}}{xend}(?![\\s{etoken}])(?!$))|\n\
                (?P<end>(?<!^)(?<![\\s{etoken}]){etoken}{{1,}}{xend})|\n\
                (?P<start>{xstart}{etoken}{{1,}}(?![\\s{etoken}])(?!$))\n"
            ))
        } else {
            crate::pytext::py_compile(&format!(
                "(?x)\n\
                (?P<ambiguous>(?<!^)(?<![\\s{etoken}]){etoken}{{1,}}(?![\\s{etoken}])(?!$))|\n\
                (?P<end>(?<!^)(?<![\\s{etoken}]){etoken}{{1,}})|\n\
                (?P<start>{etoken}{{1,}}(?![\\s{etoken}])(?!$))\n"
            ))
        };
        Delimiter {
            token: token.to_string(),
            tags: pair,
            tag_count,
            double,
            smart,
            max_size,
            bad: crate::pytext::py_compile(&format!("{etoken}+")),
            boundary,
            stack: VecDeque::new(),
        }
    }

    fn reset(&mut self) {
        self.stack.clear();
    }
}

fn escape_token(token: &str) -> String {
    let mut out = String::new();
    for c in token.chars() {
        if !c.is_alphanumeric() && c != '_' {
            out.push('\\');
        }
        out.push(c);
    }
    out
}

/// Which of the three named groups matched, as Python's `m.lastgroup` reports
/// the first letter of.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
enum Boundary {
    Ambiguous,
    End,
    Start,
}

impl Boundary {
    fn letter(self) -> char {
        match self {
            Boundary::Ambiguous => 'a',
            Boundary::End => 'e',
            Boundary::Start => 's',
        }
    }
}

fn boundary_kind(caps: &Captures<'_, str>) -> Option<Boundary> {
    if caps.name("ambiguous").is_some() {
        Some(Boundary::Ambiguous)
    } else if caps.name("end").is_some() {
        Some(Boundary::End)
    } else if caps.name("start").is_some() {
        Some(Boundary::Start)
    } else {
        None
    }
}

/// The processor for all registered delimiters.
pub struct DelimiterProcessor {
    pub regions: Vec<Region>,
    pub stack: Vec<(usize, usize, bool, usize)>,
    pub tokens: Vec<String>,
    pub delimiters: Vec<Delimiter>,
    pub cache_index: usize,
    pub cache_pos: usize,
    pub pattern: String,
}

/// A matched region: the text it covers and the tags to build.
#[derive(Clone, Debug, Default)]
pub struct Region {
    pub a: usize,
    pub b: usize,
    pub c: usize,
    pub d: usize,
    pub tags: (String, String),
    pub size: usize,
}

impl DelimiterProcessor {
    pub fn new(tokens: &[(&str, &str, bool, bool)]) -> Self {
        let mut proc = DelimiterProcessor {
            regions: Vec::new(),
            stack: Vec::new(),
            tokens: Vec::new(),
            delimiters: Vec::new(),
            cache_index: 0,
            cache_pos: 0,
            pattern: String::new(),
        };
        for (token, tags, smart, double) in tokens {
            proc.add(token, tags, *smart, *double);
        }
        proc
    }

    /// Add a delimiter.
    pub fn add(&mut self, token: &str, tags: &str, smart: bool, double: bool) {
        if !self.tokens.iter().any(|t| t == token) {
            self.tokens.push(token.to_string());
        }
        self.delimiters
            .push(Delimiter::new(token, tags, smart, double));
        self.pattern = self
            .tokens
            .iter()
            .map(|t| escape_token(t))
            .collect::<Vec<String>>()
            .join("|");
    }

    /// Remove a token.
    pub fn remove(&mut self, token: &str) {
        if let Some(i) = self.tokens.iter().position(|t| t == token) {
            self.tokens.remove(i);
            if let Some(j) = self.delimiters.iter().position(|d| d.token == token) {
                self.delimiters.remove(j);
            }
        }
        self.pattern = self
            .tokens
            .iter()
            .map(|t| escape_token(t))
            .collect::<Vec<String>>()
            .join("|");
    }

    pub fn reset(&mut self) {
        for delimiter in &mut self.delimiters {
            delimiter.reset();
        }
        self.regions.clear();
        self.stack.clear();
        self.cache_index = 0;
        self.cache_pos = 0;
    }

    fn any_stack(&self, skip: Option<usize>) -> bool {
        self.delimiters
            .iter()
            .enumerate()
            .any(|(i, d)| Some(i) != skip && !d.stack.is_empty())
    }

    /// `add_region`: register a region and drop stack entries it covers.
    fn add_region(&mut self, delim_index: usize, a: usize, b: usize, c: usize, d: usize, size: usize) {
        let tags = self.delimiters[delim_index].tags.clone();
        self.regions.push(Region {
            a,
            b,
            c,
            d,
            tags,
            size,
        });
        for delimiter in &mut self.delimiters {
            while let Some(&(p, ..)) = delimiter.stack.back() {
                if p.max(a) <= p.min(d.saturating_sub(1)) {
                    delimiter.stack.pop_back();
                } else {
                    break;
                }
            }
        }
    }

    /// `get_match`: match any delimiter's boundary at `start`, which is a
    /// character index as the original counts them.
    fn get_match(&self, data: &str, start: usize) -> Option<(usize, usize, Boundary, usize)> {
        let byte_start = crate::pytext::byte_index(data, start);
        for delimiter in &self.delimiters {
            if let Ok(Some(caps)) = delimiter.boundary.captures_from_pos(data, byte_start) {
                let (s, e) = bounds(&caps);
                return Some((s, e, boundary_kind(&caps)?, caps.get(0).map(|m| m.end()).unwrap_or(0)));
            }
        }
        None
    }

    /// `search`: find the next boundary match from `start`.
    fn search(&self, data: &str, start: usize) -> Option<(usize, usize, Boundary, usize)> {
        let chars: Vec<char> = data.chars().collect();
        for i in start..chars.len() {
            let c = chars[i];
            let index = self.delimiters.iter().position(|d| d.token == c.to_string())?;
            let delimiter = &self.delimiters[index];
            let byte_index = crate::pytext::byte_index(data, i);
            if let Ok(Some(caps)) = delimiter.boundary.captures_from_pos(data, byte_index) {
                let kind = boundary_kind(&caps)?;
                if delimiter.stack.is_empty() && kind == Boundary::End {
                    continue;
                }
                let (s, e) = bounds(&caps);
                return Some((s, e, kind, caps.get(0).map(|m| m.end()).unwrap_or(0)));
            }
        }
        None
    }

    /// `increment_next_position`: move the cache to the next insertion point.
    fn increment_next_position(&mut self, start: usize, count: usize) {
        self.cache_index += count;
        if self.cache_index < self.regions.len() {
            self.cache_pos = self.regions[self.cache_index].a;
            while !self.stack.is_empty() {
                let entry = self.stack.remove(0);
                if start < entry.0 && entry.0 <= self.cache_pos {
                    self.cache_pos = entry.0;
                    break;
                }
            }
        } else {
            // Nothing left to process.
            self.reset();
        }
    }

    /// `get_cached_result`.
    fn get_cached_result(
        &mut self,
        pos: usize,
        data: &str,
        tree: &mut crate::tree::Tree,
    ) -> Handled {
        let offset = if pos != self.cache_pos {
            pos - self.cache_pos
        } else {
            pos - self.regions[self.cache_index].a
        };
        let start = self.regions[self.cache_index].a;
        let end = self.regions[self.cache_index].c;
        let (el, count) = self.build_element(data, self.cache_index, offset, tree);
        self.increment_next_position(start, count);
        let node = match el {
            Some(node) => StashValue::Element(node),
            None => return Handled::Skip(end + offset),
        };
        Handled::Node(node, start + offset, end + offset)
    }
}

fn bounds(caps: &Captures<'_, str>) -> (usize, usize) {
    match caps.get(0) {
        Some(m) => (
            crate::pytext::char_index(m.as_str(), m.start()),
            crate::pytext::char_index(m.as_str(), m.end()),
        ),
        None => (0, 0),
    }
}

/// The pattern registered for the delimiter processor.
pub fn em_strong_re(_md: &crate::core::Markdown) -> Regex {
    let tokens = _md.delimiters.as_ref().map(|d| d.pattern.clone());
    let pattern = tokens.unwrap_or_else(|| r"\*".to_string());
    crate::pytext::py_compile_s(&pattern)
}

/// `DelimiterProcessor.handleMatch`.
#[allow(clippy::too_many_lines)]
pub fn handle_match(ctx: &mut PatternContext, caps: &Captures<'_, str>, data: &str) -> Handled {
    let Some(processor) = ctx.md.delimiters.as_mut() else {
        return Handled::NoMatch;
    };
    let m_start = match caps.get(0) {
        Some(m) => crate::pytext::char_index(data, m.start()),
        None => return Handled::NoMatch,
    };
    let m_end = match caps.get(0) {
        Some(m) => crate::pytext::char_index(data, m.end()),
        None => return Handled::NoMatch,
    };
    let m_text = caps.get(0).map(|m| m.as_str()).unwrap_or_default().to_string();

    // Do we have entries we haven't returned yet?
    if !processor.regions.is_empty() {
        return processor.get_cached_result(m_start, data, &mut *ctx.tree);
    }

    // If the token is not an opening, quit.
    let found = processor.get_match(data, m_start);
    let m2 = match &found {
        Some((start, end, kind, _)) if *kind != Boundary::End => Some((*start, *end, *kind)),
        None => {
            // Nothing matched the boundary at all, so match the raw delimiter
            // run.
            let index = processor
                .delimiters
                .iter()
                .position(|d| d.token == m_text)
                .unwrap_or(0);
            let byte_start = crate::pytext::byte_index(data, m_start);
            let bad = processor.delimiters[index]
                .bad
                .captures_from_pos(data, byte_start)
                .ok()
                .flatten();
            let (start, end) = match bad {
                Some(bad) => bounds(&bad),
                None => (m_start, m_end),
            };
            let _ = start;
            return Handled::Skip(end);
        }
        Some((start, end, _, _)) => {
            // An end delimiter was found: advance past it.
            return Handled::Skip(*end);
        }
    };

    let Some((mut start, mut end, kind)) = m2 else {
        return Handled::NoMatch;
    };
    let token_index = processor
        .delimiters
        .iter()
        .position(|d| data.chars().nth(m_start) == d.token.chars().next())
        .unwrap_or(0);
    let mut delim_index = token_index;
    let length = end - start;

    // A double delimiter needs at least a size of 2.
    if processor.delimiters[delim_index].double && length < 2 {
        return Handled::Skip(m_end);
    }

    let is_ambiguous = kind != Boundary::Start;
    processor.delimiters[delim_index].stack.push_back((
        start,
        start + length,
        is_ambiguous,
        length,
    ));

    // Pair tokens until the stack is empty or we can no longer find tokens.
    while processor.any_stack(None) {
        let m2 = processor.search(data, end);
        let Some((m2_start, m2_end, kind, _)) = m2 else {
            break;
        };
        let token = data.chars().nth(m2_start).unwrap_or('*').to_string();
        delim_index = processor
            .delimiters
            .iter()
            .position(|d| d.token == token)
            .unwrap_or(0);
        start = m2_start;
        end = m2_end;

        // Get the current and last delimiter size.
        let mut current = end - start;

        // Some delimiters may be ambiguous and look like both a start or an end.
        let mut is_start = kind != Boundary::End;
        let mut is_end = !is_start || kind != Boundary::Start;
        let is_ambiguous = is_start && is_end;

        let mut last = processor.delimiters[delim_index]
            .stack
            .back()
            .map(|e| e.3)
            .unwrap_or(0);

        // Looking for closing tokens: `*em*`, `**strong**`, `***strong,em***`,
        // `*em**`, `*em***`, `**strong***`. Avoid ambiguous tokens that could be
        // a start or an end: consume starts until the end token is consumed.
        if !processor.delimiters[delim_index].stack.is_empty()
            && is_end
            && ((!is_ambiguous && current > last) || current == last || current >= 3)
        {
            is_start = false;

            // Consume previous points until the delimiter is consumed.
            let original = current;
            while !processor.delimiters[delim_index].stack.is_empty()
                && current > 0
                && last <= current
            {
                let delimiter = processor.delimiters[delim_index].stack.pop_back().unwrap();
                let size = (delimiter.3).min(
                    if processor.delimiters[delim_index].tag_count == 2 && delimiter.3 == 3 {
                        1
                    } else {
                        processor.delimiters[delim_index].max_size
                    },
                );
                processor.add_region(
                    delim_index,
                    delimiter.1 - size,
                    delimiter.1,
                    start,
                    start + size,
                    size,
                );
                start += size;
                current -= size;
                let new = if size < delimiter.3
                    && (!processor.delimiters[delim_index].double
                        || (delimiter.3 - size) != 1)
                {
                    delimiter.3 - size
                } else {
                    0
                };
                if new > 0 {
                    processor.delimiters[delim_index]
                        .stack
                        .push_back((delimiter.0, delimiter.1 - size, delimiter.2, new));
                }
                if processor.delimiters[delim_index].stack.is_empty() {
                    if processor.any_stack(Some(delim_index)) {
                        processor.delimiters[delim_index].reset();
                        continue;
                    }
                    is_end = false;
                    break;
                }
                last = processor.delimiters[delim_index]
                    .stack
                    .back()
                    .map(|e| e.3)
                    .unwrap_or(0);
            }

            // Should the remainder be treated as a new start?
            if original >= 3 && current > 0 && is_ambiguous {
                processor.delimiters[delim_index].stack.push_back((
                    m2_start + (original - current),
                    end,
                    false,
                    current,
                ));
                is_end = false;
            } else {
                // Do we still have more to consume?
                is_end = current > 0
                    && !processor.delimiters[delim_index].stack.is_empty()
                    && last > current;
            }
        }

        // Looking for `***em*`, `***strong**` and `**em*`.
        if !processor.delimiters[delim_index].stack.is_empty()
            && is_end
            && (last >= 3 || !is_ambiguous)
            && last > current
        {
            let mut delimiter = processor.delimiters[delim_index].stack.pop_back().unwrap();

            // Don't pair with an ambiguous opening.
            while !processor.delimiters[delim_index].stack.is_empty()
                && delimiter.3 != 3
                && delimiter.2
            {
                delimiter = processor.delimiters[delim_index].stack.pop_back().unwrap();
                last = delimiter.3;
            }

            if delimiter.2 && delimiter.3 != 3 {
                if processor.any_stack(Some(delim_index)) {
                    processor.delimiters[delim_index].reset();
                    continue;
                }
                break;
            }

            // Create new regions.
            is_start = false;
            let (mut ds, mut de) = (delimiter.0, delimiter.1);
            while current > 0 && (!processor.delimiters[delim_index].double || current != 1) {
                let size = current.min(
                    if processor.delimiters[delim_index].tag_count == 2 && current == 3 {
                        1
                    } else {
                        processor.delimiters[delim_index].max_size
                    },
                );
                let new = last.saturating_sub(size);
                processor.add_region(
                    delim_index,
                    ds + new,
                    de,
                    start,
                    start + size,
                    size,
                );
                start += size;
                current -= size;
                last -= size;
                de -= size;
            }
            if last > 0 && (!processor.delimiters[delim_index].double || last > 1) {
                processor.delimiters[delim_index]
                    .stack
                    .push_back((ds, de, false, last));
            }
        }

        // Find opening tokens: `*em ...*`, `**strong ...*`, `***em ...*`.
        if is_start && (!processor.delimiters[delim_index].double || current != 1) {
            processor.delimiters[delim_index]
                .stack
                .push_back((start, end, is_ambiguous, current));
        }
    }

    // Combine the stacks and order them.
    for index in 0..processor.delimiters.len() {
        let stack = processor.delimiters[index].stack.clone();
        processor.stack.extend(stack);
    }
    processor.stack.sort_by_key(|x| x.0);

    // Build the HTML elements.
    if !processor.regions.is_empty() {
        // Regions may be out of order.
        processor.regions.sort_by_key(|r| r.a);
        let start = processor.regions[0].a;
        let end = processor.regions[0].c;
        let (el, count) = processor.build_element(data, 0, 0, ctx.tree);
        processor.increment_next_position(start, count);
        return match el {
            Some(el) => Handled::Node(StashValue::Element(el), start, end),
            None => Handled::Skip(end),
        };
    }

    // We failed to pair any valid start/end delimiters: avoid the parsed range
    // on the next pass.
    let end = processor.stack.last().map(|e| e.1).unwrap_or(m_end);
    processor.reset();
    Handled::Skip(end)
}

impl DelimiterProcessor {
    /// `_build_element`: build the elements the regions represent.
    ///
    /// Returns the outermost element and the number of regions consumed.
    #[allow(clippy::too_many_lines)]
    pub fn build_element(
        &mut self,
        data: &str,
        start: usize,
        offset: usize,
        tree: &mut crate::tree::Tree,
    ) -> (Option<crate::tree::NodeId>, usize) {
        let regions = self.regions.clone();
        let end = regions.len();
        let mut el: Option<crate::tree::NodeId> = None;
        let mut last: Option<crate::tree::NodeId> = None;
        let mut previous: Option<Region> = None;

        let mut outer: Vec<crate::tree::NodeId> = Vec::new();
        let mut outer_r: Vec<Region> = Vec::new();

        // Iterate the regions, creating the elements they represent.
        let mut idx = 0;
        for i in start..end {
            idx += 1;
            let r = &regions[i];
            // Not contained within the region we started at.
            if r.a >= regions[start].c {
                idx -= 1;
                break;
            }

            // Get the appropriate element: a size of 2 is the outer (strong)
            // tag, anything else the inner (emphasis) tag.
            let tag = if r.size == 2 { &r.tags.0 } else { &r.tags.1 };
            let el1 = tree.create(tag);

            // Populate the elements with their text.
            if idx > 1 {
                let previous = previous.clone().unwrap();
                if tree.text(el1).is_none() {
                    let text = if previous.b < r.a {
                        crate::pytext::py_slice(data, previous.b + offset, previous.c + offset)
                    } else {
                        crate::pytext::py_slice(data, previous.b + offset, r.a + offset)
                    };
                    tree.set_text(el1, text);
                }
                let last_id = last.unwrap();
                let outer_last = *outer.last().unwrap_or(&el1);
                if last_id != outer_last && tree.tail(last_id).is_none() {
                    let outer_region = outer_r.last().cloned().unwrap();
                    if r.a < outer_region.d {
                        let text =
                            crate::pytext::py_slice(data, previous.d + offset, r.a + offset);
                        tree.set_tail(last_id, text);
                    } else {
                        let text = crate::pytext::py_slice(
                            data,
                            previous.d + offset,
                            outer_region.b + offset,
                        );
                        tree.set_tail(last_id, text);
                        let tail_text =
                            crate::pytext::py_slice(data, outer_region.d + offset, r.a + offset);
                        tree.set_tail(outer_last, tail_text);
                    }
                }
            }

            if el.is_none() {
                // First element.
                el = Some(el1);
                last = Some(el1);
                outer.push(el1);
                outer_r.push(r.clone());
            } else {
                // Is the current outer element no longer wrapping this one?
                while outer_r.len() > 1 && r.d > outer_r.last().unwrap().d {
                    outer.pop();
                    outer_r.pop();
                }
                let parent = *outer.last().unwrap_or(&el1);
                tree.append(parent, el1);

                // Is this element wrapping the next?
                if i + 1 < end && r.d > regions[i + 1].d {
                    outer.push(el1);
                    outer_r.push(r.clone());
                }
                // Track the last element we parsed.
                last = Some(el1);
            }
            // Track the previous region.
            previous = Some(r.clone());
        }

        // Populate the remaining elements with their text.
        while !outer.is_empty() {
            let region = previous
                .clone()
                .or_else(|| regions.first().cloned())
                .unwrap_or_default();
            let last_id = last.unwrap_or_default();
            if tree.text(last_id).is_none() {
                let text = crate::pytext::py_slice(data, region.b + offset, region.c + offset);
                tree.set_text(last_id, text);
            }
            let outer_last = *outer.last().unwrap_or(&last_id);
            if tree.tail(last_id).is_none() && last_id != outer_last {
                let outer_region = outer_r.last().cloned().unwrap_or_default();
                let text =
                    crate::pytext::py_slice(data, region.d + offset, outer_region.c + offset);
                tree.set_tail(last_id, text);
            }
            last = outer.pop();
            previous = outer_r.pop();
        }
        (el, idx)
    }
}
