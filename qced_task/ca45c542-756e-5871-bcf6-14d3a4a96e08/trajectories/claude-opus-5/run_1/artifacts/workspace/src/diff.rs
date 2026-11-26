//! A port of the parts of Python's `difflib` that the report needs, so that
//! `--diff` output matches the original byte for byte.

use std::collections::HashMap;
use std::hash::Hash;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Tag {
    Equal,
    Replace,
    Delete,
    Insert,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Opcode {
    pub tag: Tag,
    pub i1: usize,
    pub i2: usize,
    pub j1: usize,
    pub j2: usize,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
struct Match {
    a: usize,
    b: usize,
    size: usize,
}

/// A port of `difflib.SequenceMatcher` with `isjunk=None` and autojunk
/// enabled, which is how `difflib.unified_diff` uses it.
struct SequenceMatcher<'a, T: Eq + Hash> {
    a: &'a [T],
    b: &'a [T],
    /// For each element of b, the indices where it occurs; popular elements
    /// are left out when b is long enough (difflib's "autojunk" heuristic).
    b2j: HashMap<&'a T, Vec<usize>>,
}

impl<'a, T: Eq + Hash> SequenceMatcher<'a, T> {
    fn new(a: &'a [T], b: &'a [T]) -> Self {
        let mut b2j: HashMap<&T, Vec<usize>> = HashMap::new();
        for (i, elt) in b.iter().enumerate() {
            b2j.entry(elt).or_default().push(i);
        }

        let n = b.len();
        if n >= 200 {
            let ntest = n / 100 + 1;
            b2j.retain(|_, indices| indices.len() <= ntest);
        }

        SequenceMatcher { a, b, b2j }
    }

    /// Find the longest matching block in `a[alo..ahi]` and `b[blo..bhi]`.
    fn find_longest_match(&self, alo: usize, ahi: usize, blo: usize, bhi: usize) -> Match {
        let (mut besti, mut bestj, mut bestsize) = (alo, blo, 0usize);

        // j2len[j] = length of the longest match ending with a[i-1] and b[j-1]
        let mut j2len: HashMap<usize, usize> = HashMap::new();
        for i in alo..ahi {
            let mut newj2len: HashMap<usize, usize> = HashMap::new();
            if let Some(indices) = self.b2j.get(&self.a[i]) {
                for &j in indices {
                    if j < blo {
                        continue;
                    }
                    if j >= bhi {
                        break;
                    }
                    let k = j
                        .checked_sub(1)
                        .and_then(|prev| j2len.get(&prev).copied())
                        .unwrap_or(0)
                        + 1;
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

        // Extend the best match with elements that were left out of b2j
        // because they are popular; with isjunk=None nothing is junk, so only
        // the first pair of loops in difflib applies.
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

    fn get_matching_blocks(&self) -> Vec<Match> {
        let (la, lb) = (self.a.len(), self.b.len());

        let mut queue = vec![(0, la, 0, lb)];
        let mut matching_blocks: Vec<Match> = Vec::new();
        while let Some((alo, ahi, blo, bhi)) = queue.pop() {
            let m = self.find_longest_match(alo, ahi, blo, bhi);
            if m.size > 0 {
                if alo < m.a && blo < m.b {
                    queue.push((alo, m.a, blo, m.b));
                }
                matching_blocks.push(m);
                if m.a + m.size < ahi && m.b + m.size < bhi {
                    queue.push((m.a + m.size, ahi, m.b + m.size, bhi));
                }
            }
        }
        matching_blocks.sort_by_key(|m| (m.a, m.b, m.size));

        // Collapse adjacent equal blocks
        let mut non_adjacent: Vec<Match> = Vec::new();
        let (mut i1, mut j1, mut k1) = (0usize, 0usize, 0usize);
        for m in matching_blocks {
            if i1 + k1 == m.a && j1 + k1 == m.b {
                k1 += m.size;
            } else {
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

    fn get_opcodes(&self) -> Vec<Opcode> {
        let mut i = 0;
        let mut j = 0;
        let mut answer: Vec<Opcode> = Vec::new();
        for m in self.get_matching_blocks() {
            let tag = if i < m.a && j < m.b {
                Some(Tag::Replace)
            } else if i < m.a {
                Some(Tag::Delete)
            } else if j < m.b {
                Some(Tag::Insert)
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
                    tag: Tag::Equal,
                    i1: m.a,
                    i2: i,
                    j1: m.b,
                    j2: j,
                });
            }
        }
        answer
    }

    /// A measure of the sequences' similarity in [0, 1], like difflib's
    /// `SequenceMatcher.ratio`.
    fn ratio(&self) -> f64 {
        let matches: usize = self.get_matching_blocks().iter().map(|m| m.size).sum();
        let total = self.a.len() + self.b.len();
        if total == 0 {
            1.0
        } else {
            2.0 * matches as f64 / total as f64
        }
    }

    /// Isolate change clusters by eliminating ranges with no changes.
    fn get_grouped_opcodes(&self, n: usize) -> Vec<Vec<Opcode>> {
        let mut codes = self.get_opcodes();
        if codes.is_empty() {
            codes = vec![Opcode {
                tag: Tag::Equal,
                i1: 0,
                i2: 1,
                j1: 0,
                j2: 1,
            }];
        }
        if codes[0].tag == Tag::Equal {
            let code = codes[0];
            codes[0] = Opcode {
                tag: code.tag,
                i1: code.i1.max(code.i2.saturating_sub(n)),
                i2: code.i2,
                j1: code.j1.max(code.j2.saturating_sub(n)),
                j2: code.j2,
            };
        }
        let last = codes.len() - 1;
        if codes[last].tag == Tag::Equal {
            let code = codes[last];
            codes[last] = Opcode {
                tag: code.tag,
                i1: code.i1,
                i2: code.i2.min(code.i1 + n),
                j1: code.j1,
                j2: code.j2.min(code.j1 + n),
            };
        }

        let nn = n + n;
        let mut groups: Vec<Vec<Opcode>> = Vec::new();
        let mut group: Vec<Opcode> = Vec::new();
        for code in codes {
            let mut code = code;
            if code.tag == Tag::Equal && code.i2 - code.i1 > nn {
                group.push(Opcode {
                    tag: code.tag,
                    i1: code.i1,
                    i2: code.i2.min(code.i1 + n),
                    j1: code.j1,
                    j2: code.j2.min(code.j1 + n),
                });
                groups.push(std::mem::take(&mut group));
                code.i1 = code.i1.max(code.i2.saturating_sub(n));
                code.j1 = code.j1.max(code.j2.saturating_sub(n));
            }
            group.push(code);
        }
        if !group.is_empty() && !(group.len() == 1 && group[0].tag == Tag::Equal) {
            groups.push(group);
        }
        groups
    }
}

/// Convert a range into the "start,length" form a unified diff uses.
fn format_range_unified(start: usize, stop: usize) -> String {
    let mut beginning = start + 1;
    let length = stop - start;
    if length == 1 {
        return beginning.to_string();
    }
    if length == 0 {
        beginning -= 1;
    }
    format!("{beginning},{length}")
}

/// Compare two sequences of lines; generate the delta as a unified diff, like
/// `difflib.unified_diff`.
#[allow(clippy::too_many_arguments)]
pub fn unified_diff(
    a: &[&str],
    b: &[&str],
    from_file: &str,
    to_file: &str,
    from_file_date: &str,
    to_file_date: &str,
    n: usize,
) -> Vec<String> {
    let mut out: Vec<String> = Vec::new();
    let matcher = SequenceMatcher::new(a, b);
    let mut started = false;
    for group in matcher.get_grouped_opcodes(n) {
        if !started {
            started = true;
            out.push(format!("--- {from_file}\t{from_file_date}\n"));
            out.push(format!("+++ {to_file}\t{to_file_date}\n"));
        }

        let first = group[0];
        let last = group[group.len() - 1];
        let file1_range = format_range_unified(first.i1, last.i2);
        let file2_range = format_range_unified(first.j1, last.j2);
        out.push(format!("@@ -{file1_range} +{file2_range} @@\n"));

        for code in group {
            if code.tag == Tag::Equal {
                for line in &a[code.i1..code.i2] {
                    out.push(format!(" {line}"));
                }
                continue;
            }
            if matches!(code.tag, Tag::Replace | Tag::Delete) {
                for line in &a[code.i1..code.i2] {
                    out.push(format!("-{line}"));
                }
            }
            if matches!(code.tag, Tag::Replace | Tag::Insert) {
                for line in &b[code.j1..code.j2] {
                    out.push(format!("+{line}"));
                }
            }
        }
    }
    out
}

/// Returns the best "good enough" matches for `word` among `possibilities`,
/// like `difflib.get_close_matches`.
pub fn get_close_matches(
    word: &str,
    possibilities: &[String],
    n: usize,
    cutoff: f64,
) -> Vec<String> {
    let b: Vec<char> = word.chars().collect();
    let mut scored: Vec<(f64, &String)> = Vec::new();
    for candidate in possibilities {
        let a: Vec<char> = candidate.chars().collect();
        let ratio = SequenceMatcher::new(&a, &b).ratio();
        if ratio >= cutoff {
            scored.push((ratio, candidate));
        }
    }
    // heapq.nlargest sorts by the whole tuple, so ties are broken by the
    // candidate, in descending order
    scored.sort_by(|left, right| {
        right
            .0
            .partial_cmp(&left.0)
            .unwrap_or(std::cmp::Ordering::Equal)
            .then_with(|| right.1.cmp(left.1))
    });
    scored
        .into_iter()
        .take(n)
        .map(|(_, candidate)| candidate.clone())
        .collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    fn lines(text: &str) -> Vec<&str> {
        crate::pyutil::splitlines_keepends(text)
    }

    #[test]
    fn diffs_a_changed_line() {
        let a = lines("select    1\n");
        let b = lines("select 1\n");
        assert_eq!(
            vec![
                "--- a.sql\t(Source Query)\n",
                "+++ a.sql\t(Formatted Query)\n",
                "@@ -1 +1 @@\n",
                "-select    1\n",
                "+select 1\n",
            ],
            unified_diff(
                &a,
                &b,
                "a.sql",
                "a.sql",
                "(Source Query)",
                "(Formatted Query)",
                3
            )
        );
    }

    #[test]
    fn diffs_nothing_when_the_lines_are_equal() {
        let a = lines("select 1\nfrom b\n");
        assert!(unified_diff(&a, &a, "a", "b", "c", "d", 3).is_empty());
    }

    #[test]
    fn groups_changes_with_three_lines_of_context() {
        let before: String = (1..=20).map(|i| format!("line {i}\n")).collect();
        let after = before.replace("line 10\n", "changed\n");
        let diff = unified_diff(
            &lines(&before),
            &lines(&after),
            "f",
            "f",
            "before",
            "after",
            3,
        );
        assert_eq!("@@ -7,7 +7,7 @@\n", diff[2]);
        assert_eq!(11, diff.len());
    }

    #[test]
    fn formats_ranges_like_difflib() {
        assert_eq!("1", format_range_unified(0, 1));
        assert_eq!("1,2", format_range_unified(0, 2));
        assert_eq!("0,0", format_range_unified(0, 0));
        assert_eq!("4,0", format_range_unified(4, 4));
    }

    #[test]
    fn finds_close_matches() {
        let options: Vec<String> = ["--exclude", "--encoding", "--check", "--diff"]
            .iter()
            .map(|s| s.to_string())
            .collect();
        assert_eq!(
            vec!["--exclude"],
            get_close_matches("--exclud", &options, 3, 0.6)
        );
        assert!(get_close_matches("--zzzzzz", &options, 3, 0.6).is_empty());
    }
}
