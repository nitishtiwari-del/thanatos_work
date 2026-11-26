//! The part of Python's `textwrap` that `optparse` uses to format help.
//!
//! The option help and the description are wrapped with `textwrap.wrap` and
//! `textwrap.fill` at their default settings, so the greedy line breaking and
//! the word separator pattern are reproduced here.

use std::sync::OnceLock;

use crate::pyre::{Pattern, W};
use crate::pystr;

/// `textwrap.TextWrapper.wordsep_re`.
///
/// The pattern splits text into whitespace runs, em-dashes between words and
/// words which may be hyphenated. `word_punct`, `letters`, `whitespace` and
/// `nowhitespace` are spelled out with Python's character classes.
fn wordsep_re() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| {
        let ws = r"[\t\n\x0b\x0c\r ]";
        let nws = r"[^\t\n\x0b\x0c\r ]";
        let wp = format!("[{W}!\"'&.,?]");
        // `[^\d\W]` is a word character which is not a decimal digit.
        let lt = r"[_\p{L}\p{Nl}\p{No}]";
        let source = format!(
            "({ws}+|(?<={wp})-{{2,}}(?=[{W}])|{nws}+?(?:\
             -(?:(?<={lt}{{2}}-)|(?<={lt}-{lt}-))(?={lt}-?{lt})\
             |(?={ws}|\\z)\
             |(?<={wp})(?=-{{2,}}[{W}])))"
        );
        Pattern::new(&source)
    })
}

/// Wrap `text` to `width` columns.
pub fn wrap(text: &str, width: usize) -> Vec<String> {
    wrap_indented(text, width, "", "")
}

/// Wrap `text`, prefixing the first and the following lines.
pub fn wrap_indented(
    text: &str,
    width: usize,
    initial_indent: &str,
    subsequent_indent: &str,
) -> Vec<String> {
    let text = munge_whitespace(text);
    let mut chunks: Vec<String> = split(&text);
    chunks.reverse();

    let mut lines: Vec<String> = Vec::new();
    while !chunks.is_empty() {
        let mut cur_line: Vec<String> = Vec::new();
        let mut cur_len = 0usize;
        let indent = if lines.is_empty() {
            initial_indent
        } else {
            subsequent_indent
        };
        let line_width = width.saturating_sub(indent.chars().count());

        // Drop any leading whitespace on a continuation line.
        if !lines.is_empty() && chunks.last().is_some_and(|c| pystr::strip(c).is_empty()) {
            chunks.pop();
        }

        while let Some(chunk) = chunks.last() {
            let len = chunk.chars().count();
            if cur_len + len <= line_width {
                cur_len += len;
                cur_line.push(chunks.pop().expect("checked"));
            } else {
                break;
            }
        }

        // The line is full; a chunk too long to ever fit is broken up.
        if chunks
            .last()
            .is_some_and(|c| c.chars().count() > line_width)
        {
            handle_long_word(&mut chunks, &mut cur_line, cur_len, line_width);
        }

        // Drop any trailing whitespace on the line.
        if cur_line.last().is_some_and(|c| pystr::strip(c).is_empty()) {
            cur_line.pop();
        }

        if !cur_line.is_empty() {
            lines.push(format!("{indent}{}", cur_line.concat()));
        }
    }
    lines
}

/// Wrap `text` and join the lines, as `textwrap.fill` does.
pub fn fill(text: &str, width: usize) -> String {
    wrap(text, width).join("\n")
}

fn munge_whitespace(text: &str) -> String {
    pystr::expandtabs(text, 8)
        .chars()
        .map(|c| {
            if matches!(c, '\t' | '\n' | '\u{b}' | '\u{c}' | '\r') {
                ' '
            } else {
                c
            }
        })
        .collect()
}

/// Split the text into indivisible chunks.
fn split(text: &str) -> Vec<String> {
    // `re.split` on a pattern with one group yields the text between matches
    // and the matched separators; empty pieces are dropped.
    let mut out = Vec::new();
    let mut last = 0usize;
    for m in wordsep_re().find_iter(text, 0) {
        if m.start() > last {
            out.push(text[last..m.start()].to_string());
        }
        let piece = m.as_str(text);
        if !piece.is_empty() {
            out.push(piece.to_string());
        }
        last = m.end();
    }
    if last < text.len() {
        out.push(text[last..].to_string());
    }
    out
}

fn handle_long_word(
    reversed_chunks: &mut Vec<String>,
    cur_line: &mut Vec<String>,
    cur_len: usize,
    width: usize,
) {
    let space_left = if width < 1 { 1 } else { width - cur_len };
    let chunk = reversed_chunks.pop().expect("the caller checked");
    let chars: Vec<char> = chunk.chars().collect();
    let mut end = space_left.min(chars.len());
    if chars.len() > space_left {
        // Break after a hyphen when one is available in the part that fits.
        let hyphen = chars[..space_left].iter().rposition(|c| *c == '-');
        if let Some(hyphen) = hyphen.filter(|h| *h > 0) {
            if chars[..hyphen].iter().any(|c| *c != '-') {
                end = hyphen + 1;
            }
        }
    }
    cur_line.push(chars[..end].iter().collect());
    reversed_chunks.push(chars[end..].iter().collect());
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn breaks_on_hyphens_like_python() {
        let text = "A Python implementation of John Gruber's Markdown. \
                    https://python-markdown.github.io/";
        assert_eq!(
            fill(text, 78),
            "A Python implementation of John Gruber's Markdown. https://python-\n\
             markdown.github.io/"
        );
    }

    #[test]
    fn whitespace_is_expanded_but_not_collapsed() {
        assert_eq!(wrap("a  b\tc", 10), vec!["a  b    c"]);
        assert_eq!(wrap("a  b  c", 4), vec!["a  b", "c"]);
    }
}
