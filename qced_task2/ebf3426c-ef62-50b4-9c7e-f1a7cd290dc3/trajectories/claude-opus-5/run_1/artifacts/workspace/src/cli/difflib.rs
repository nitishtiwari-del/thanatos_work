//! The part of Python's `difflib` that Click uses to suggest a replacement for
//! an unrecognised option: `get_close_matches`, built on
//! `SequenceMatcher.ratio`.

use std::collections::HashMap;

/// `SequenceMatcher(None, a, b).ratio()` for sequences of characters.
fn ratio(a: &[char], b: &[char]) -> f64 {
    let total = a.len() + b.len();
    if total == 0 {
        return 1.0;
    }
    let matches = matching_total(a, b);
    2.0 * matches as f64 / total as f64
}

/// Sum of the sizes of `get_matching_blocks()`.
fn matching_total(a: &[char], b: &[char]) -> usize {
    // Index of each element of `b`. Python's `autojunk` heuristic only kicks in
    // for sequences of 200 elements or more, which option names never reach.
    let mut b2j: HashMap<char, Vec<usize>> = HashMap::new();
    for (i, c) in b.iter().enumerate() {
        b2j.entry(*c).or_default().push(i);
    }
    let mut total = 0usize;
    // Iterative version of `get_matching_blocks`'s queue walk.
    let mut queue = vec![(0usize, a.len(), 0usize, b.len())];
    while let Some((alo, ahi, blo, bhi)) = queue.pop() {
        let (i, j, k) = find_longest_match(a, &b2j, alo, ahi, blo, bhi);
        if k == 0 {
            continue;
        }
        total += k;
        if alo < i && blo < j {
            queue.push((alo, i, blo, j));
        }
        if i + k < ahi && j + k < bhi {
            queue.push((i + k, ahi, j + k, bhi));
        }
    }
    total
}

/// `SequenceMatcher.find_longest_match`.
fn find_longest_match(
    a: &[char],
    b2j: &HashMap<char, Vec<usize>>,
    alo: usize,
    ahi: usize,
    blo: usize,
    bhi: usize,
) -> (usize, usize, usize) {
    let (mut besti, mut bestj, mut bestsize) = (alo, blo, 0usize);
    let mut j2len: HashMap<usize, usize> = HashMap::new();
    for i in alo..ahi {
        let mut newj2len: HashMap<usize, usize> = HashMap::new();
        if let Some(indices) = b2j.get(&a[i]) {
            for &j in indices {
                if j < blo {
                    continue;
                }
                if j >= bhi {
                    break;
                }
                let k = j2len.get(&j.wrapping_sub(1)).copied().unwrap_or(0) + 1;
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
    (besti, bestj, bestsize)
}

/// `difflib.get_close_matches(word, possibilities, n=3, cutoff=0.6)`.
pub fn get_close_matches(word: &str, possibilities: &[String]) -> Vec<String> {
    let n = 3usize;
    let cutoff = 0.6f64;
    let b: Vec<char> = word.chars().collect();
    let mut scored: Vec<(f64, String)> = Vec::new();
    for candidate in possibilities {
        let a: Vec<char> = candidate.chars().collect();
        let r = ratio(&a, &b);
        if r >= cutoff {
            scored.push((r, candidate.clone()));
        }
    }
    // `heapq.nlargest` orders by (ratio, string) descending.
    scored.sort_by(|x, y| {
        y.0.partial_cmp(&x.0)
            .unwrap_or(std::cmp::Ordering::Equal)
            .then_with(|| y.1.cmp(&x.1))
    });
    scored.truncate(n);
    scored.into_iter().map(|(_, s)| s).collect()
}

/// Click's `_format_possibilities`.
pub fn format_possibilities(possibilities: &[String]) -> String {
    let mut sorted = possibilities.to_vec();
    sorted.sort();
    let joined = sorted
        .iter()
        .map(|p| format!("'{}'", p))
        .collect::<Vec<_>>()
        .join(", ");
    if sorted.len() == 1 {
        format!("Did you mean {}?", joined)
    } else {
        format!("(Did you mean one of: {}?)", joined)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn suggests_similar_options() {
        let options: Vec<String> = ["--nl", "--arrays", "--csv", "--tsv", "--no-headers"]
            .iter()
            .map(|s| s.to_string())
            .collect();
        assert_eq!(get_close_matches("--nope", &options), vec!["--nl"]);
    }

    #[test]
    fn ratio_matches_python() {
        let a: Vec<char> = "--nope".chars().collect();
        let b: Vec<char> = "--nl".chars().collect();
        // Python: SequenceMatcher(None, '--nope', '--nl').ratio() == 0.6
        assert!((ratio(&a, &b) - 0.6).abs() < 1e-12);
    }
}
