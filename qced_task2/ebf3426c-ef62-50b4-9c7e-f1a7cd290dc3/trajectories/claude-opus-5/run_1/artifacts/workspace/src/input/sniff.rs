//! A port of `csv.Sniffer`, used by `--sniff` and by the format detection in
//! `sqlite-utils memory`.

use super::Dialect;
use std::collections::HashMap;

/// `csv.Sniffer.preferred`.
const PREFERRED: &[char] = &[',', '\t', ';', ' ', ':'];

/// `csv.Sniffer().sniff(sample)`.
///
/// Returns `None` when the sniffer could not determine a delimiter, which is
/// where the original raises `csv.Error("Could not determine delimiter")`.
pub fn sniff(sample: &str) -> Option<Dialect> {
    let sample = sample.replace("\r\n", "\n").replace('\r', "\n");
    let (quotechar, delimiter) = guess_quote_and_delimiter(&sample);
    let quote = quotechar.unwrap_or('"');
    match delimiter {
        Some(delimiter) => Some(Dialect {
            delimiter,
            quotechar: quote,
            doublequote: has_doubled_quotes(&sample, delimiter, quote),
        }),
        None => guess_delimiter(&sample).map(|delimiter| Dialect {
            delimiter,
            quotechar: quote,
            // `_guess_delimiter` leaves `doublequote` at the dialect default.
            doublequote: true,
        }),
    }
}

/// The `doublequote` half of `_guess_quote_and_delimiter`: does any whole
/// quoted field contain a doubled quote?
fn has_doubled_quotes(data: &str, delimiter: char, quote: char) -> bool {
    let chars: Vec<char> = data.chars().collect();
    let mut i = 0usize;
    while i < chars.len() {
        // A field starts after a delimiter or at the start of a line.
        let at_field_start = i == 0 || chars[i - 1] == delimiter || chars[i - 1] == '\n';
        if !at_field_start {
            i += 1;
            continue;
        }
        let mut j = i;
        // Leading spaces are skipped unless the delimiter is itself a space.
        if delimiter != ' ' {
            while chars.get(j) == Some(&' ') {
                j += 1;
            }
        }
        if chars.get(j) != Some(&quote) {
            i += 1;
            continue;
        }
        // The body is a run of doubled quotes and non-quote characters.
        let mut k = j + 1;
        let mut doubled = false;
        while k < chars.len() {
            if chars[k] == quote {
                if chars.get(k + 1) == Some(&quote) {
                    doubled = true;
                    k += 2;
                    continue;
                }
                break;
            }
            k += 1;
        }
        if chars.get(k) == Some(&quote) {
            let after = chars.get(k + 1);
            let closes = matches!(after, None | Some('\n')) || after == Some(&delimiter);
            if closes && doubled {
                return true;
            }
            i = k + 1;
            continue;
        }
        i += 1;
    }
    false
}

/// One match of the quoted-field patterns.
struct QuotedMatch {
    quote: char,
    delimiter: Option<char>,
}

/// Could this character be a delimiter? (`[^\w\n"']` in the original.)
fn delimiter_candidate(c: char) -> bool {
    !(c.is_alphanumeric() || c == '_' || c == '\n' || c == '"' || c == '\'')
}

/// `_guess_quote_and_delimiter`: look for text enclosed in matching quotes
/// that is preceded and followed by the same character.
///
/// The original tries four patterns in order and stops at the first that
/// matches anything:
///   `,"...",` then `"...",` then `,"..."` then `"..."`.
fn guess_quote_and_delimiter(data: &str) -> (Option<char>, Option<char>) {
    let chars: Vec<char> = data.chars().collect();
    let mut matches: Vec<QuotedMatch> = Vec::new();
    for pattern in 0..4 {
        matches = find_quoted(&chars, pattern);
        if !matches.is_empty() {
            break;
        }
    }
    if matches.is_empty() {
        return (None, None);
    }
    let mut quotes: Vec<(char, usize)> = Vec::new();
    let mut delims: Vec<(char, usize)> = Vec::new();
    for m in &matches {
        bump(&mut quotes, m.quote);
        if let Some(d) = m.delimiter {
            bump(&mut delims, d);
        }
    }
    // `max(dict, key=dict.get)` keeps the first key with the highest count.
    let quotechar = most_common(&quotes);
    let delimiter = most_common(&delims).and_then(|d| if d == '\n' { None } else { Some(d) });
    (quotechar, delimiter)
}

fn bump(counts: &mut Vec<(char, usize)>, key: char) {
    match counts.iter_mut().find(|(k, _)| *k == key) {
        Some(entry) => entry.1 += 1,
        None => counts.push((key, 1)),
    }
}

fn most_common(counts: &[(char, usize)]) -> Option<char> {
    counts
        .iter()
        .max_by_key(|(_, count)| *count)
        .map(|(key, _)| *key)
}

/// The body of a quoted field: doubled quotes or non-quote characters, ending
/// at the first quote that is not doubled. Returns the index of that quote.
fn quoted_body_end(chars: &[char], start: usize, quote: char) -> Option<usize> {
    let mut k = start;
    while k < chars.len() {
        if chars[k] == quote {
            if chars.get(k + 1) == Some(&quote) {
                k += 2;
                continue;
            }
            return Some(k);
        }
        k += 1;
    }
    None
}

/// Scan `chars` for one of the four quoted-field patterns, as `re.findall`
/// would: non-overlapping matches, left to right.
fn find_quoted(chars: &[char], pattern: usize) -> Vec<QuotedMatch> {
    let mut found: Vec<QuotedMatch> = Vec::new();
    let mut i = 0usize;
    while i < chars.len() {
        // Patterns 1 and 2 (indices 0 and 2) start with the delimiter.
        let starts_with_delimiter = pattern == 0 || pattern == 2;
        let mut j = i;
        let mut delimiter: Option<char> = None;
        if starts_with_delimiter {
            if !delimiter_candidate(chars[i]) {
                i += 1;
                continue;
            }
            delimiter = Some(chars[i]);
            j = i + 1;
            if chars.get(j) == Some(&' ') {
                j += 1;
            }
        } else if !(i == 0 || chars[i - 1] == '\n') {
            i += 1;
            continue;
        }
        let quote = match chars.get(j) {
            Some(&c @ ('"' | '\'')) => c,
            _ => {
                i += 1;
                continue;
            }
        };
        let end = match quoted_body_end(chars, j + 1, quote) {
            Some(end) => end,
            None => break,
        };
        let after = end + 1;
        let (matched, trailing_delimiter, next) = match pattern {
            // `,"...",`
            0 => match chars.get(after) {
                Some(c) if Some(*c) == delimiter => (true, None, after + 1),
                _ => (false, None, 0),
            },
            // `"...",`
            1 => match chars.get(after) {
                Some(&c) if delimiter_candidate(c) => {
                    let mut next = after + 1;
                    if chars.get(next) == Some(&' ') {
                        next += 1;
                    }
                    (true, Some(c), next)
                }
                _ => (false, None, 0),
            },
            // `,"..."` at the end of a line
            2 => match chars.get(after) {
                None => (true, None, after),
                Some('\n') => (true, None, after + 1),
                _ => (false, None, 0),
            },
            // `"..."` alone on a line
            _ => match chars.get(after) {
                None => (true, None, after),
                Some('\n') => (true, None, after + 1),
                _ => (false, None, 0),
            },
        };
        if matched {
            found.push(QuotedMatch {
                quote,
                delimiter: trailing_delimiter.or(delimiter),
            });
            i = next.max(i + 1);
        } else {
            i += 1;
        }
    }
    found
}

/// `_guess_delimiter`: look for a character that appears the same number of
/// times on most lines.
fn guess_delimiter(data: &str) -> Option<char> {
    let lines: Vec<&str> = data.split('\n').filter(|l| !l.is_empty()).collect();
    if lines.is_empty() {
        return None;
    }
    let ascii: Vec<char> = (0u8..127).map(|c| c as char).collect();
    let chunk_length = 10.min(lines.len());
    let mut iteration = 0usize;
    // char -> (count per line -> how many lines had that count)
    let mut char_frequency: HashMap<char, HashMap<usize, usize>> = HashMap::new();
    let mut delims: HashMap<char, (usize, usize)> = HashMap::new();
    let mut start = 0usize;
    let mut end = chunk_length;
    while start < lines.len() {
        iteration += 1;
        for line in &lines[start..end.min(lines.len())] {
            for c in &ascii {
                let freq = line.matches(*c).count();
                *char_frequency
                    .entry(*c)
                    .or_default()
                    .entry(freq)
                    .or_insert(0) += 1;
            }
        }
        let mut modes: HashMap<char, (usize, usize)> = HashMap::new();
        for (c, counts) in &char_frequency {
            let mut items: Vec<(usize, usize)> =
                counts.iter().map(|(k, v)| (*k, *v)).collect();
            if items.len() == 1 && items[0].0 == 0 {
                continue;
            }
            if items.len() > 1 {
                // `max` by number of lines; ties go to the first in iteration
                // order, so sort for determinism.
                items.sort_by(|a, b| b.1.cmp(&a.1).then(a.0.cmp(&b.0)));
                let best = items[0];
                let rest: usize = items[1..].iter().map(|i| i.1).sum();
                modes.insert(*c, (best.0, best.1.saturating_sub(rest)));
            } else {
                modes.insert(*c, items[0]);
            }
        }
        let total = (chunk_length * iteration).min(lines.len());
        let mut consistency = 1.0f64;
        let threshold = 0.9f64;
        while delims.is_empty() && consistency >= threshold {
            for (c, v) in &modes {
                if v.0 > 0 && v.1 > 0 && (v.1 as f64 / total as f64) >= consistency {
                    delims.insert(*c, *v);
                }
            }
            consistency -= 0.01;
        }
        if delims.len() == 1 {
            return delims.keys().next().copied();
        }
        start = end;
        end += chunk_length;
    }
    if delims.is_empty() {
        return None;
    }
    if delims.len() > 1 {
        for d in PREFERRED {
            if delims.contains_key(d) {
                return Some(*d);
            }
        }
    }
    // Otherwise take the character with the highest mode.
    let mut items: Vec<((usize, usize), char)> =
        delims.iter().map(|(k, v)| (*v, *k)).collect();
    items.sort();
    items.last().map(|(_, c)| *c)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn detects_comma() {
        let dialect = sniff("id,name\n1,Cleo\n2,Pancakes\n").unwrap();
        assert_eq!(dialect.delimiter, ',');
    }

    #[test]
    fn detects_tab() {
        let dialect = sniff("id\tname\n1\tCleo\n2\tPancakes\n").unwrap();
        assert_eq!(dialect.delimiter, '\t');
    }

    #[test]
    fn detects_semicolon_with_quotes() {
        let dialect = sniff("id;name\n1;\"Cleo\";\n").unwrap();
        assert_eq!(dialect.delimiter, ';');
    }
}
