//! Port of `difflib.get_close_matches`, used by Click when it suggests an
//! alternative for an unknown option.

use std::collections::HashMap;

/// Sum of the sizes of all matching blocks between `a` and `b`.
fn total_matches(a: &[char], b: &[char]) -> usize {
    let mut b2j: HashMap<char, Vec<usize>> = HashMap::new();
    for (j, c) in b.iter().enumerate() {
        b2j.entry(*c).or_default().push(j);
    }

    // Iterative version of SequenceMatcher.get_matching_blocks(): the queue
    // holds the regions still to be examined.
    let mut queue = vec![(0usize, a.len(), 0usize, b.len())];
    let mut total = 0usize;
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
        if let Some(js) = b2j.get(&a[i]) {
            for &j in js {
                if j < blo {
                    continue;
                }
                if j >= bhi {
                    break;
                }
                let k = if j == 0 {
                    1
                } else {
                    j2len.get(&(j - 1)).copied().unwrap_or(0) + 1
                };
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

fn ratio(a: &[char], b: &[char]) -> f64 {
    let total = a.len() + b.len();
    if total == 0 {
        return 1.0;
    }
    2.0 * total_matches(a, b) as f64 / total as f64
}

/// `difflib.get_close_matches(word, possibilities, n=3, cutoff=0.6)`.
pub fn get_close_matches(word: &str, possibilities: &[String]) -> Vec<String> {
    let n = 3;
    let cutoff = 0.6;
    let b: Vec<char> = word.chars().collect();
    let mut scored: Vec<(f64, String)> = Vec::new();
    for candidate in possibilities {
        let a: Vec<char> = candidate.chars().collect();
        let r = ratio(&a, &b);
        if r >= cutoff {
            scored.push((r, candidate.clone()));
        }
    }
    // heapq.nlargest sorts by the whole tuple, descending.
    scored.sort_by(|x, y| {
        y.0.partial_cmp(&x.0)
            .unwrap_or(std::cmp::Ordering::Equal)
            .then_with(|| y.1.cmp(&x.1))
    });
    scored.truncate(n);
    scored.into_iter().map(|(_, s)| s).collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn matches_python_difflib() {
        let opts: Vec<String> = ["--fmt", "--nl", "--arrays", "--csv"]
            .iter()
            .map(|s| s.to_string())
            .collect();
        assert_eq!(get_close_matches("--foo", &opts), vec!["--fmt".to_string()]);
    }
}
