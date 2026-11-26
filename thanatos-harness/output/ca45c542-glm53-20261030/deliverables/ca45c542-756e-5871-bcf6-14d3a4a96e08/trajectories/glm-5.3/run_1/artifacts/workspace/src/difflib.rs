//! A port of the parts of python's `difflib` that this program uses:
//! `SequenceMatcher`, `unified_diff`, and `get_close_matches`.

use std::collections::HashMap;

/// A triple `(a, b, size)` describing a matching block.
#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord)]
struct Match {
    a: usize,
    b: usize,
    size: usize,
}

/// The elements of the sequences that a matcher compares.
trait Element: std::hash::Hash + PartialEq + Eq + Clone {}

impl<T: std::hash::Hash + PartialEq + Eq + Clone> Element for T {}

/// An opcode describing how to turn `a` into `b`.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct Opcode {
    pub tag: OpcodeTag,
    pub i1: usize,
    pub i2: usize,
    pub j1: usize,
    pub j2: usize,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum OpcodeTag {
    Replace,
    Delete,
    Insert,
    Equal,
}

/// A sequence matcher that compares pairs of sequences of lines.
///
/// The algorithm is the "gestalt pattern matching" algorithm: find the longest
/// contiguous matching subsequence, then apply the same idea recursively to
/// the pieces to the left and to the right of the match.  This does not yield
/// minimal edit sequences, but does tend to yield matches that look right to
/// people.
struct SequenceMatcher<'a, T: Element> {
    a: &'a [T],
    b: &'a [T],
    /// For each element in b, the indices at which it appears.
    b2j: HashMap<&'a T, Vec<usize>>,
    /// Whether the automatic junk heuristic is enabled.
    autojunk: bool,
}

impl<'a, T: Element> SequenceMatcher<'a, T> {
    /// Creates a matcher for the two sequences, with the automatic junk
    /// heuristic enabled.
    pub fn new(a: &'a [T], b: &'a [T]) -> Self {
        let mut matcher = Self {
            a,
            b,
            b2j: HashMap::new(),
            autojunk: true,
        };
        matcher.chain_b();
        matcher
    }

    /// Builds the map from elements of b to the indices at which they appear.
    ///
    /// Popular elements -- elements that account for more than 1% of the
    /// total elements and appear more than 1 + 1% of the time, when the
    /// sequence is at least 200 elements -- are dropped from the map.  This
    /// adaptive notion of semi-junk yields an enormous speedup when comparing
    /// files with hundreds of similar lines.
    fn chain_b(&mut self) {
        for (i, elt) in self.b.iter().enumerate() {
            self.b2j.entry(elt).or_default().push(i);
        }

        if self.autojunk && self.b.len() >= 200 {
            let ntest = self.b.len() / 100 + 1;
            self.b2j.retain(|_, idxs| idxs.len() <= ntest);
        }
    }

    /// Finds the longest matching block in a[alo..ahi] and b[blo..bhi].
    ///
    /// Of all maximal matching blocks, returns one that starts earliest in a,
    /// and of all those that start earliest in a, the one that starts
    /// earliest in b.
    fn find_longest_match(&self, alo: usize, ahi: usize, blo: usize, bhi: usize) -> Match {
        let mut besti = alo;
        let mut bestj = blo;
        let mut bestsize = 0;

        // during an iteration of the loop, j2len[j] holds the length of the
        // longest match ending with a[i-1] and b[j]
        let mut j2len: HashMap<usize, usize> = HashMap::new();
        for i in alo..ahi {
            let mut newj2len: HashMap<usize, usize> = HashMap::new();
            if let Some(indices) = self.b2j.get(&self.a[i]) {
                for &j in indices {
                    // a[i] matches b[j]
                    if j < blo {
                        continue;
                    }
                    if j >= bhi {
                        break;
                    }
                    let k = j2len.get(&(j.wrapping_sub(1))).copied().unwrap_or(0) + 1;
                    newj2len.insert(j, k);
                    if k > bestsize {
                        besti = i + 1 - k;
                        bestj = j + 1 - k;
                        bestsize = k;
                    }
                }
            }
            j2len = newj2len;
        }

        // extend the best by non-junk elements on each end; in particular,
        // "popular" non-junk elements aren't in b2j, which greatly speeds the
        // inner loop above, but also means "the best" match so far doesn't
        // contain any popular elements
        while besti > alo && bestj > blo && self.a[besti - 1] == self.b[bestj - 1] {
            besti -= 1;
            bestj -= 1;
            bestsize += 1;
        }
        while besti + bestsize < ahi
            && bestj + bestsize < bhi
            && self.a[besti + bestsize] == self.b[bestj + bestsize]
        {
            bestsize += 1;
        }

        Match {
            a: besti,
            b: bestj,
            size: bestsize,
        }
    }

    /// Returns the triples describing matching subsequences.  The triples
    /// are monotonically increasing in both sequences, adjacent triples never
    /// describe adjacent equal blocks, and the last triple is a dummy,
    /// `(len(a), len(b), 0)`.
    fn get_matching_blocks(&self) -> Vec<Match> {
        let la = self.a.len();
        let lb = self.b.len();

        // This is most naturally expressed as a recursive algorithm, but at
        // least one user bumped into extreme use cases that exceeded the
        // recursion limit, so we maintain a queue of blocks we still need to
        // look at, and sort the partial results at the end.
        let mut queue: Vec<(usize, usize, usize, usize)> = vec![(0, la, 0, lb)];
        let mut matching_blocks: Vec<Match> = Vec::new();
        while let Some((alo, ahi, blo, bhi)) = queue.pop() {
            let m = self.find_longest_match(alo, ahi, blo, bhi);
            // a[alo..i] vs b[blo..j] unknown
            // a[i..i+k] same as b[j..j+k]
            // a[i+k..ahi] vs b[j+k..bhi] unknown
            if m.size > 0 {
                matching_blocks.push(m);
                if alo < m.a && blo < m.b {
                    queue.push((alo, m.a, blo, m.b));
                }
                if m.a + m.size < ahi && m.b + m.size < bhi {
                    queue.push((m.a + m.size, ahi, m.b + m.size, bhi));
                }
            }
        }
        matching_blocks.sort();

        // It's possible that we have adjacent equal blocks in the
        // matching_blocks list now, so collapse them.
        let mut non_adjacent: Vec<Match> = Vec::new();
        let (mut i1, mut j1, mut k1) = (0, 0, 0);
        for m in matching_blocks {
            // Is this block adjacent to (i1, j1, k1)?
            if i1 + k1 == m.a && j1 + k1 == m.b {
                // Yes, so collapse them: this just increases the length of
                // the first block.
                k1 += m.size;
            } else {
                // Not adjacent.  Remember the first block, and make the
                // second block the new block to compare against.
                if k1 > 0 {
                    non_adjacent.push(Match {
                        a: i1,
                        b: j1,
                        size: k1,
                    });
                }
                i1 = m.a;
                j1 = m.b;
                k1 = m.size;
            }
        }
        if k1 > 0 {
            non_adjacent.push(Match {
                a: i1,
                b: j1,
                size: k1,
            });
        }
        non_adjacent.push(Match {
            a: la,
            b: lb,
            size: 0,
        });

        non_adjacent
    }

    /// Returns the opcodes describing how to turn a into b.
    pub fn get_opcodes(&self) -> Vec<Opcode> {
        let mut answer: Vec<Opcode> = Vec::new();
        let mut i = 0;
        let mut j = 0;
        for m in self.get_matching_blocks() {
            // we need to pump out a diff to change a[i..ai] into b[j..bj],
            // pump out the matching block, and move (i, j) beyond the match
            let tag = if i < m.a && j < m.b {
                Some(OpcodeTag::Replace)
            } else if i < m.a {
                Some(OpcodeTag::Delete)
            } else if j < m.b {
                Some(OpcodeTag::Insert)
            } else {
                None
            };
            if let Some(tag) = tag {
                answer.push(Opcode {
                    tag,
                    i1: i,
                    i2: m.a,
                    j1: j,
                    j2: m.b,
                });
            }
            i = m.a + m.size;
            j = m.b + m.size;
            if m.size > 0 {
                answer.push(Opcode {
                    tag: OpcodeTag::Equal,
                    i1: m.a,
                    i2: i,
                    j1: m.b,
                    j2: j,
                });
            }
        }
        answer
    }

    /// Isolates change clusters by eliminating ranges with no changes.
    /// Returns groups of opcodes with up to `n` lines of context.
    pub fn get_grouped_opcodes(&self, n: usize) -> Vec<Vec<Opcode>> {
        let mut codes = self.get_opcodes();
        if codes.is_empty() {
            codes = vec![Opcode {
                tag: OpcodeTag::Equal,
                i1: 0,
                i2: 1,
                j1: 0,
                j2: 1,
            }];
        }
        // fixup leading and trailing groups if they show no changes
        if codes[0].tag == OpcodeTag::Equal {
            let first = codes[0];
            codes[0] = Opcode {
                tag: first.tag,
                i1: first.i1.max(first.i2.saturating_sub(n)),
                i2: first.i2,
                j1: first.j1.max(first.j2.saturating_sub(n)),
                j2: first.j2,
            };
        }
        if codes[codes.len() - 1].tag == OpcodeTag::Equal {
            let last_idx = codes.len() - 1;
            let last = codes[last_idx];
            codes[last_idx] = Opcode {
                tag: last.tag,
                i1: last.i1,
                i2: last.i2.min(last.i1 + n),
                j1: last.j1,
                j2: last.j2.min(last.j1 + n),
            };
        }

        let nn = n * 2;
        let mut groups: Vec<Vec<Opcode>> = Vec::new();
        let mut group: Vec<Opcode> = Vec::new();
        for code in codes {
            // end the current group and start a new one whenever there is a
            // large range with no changes
            if code.tag == OpcodeTag::Equal && code.i2 - code.i1 > nn {
                group.push(Opcode {
                    tag: code.tag,
                    i1: code.i1,
                    i2: code.i2.min(code.i1 + n),
                    j1: code.j1,
                    j2: code.j2.min(code.j1 + n),
                });
                groups.push(std::mem::take(&mut group));
                group.push(Opcode {
                    tag: code.tag,
                    i1: code.i1.max(code.i2 - n),
                    i2: code.i2,
                    j1: code.j1.max(code.j2 - n),
                    j2: code.j2,
                });
            } else {
                group.push(code);
            }
        }
        if !(group.len() == 1 && group[0].tag == OpcodeTag::Equal) {
            groups.push(group);
        }
        groups
    }

    /// A measure of the sequences' similarity, in [0, 1].
    fn ratio(&self) -> f64 {
        let matches: usize = self.get_matching_blocks().iter().map(|m| m.size).sum();
        calculate_ratio(matches, self.a.len() + self.b.len())
    }

    /// An upper bound on [`SequenceMatcher::ratio`], quickly.
    fn real_quick_ratio(&self) -> f64 {
        let la = self.a.len();
        let lb = self.b.len();
        calculate_ratio(la.min(lb), la + lb)
    }

    /// An upper bound on [`SequenceMatcher::ratio`], somewhat less quickly.
    fn quick_ratio(&self) -> f64 {
        // the number of times each element appears in b
        let mut fullbcount: HashMap<&T, usize> = HashMap::new();
        for elt in self.b {
            *fullbcount.entry(elt).or_insert(0) += 1;
        }
        // the number of each element of a that is still available for matching
        let mut avail: HashMap<&T, i64> = HashMap::new();
        let mut matches = 0usize;
        for elt in self.a {
            let numb = match avail.get(elt) {
                Some(numb) => *numb,
                None => fullbcount.get(elt).copied().unwrap_or(0) as i64,
            };
            avail.insert(elt, numb - 1);
            if numb > 0 {
                matches += 1;
            }
        }
        calculate_ratio(matches, self.a.len() + self.b.len())
    }
}

fn calculate_ratio(matches: usize, length: usize) -> f64 {
    if length > 0 {
        2.0 * matches as f64 / length as f64
    } else {
        1.0
    }
}

/// Compare two sequences of lines, and generate the delta as a unified diff.
///
/// Every line in the output ends with a newline, unless the corresponding
/// input line did not, in which case a `\ No newline at end of file` line
/// follows it.
pub fn unified_diff(a: &[String], b: &[String], fromfile: &str, tofile: &str) -> Vec<String> {
    let mut output: Vec<String> = Vec::new();
    let mut started = false;
    for group in SequenceMatcher::new(a, b).get_grouped_opcodes(3) {
        if !started {
            started = true;
            output.push(format!("--- {fromfile}\t(Source Query)\n"));
            output.push(format!("+++ {tofile}\t(Formatted Query)\n"));
        }
        let first = &group[0];
        let last = &group[group.len() - 1];
        output.push(format!(
            "@@ -{} +{} @@\n",
            format_range_unified(first.i1, last.i2),
            format_range_unified(first.j1, last.j2)
        ));
        for code in group {
            match code.tag {
                OpcodeTag::Equal => {
                    for line in &a[code.i1..code.i2] {
                        output.push(format!(" {line}"));
                    }
                }
                OpcodeTag::Replace | OpcodeTag::Delete => {
                    for line in &a[code.i1..code.i2] {
                        output.push(format!("-{line}"));
                    }
                }
                OpcodeTag::Insert => {}
            }
            if matches!(code.tag, OpcodeTag::Replace | OpcodeTag::Insert) {
                for line in &b[code.j1..code.j2] {
                    output.push(format!("+{line}"));
                }
            }
        }
    }
    output
}

/// Converts a range to the "ed" format: lines start numbering with one, and
/// empty ranges begin at the line just before the range.
fn format_range_unified(start: usize, stop: usize) -> String {
    let beginning = start + 1;
    let length = stop - start;
    if length == 1 {
        format!("{beginning}")
    } else if length == 0 {
        format!("{},{}", beginning - 1, length)
    } else {
        format!("{beginning},{length}")
    }
}

/// Uses [`SequenceMatcher`] to return a list of the best "good enough"
/// matches for `word` among `possibilities`.
pub fn get_close_matches(word: &str, possibilities: &[String]) -> Vec<String> {
    let n = 3;
    let cutoff = 0.6;
    // the original program compares the characters of the strings
    let word_chars: Vec<char> = word.chars().collect();
    let mut result: Vec<(f64, &str)> = Vec::new();
    for x in possibilities {
        let x_chars: Vec<char> = x.chars().collect();
        let s = SequenceMatcher::new(&x_chars, &word_chars);
        if s.real_quick_ratio() >= cutoff && s.quick_ratio() >= cutoff && s.ratio() >= cutoff {
            result.push((s.ratio(), x));
        }
    }

    // move the best scorers to the head of the list, and strip the scores
    result.sort_by(|a, b| {
        b.0.partial_cmp(&a.0)
            .unwrap_or(std::cmp::Ordering::Equal)
            .then_with(|| b.1.cmp(a.1))
    });
    result
        .into_iter()
        .take(n)
        .map(|(_, x)| x.to_owned())
        .collect()
}
