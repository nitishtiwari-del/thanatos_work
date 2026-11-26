//! Thin conveniences over `fancy_regex` that mirror the `re` functions the
//! Python tools used.

use fancy_regex::{Captures, Regex};

/// Compiles a pattern, panicking only on patterns baked into the binary.
///
/// Every call site passes a literal pattern carried over from the Python
/// sources, so a failure here is a programming error rather than bad input.
pub fn compile(pattern: &str) -> Regex {
    Regex::new(pattern).expect("built-in regular expression")
}

/// `re.search`: the first match anywhere in the text.
pub fn search<'t>(regex: &Regex, text: &'t str) -> Option<Captures<'t>> {
    regex.captures(text).ok().flatten()
}

/// True when the pattern matches anywhere in the text.
pub fn is_match(regex: &Regex, text: &str) -> bool {
    regex.is_match(text).unwrap_or(false)
}

/// `re.findall` for a pattern with no capture groups or exactly one group:
/// the whole match, or the group, for every non-overlapping match.
pub fn findall(regex: &Regex, text: &str) -> Vec<String> {
    let group = if regex.captures_len() > 1 { 1 } else { 0 };
    regex
        .captures_iter(text)
        .filter_map(|c| c.ok())
        .filter_map(|c| c.get(group).map(|m| m.as_str().to_string()))
        .collect()
}

/// `re.findall` for a pattern with several capture groups.
pub fn findall_groups(regex: &Regex, text: &str) -> Vec<Vec<String>> {
    let count = regex.captures_len();
    regex
        .captures_iter(text)
        .filter_map(|c| c.ok())
        .map(|c| {
            (1..count)
                .map(|i| c.get(i).map(|m| m.as_str().to_string()).unwrap_or_default())
                .collect()
        })
        .collect()
}

/// `re.finditer`, yielding the owned capture texts of every match.
pub fn finditer(regex: &Regex, text: &str) -> Vec<Vec<Option<String>>> {
    let count = regex.captures_len();
    regex
        .captures_iter(text)
        .filter_map(|c| c.ok())
        .map(|c| {
            (0..count)
                .map(|i| c.get(i).map(|m| m.as_str().to_string()))
                .collect()
        })
        .collect()
}

/// `re.sub` with a literal replacement that may contain no group references.
pub fn sub_literal(regex: &Regex, text: &str, replacement: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut last = 0;
    for found in regex.find_iter(text).filter_map(|m| m.ok()) {
        out.push_str(&text[last..found.start()]);
        out.push_str(replacement);
        last = found.end();
    }
    out.push_str(&text[last..]);
    out
}
